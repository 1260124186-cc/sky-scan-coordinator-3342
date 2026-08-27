package domain

import "time"

type Review struct {
	Reviewer  string    `json:"reviewer"`
	Accepted  bool      `json:"accepted"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

func NewReview(reviewer string, accepted bool, note string, now time.Time) Review {
	return Review{Reviewer: reviewer, Accepted: accepted, Note: note, CreatedAt: now}
}
func (r Review) IsMeaningful() bool { return r.Reviewer != "" && len(r.Note) >= 3 }
func (r Review) IsRecent(now time.Time, limit time.Duration) bool {
	return now.Sub(r.CreatedAt) <= limit
}
func AcceptedReviewCount(reviews []Review) int {
	count := 0
	for _, review := range reviews {
		if review.Accepted {
			count++
		}
	}
	return count
}
func LatestReview(reviews []Review) (Review, bool) {
	if len(reviews) == 0 {
		return Review{}, false
	}
	return reviews[len(reviews)-1], true
}
