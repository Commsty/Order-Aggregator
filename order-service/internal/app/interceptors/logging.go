package logmw

import (
	"context"
	"log/slog"
	"order-service/internal/app/logging"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

func UnaryServerInterceptor(log *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {

		start := time.Now()
		requestID := extractRequestID(ctx)
		clientIP := getClientIP(ctx)
		resp, err := handler(ctx, req)
		duration := time.Since(start)
		st, _ := status.FromError(err)

		log.Info("gRPC request", logging.JSONPretty("request", struct {
			RequestID string `json:"request_id"`
			Method    string `json:"method"`
			Code      int    `json:"code"`
			Status    string `json:"status"`
			Duration  int64  `json:"duration_ms"`
			IP        string `json:"ip"`
		}{
			RequestID: requestID,
			Method:    info.FullMethod,
			Code:      int(st.Code()),
			Status:    st.Code().String(),
			Duration:  duration.Milliseconds(),
			IP:        clientIP,
		}))

		return resp, err
	}
}

func getClientIP(ctx context.Context) string {
	if p, ok := peer.FromContext(ctx); ok {
		return p.Addr.String()
	}
	return "unknown"
}

func extractRequestID(ctx context.Context) string {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if values := md.Get("request_id"); len(values) > 0 && values[0] != "" {
			return values[0]
		}
	}

	return "empty request id"
}
