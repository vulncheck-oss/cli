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
