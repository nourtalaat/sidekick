package gitlabcode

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
	addressBefore   = testBefore + "# payments@example.com\n"
	addressRedacted = testAfter + "# " + placeholder + "\n"
)

// placeholderParams change the test file to content, with a placeholder in
// the text people read.
func placeholderParams(content string) Params {
	p := validParams()
	p.Files = []gitchange.FileChange{{Path: testPath, Content: &content}}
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
		{name: "in a file that holds the same text already", base: testBefore + "# " + placeholder + "\n", content: addressRedacted},
		{name: "only in the title and the body", base: testBefore, content: testAfter},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			b := newBed(t, nil)
			b.serveRepo(repo{testPath: regular(tt.base)})

			err := b.code.CheckProposal(t.Context(), invocation(placeholderParams(tt.content)).Params)
			if !tt.refused {
				require.NoError(t, err)

				return
			}

			require.ErrorIs(t, err, action.ErrLimit)
			require.ErrorContains(t, err, `path "`+testPath+`": the new content holds `+placeholder)
		})
	}
}

// A proposal stored before Sidekick made this check can still hold a
// placeholder. It fails for good when it runs, and writes nothing.
func TestExecuteOfAStoredProposalWithAPlaceholder(t *testing.T) {
	t.Parallel()

	b := newBed(t, nil)
	b.serveRepo(repo{testPath: regular(addressBefore)})
	b.handleMergeRequests(nil)
	b.expectNoBranch()

	before, err := json.Marshal(map[string]gitchange.BlobRef{testPath: {Blob: blobOf(addressBefore)}})
	require.NoError(t, err)

	after, err := json.Marshal(map[string]gitchange.AfterEntry{testPath: {Blob: gitchange.BlobSHA(addressRedacted), Status: gitchange.FileChanged}})
	require.NoError(t, err)

	inv := invocation(placeholderParams(addressRedacted))
	inv.Snapshot = &action.Snapshot{Target: "gitlab:" + testProject, Before: before, After: after, Version: testBaseSHA}

	_, err = b.code.Execute(t.Context(), inv)
	require.ErrorIs(t, err, action.ErrPermanent)
	require.ErrorContains(t, err, "the new content holds "+placeholder)

	for _, call := range sent(b.gitlab) {
		require.NotContains(t, call, "POST", "nothing is written")
	}
}
