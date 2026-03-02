package logging

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
)

type PrettyHandler struct {
	inner slog.Handler
	w     io.Writer
	mu    *sync.Mutex
}

func NewPrettyHandler(inner slog.Handler, w io.Writer) *PrettyHandler {
	return &PrettyHandler{inner: inner, w: w, mu: &sync.Mutex{}}
}

func (h *PrettyHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *PrettyHandler) Handle(ctx context.Context, record slog.Record) error {
	var op, errMsg, details string
	hasOp := false
	hasError := false

	record.Attrs(func(a slog.Attr) bool {
		val := a.Value.String()
		switch a.Key {
		case "op":
			op = val
			hasOp = true
		case "error":
			errMsg = val
			hasError = true
		case "details":
			details = val
		}
		return true
	})

	if hasOp && hasError {
		h.mu.Lock()
		defer h.mu.Unlock()

		headerRecord := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
		if err := h.inner.Handle(ctx, headerRecord); err != nil {
			return err
		}
		_, _ = io.WriteString(h.w, "\n  op: ")
		_, _ = io.WriteString(h.w, op)
		_, _ = io.WriteString(h.w, "\n  error: ")
		_, _ = io.WriteString(h.w, errMsg)
		if details != "" {
			_, _ = io.WriteString(h.w, "\n  details:\n")
			for line := range strings.SplitSeq(strings.TrimSuffix(details, "\n"), "\n") {
				_, _ = io.WriteString(h.w, "    ")
				_, _ = io.WriteString(h.w, line)
				_, _ = io.WriteString(h.w, "\n")
			}
		}
		_, _ = io.WriteString(h.w, "\n")
		return nil
	}

	var prettyAttrs []struct {
		key   string
		value string
	}
	newRecord := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	record.Attrs(func(a slog.Attr) bool {
		val := a.Value.String()
		if strings.Contains(val, "\n") {
			prettyAttrs = append(prettyAttrs, struct{ key, value string }{a.Key, val})
			newRecord.AddAttrs(slog.String(a.Key, "(see below)"))
		} else {
			newRecord.AddAttrs(a)
		}
		return true
	})

	if err := h.inner.Handle(ctx, newRecord); err != nil {
		return err
	}

	if len(prettyAttrs) == 0 {
		return nil
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	for _, p := range prettyAttrs {
		_, _ = io.WriteString(h.w, "\n  ")
		_, _ = io.WriteString(h.w, p.key)
		_, _ = io.WriteString(h.w, ":\n")
		for line := range strings.SplitSeq(p.value, "\n") {
			_, _ = io.WriteString(h.w, "    ")
			_, _ = io.WriteString(h.w, line)
			_, _ = io.WriteString(h.w, "\n")
		}
	}
	return nil
}

func (h *PrettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &PrettyHandler{inner: h.inner.WithAttrs(attrs), w: h.w, mu: h.mu}
}

func (h *PrettyHandler) WithGroup(name string) slog.Handler {
	return &PrettyHandler{inner: h.inner.WithGroup(name), w: h.w, mu: h.mu}
}
