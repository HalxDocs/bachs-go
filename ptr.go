package bachs

// Bool returns a pointer to v. Use it for optional boolean request fields such
// as CapabilityRequest.Requested, where nil means "leave the field out".
func Bool(v bool) *bool {
	return &v
}
