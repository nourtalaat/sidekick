package action

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nourtalaat/sidekick/internal/redact"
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

// CheckPlaceholders refuses a change in place whose new values hold a
// redaction placeholder that the field does not hold now: the model read the
// definition redacted, and the change would replace the real value. The error
// is a PlaceholderError that names the fields, or says that the two sides
// cannot be compared. Each field that differs is compared with its own old
// value, so a field the change leaves alone never counts. A new key counts
// like a value, because redaction replaces keys too.
//
// Three kinds of snapshot pass: one that removes a definition writes nothing,
// one that creates a definition may hold text for people, which its action
// checks itself, and the values of a rollback come from the platform.
func CheckPlaceholders(snap Snapshot) error {
	if snap.Deletes() || snap.Creates() || snap.Revision {
		return nil
	}

	deltas, err := Diff(snap.Before, snap.After)
	if err != nil {
		return fmt.Errorf("compare the snapshot: %w", err)
	}

	var fields, placeholders []string

	for _, d := range deltas {
		if found := newPlaceholders(d); len(found) > 0 {
			fields = append(fields, d.Path.String())
			placeholders = append(placeholders, found...)
		}
	}

	if len(fields) == 0 {
		return nil
	}

	slices.Sort(placeholders)

	return &PlaceholderError{
		Finding:  fmt.Sprintf("the new value of %s holds %s", NameSome(fields), NameSome(slices.Compact(placeholders))),
		LeaveOut: "Leave out every field that holds one",
	}
}

// NameSome lists the first items for a refusal, and says how many more there
// are.
func NameSome(items []string) string {
	if len(items) <= maxNamed {
		return strings.Join(items, ", ")
	}

	return fmt.Sprintf("%s and %d more", strings.Join(items[:maxNamed], ", "), len(items)-maxNamed)
}

// newPlaceholders returns the placeholders that a change to one field adds,
// in its value or, for a new field, in its key.
func newPlaceholders(d Delta) []string {
	if d.After == nil {
		return nil
	}

	updated := string(d.After)
	if d.Before == nil && len(d.Path) > 0 {
		updated = d.Path[len(d.Path)-1] + " " + updated
	}

	return redact.NewPlaceholders(updated, string(d.Before))
}
