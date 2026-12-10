package sdk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// PackageIntelResponse is the envelope every /package-intel/v1 route but
// /openapi.json answers with: _benchmark, a route-specific _meta and data.
type PackageIntelResponse[M any, D any] struct {
	Benchmark float64 `json:"_benchmark"`
	Meta      M       `json:"_meta"`
	Data      D       `json:"data"`
}

// PackageIntelMeta is the _meta of the catalog, status and backup routes.
type PackageIntelMeta struct {
	Timestamp      string `json:"timestamp"`
	TotalDocuments int    `json:"total_documents"`
}

// packageIntelGet sends GET {PackageIntelBasePath}{path} with the given query
// and decodes the envelope. A body that does not decode is an error: a schema
// mismatch must not read as an empty answer.
func packageIntelGet[M any, D any](c *Client, path string, query url.Values) (*PackageIntelResponse[M, D], error) {
	c.ResetQuery()
	if len(query) > 0 {
		c.Values = &query
	}
	resp, err := c.Request(http.MethodGet, PackageIntelBasePath+path)
	if err != nil {
		return nil, err
	}
	return decodePackageIntel[M, D](resp, path)
}

// packageIntelPost sends body as JSON to POST {PackageIntelBasePath}{path}
// and decodes the envelope.
func packageIntelPost[M any, D any](c *Client, path string, body any) (*PackageIntelResponse[M, D], error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encoding %s request: %w", path, err)
	}
	resp, err := c.PostRequestWithBody(PackageIntelBasePath+path, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	return decodePackageIntel[M, D](resp, path)
}

func decodePackageIntel[M any, D any](resp *http.Response, path string) (*PackageIntelResponse[M, D], error) {
	defer func() { _ = resp.Body.Close() }()
	var out PackageIntelResponse[M, D]
	if err := json.NewDecoder(LimitedBody(resp.Body)).Decode(&out); err != nil {
		return nil, fmt.Errorf("decoding %s response: %w", path, err)
	}
	return &out, nil
}
