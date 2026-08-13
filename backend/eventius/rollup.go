package eventius

// RsvpRollup is the computed attendance summary for an event.
type RsvpRollup struct {
	Yes             int  `json:"yes"`
	No              int  `json:"no"`
	Maybe           int  `json:"maybe"`
	Adults          int  `json:"adults"`
	Children        int  `json:"children"`
	MinParticipants int  `json:"minParticipants"`
	MinimumMet      bool `json:"minimumMet"`
	OpenAttention   int  `json:"openAttention"` // filled in by caller with attention count

	// ConfirmedHeadcount is the sum of adults+children for yes RSVPs. Exposed in
	// the rollup so the frontend can render "N of C confirmed" without recomputing.
	ConfirmedHeadcount int `json:"confirmedHeadcount"`
	// Capacity mirrors the event's cap so consumers don't need to join the Event.
	// 0 means uncapped (no cap was set). (feature: organiser-wedge/event-capacity)
	Capacity int `json:"capacity"`
}

// ComputeRollup counts RSVPs and computes attendance totals.
// confirmedHeadcount = sum of adults+children for yes RSVPs.
// MinimumMet = (minParticipants == 0) || (confirmedHeadcount >= minParticipants).
func ComputeRollup(rsvps []Rsvp, minParticipants int) RsvpRollup {
	return computeRollupWithCapacity(rsvps, minParticipants, 0)
}

// ComputeRollupWithCapacity is like ComputeRollup but also surfaces capacity
// information. capacity=0 means uncapped.
func ComputeRollupWithCapacity(rsvps []Rsvp, minParticipants, capacity int) RsvpRollup {
	return computeRollupWithCapacity(rsvps, minParticipants, capacity)
}

func computeRollupWithCapacity(rsvps []Rsvp, minParticipants, capacity int) RsvpRollup {
	r := RsvpRollup{MinParticipants: minParticipants, Capacity: capacity}
	for _, rsvp := range rsvps {
		switch rsvp.Status {
		case RsvpYes:
			r.Yes++
			r.Adults += int(rsvp.Adults)
			r.Children += int(rsvp.Children)
		case RsvpNo:
			r.No++
		case RsvpMaybe:
			r.Maybe++
		}
	}
	r.ConfirmedHeadcount = r.Adults + r.Children
	r.MinimumMet = minParticipants == 0 || r.ConfirmedHeadcount >= minParticipants
	return r
}
