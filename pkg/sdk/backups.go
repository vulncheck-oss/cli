package sdk

import (
	"encoding/json"
	"fmt"
)

type BackupsMeta struct {
	Name string `json:"name"`
	// Title is the index's short human-readable title.
	Title string `json:"title"`
	// Description is the index's prose description with view=full. With
	// view=basic the API repeats the title here; that use is deprecated, so
	// read Title instead.
	Description string `json:"description"`
	Href        string `json:"href"`
}

type BackupsResponse struct {
	Benchmark float64       `json:"_benchmark"`
	Data      []BackupsMeta `json:"data"`
}

// GetBackups https://docs.vulncheck.com/api/backups
func (c *Client) GetBackups() (responseJSON *BackupsResponse, err error) {
	return c.GetBackupsView("")
}

// GetBackupsView lists the backups with the given view: "basic" (the API's
// default) or "full", which puts each backup's prose description in
// Description. An empty view sends no view parameter. GET /v3/backup rejects any
// query parameter but view, so the request starts from none.
func (c *Client) GetBackupsView(view string) (responseJSON *BackupsResponse, err error) {
	resp, err := c.withView(view).Request("GET", "/v3/backup")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	_ = json.NewDecoder(LimitedBody(resp.Body)).Decode(&responseJSON)
	return responseJSON, nil
}

// Strings representation of the response
func (r BackupsResponse) String() string {
	return fmt.Sprintf("Benchmark: %v\nData: %v\n", r.Benchmark, r.Data)
}

// GetData - Returns the data from the response
func (r BackupsResponse) GetData() []BackupsMeta {
	return r.Data
}
