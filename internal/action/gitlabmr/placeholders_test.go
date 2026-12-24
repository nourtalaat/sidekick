package gitlabmr

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nourtalaat/sidekick/internal/action"
	"github.com/nourtalaat/sidekick/internal/action/gitchange"
)

// The test file with an address, as it is on the base branch and as a model
// that read it redacted writes it back.
const (
	placeholder     = "[REDACTED:emails:3f9a1c]"
	addressBefore   = testRulesBefore + "# payments@example.com\n"
	addressRedacted = testRulesAfter + "# " + placeholder + "\n"
)

// placeholderParams change the test file to content, with a placeholder in
// the text people read.
func placeholderParams(content string) Params {
	p := rulesParams()
	p.Files = []gitchange.FileChange{{Path: testRulesPath, Content: &content}}
	p.Title, p.Body = "Fix for "+placeholder, "Reported by "+placeholder+"."

	return p
}

func TestCheckProposalWithAPlaceholder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		base    string
		content string
		refused bool
	}{
		{name: "over a real value", base: addressBefore, content: addressRedacted, refused: true},
		{name: "in a file that holds the same text already", base: testRulesBefore + "# " + placeholder + "\n", content: addressRedacted},
		{name: "only in the title and the body", base: testRulesBefore, content: testRulesAfter},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			b := newBed(t, nil)
			b.expectBase()
			b.expectFile(testRulesPath, tt.base)

			if !tt.refused {
				b.validatorPasses(1)
			}

			err := b.mr.CheckProposal(t.Context(), invocation(placeholderParams(tt.content)).Params)
			if !tt.refused {
				require.NoError(t, err)

				return
			}

			require.ErrorIs(t, err, action.ErrLimit)
			require.ErrorContains(t, err, `path "`+testRulesPath+`": the new content holds `+placeholder)
			require.Empty(t, b.validator.Requests(), "the validator is not asked")
		})
	}
}

// A proposal stored before Sidekick made this check can still hold a
// placeholder. It fails for good when it runs, and writes nothing.
func TestExecuteOfAStoredProposalWithAPlaceholder(t *testing.T) {
	t.Parallel()

	b := newBed(t, nil)
	b.handleMergeRequests(nil)
	b.expectNoBranch()
	b.expectBase()
	b.expectFile(testRulesPath, addressBefore)

	before, err := json.Marshal(map[string]gitchange.BlobRef{testRulesPath: {Blob: gitchange.BlobSHA(addressBefore)}})
	require.NoError(t, err)

	after, err := json.Marshal(map[string]gitchange.AfterEntry{testRulesPath: {Blob: gitchange.BlobSHA(addressRedacted), Status: gitchange.FileChanged}})
	require.NoError(t, err)

	inv := invocation(placeholderParams(addressRedacted))
	inv.Snapshot = &action.Snapshot{Target: "gitlab:" + testProject, Before: before, After: after, Version: testBaseSHA}

	_, err = b.mr.Execute(t.Context(), inv)
	require.ErrorIs(t, err, action.ErrPermanent)
	require.ErrorContains(t, err, "the new content holds "+placeholder)

	for _, call := range sent(b.gitlab) {
		require.NotContains(t, call, "POST", "nothing is written")
	}
}
