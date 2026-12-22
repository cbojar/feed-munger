package write

type Attributes map[string]string

func ValueOrDefault(value string, defaultValue string) string {
	if value != "" {
		return value
	} else {
		return defaultValue
	}
}
