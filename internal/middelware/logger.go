package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/sachinms27/go-dig-lookup-svc/pkg/log"
)

// SetLogger returns a middleware that logs the start and end of each request, along
// with some useful data about what was requested, what the response status was,
// and how long it took to return.
// Inspired by https://github.com/treastech/logger
func SetLogger(l log.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			t1 := time.Now()
			defer func() {
				l.Info("served request",
					log.String("proto", r.Proto),
					log.String("method", r.Method),
					log.String("path", r.URL.Path),
					log.Duration(time.Since(t1)),
					log.Int("status", ww.Status()),
					log.Int("size", ww.BytesWritten()),
					log.String("reqId", middleware.GetReqID(r.Context())))
			}()

			ctx := context.WithValue(r.Context(), LoggerKey, l)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
		return http.HandlerFunc(fn)
	}
}
