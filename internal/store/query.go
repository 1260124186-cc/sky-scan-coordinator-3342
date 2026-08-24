package store

import (
	"example.com/sky-scan-coordinator/internal/domain"
	"sort"
	"strings"
)

func sortObservations(items []domain.Observation) []domain.Observation {
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items
}
func FindByTarget(items []domain.Observation, target string) []domain.Observation {
	result := make([]domain.Observation, 0)
	needle := strings.ToLower(strings.TrimSpace(target))
	for _, item := range items {
		if strings.Contains(strings.ToLower(item.Target), needle) {
			result = append(result, item)
		}
	}
	return result
}
