package main_test

import (
	"log/slog"
	"testing"
)

func TestSlogGroupAttrs(t *testing.T) {
	slog.Info("My custom log message",
		slog.GroupAttrs("user",
			slog.Int("id", 1),
			slog.String("name", "John Smith"),
			slog.String("email", "jsmith@email.com"),
			slog.String("age", "30"),
			slog.Bool("active", true),
			slog.Any("metadata", []byte(`{"request_id":"123abc","host":"example.com"}`)),
		),
		slog.GroupAttrs("order",
			slog.Int("id", 2),
			slog.String("type", "order"),
			slog.Float64("salary", 5000.0),
			slog.Float64("bonus", 100),
		),
	)
}
