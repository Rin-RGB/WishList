package core_response

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"Wishlist/internal/core/errors"
	"Wishlist/internal/core/logger"

	"go.uber.org/zap"
)

type Writer struct {
	http.ResponseWriter
	StatusCode int
	logger     *zap.Logger
	committed  bool
}

func WrapWriter(w http.ResponseWriter, ctx context.Context) *Writer {
	if writer, ok := w.(*Writer); ok {
		return writer
	}
	return &Writer{ResponseWriter: w, StatusCode: http.StatusOK, logger: core_logger.FromContext(ctx)}
}

func (w *Writer) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *Writer) Committed() bool {
	return w.committed
}

func (w *Writer) WriteHeader(status int) {
	if w.committed {
		return
	}
	w.ResponseWriter.WriteHeader(status)
	if status >= 200 || status == http.StatusSwitchingProtocols {
		w.StatusCode = status
		w.committed = true
	}
}

func (w *Writer) Write(body []byte) (int, error) {
	if !w.committed {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

func (w *Writer) WriteJSON(status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		w.WriteError(fmt.Errorf("encode JSON response: %w", err))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if _, err := w.Write(append(data, '\n')); err != nil {
		w.logger.Error("write HTTP response", zap.Error(err))
	}
}

func (w *Writer) WriteError(err error) {
	status, body := mapError(err)
	if status >= http.StatusInternalServerError && err != core_errors.ErrInternal {
		w.logger.Error("request failed", zap.Error(err))
	}
	if body.Code == "unauthorized" {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	w.WriteJSON(status, body)
}
