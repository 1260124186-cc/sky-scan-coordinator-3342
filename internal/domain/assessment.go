package domain

import "strings"

type Assessment struct {
	Label             string `json:"label"`
	Severity          string `json:"severity"`
	Detail            string `json:"detail"`
	RecommendedAction string `json:"recommended_action"`
}

func NewAssessment(label, severity, detail, action string) Assessment {
	return Assessment{Label: label, Severity: severity, Detail: detail, RecommendedAction: action}
}
func (a Assessment) IsBlocking() bool      { return a.Severity == "high" }
func (a Assessment) IsInformational() bool { return a.Severity == "low" }
func AssessSummary(summary QualitySummary) []Assessment {
	assessments := make([]Assessment, 0)
	for _, reason := range summary.Reasons {
		switch reason {
		case "no_frames":
			assessments = append(assessments, NewAssessment("frame-coverage", "high", "No frames have been captured.", "Keep the session active and collect signal frames."))
		case "insufficient_frames":
			assessments = append(assessments, NewAssessment("frame-coverage", "medium", "The session has fewer frames than the evidence rule.", "Capture more sequential frames."))
		case "weak_signal":
			assessments = append(assessments, NewAssessment("signal-strength", "high", "Average signal-to-noise is below the desired floor.", "Check pointing and receiver configuration."))
		case "missing_accepted_review":
			assessments = append(assessments, NewAssessment("review", "medium", "A scientific acceptance review is missing.", "Ask a reviewer to record an acceptance note."))
		case "score_below_threshold":
			assessments = append(assessments, NewAssessment("quality-score", "medium", "Composite quality has not reached the sealing threshold.", "Improve coverage or signal strength."))
		}
	}
	return assessments
}
func AssessmentLabels(values []Assessment) []string {
	labels := make([]string, 0, len(values))
	for _, value := range values {
		labels = append(labels, value.Label)
	}
	return labels
}
func HasAssessment(values []Assessment, label string) bool {
	for _, value := range values {
		if strings.EqualFold(value.Label, label) {
			return true
		}
	}
	return false
}
