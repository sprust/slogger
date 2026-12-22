package datetime_helper

import (
	"fmt"
	"log/slog"
	"time"
)

// ConvertLoggedAt reads a trace's logged-at moment in UTC, at the microsecond precision
// of the traces table. The precision is part of the trace's key there: a create and its
// update meet only if both round the same moment the same way.
func ConvertLoggedAt(loggedAt interface{}) time.Time {
	if loggedAtTime, ok := loggedAt.(time.Time); ok {
		return loggedAtTime.UTC().Truncate(time.Microsecond)
	}

	loggedAtString, ok := loggedAt.(string)

	if ok {
		layouts := []string{
			time.RFC3339Nano,
			time.RFC3339,
			"2006-01-02 15:04:05.999999999",
			"2006-01-02 15:04:05",
		}

		for _, layout := range layouts {
			t, err := time.Parse(layout, loggedAtString)

			if err == nil {
				return t.UTC().Truncate(time.Microsecond)
			}
		}
	}

	slog.Error(fmt.Sprintf("failed to parse loggedAt: %T(%v)", loggedAt, loggedAt))

	return time.Now().UTC().Truncate(time.Microsecond)
}
