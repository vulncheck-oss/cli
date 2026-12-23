// Package packageintel is a client for the Package Intelligence API, the
// /v4/package routes. Its methods are the API's operations and its types
// are the API's schemas, under the names the OpenAPI document gives them:
// ListVulnerabilityPackages is listVulnerabilityPackages, Artifact is
// Artifact.
//
// A parameter the API takes as a comma-separated list is a []string here and
// is joined on send.
package packageintel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/vulncheck-oss/cli/pkg/sdk"
)

// BasePath is the prefix of the Package Intelligence routes.
const BasePath = "/v4/package"

// v1BasePath is the API's former prefix, which the gateway still serves.
// Only GetEcosystemBackup calls it: its v4 route, GET
// /v4/backup/{eco}-packages, is another service with another response, and
// it moves there in a follow-up.
const v1BasePath = "/package-intel/v1"

// ErrorCodeRoleRequired is the code a route answers with (HTTP 402) when the
// token lacks the Package Intelligence entitlement.
const ErrorCodeRoleRequired = "role_required"

// defaultTimeout is the timeout of a request sent without an HTTP client.
const defaultTimeout = 5 * time.Minute

// Client calls the Package Intelligence API with an sdk.Client's base URL,
// token, user agent and HTTP client. It holds no request state, so one
// Client serves concurrent calls.
type Client struct {
	sdk *sdk.Client
}

// New returns a Client that calls the API through c.
func New(c *sdk.Client) *Client {
	return &Client{sdk: c}
}

// Envelope is the body every route answers with: the time the API took, a
// route-specific _meta and the data.
type Envelope[M, D any] struct {
	Benchmark float64 `json:"_benchmark"`
	Meta      M       `json:"_meta"`
	Data      D       `json:"data"`
	// Raw is the body as the server sent it. The typed fields hold only what
	// this package models; Raw keeps every field and every explicit null, so
	// a caller can pass the answer through unchanged.
	Raw json.RawMessage `json:"-"`
}

// Meta is the _meta of the routes that add nothing to it.
type Meta struct {
	Timestamp      string `json:"timestamp"`
	TotalDocuments int    `json:"total_documents"`
}

// get sends GET {BasePath}{path} with query and decodes the envelope. A
// body that does not decode is an error: a schema mismatch must not read as
// an empty answer.
func get[M, D any](ctx context.Context, c *Client, path string, query url.Values) (*Envelope[M, D], error) {
	return getFrom[M, D](ctx, c, BasePath, path, query)
}

// getFrom is get under base instead of BasePath.
func getFrom[M, D any](ctx context.Context, c *Client, base, path string, query url.Values) (*Envelope[M, D], error) {
	path = base + path
	resp, err := c.send(ctx, http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	if err := check(resp); err != nil {
		return nil, err
	}
	return decode[M, D](resp, path)
}

// post sends body as JSON to POST {BasePath}{path} and decodes the envelope.
func post[M, D any](ctx context.Context, c *Client, path string, body any) (*Envelope[M, D], error) {
	path = BasePath + path
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encoding %s request: %w", path, err)
	}
	resp, err := c.send(ctx, http.MethodPost, path, nil, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	if err := check(resp); err != nil {
		return nil, err
	}
	return decode[M, D](resp, path)
}

// send sends one request to path, the full path under the base URL, and
// returns the response whatever its status.
func (c *Client) send(ctx context.Context, method, path string, query url.Values, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.sdk.GetUrl()+path, body)
	if err != nil {
		return nil, err
	}
	req.URL.RawQuery = query.Encode()
	c.sdk.SetAuthHeader(req)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.sdk.UserAgent != "" {
		req.Header.Set("User-Agent", c.sdk.UserAgent)
	}

	httpClient := c.sdk.HttpClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}
	return httpClient.Do(req)
}

// check returns nil for a 200. For any other status it closes the body and
// returns the error the sdk.Client's own calls return: sdk.ErrorUnauthorized
// for a 401, else an sdk.ReqError with the decoded error body.
func check(resp *http.Response) error {
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusUnauthorized {
		return sdk.ErrorUnauthorized
	}
	reqErr := sdk.ReqError{StatusCode: resp.StatusCode}
	_ = json.NewDecoder(sdk.LimitedBody(resp.Body)).Decode(&reqErr.Reason)
	return reqErr
}

func decode[M, D any](resp *http.Response, path string) (*Envelope[M, D], error) {
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(sdk.LimitedBody(resp.Body))
	if err != nil {
		return nil, fmt.Errorf("reading %s response: %w", path, err)
	}
	var out Envelope[M, D]
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decoding %s response: %w", path, err)
	}
	out.Raw = body
	return &out, nil
}

// pathSegment escapes id into one path segment. It refuses "", "." and "..",
// which url.PathEscape leaves as they are: a proxy that cleans dot segments
// would send them to another route.
func pathSegment(what, id string) (string, error) {
	switch id {
	case "", ".", "..":
		return "", fmt.Errorf("packageintel: %q is not a valid %s", id, what)
	}
	return url.PathEscape(id), nil
}

// query builds a request's query string. A zero value is not sent.
type query url.Values

func (q query) set(key, value string) query {
	if value != "" {
		url.Values(q).Set(key, value)
	}
	return q
}

func (q query) setList(key string, values []string) query {
	if len(values) > 0 {
		url.Values(q).Set(key, strings.Join(values, ","))
	}
	return q
}

func (q query) setInt(key string, value int) query {
	if value > 0 {
		url.Values(q).Set(key, strconv.Itoa(value))
	}
	return q
}

func (q query) setBool(key string, value bool) query {
	if value {
		url.Values(q).Set(key, "true")
	}
	return q
}

// joined is a list the API takes as one comma-separated string in a JSON
// body. An empty list is omitted.
type joined []string

func (j joined) MarshalJSON() ([]byte, error) {
	return json.Marshal(strings.Join(j, ","))
}
