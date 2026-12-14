package utils

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
)

var SecLog *slog.Logger

func InitSecurityLogger() {
	logDir := "./logs"
	if err := os.MkdirAll(logDir, 0750); err != nil {
		panic("CRITICAL: failed to create security log directory")
	}

	logFile := filepath.Join(logDir, "security_audit.log")
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		panic("CRITICAL: failed to open security_audit.log")
	}

	handler := slog.NewJSONHandler(file, &slog.HandlerOptions{
		Level: slog.LevelWarn,
	})

	SecLog = slog.New(handler)
}

func LogSecurityEvent(ctx context.Context, eventType string, actorID string, actorIP string, targetID string, details string) {
	if SecLog == nil {
		return
	}

	SecLog.WarnContext(ctx, "SECURITY_ALERT",
		slog.String("event_type", eventType),
		slog.String("actor_id", actorID),
		slog.String("actor_ip", actorIP),
		slog.String("target_id", targetID),
		slog.String("details", details),
	)
}
