package grpc

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/wwhoisriri/go-courses/internal/logging"
	"github.com/wwhoisriri/go-courses/internal/requestid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func (m RequestMetrics) MetricsInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	startedAt := time.Now()

	response, err := handler(ctx, req)

	duration := time.Since(startedAt).Seconds()
	code := status.Code(err).String()

	m.requests.WithLabelValues(info.FullMethod, code).Inc()
	m.duration.WithLabelValues(info.FullMethod).Observe(duration)

	return response, err
}

func RequestIDInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	id := rand.Text()
	ctx = requestid.WithID(ctx, id)

	logger := logging.RequestLogger(ctx)
	logger.Info("gRPC request received", "method", info.FullMethod)

	err := grpc.SetHeader(ctx, metadata.Pairs("x-request-id", id))
	if err != nil {
		logger.Error("failed to set gRPC response header", "error", err)
		return nil, err
	}

	return handler(ctx, req)
}
