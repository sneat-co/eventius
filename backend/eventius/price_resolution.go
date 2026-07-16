package eventius

// ResolveTerms resolves effective payment terms using the four-rung ladder:
//  1. Slot override (slotPricing non-nil) — use it as a whole unit.
//  2. Happening-level price (happeningPricing non-nil) — use it as a whole unit.
//  3. Asset default (assetDefault non-nil) — use it as a whole unit.
//  4. Unpriced — all nil; returns nil.
//
// Whole-terms resolution: the winning rung supplies BOTH PerAsset and PerPerson
// together with Prepay and Deadline. There is NO per-component mixing across
// rungs (a slot override cannot contribute only PerPerson while PerAsset is
// inherited from the asset default).
//
// The returned *Terms is a copy of the winning rung's value; callers may
// mutate the result without affecting the inputs.
func ResolveTerms(slotPricing, happeningPricing, assetDefault *Terms) *Terms {
	for _, candidate := range []*Terms{slotPricing, happeningPricing, assetDefault} {
		if candidate != nil {
			cp := *candidate
			return &cp
		}
	}
	return nil // unpriced
}
