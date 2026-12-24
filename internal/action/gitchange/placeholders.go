package gitchange

import (
	"fmt"

	"github.com/nourtalaat/sidekick/internal/action"
	"github.com/nourtalaat/sidekick/internal/redact"
)

// leaveFileOut tells the model what to do with a refused file.
const leaveFileOut = "Leave this file out"

// CheckPlaceholders refuses a file whose new content holds a redaction
// placeholder that base, the content of the file on the base branch, does
// not hold: the model wrote the file from a redacted copy, and the change
// would replace the real value. It also refuses a new file whose path holds
// one. exists says whether the file is on the base branch. A file that holds
// the placeholder text already may change, and a delete writes nothing, so
// both pass. The refusal matches action.ErrLimit and action.ErrPermanent.
func CheckPlaceholders(f PlannedFile, base string, exists bool) error {
	if f.Deleted() {
		return nil
	}

	if found := redact.NewPlaceholders(f.Path, ""); !exists && len(found) > 0 {
		return Refuse(&action.PlaceholderError{Finding: fmt.Sprintf("path %q: the path holds %s", f.Path, action.NameSome(found)), LeaveOut: leaveFileOut})
	}

	if found := redact.NewPlaceholders(*f.Content, base); len(found) > 0 {
		return Refuse(&action.PlaceholderError{
			Finding:  fmt.Sprintf("path %q: the new content holds %s, which the file on the base branch does not hold", f.Path, action.NameSome(found)),
			LeaveOut: leaveFileOut,
		})
	}

	return nil
}
