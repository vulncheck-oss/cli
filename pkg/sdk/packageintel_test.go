package sdk

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const reversePageBody = `{"_meta":{"timestamp":"2026-12-08T00:00:00Z","query":{"id":"CVE-2021-44228","binary":false},` +
	`"total_documents":1,"next_cursor":"tok123","coverage":[` +
	`{"ecosystem":"maven","covered":true,"source_packages":1},{"ecosystem":"vcpkg","covered":false,"source_packages":null}]},` +
	`"data":[{"purl":"pkg:maven/org.apache.logging.log4j/log4j-core","ecosystem":"maven","kind":"language","status":"affected"}]}`

func TestGetVulnerabilityPackages(t *testing.T) {
	t.Parallel()

	t.Run("sends only the parameters given", func(t *testing.T) {
		t.Parallel()
		var gotPath, gotQuery string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
			_, _ = fmt.Fprint(w, reversePageBody)
		}))
		defer srv.Close()

		_, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{
			Ecosystems: []string{"maven", "pypi"},
			Status:     "all",
			Limit:      5,
			Cursor:     "abc",
		})
		require.NoError(t, err)

		assert.Equal(t, "/package-intel/v1/vulnerabilities/CVE-2021-44228/packages", gotPath)
		assert.Equal(t, "cursor=abc&ecosystem=maven%2Cpypi&limit=5&status=all", gotQuery)
	})

	t.Run("the query does not reach the next request", func(t *testing.T) {
		t.Parallel()
		var gotQuery string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotQuery = r.URL.RawQuery
			_, _ = fmt.Fprint(w, reversePageBody)
		}))
		defer srv.Close()

		c := Connect(srv.URL, "tok")
		_, err := c.GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{Status: "all"})
		require.NoError(t, err)
		resp, err := c.Request(http.MethodGet, "/v3/index")
		require.NoError(t, err)
		_ = resp.Body.Close()
		assert.Empty(t, gotQuery)
	})

	t.Run("a zero value sends no parameters", func(t *testing.T) {
		t.Parallel()
		var gotQuery string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotQuery = r.URL.RawQuery
			_, _ = fmt.Fprint(w, reversePageBody)
		}))
		defer srv.Close()

		_, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{})
		require.NoError(t, err)
		assert.Empty(t, gotQuery)
	})

	t.Run("PerBinary and Release send binary and release", func(t *testing.T) {
		t.Parallel()
		var gotQuery string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotQuery = r.URL.RawQuery
			_, _ = fmt.Fprint(w, reversePageBody)
		}))
		defer srv.Close()

		_, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-2023-0286", ReverseParams{
			Ecosystems: []string{"debian"},
			Release:    "12",
			PerBinary:  true,
		})
		require.NoError(t, err)
		assert.Equal(t, "binary=true&ecosystem=debian&release=12", gotQuery)
	})

	t.Run("the id is escaped into one path segment", func(t *testing.T) {
		t.Parallel()
		var gotPath string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.EscapedPath()
			_, _ = fmt.Fprint(w, reversePageBody)
		}))
		defer srv.Close()

		_, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-1/../../x?y", ReverseParams{})
		require.NoError(t, err)
		assert.Equal(t, "/package-intel/v1/vulnerabilities/CVE-1%2F..%2F..%2Fx%3Fy/packages", gotPath)
	})

	t.Run("a reused client does not carry the previous call's parameters", func(t *testing.T) {
		t.Parallel()
		var gotQuery string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotQuery = r.URL.RawQuery
			_, _ = fmt.Fprint(w, reversePageBody)
		}))
		defer srv.Close()

		client := Connect(srv.URL, "tok")
		_, err := client.GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{Status: "all"})
		require.NoError(t, err)
		_, err = client.GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{Cursor: "next"})
		require.NoError(t, err)
		assert.Equal(t, "cursor=next", gotQuery)
	})

	t.Run("decodes the page and keeps the response as sent", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, reversePageBody)
		}))
		defer srv.Close()

		response, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{})
		require.NoError(t, err)

		envelope, err := response.Envelope(response.GetData())
		require.NoError(t, err)
		got, err := json.Marshal(envelope)
		require.NoError(t, err)
		assert.JSONEq(t, reversePageBody, string(got), "the envelope rebuilds the response as sent")
		require.Len(t, response.GetData(), 1)
		assert.JSONEq(t, `{"purl":"pkg:maven/org.apache.logging.log4j/log4j-core","ecosystem":"maven","kind":"language","status":"affected"}`,
			string(response.GetData()[0]))
		assert.Equal(t, "tok123", response.Next())
		assert.Equal(t, 1, response.Meta.TotalDocuments)
		require.Len(t, response.Meta.Coverage, 2)
		assert.True(t, response.Meta.Coverage[0].Covered)
		require.NotNil(t, response.Meta.Coverage[0].SourcePackages)
		assert.Equal(t, 1, *response.Meta.Coverage[0].SourcePackages)
		assert.False(t, response.Meta.Coverage[1].Covered)
		assert.Nil(t, response.Meta.Coverage[1].SourcePackages)
	})

	t.Run("the last page has no next cursor and an empty page has no rows", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `{"_meta":{"total_documents":0,"next_cursor":null,"coverage":[]},"data":null}`)
		}))
		defer srv.Close()

		response, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{})
		require.NoError(t, err)
		assert.Empty(t, response.Next())
		assert.NotNil(t, response.GetData())
		assert.Empty(t, response.GetData())
	})

	t.Run("Envelope replaces data, counts it in total_documents and keeps every other field", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `{"_meta":{"next_cursor":null},"data":[1],"_benchmark":0.5}`)
		}))
		defer srv.Close()

		response, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{})
		require.NoError(t, err)

		envelope, err := response.Envelope([]json.RawMessage{json.RawMessage(`2`), json.RawMessage(`3`)})
		require.NoError(t, err)
		got, err := json.Marshal(envelope)
		require.NoError(t, err)
		assert.JSONEq(t, `{"_meta":{"next_cursor":null,"total_documents":2},"data":[2,3],"_benchmark":0.5}`, string(got))

		again, err := response.Envelope(response.GetData())
		require.NoError(t, err)
		got, err = json.Marshal(again)
		require.NoError(t, err)
		assert.JSONEq(t, `{"_meta":{"next_cursor":null,"total_documents":1},"data":[1],"_benchmark":0.5}`, string(got),
			"Envelope does not change the response it was called on")
	})

	t.Run("Envelope sets total_documents on a null _meta", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `{"_meta":null,"data":[1]}`)
		}))
		defer srv.Close()

		response, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{})
		require.NoError(t, err)

		envelope, err := response.Envelope(response.GetData())
		require.NoError(t, err)
		got, err := json.Marshal(envelope)
		require.NoError(t, err)
		assert.JSONEq(t, `{"_meta":{"total_documents":1},"data":[1]}`, string(got))
	})

	t.Run("Entitlements send entitlements", func(t *testing.T) {
		t.Parallel()
		var gotQuery string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotQuery = r.URL.RawQuery
			_, _ = fmt.Fprint(w, reversePageBody)
		}))
		defer srv.Close()

		_, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-2023-0286", ReverseParams{
			Entitlements: []string{"ubuntu-pro", "freexian-elts"},
		})
		require.NoError(t, err)
		assert.Equal(t, "entitlements=ubuntu-pro%2Cfreexian-elts", gotQuery)
	})

	t.Run("an empty or dot id is refused without a request", func(t *testing.T) {
		t.Parallel()
		called := false
		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
		defer srv.Close()

		for _, id := range []string{"", ".", ".."} {
			_, err := Connect(srv.URL, "tok").GetVulnerabilityPackages(id, ReverseParams{})
			require.Error(t, err, id)
		}
		assert.False(t, called)
	})

	t.Run("a body that is not JSON is a decode error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `<html>gateway</html>`)
		}))
		defer srv.Close()

		_, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{})
		require.ErrorContains(t, err, "decoding /package-intel/v1/vulnerabilities/CVE-2021-44228/packages response")
	})

	errorCases := map[string]struct {
		status int
		body   string
		code   string
	}{
		"a token without the role is a 402 role_required": {http.StatusPaymentRequired,
			`{"error":true,"errors":["the Package Intelligence role is required"],"code":"role_required"}`, ErrorCodeRoleRequired},
		"an id that is not a CVE is a 422 id_invalid": {http.StatusUnprocessableEntity,
			`{"error":true,"errors":["\"GHSA-x\" is not a CVE id"],"code":"id_invalid","details":{"id":"GHSA-x"}}`, "id_invalid"},
		"an unindexed CVE is a 404 not_found": {http.StatusNotFound,
			`{"error":true,"errors":["no vulnerability CVE-1999-0001"],"code":"not_found"}`, "not_found"},
	}
	for name, tc := range errorCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = fmt.Fprint(w, tc.body)
			}))
			defer srv.Close()

			_, err := Connect(srv.URL, "tok").GetVulnerabilityPackages("CVE-2021-44228", ReverseParams{})
			var reqErr ReqError
			require.True(t, errors.As(err, &reqErr), "got %T", err)
			assert.Equal(t, tc.status, reqErr.StatusCode)
			assert.Equal(t, tc.code, reqErr.Reason.Code)
			assert.True(t, reqErr.Reason.Error)
			assert.NotEmpty(t, reqErr.Reason.Errors)
		})
	}
}
