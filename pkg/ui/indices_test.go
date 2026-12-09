package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vulncheck-oss/cli/pkg/sdk"
)

func TestIndicesRowsSearchesNameAndTitle(t *testing.T) {
	indices := []sdk.IndicesMeta{
		{Name: "vulncheck-kev", Title: "VulnCheck KEV", Description: "Each record is one known exploited vulnerability.", Href: "h1"},
		{Name: "a10", Title: "A10 Networks Security Advisories", Description: "Each record is one A10 advisory.", Href: "h2"},
	}

	assert.Len(t, IndicesRows(indices, ""), 2, "an empty search keeps every index")
	assert.Equal(t, "a10", IndicesRows(indices, "a10")[0][0], "matches the name")
	assert.Equal(t, "a10", IndicesRows(indices, "Networks")[0][0], "matches the title")
	assert.Empty(t, IndicesRows(indices, "exploited"), "does not search the description")

	row := IndicesRows(indices, "kev")[0]
	assert.Equal(t, []string{"vulncheck-kev", "VulnCheck KEV", "h1"}, []string(row), "rows show the title")
}

// MatchingIndices backs --json output, so it returns the API's entries whole: a search
// with --view full keeps each match's description.
func TestMatchingIndicesKeepsTheWholeEntry(t *testing.T) {
	indices := []sdk.IndicesMeta{
		{Name: "vulncheck-kev", Title: "VulnCheck KEV", Description: "Each record is one known exploited vulnerability.", Href: "h1"},
		{Name: "a10", Title: "A10 Networks Security Advisories", Description: "Each record is one A10 advisory.", Href: "h2"},
	}

	assert.Equal(t, indices, MatchingIndices(indices, ""), "an empty search keeps every index")
	assert.Equal(t, []sdk.IndicesMeta{indices[1]}, MatchingIndices(indices, "Networks"), "matches the title, entry kept whole")
	assert.Equal(t, []sdk.IndicesMeta{indices[0]}, MatchingIndices(indices, "kev"), "matches the name")

	none := MatchingIndices(indices, "exploited")
	assert.NotNil(t, none, "no match is an empty list, so --json prints [] rather than null")
	assert.Empty(t, none, "does not search the description")
}
