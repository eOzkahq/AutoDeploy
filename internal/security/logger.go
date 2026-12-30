package security

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
)

// RedactingHandler wraps an slog.Handler and masks secrets in messages and attributes.
type RedactingHandler struct {
	next     slog.Handler
	redactor *Redactor
}

// NewJSONLogger returns a structured JSON slog.Logger backed by a RedactingHandler.
func NewJSONLogger(w io.Writer, level string, redactor *Redactor) *slog.Logger {
	if w == nil {
		w = os.Stdout
	}
	if redactor == nil {
		redactor = NewRedactor()
	}
	jsonHandler := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: parseLogLevel(level),
	})
	return slog.New(NewRedactingHandler(jsonHandler, redactor))
}

// NewRedactingHandler wraps next so all log records pass through redactor.
func NewRedactingHandler(next slog.Handler, redactor *Redactor) *RedactingHandler {
	return &RedactingHandler{
		next:     next,
		redactor: redactor,
	}
}

func (h *RedactingHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *RedactingHandler) Handle(ctx context.Context, record slog.Record) error {
	clean := slog.NewRecord(record.Time, record.Level, h.redactor.Redact(record.Message), record.PC)
	record.Attrs(func(attr slog.Attr) bool {
		clean.AddAttrs(h.redactAttr(attr))
		return true
	})
	return h.next.Handle(ctx, clean)
}

func (h *RedactingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clean := make([]slog.Attr, len(attrs))
	for i, attr := range attrs {
		clean[i] = h.redactAttr(attr)
	}
	return &RedactingHandler{
		next:     h.next.WithAttrs(clean),
		redactor: h.redactor,
	}
}

func (h *RedactingHandler) WithGroup(name string) slog.Handler {
	return &RedactingHandler{
		next:     h.next.WithGroup(name),
		redactor: h.redactor,
	}
}

func (h *RedactingHandler) redactAttr(attr slog.Attr) slog.Attr {
	switch attr.Value.Kind() {
	case slog.KindString:
		return slog.String(attr.Key, h.redactor.Redact(attr.Value.String()))
	case slog.KindGroup:
		group := attr.Value.Group()
		clean := make([]slog.Attr, len(group))
		for i, item := range group {
			clean[i] = h.redactAttr(item)
		}
		return slog.Attr{Key: attr.Key, Value: slog.GroupValue(clean...)}
	case slog.KindAny:
		if err, ok := attr.Value.Any().(error); ok && err != nil {
			return slog.String(attr.Key, h.redactor.Redact(err.Error()))
		}
		return slog.String(attr.Key, h.redactor.Redact(fmt.Sprint(attr.Value.Any())))
	default:
		return attr
	}
}

func parseLogLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
