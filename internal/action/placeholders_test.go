package action

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckPlaceholders(t *testing.T) {
	t.Parallel()

	const email = "[REDACTED:emails:3f9a1c]"

	tests := []struct {
		name          string
		before, after string
		revision      bool
		broken        bool
		wantErr       string
	}{
		{name: "no placeholder", before: `{"for":"5m"}`, after: `{"for":"10m"}`},
		{
			name: "over a real value", before: `{"annotations":{"summary":"Page payments@example.com"}}`, after: `{"annotations":{"summary":"Page ` + email + `"}}`,
			wantErr: "the new value of annotations.summary holds " + email + ". Leave out every field",
		},
		{name: "in a field that holds the same text now", before: `{"message":"see ` + email + `"}`, after: `{"message":"` + email + ` again"}`},
		{name: "in a field the change leaves alone", before: `{"message":"` + email + `","for":"5m"}`, after: `{"message":"` + email + `","for":"10m"}`},
		{
			name: "copied from another field", before: `{"message":"` + email + `","title":"payments@example.com"}`, after: `{"message":"` + email + `","title":"` + email + `"}`,
			wantErr: "the new value of title holds " + email,
		},
		{name: "in a list", before: `{"tags":["a","payments@example.com"]}`, after: `{"tags":["` + email + `"]}`, wantErr: "the new value of tags holds"},
		{
			name: "in a list of objects", before: `{"data":[{"expr":"a"},{"expr":"b"}]}`, after: `{"data":[{"expr":"a"},{"expr":"` + email + `"}]}`,
			wantErr: "the new value of data[1].expr holds",
		},
		{
			name: "in a pattern with escaped brackets", before: `{"expr":"up{owner!~\"payments@example.com\"}"}`,
			after:   `{"expr":"up{owner!~\"\\\\[REDACTED:emails:3f9a1c\\\\]\"}"}`,
			wantErr: "the new value of expr holds " + email,
		},
		{
			name: "in a new key", before: `{"labels":{"payments@example.com":"x"}}`, after: `{"labels":{"` + email + `":"x"}}`,
			wantErr: "the new value of labels" + email + " holds " + email,
		},
		{name: "in a key that is there", before: `{"labels":{"` + email + `":"x"}}`, after: `{"labels":{"` + email + `":"y"}}`},
		{name: "in a field that is removed", before: `{"message":"` + email + `","for":"5m"}`, after: `{"for":"5m"}`},
		{
			name: "in several fields", before: `{"a":"1","b":"2","c":"3","d":"4"}`, after: `{"a":"` + email + `","b":"` + email + `","c":"` + email + `","d":"` + email + `"}`,
			wantErr: "the new value of a, b, c and 1 more holds " + email + ". Leave",
		},
		{name: "a delete", before: `{"message":"payments@example.com"}`, after: `null`},
		{name: "a new definition, such as a silence", before: `null`, after: `{"comment":"for ` + email + `"}`},
		{name: "a rollback", before: `{"notes":"a"}`, after: `{"notes":"` + email + `"}`, revision: true},
		{name: "a snapshot that does not decode", before: `{`, after: `{}`, broken: true, wantErr: "compare the snapshot"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := CheckPlaceholders(Snapshot{Before: json.RawMessage(tt.before), After: json.RawMessage(tt.after), Revision: tt.revision})
			if tt.wantErr == "" {
				require.NoError(t, err)

				return
			}

			require.ErrorContains(t, err, tt.wantErr)
			require.Equal(t, tt.broken, !errors.As(err, new(*PlaceholderError)), "only a placeholder makes a PlaceholderError")
			require.NotContains(t, err.Error(), "payments@example.com", "the refusal never quotes the old value")
		})
	}
}

func TestPlaceholderError(t *testing.T) {
	t.Parallel()

	require.EqualError(t, &PlaceholderError{Finding: "the path holds [REDACTED:emails:3f9a1c]", LeaveOut: "Leave this file out"},
		"the path holds [REDACTED:emails:3f9a1c]. Leave this file out; if the fix needs it, describe the fix in the report for a person to make. "+
			"Sidekick puts such a placeholder where it hid a value from you, so this change would write the placeholder in place of the real value")
}

func TestNameSome(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		items []string
		want  string
	}{
		{name: "one", items: []string{"a"}, want: "a"},
		{name: "the most that are named", items: []string{"a", "b", "c"}, want: "a, b, c"},
		{name: "more", items: []string{"a", "b", "c", "d", "e"}, want: "a, b, c and 2 more"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.want, NameSome(tt.items))
		})
	}
}
