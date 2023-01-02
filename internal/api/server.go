package api

import (
	"context"
	"errors"
	"fmt"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/render"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/log"
	v1 "github.com/sachinms27/go-dig/frontend-svc/internal/api/v1"
	"github.com/sachinms27/go-dig/frontend-svc/internal/db"
	m "github.com/sachinms27/go-dig/frontend-svc/internal/middelware"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net/http"
	"time"
)

const (
	LookupSvcFqdn = "lookup.svc.fqdn"
	LookupSvcPort = "lookup.svc.port"
)

const (
	SettingAppHttpPort = "app.http.port"
)

type Server interface {
	Start(ctx context.Context, client db.ClientInterface) error
}

type httpServer struct {
	*http.Server
	dbClient       db.ClientInterface
	lookupSvcAddr  string
	grpcClientPool grpc.ClientConnInterface
}

func NewServer(cfg config.Configuration) (Server, error) {
	port := config.GetSettingAsInt(cfg, SettingAppHttpPort, 80)

	lookupSvcfqdn, ok := cfg.Setting(LookupSvcFqdn, "localhost")
	if !ok {
		return nil, errors.New("failed to read lookup service fqdn from config")
	}
	lookupSvcPort := config.GetSettingAsInt(cfg, LookupSvcPort, 5002)

	return &httpServer{
		Server: &http.Server{
			Addr: fmt.Sprintf(":%d", port),
		},
		lookupSvcAddr: fmt.Sprintf("%s:%d", lookupSvcfqdn, lookupSvcPort),
	}, nil
}

// addRoutes configures a chi router and sets up the routes
// @title Remote Logger API
// @description Components can use this API to write logs into a mongo DB
// @description It also does this.
// @contact.name Sachin Mandya Shankar
// @contact.email sachincountache@gmail.com
// @host localhost:8080
// @BasePath /v1/log
func (s *httpServer) addRoutes(ctx context.Context) {
	logger := log.FromContext(ctx)
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://", "https://"},
		AllowedMethods:   []string{"GET", "POST"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(middleware.Heartbeat("/ping"))
	r.Use(middleware.RequestID)
	r.Use(render.SetContentType(render.ContentTypeJSON))
	r.Use(m.SetLogger(logger))
	r.HandleFunc("/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.RequestURI+"/", http.StatusMovedPermanently)
	})
	r.Get("/swagger*", httpSwagger.Handler())

	// add v1 api
	r.Route("/api/v1/dig", func(r chi.Router) {
		// GET dns query history
		r.With(
			m.SetDbClientContext(s.dbClient),
			m.Pagination,
		).Get("/history", v1.GetHistory)

		// POST dns lookup
		// Use middlewares for validating query and storing query in DB
		r.With(
			m.ValidateDnsQueryRequest(),
			m.SetLookupSvcContext(s.grpcClientPool),
			m.SetDbClientContext(s.dbClient),
		).Post("/", v1.QueryDNS)
	})

	s.Handler = r
}

func (s *httpServer) Start(ctx context.Context, client db.ClientInterface) error {
	logger := log.FromContext(ctx)

	logger.Info("try DB ping")
	var err error
	if err = client.Ping(); err != nil {
		logger.Error("failed to ping DB", log.Error(err))
		return err
	}
	s.dbClient = client

	logger.Info("dial grpc connection pool for lookup svc", log.String("addr", s.lookupSvcAddr))
	cred := grpc.WithTransportCredentials(insecure.NewCredentials())
	s.grpcClientPool, err = grpc.DialContext(ctx, s.lookupSvcAddr, cred)
	if err != nil {
		logger.Error("error dialling grpc connection pool", log.String("addr", s.lookupSvcAddr))
		return err
	}

	logger.Info("adding default routes...")
	s.addRoutes(ctx)

	//graceful shutdown
	go func() {
		<-ctx.Done()
		logger.Info("initiating http shutdown gracefully...")
		ctxShutDown, cCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer func() {
			cCancel()
		}()

		if err = s.Shutdown(ctxShutDown); err != nil {
			logger.Error("failed to shut down http gracefully", log.Error(err))
		}
	}()

	logger.Info("starting http server...", log.String("host", s.Addr))
	return s.ListenAndServe()
}
