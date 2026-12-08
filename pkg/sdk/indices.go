package sdk

import (
	"encoding/json"
	"fmt"
	"net/url"
)

type IndicesMeta struct {
	Name string `json:"name"`
	// Title is the index's short human-readable title.
	Title string `json:"title"`
	// Description is the index's prose description with view=full. With
	// view=basic the API repeats the title here; that use is deprecated, so
	// read Title instead.
	Description string `json:"description"`
	Href        string `json:"href"`
}

type IndicesResponse struct {
	Benchmark float64       `json:"_benchmark"`
	Data      []IndicesMeta `json:"data"`
}

// GetIndices https://docs.vulncheck.com/api/indexes
func (c *Client) GetIndices() (responseJSON *IndicesResponse, err error) {
	return c.GetIndicesView("")
}

// GetIndicesView lists the indices with the given view: "basic" (the API's
// default) or "full", which puts each index's prose description in
// Description. An empty view sends no view parameter.
func (c *Client) GetIndicesView(view string) (responseJSON *IndicesResponse, err error) {
	// GET /v3/index rejects any query parameter but view, so start from none
	c.Values = &url.Values{}
	if view != "" {
		c.Values.Set("view", view)
	}

	resp, err := c.Request("GET", "/v3/index")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	_ = json.NewDecoder(LimitedBody(resp.Body)).Decode(&responseJSON)
	return responseJSON, nil
}

// Strings representation of the response
func (r IndicesResponse) String() string {
	return fmt.Sprintf("Benchmark: %v\nData: %v\n", r.Benchmark, r.Data)
}

// GetData - Returns the data from the response
func (r IndicesResponse) GetData() []IndicesMeta {
	return r.Data
}
