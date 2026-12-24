package action

import (
	"fmt"
	"strings"
)

// maxNamed is the most items NameSome names, so a refusal stays short enough
// for the model to read whole.
const maxNamed = 3

// PlaceholderError is the refusal of a change whose new content holds a
// redaction placeholder in place of a value the model did not see. Its text
// is for the model. Neither field may quote the real value.
type PlaceholderError struct {
	// Finding says where which placeholder is.
	Finding string
	// LeaveOut says what to leave out of the change.
	LeaveOut string
}

// Error implements error. What to do comes before the explanation, so a cut
// at the end does not take it away.
func (e *PlaceholderError) Error() string {
	return fmt.Sprintf("%s. %s; if the fix needs it, describe the fix in the report for a person to make. "+
		"Sidekick puts such a placeholder where it hid a value from you, so this change would write the placeholder in place of the real value", e.Finding, e.LeaveOut)
}

// NameSome lists the first items for a refusal, and says how many more there
// are.
func NameSome(items []string) string {
	if len(items) <= maxNamed {
		return strings.Join(items, ", ")
	}

	return fmt.Sprintf("%s and %d more", strings.Join(items[:maxNamed], ", "), len(items)-maxNamed)
}
