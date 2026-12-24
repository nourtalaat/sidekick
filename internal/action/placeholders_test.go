package action

import (
	"testing"

	"github.com/stretchr/testify/require"
)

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
