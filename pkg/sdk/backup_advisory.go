package sdk

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
)

type AdvisoryBackupMeta struct {
	Name string `json:"name"`
	// Title is the feed's short human-readable title. The API leaves it out for
	// a feed that has none.
	Title string `json:"title,omitempty"`
	// Description is the feed's prose description, sent only with view=full and
	// left out for a feed that has none.
	Description     string `json:"description,omitempty"`
	Href            string `json:"href"`
	Available       bool   `json:"available"`
	BackupWrittenAt string `json:"backup_written_at"`
}

type AdvisoryBackupsResponse struct {
	Data []AdvisoryBackupMeta `json:"data"`
}

// AdvisoryBackup is the /v4/backup/{feed} payload. The route serves advisory
// feeds and, under {eco}-packages, Package Intelligence backups, which answer
// with the same fields.
//
// Unlike /v3/backup/{index} this is a flat object rather than a data array, it
// carries no filename or date_added (backup_written_at lives on the list
// endpoint instead), and url_ttl_minutes is a number here where v3 sends a
// string.
type AdvisoryBackup struct {
	Feed          string `json:"feed"`
	Available     bool   `json:"available"`
	URL           string `json:"url"`
	URLExpires    string `json:"url_expires"`
	URLTTLMinutes int    `json:"url_ttl_minutes"`
	SHA256        string `json:"sha256"`
	// Raw is the body as the server sent it, the regional url_* fields
	// included. It is not marshalled, so --json output of this struct keeps
	// only url.
	Raw json.RawMessage `json:"-"`
}

// GetAdvisoryBackups https://docs.vulncheck.com/api/v4/backup
func (c *Client) GetAdvisoryBackups() (responseJSON *AdvisoryBackupsResponse, err error) {
	return c.GetAdvisoryBackupsView("")
}

// GetAdvisoryBackupsView lists the v4 backups with the given view: "basic" (the
// API's default) or "full", which adds each feed's prose description. An empty
// view sends no view parameter.
func (c *Client) GetAdvisoryBackupsView(view string) (responseJSON *AdvisoryBackupsResponse, err error) {
	resp, err := c.withView(view).Request("GET", "/v4/backup")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	_ = json.NewDecoder(LimitedBody(resp.Body)).Decode(&responseJSON)
	return responseJSON, nil
}

// GetAdvisoryBackup https://docs.vulncheck.com/api/v4/backup
//
// feed is an advisory feed or a Package Intelligence {eco}-packages backup.
// A non-200 answer is the error Request returns: ErrorUnauthorized for a
// 401, else a ReqError with the status and decoded error body. A body that
// does not decode is an error too, not an empty backup.
//
// PathEscape, not QueryEscape: the feed is a path segment, and QueryEscape
// encodes a space as "+" rather than "%20".
func (c *Client) GetAdvisoryBackup(feed string) (responseJSON *AdvisoryBackup, err error) {
	resp, err := c.ResetQuery().Request("GET", "/v4/backup/"+url.PathEscape(feed))
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(LimitedBody(resp.Body))
	if err != nil {
		return nil, fmt.Errorf("reading /v4/backup/%s response: %w", feed, err)
	}
	if err := json.Unmarshal(body, &responseJSON); err != nil {
		return nil, fmt.Errorf("decoding /v4/backup/%s response: %w", feed, err)
	}
	if responseJSON != nil {
		responseJSON.Raw = body
	}
	return responseJSON, nil
}

// Strings representation of the response
func (r AdvisoryBackupsResponse) String() string {
	return fmt.Sprintf("Data: %v\n", r.Data)
}

// GetData - Returns the data from the response
func (r AdvisoryBackupsResponse) GetData() []AdvisoryBackupMeta {
	return r.Data
}
