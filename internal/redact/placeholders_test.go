package redact

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewPlaceholders(t *testing.T) {
	t.Parallel()

	const (
		email  = "[REDACTED:emails:3f9a1c]"
		other  = "[REDACTED:emails:000000]"
		custom = "[REDACTED:my_rule-2:abcdef]"
	)

	tests := []struct {
		name             string
		updated, current string
		want             []string
	}{
		{name: "no placeholder", updated: "page someone", current: "page no one"},
		{name: "a new one", updated: "page " + email, current: "page payments@example.com", want: []string{email}},
		{name: "a text that is new", updated: email, want: []string{email}},
		{name: "one that was there", updated: "raised, " + email, current: email},
		{name: "one that moved to another line", updated: "a\nb\n" + email, current: email + "\na\nb"},
		{name: "one that is there once and now twice", updated: email + email, current: email},
		{name: "a new one that repeats", updated: email + " " + email, want: []string{email}},
		{name: "several, in the order they appear", updated: custom + " " + email + " " + custom, want: []string{custom, email}},
		{name: "one that was there and a new one", updated: email + custom, current: email, want: []string{custom}},
		{name: "the same rule with another hash", updated: other, current: email, want: []string{other}},
		{name: "one with escaped brackets", updated: `owner!~"\[REDACTED:emails:3f9a1c\]"`, current: `owner!~"payments@example.com"`, want: []string{email}},
		{name: "one with brackets escaped twice, as in raw JSON", updated: `{"expr":"owner!~\"\\[REDACTED:emails:3f9a1c\\]\""}`, want: []string{email}},
		{name: "one with escaped brackets that was there", updated: `a|\[REDACTED:emails:3f9a1c\]`, current: `\[REDACTED:emails:3f9a1c\]`},
		{name: "one that is removed", updated: "nothing", current: email},
		{
			name: "shortened or changed ones", updated: "[REDACTED] [REDACTED:emails] [REDACTED:emails:3F9A1C] [redacted:emails:3f9a1]", current: email,
			want: []string{"[REDACTED]", "[REDACTED:emails]", "[REDACTED:emails:3F9A1C]", "[redacted:emails:3f9a1]"},
		},
		{name: "a shortened one with escaped brackets", updated: `a|\[REDACTED\]`, want: []string{"[REDACTED]"}},
		{name: "a shortened one that was there", updated: "[REDACTED] again", current: "log [REDACTED]"},
		{name: "text that only looks like one", updated: "REDACTED [redaction] [REDACTED_AT] [REDACTED: see below] [REDACTED:a[0]] [REDACTED"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tt.want, NewPlaceholders(tt.updated, tt.current))
		})
	}
}

func TestNewPlaceholdersFindsWhatARedactorWrites(t *testing.T) {
	t.Parallel()

	const real = "summary: Page payments@example.com\nfor: 1m\n"

	seen := newTestRedactor(t, Options{HashKey: testKey}).Text(real).Text

	require.Equal(t, []string{placeholderFor(testKey, Emails, "payments@example.com")}, NewPlaceholders(seen, real))
	require.Empty(t, NewPlaceholders(real, real))
}
