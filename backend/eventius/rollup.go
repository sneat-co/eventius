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
}

// ComputeRollup counts RSVPs and computes attendance totals.
// confirmedHeadcount = sum of adults+children for yes RSVPs.
// MinimumMet = (minParticipants == 0) || (confirmedHeadcount >= minParticipants).
func ComputeRollup(rsvps []Rsvp, minParticipants int) RsvpRollup {
	r := RsvpRollup{MinParticipants: minParticipants}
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
	confirmedHeadcount := r.Adults + r.Children
	r.MinimumMet = minParticipants == 0 || confirmedHeadcount >= minParticipants
	return r
}
