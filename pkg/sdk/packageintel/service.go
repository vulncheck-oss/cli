package packageintel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/vulncheck-oss/cli/pkg/sdk"
)

// ProductHealth is the product's health: ok, degraded or down.
type ProductHealth string

// The product health values. Down is answered with a 503.
const (
	ProductHealthOK       ProductHealth = "ok"
	ProductHealthDegraded ProductHealth = "degraded"
	ProductHealthDown     ProductHealth = "down"
)

// DatasetHealth is one dataset's health.
type DatasetHealth string

// The dataset health values.
const (
	DatasetHealthOK      DatasetHealth = "ok"
	DatasetHealthStale   DatasetHealth = "stale"
	DatasetHealthMissing DatasetHealth = "missing"
	DatasetHealthUnknown DatasetHealth = "unknown"
	DatasetHealthPlanned DatasetHealth = "planned"
)

// Status is the product's and each dataset's health.
type Status struct {
	Status     ProductHealth   `json:"status"`
	DegradedBy []string        `json:"degraded_by"`
	Datasets   []DatasetStatus `json:"datasets"`
}

// DatasetStatus is one dataset's health.
type DatasetStatus struct {
	Ecosystem     string        `json:"ecosystem"`
	Status        DatasetHealth `json:"status"`
	LastPublished string        `json:"last_published,omitempty"`
	// UnavailableModes are the lookups an ok dataset cannot answer.
	UnavailableModes []string `json:"unavailable_modes,omitempty"`
	// BackupPublished is the generated_at of the ecosystem's published
	// backup.
	BackupPublished string `json:"backup_published,omitempty"`
}

// GetStatus reports the product's and each dataset's health. It needs no
// token. A product that is down answers 503 with the same body, so that is
// a response with Status down.
//
// GET /package-intel/v1/status
func (c *Client) GetStatus(ctx context.Context) (*Envelope[Meta, Status], error) {
	const path = "/status"
	resp, err := c.send(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusServiceUnavailable {
		if err := check(resp); err != nil {
			return nil, err
		}
		return decode[Meta, Status](resp, path)
	}
	// A 503 from in front of the API, such as a load balancer's page, is
	// not the status body: it is the request's error.
	out, err := decode[Meta, Status](resp, path)
	if err != nil || out.Data.Status == "" {
		return nil, sdk.ReqError{StatusCode: resp.StatusCode, Reason: sdk.MetaError{Error: true, Errors: []string{"Package Intelligence is unavailable"}}}
	}
	return out, nil
}

// GetOpenAPI returns the served OpenAPI document as sent. It needs no token.
//
// GET /package-intel/v1/openapi.json
func (c *Client) GetOpenAPI(ctx context.Context) (json.RawMessage, error) {
	const path = "/openapi.json"
	resp, err := c.send(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, err
	}
	if err := check(resp); err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	var doc json.RawMessage
	if err := json.NewDecoder(sdk.LimitedBody(resp.Body)).Decode(&doc); err != nil {
		return nil, fmt.Errorf("decoding %s response: %w", path, err)
	}
	return doc, nil
}
