package middleware

import (
	"context"
	"fmt"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/log"
	"github.com/sachinms27/go-dig/frontend-svc/pkg/types"
	"net/http"
	"strconv"
	"time"
)

// Pagination middleware is used to extract the last query time stamp from the url query
func Pagination(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rId := r.Context().Value(middleware.RequestIDKey).(string)
		logger := r.Context().Value(LoggerKey).(log.Logger)
		lastQueryTimeString := r.URL.Query().Get(string(LastQueryTimeStampKey))
		lastQueryTime := time.Now().UnixNano()
		if lastQueryTimeString != "" {
			logger.Info("parsing pagination key from Url Query", log.String("query-since", lastQueryTimeString), log.String("request-id", rId))
			// time_since must be in the unix timestamp format with nano time precision
			var err error
			lastQueryTime, err = strconv.ParseInt(lastQueryTimeString, 10, 64)
			if err != nil {
				_ = render.Render(w, r, types.ErrInvalidRequest(fmt.Errorf("couldn't read %s: %w", LastQueryTimeStampKey, err)))
				return
			}

		} else {
			logger.Info("no pagination key in for last query time-stamp. Use current time as default")
		}
		ctx := context.WithValue(r.Context(), LastQueryTimeStampKey, lastQueryTime)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
