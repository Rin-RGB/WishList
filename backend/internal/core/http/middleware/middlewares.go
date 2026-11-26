package core_middleware

import (
	"net/http"
	"time"

	"Wishlist/internal/core/errors"
	"Wishlist/internal/core/http/response"
	"Wishlist/internal/core/logger"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const requestIDHeader = "X-Request-ID"

func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(requestIDHeader)
			if requestID == "" {
				requestID = uuid.NewString()
			}
			r.Header.Set(requestIDHeader, requestID)
			w.Header().Set(requestIDHeader, requestID)
			next.ServeHTTP(w, r)
		})
	}
}

func Logger(logger *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestLogger := logger.With(
				zap.String("request_id", r.Header.Get(requestIDHeader)),
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
			)
			next.ServeHTTP(w, r.WithContext(core_logger.CtxWithLogger(r.Context(), requestLogger)))
		})
	}
}

func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writer := core_response.WrapWriter(w, r.Context())
			logger := core_logger.FromContext(r.Context())
			startedAt := time.Now()
			logger.Debug("starting request")

			next.ServeHTTP(writer, r)

			logger.Debug("request completed",
				zap.Int("status", writer.StatusCode),
				zap.Duration("duration", time.Since(startedAt)),
			)
		})
	}
}

func PanicRecoverer() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writer := core_response.WrapWriter(w, r.Context())
			defer func() {
				panicValue := recover()
				if panicValue == nil {
					return
				}
				if panicValue == http.ErrAbortHandler {
					panic(http.ErrAbortHandler)
				}

				core_logger.FromContext(r.Context()).Error("panic recovered",
					zap.Any("panic", panicValue), zap.Stack("stack"))
				if writer.Committed() {
					panic(http.ErrAbortHandler)
				}
				writer.WriteError(core_errors.ErrInternal)
			}()
			next.ServeHTTP(writer, r)
		})
	}
}
