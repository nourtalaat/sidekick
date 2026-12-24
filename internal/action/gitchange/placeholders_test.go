package gitchange

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nourtalaat/sidekick/internal/action"
)

func TestCheckPlaceholders(t *testing.T) {
	t.Parallel()

	const (
		path  = "rules/payments.yaml"
		email = "[REDACTED:emails:3f9a1c]"
	)

	advice := ". Leave this file out; if the fix needs it, describe the fix in the report for a person to make. " +
		"Sidekick puts such a placeholder where it hid a value from you, so this change would write the placeholder in place of the real value"

	tests := []struct {
		name    string
		file    PlannedFile
		base    string
		isNew   bool
		wantErr string
	}{
		{name: "no placeholder", file: PlannedFile{Path: path, Content: new("for: 10m\n")}, base: "for: 1m\n"},
		{
			name: "a placeholder over a real value", file: PlannedFile{Path: path, Content: new("page: " + email + "\nfor: 10m\n")}, base: "page: payments@example.com\nfor: 1m\n",
			wantErr: `path "rules/payments.yaml": the new content holds ` + email + ", which the file on the base branch does not hold" + advice,
		},
		{
			name: "a shortened placeholder over a real value", file: PlannedFile{Path: path, Content: new("page: [REDACTED]\nfor: 10m\n")}, base: "page: payments@example.com\nfor: 1m\n",
			wantErr: "the new content holds [REDACTED], which",
		},
		{name: "a file that holds the text already", file: PlannedFile{Path: path, Content: new("doc: " + email + "\nfor: 10m\n")}, base: "doc: " + email + "\nfor: 1m\n"},
		{name: "a placeholder that moved to another line", file: PlannedFile{Path: path, Content: new("for: 1m\ndoc: " + email + "\n")}, base: "doc: " + email + "\nfor: 1m\n"},
		{
			name: "a new file", file: PlannedFile{Path: path, Content: new(email)}, isNew: true,
			wantErr: `path "rules/payments.yaml": the new content holds ` + email,
		},
		{
			name: "the path of a new file", file: PlannedFile{Path: "rules/" + email + ".yaml", Content: new("for: 1m\n")}, isNew: true,
			wantErr: `path "rules/` + email + `.yaml": the path holds ` + email + advice,
		},
		{name: "the path of a file that is there", file: PlannedFile{Path: "rules/" + email + ".yaml", Content: new("for: 10m\n")}, base: "for: 1m\n"},
		{name: "a deleted file", file: PlannedFile{Path: path}, base: "page: payments@example.com\n"},
		{
			name: "more placeholders than are named",
			file: PlannedFile{Path: path, Content: new("[REDACTED:a:000001] [REDACTED:a:000002] [REDACTED:a:000003] [REDACTED:a:000004]")}, base: "x",
			wantErr: "holds [REDACTED:a:000001], [REDACTED:a:000002], [REDACTED:a:000003] and 1 more, which",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := CheckPlaceholders(tt.file, tt.base, !tt.isNew)
			if tt.wantErr == "" {
				require.NoError(t, err)

				return
			}

			require.ErrorContains(t, err, tt.wantErr)
			require.NotContains(t, err.Error(), "payments@example.com", "the refusal never quotes the real value")
			require.ErrorIs(t, err, action.ErrLimit)
			require.ErrorIs(t, err, action.ErrPermanent)
		})
	}
}
