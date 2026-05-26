//go:build !solution

package requestlog

import (
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *responseWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *responseWriter) Write(b []byte) (int, error) {
	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

var reqIDCounter uint64

func nextRequestID() string {
	id := atomic.AddUint64(&reqIDCounter, 1)
	return strconv.FormatUint(id, 10)
}

func Log(l *zap.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := nextRequestID()
			startFields := []zap.Field{
				zap.String("path", r.URL.Path),
				zap.String("method", r.Method),
				zap.String("request_id", id),
			}
			l.Info("request started", startFields...)
			start := time.Now()
			rw := &responseWriter{ResponseWriter: w}

			defer func() {
				if rec := recover(); rec != nil {
					l.Info("request panicked",
						zap.String("path", r.URL.Path),
						zap.String("method", r.Method),
						zap.String("request_id", id),
					)
					panic(rec)
				}

				code := rw.statusCode
				if code == 0 {
					code = http.StatusOK
				}
				duration := time.Since(start)

				l.Info("request finished",
					zap.String("path", r.URL.Path),
					zap.String("method", r.Method),
					zap.String("request_id", id),
					zap.Int("status_code", code),
					zap.Duration("duration", duration),
				)
			}()

			next.ServeHTTP(rw, r)
		})
	}
}
