package domain

import "strings"

// Content sources: where an activity, article or video (post) comes from. Stored as text and
// checked by the <table>_source_chk constraints. Content stored before sources existed is
// SourceTest; new content defaults to SourceAdmin.
const (
	SourceTest    = "test"    // sample content made for testing
	SourceAdmin   = "admin"   // written by an admin in the dashboard
	SourceHarvard = "harvard" // taken from Harvard material
	SourceAI      = "ai"      // generated with AI
	SourceArabboy = "arabboy" // written by Arabboy (Figma page "Content")
)

// ValidSource reports whether s is one of the content sources.
func ValidSource(s string) bool {
	switch s {
	case SourceTest, SourceAdmin, SourceHarvard, SourceAI, SourceArabboy:
		return true
	default:
		return false
	}
}

// NormalizeSource trims and lower-cases a source given by a client.
func NormalizeSource(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
