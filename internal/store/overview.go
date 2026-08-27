package store

import "example.com/sky-scan-coordinator/internal/domain"

type Overview struct {
	Total     int `json:"total"`
	Draft     int `json:"draft"`
	Active    int `json:"active"`
	Reviewing int `json:"reviewing"`
	Sealed    int `json:"sealed"`
	Frames    int `json:"frames"`
}

func BuildOverview(items []domain.Observation) Overview {
	result := Overview{Total: len(items)}
	for _, item := range items {
		result.Frames += len(item.Frames)
		switch item.Status {
		case domain.StatusDraft:
			result.Draft++
		case domain.StatusActive:
			result.Active++
		case domain.StatusReviewing:
			result.Reviewing++
		case domain.StatusSealed:
			result.Sealed++
		}
	}
	return result
}
func (r *MemoryRepository) Overview() Overview { return BuildOverview(r.List()) }
func (o Overview) OpenCount() int              { return o.Draft + o.Active + o.Reviewing }
func (o Overview) IsEmpty() bool               { return o.Total == 0 }
