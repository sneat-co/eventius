package eventius_test

import (
	"testing"

	"github.com/sneat-co/eventius/backend/eventius"
)

func TestComputeRollup(t *testing.T) {
	yes := eventius.RsvpYes
	no := eventius.RsvpNo
	maybe := eventius.RsvpMaybe

	cases := []struct {
		name            string
		rsvps           []eventius.Rsvp
		minParticipants int
		wantYes         int
		wantNo          int
		wantMaybe       int
		wantAdults      int
		wantChildren    int
		wantMinMet      bool
	}{
		{
			name:            "empty — no minimum",
			minParticipants: 0,
			wantMinMet:      true,
		},
		{
			name: "all yes headcount",
			rsvps: []eventius.Rsvp{
				{Status: yes, Adults: 2, Children: 1},
				{Status: yes, Adults: 1, Children: 0},
			},
			minParticipants: 0,
			wantYes:         2,
			wantAdults:      3,
			wantChildren:    1,
			wantMinMet:      true,
		},
		{
			name: "no RSVPs zeroes headcount",
			rsvps: []eventius.Rsvp{
				{Status: no, Adults: 3, Children: 2},
			},
			minParticipants: 0,
			wantNo:          1,
			wantAdults:      0,
			wantChildren:    0,
			wantMinMet:      true,
		},
		{
			name: "maybe counted",
			rsvps: []eventius.Rsvp{
				{Status: maybe, Adults: 1, Children: 0},
			},
			minParticipants: 0,
			wantMaybe:       1,
			wantAdults:      0,
			wantMinMet:      true,
		},
		{
			name: "below minimum",
			rsvps: []eventius.Rsvp{
				{Status: yes, Adults: 2, Children: 0},
			},
			minParticipants: 5,
			wantYes:         1,
			wantAdults:      2,
			wantMinMet:      false,
		},
		{
			name: "exactly at minimum",
			rsvps: []eventius.Rsvp{
				{Status: yes, Adults: 3, Children: 2},
			},
			minParticipants: 5,
			wantYes:         1,
			wantAdults:      3,
			wantChildren:    2,
			wantMinMet:      true,
		},
		{
			name: "over minimum",
			rsvps: []eventius.Rsvp{
				{Status: yes, Adults: 4, Children: 3},
			},
			minParticipants: 5,
			wantYes:         1,
			wantAdults:      4,
			wantChildren:    3,
			wantMinMet:      true,
		},
		{
			name: "mixed statuses",
			rsvps: []eventius.Rsvp{
				{Status: yes, Adults: 2, Children: 1},
				{Status: no, Adults: 1, Children: 0},
				{Status: maybe, Adults: 1, Children: 0},
			},
			minParticipants: 4,
			wantYes:         1,
			wantNo:          1,
			wantMaybe:       1,
			wantAdults:      2,
			wantChildren:    1,
			wantMinMet:      false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := eventius.ComputeRollup(tc.rsvps, tc.minParticipants)
			if r.Yes != tc.wantYes {
				t.Errorf("Yes=%d, want %d", r.Yes, tc.wantYes)
			}
			if r.No != tc.wantNo {
				t.Errorf("No=%d, want %d", r.No, tc.wantNo)
			}
			if r.Maybe != tc.wantMaybe {
				t.Errorf("Maybe=%d, want %d", r.Maybe, tc.wantMaybe)
			}
			if r.Adults != tc.wantAdults {
				t.Errorf("Adults=%d, want %d", r.Adults, tc.wantAdults)
			}
			if r.Children != tc.wantChildren {
				t.Errorf("Children=%d, want %d", r.Children, tc.wantChildren)
			}
			if r.MinimumMet != tc.wantMinMet {
				t.Errorf("MinimumMet=%v, want %v", r.MinimumMet, tc.wantMinMet)
			}
			if r.MinParticipants != tc.minParticipants {
				t.Errorf("MinParticipants=%d, want %d", r.MinParticipants, tc.minParticipants)
			}
		})
	}
}
