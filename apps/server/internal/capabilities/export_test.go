package capabilities

// ValidateOutput validates a destination that consists of a single segment.
func ValidateOutput(provider, outputProfile, fallbackProfile, body, title, description string, media []MediaItem, settings map[string]any) []ValidationIssue {
	return ValidateSegmentOutput(provider, outputProfile, fallbackProfile, body, title, description, media, media, settings)
}
