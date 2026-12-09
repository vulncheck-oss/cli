package sdk

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Every catalogue listing takes the API's view parameter: passed through as given,
// left off when empty, and sent on a request that starts from no other query values.
func TestListingsSendView(t *testing.T) {
	entry := `{"name":"a10","title":"A10 Networks Security Advisories","description":"Each record is one A10 advisory.","href":"h"}`

	listings := []struct {
		name string
		path string
		call func(c *Client, view string) (title, description string, err error)
	}{
		{"backups", "/v3/backup", func(c *Client, view string) (string, string, error) {
			r, err := c.GetBackupsView(view)
			if err != nil {
				return "", "", err
			}
			return r.GetData()[0].Title, r.GetData()[0].Description, nil
		}},
		{"advisory feeds", "/v4/advisory/list", func(c *Client, view string) (string, string, error) {
			r, err := c.GetAdvisoryFeedsView(view)
			if err != nil {
				return "", "", err
			}
			return r.GetData()[0].Title, r.GetData()[0].Description, nil
		}},
		{"advisory backups", "/v4/backup", func(c *Client, view string) (string, string, error) {
			r, err := c.GetAdvisoryBackupsView(view)
			if err != nil {
				return "", "", err
			}
			return r.GetData()[0].Title, r.GetData()[0].Description, nil
		}},
	}

	for _, l := range listings {
		for _, view := range []string{"", "basic", "full", "bogus"} {
			t.Run(l.name+"/"+view, func(t *testing.T) {
				var gotPath, gotQuery string
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
					_, _ = fmt.Fprintf(w, `{"data":[%s]}`, entry)
				}))
				defer srv.Close()

				c := Connect(srv.URL, "tok")
				c.Query("limit", "1") // left over from an earlier request; must not be sent
				title, description, err := l.call(c, view)
				require.NoError(t, err)

				assert.Equal(t, l.path, gotPath)
				want := ""
				if view != "" {
					want = "view=" + view // passed through; the API validates it
				}
				assert.Equal(t, want, gotQuery)
				assert.Equal(t, "A10 Networks Security Advisories", title)
				assert.Equal(t, "Each record is one A10 advisory.", description)
			})
		}
	}
}
