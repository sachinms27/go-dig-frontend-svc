package v1

import (
	"encoding/json"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
	"github.com/sachinms27/go-dig-frontend-svc/internal/db"
	m "github.com/sachinms27/go-dig-frontend-svc/internal/middelware"
	"github.com/sachinms27/go-dig-frontend-svc/pkg/types"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/log"
	pb "github.com/sachinms27/go-dig-lookup-svc/pkg/types"
	"net/http"
)

const pageSize = 10

// GetHistory retrieves the DNS query history of all users
// @Summary Get all DNS queries ordered by timestamp
// @Description Retrieves the DNS query history of all users
// @Description Results are paginated with 10 queries per page
// @Description Response will include the field next_query_time_stamp which is a unix time stamp of the next query in the database
// @Description To get logs beginning from a given time stamp include the since=<unix_time_stamp> URL query parameter
// @Tags go-dig v1
// @Produce json
// @Param since query string false "get query history since a given unix time"
// @Router /api/v1/dig/history [get]
// @Success 200 {list of objects} types.DnsQueryHistory
// @Failure 400 {object} types.ErrResponse
// @Failure 503 {object} types.ErrResponse
func GetHistory(w http.ResponseWriter, r *http.Request) {
	rId := r.Context().Value(middleware.RequestIDKey).(string)
	logger := r.Context().Value(m.LoggerKey).(log.Logger)
	dbClient := r.Context().Value(m.DbClientKey).(db.ClientInterface)
	lastQueryTimeStamp := r.Context().Value(m.LastQueryTimeStampKey).(int64)

	logger.Info("Received Get Query History request", log.Int64("last-query-since", lastQueryTimeStamp), log.String("request-id", rId))

	if err := render.Render(w, r, dbClient.GetDnsQueryHistory(lastQueryTimeStamp, pageSize)); err != nil {
		_ = render.Render(w, r, types.ErrRender(err))
		return
	}
}

// QueryDNS performs a DNS lookup for a given domain and record type
// @Summary Get DNS answer for a given Domain and Query type
// @Description Frontend-Service performs a DNS lookup over gRPC via the Lookup-Service
// @Description Lookup-Service implements a recursive DNS resolver with Cache
// @Tags go-dig v1
// @Produce json
// @Router /api/v1/dig [post]
// @Success 200 {object} pb.DnsResponse
// @Failure 400 {object} types.ErrResponse
// @Failure 503 {object} types.ErrResponse
func QueryDNS(w http.ResponseWriter, r *http.Request) {
	rId := r.Context().Value(middleware.RequestIDKey).(string)
	logger := r.Context().Value(m.LoggerKey).(log.Logger)
	lookupClient := r.Context().Value(m.LookupSvcClientConnKey).(pb.DnsServiceClient)
	dbClient := r.Context().Value(m.DbClientKey).(db.ClientInterface)
	req := r.Context().Value(m.LookupDnsRequestKey).(*pb.DnsRequest)

	logger.Info("performing dns lookup", log.String("domain", req.DomainName), log.String("query-type", req.Type.String()), log.String("request-id", rId))
	resp, err := lookupClient.Lookup(r.Context(), req)
	if err != nil {
		logger.Error("failed to perform lookup", log.String("request-id", rId), log.Error(err))
		_ = render.Render(w, r, types.ErrInternalServerError(err))
		return
	}

	logger.Info("save lookup query in db", log.String("domain", req.DomainName), log.String("query-type", req.Type.String()), log.String("request-id", rId))
	go func() {
		if err = dbClient.StoreDnsQueryRequest(req); err != nil {
			logger.Error("error saving dns request in db", log.String("request-id", rId), log.Error(err))
		}
	}()

	logger.Info("lookup success", log.String("domain", req.DomainName), log.String("query-type", req.Type.String()), log.String("request-id", rId))
	if err = json.NewEncoder(w).Encode(resp); err != nil {
		logger.Error("response parser error", log.String("request-id", rId), log.Error(err))
		_ = render.Render(w, r, types.ErrRender(err))
	}
}
