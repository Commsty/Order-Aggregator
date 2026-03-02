package logging

import (
	"encoding/json"
	"log/slog"
)

func JSON(key string, value any) slog.Attr {
	b, err := json.Marshal(value)
	if err != nil {
		return slog.String(key, "<json marshal error: "+err.Error()+">")
	}
	return slog.String(key, string(b))
}

func JSONPretty(key string, value any) slog.Attr {
	b, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return slog.String(key, "<json marshal error: "+err.Error()+">")
	}
	return slog.String(key, string(b))
}
