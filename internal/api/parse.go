package api

import "strconv"

func parseLimit(raw string) int {
	if raw == "" {
		return 20
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return 20
	}
	if value > 100 {
		return 100
	}
	return value
}
func firstQuery(values map[string][]string, key string) string {
	if value := values[key]; len(value) > 0 {
		return value[0]
	}
	return ""
}
func hasQuery(values map[string][]string, key string) bool { return firstQuery(values, key) != "" }
