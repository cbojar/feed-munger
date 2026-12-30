package feeds

import "time"

func firstOf(values ...*time.Time) *time.Time {
	for _, value := range values {
		if value != nil {
			return value
		}
	}

	return nil
}

func firstOfFormatted(format string, values ...*time.Time) string {
	if timestamp := firstOf(values...); timestamp == nil {
		return ""
	} else {
		return timestamp.Format(format)
	}
}
