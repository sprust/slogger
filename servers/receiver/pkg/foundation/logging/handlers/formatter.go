package handlers

import (
	"log/slog"
	"strings"
)

func makeMessageByRecord(r slog.Record) string {
	var builder strings.Builder

	builder.WriteString(r.Time.Format("2006-01-02 15:04:05.000"))
	builder.WriteByte(' ')
	builder.WriteString(r.Level.String())
	builder.WriteByte(' ')
	builder.WriteString(r.Message)

	r.Attrs(func(attr slog.Attr) bool {
		if attr.Equal(slog.Attr{}) {
			return true
		}

		builder.WriteByte(' ')
		builder.WriteString(attr.Key)
		builder.WriteByte('=')
		builder.WriteString(attr.Value.String())

		return true
	})

	return builder.String()
}
