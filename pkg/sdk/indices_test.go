package sdk

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetIndices(t *testing.T) {
	req := httptest.NewRequest("GET", "/index", nil)
	w := httptest.NewRecorder()

	mockJson := `{"_benchmark":0.02508,"data":[{"name":"a10","description":"A10 Networks Security Advisories","href":"https://api.vulncheck.com/v3/index/a10"}]}`

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintln(w, mockJson)
	})

	handler.ServeHTTP(w, req)

	resp := w.Result()

	assert.Equal(t, 200, resp.StatusCode)

	body, _ := io.ReadAll(resp.Body)

	var indexResp IndicesResponse
	err := json.Unmarshal(body, &indexResp)
	if err != nil {
		t.Error("error unmarshalling response")
	}

	t.Run("indexes response is parsed", func(t *testing.T) {
		assert.Equal(t, "a10", indexResp.Data[0].Name)
	})
}

func TestGetIndicesView(t *testing.T) {
	const body = `{"data":[{"name":"a10","title":"A10 Networks Security Advisories","description":"Each record is one A10 Networks security advisory.","href":"https://api.vulncheck.com/v3/index/a10"}]}`

	tests := []struct {
		name      string
		view      string
		wantQuery string
	}{
		{name: "no view sends no parameter", view: "", wantQuery: ""},
		{name: "basic", view: "basic", wantQuery: "view=basic"},
		{name: "full", view: "full", wantQuery: "view=full"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPath, gotQuery string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath, gotQuery = r.URL.Path, r.URL.RawQuery
				_, _ = fmt.Fprint(w, body)
			}))
			defer srv.Close()

			c := Connect(srv.URL, "tok")
			// a value left on the client by an earlier request must not reach /v3/index,
			// which rejects any parameter but view
			c.Query("limit", "1")
			resp, err := c.GetIndicesView(tt.view)
			assert.NoError(t, err)
			assert.Equal(t, "/v3/index", gotPath)
			assert.Equal(t, tt.wantQuery, gotQuery)

			assert.Equal(t, "a10", resp.GetData()[0].Name)
			assert.Equal(t, "A10 Networks Security Advisories", resp.GetData()[0].Title)
			assert.Equal(t, "Each record is one A10 Networks security advisory.", resp.GetData()[0].Description)
		})
	}
}
