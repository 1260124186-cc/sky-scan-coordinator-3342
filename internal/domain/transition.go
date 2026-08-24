package domain

type Transition struct {
	From    Status `json:"from"`
	To      Status `json:"to"`
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason"`
}

func EvaluateTransition(from, to Status) Transition {
	if from == StatusDraft && to == StatusActive {
		return Transition{From: from, To: to, Allowed: true, Reason: "draft sessions can be activated"}
	}
	if from == StatusActive && to == StatusReviewing {
		return Transition{From: from, To: to, Allowed: true, Reason: "frames move a session into review"}
	}
	if from == StatusReviewing && to == StatusSealed {
		return Transition{From: from, To: to, Allowed: true, Reason: "reviewing sessions may be sealed after evidence checks"}
	}
	return Transition{From: from, To: to, Allowed: false, Reason: "state transition is not permitted"}
}
func KnownStatuses() []Status {
	return []Status{StatusDraft, StatusActive, StatusReviewing, StatusSealed}
}
func StatusIndex(status Status) int {
	for index, value := range KnownStatuses() {
		if value == status {
			return index
		}
	}
	return -1
}
func IsForwardTransition(from, to Status) bool {
	return EvaluateTransition(from, to).Allowed && StatusIndex(to) > StatusIndex(from)
}
