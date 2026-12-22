package logging

import (
	"context"
	"log/slog"

	"github.com/wwhoisriri/go-courses/internal/requestid"
)

func RequestLogger(ctx context.Context) *slog.Logger {
	id := requestid.FromContext(ctx)
	if id == "" {
		return slog.Default()
	}
	return slog.With("request_id", id)
}
