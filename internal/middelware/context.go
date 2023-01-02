package middleware

import (
	"context"
	"errors"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/log"
	pb "github.com/sachinms27/go-dig-lookup-svc/pkg/types"
	"github.com/sachinms27/go-dig/frontend-svc/internal/db"
	"github.com/sachinms27/go-dig/frontend-svc/pkg/types"
	"google.golang.org/grpc"
	"net/http"
)

func SetLookupSvcContext(c grpc.ClientConnInterface) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), LookupSvcClientConnKey, pb.NewDnsServiceClient(c))
			next.ServeHTTP(w, r.WithContext(ctx))
		}
		return http.HandlerFunc(fn)
	}
}

func ValidateDnsQueryRequest() func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			logger := r.Context().Value(LoggerKey).(log.Logger)
			rId := r.Context().Value(middleware.RequestIDKey).(string)
			var req types.DnsQuery
			if err := render.Decode(r, &req); err != nil {
				logger.Error("new dns query http request - invalid request payload", log.String("request-id", rId))
				_ = render.Render(w, r, types.ErrInvalidRequest(err))
				return
			}

			if req.DomainName == "" {
				logger.Error("new dns query http request - empty domain name", log.String("request-id", rId))
				_ = render.Render(w, r, types.ErrInvalidRequest(errors.New("domain_name cannot be empty")))
				return
			}

			if req.Type == "" {
				logger.Error("new dns query http request - empty record type", log.String("request-id", rId))
				_ = render.Render(w, r, types.ErrInvalidRequest(errors.New("record type cannot be empty")))
				return
			}

			recType, ok := pb.RECORDTYPE_value[req.Type]
			if !ok {
				logger.Error("new dns query http request - unsupported record type", log.String("request-id", rId), log.String("record-type", req.Type))
				_ = render.Render(w, r, types.ErrInvalidRequest(errors.New("record type must one of supported DNS record type")))
				return
			}
			recordType := pb.RECORDTYPE(recType)

			// use ANY if record type is unspecified
			if recordType == pb.RECORDTYPE_UNSPECIFIED {
				recordType = pb.RECORDTYPE_ANY
			}

			ctx := context.WithValue(r.Context(), LookupDnsRequestKey, &pb.DnsRequest{
				DomainName: req.DomainName,
				Type:       recordType,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		}
		return http.HandlerFunc(fn)
	}
}

func SetDbClientContext(dbClient db.ClientInterface) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), DbClientKey, dbClient)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
		return http.HandlerFunc(fn)
	}
}
