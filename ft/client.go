// Package ft is a thin client for Folketingets Open Data API (oda.ft.dk).
//
// The API is an OData v3 endpoint. The same query primitives ($filter, $top,
// $skip, $orderby, $expand, $select, $inlinecount, $format) work against every
// entity set. The client wraps GETs against any entity set so command code can
// stay declarative.
package ft

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const BaseURL = "https://oda.ft.dk/api"

// APIError is returned when the ODA API responds with a non-2xx status.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("ODA API error %d: %s", e.StatusCode, e.Body)
}

// Client wraps HTTP calls against oda.ft.dk.
type Client struct {
	http *http.Client
	base string
}

// NewClient builds a default ODA client with a 30s timeout.
func NewClient() *Client {
	return &Client{
		http: &http.Client{Timeout: 30 * time.Second},
		base: BaseURL,
	}
}

// Query is a typed wrapper around the OData query string params we support.
// Empty fields are omitted. The struct exists so subcommands don't have to
// stitch together raw query strings.
type Query struct {
	Filter      string
	Top         int
	Skip        int
	OrderBy     string
	Expand      string
	Select      string
	InlineCount bool
}

func (q Query) values() url.Values {
	v := url.Values{}
	v.Set("$format", "json")
	if q.Filter != "" {
		v.Set("$filter", q.Filter)
	}
	if q.Top > 0 {
		v.Set("$top", strconv.Itoa(q.Top))
	}
	if q.Skip > 0 {
		v.Set("$skip", strconv.Itoa(q.Skip))
	}
	if q.OrderBy != "" {
		v.Set("$orderby", q.OrderBy)
	}
	if q.Expand != "" {
		v.Set("$expand", q.Expand)
	}
	if q.Select != "" {
		v.Set("$select", q.Select)
	}
	if q.InlineCount {
		v.Set("$inlinecount", "allpages")
	}
	return v
}

// URL builds the full request URL for an entity set, with optional /id path
// segment when id is non-empty. The entity name is URL-path-escaped so callers
// can pass "Aktør" or "Møde" verbatim and get the right %-encoding.
func (c *Client) URL(entity, id string, q Query) string {
	path := url.PathEscape(entity)
	if id != "" {
		path += "(" + url.PathEscape(id) + ")"
	}
	return fmt.Sprintf("%s/%s?%s", c.base, path, q.values().Encode())
}

// GetRaw executes a GET against entity (optionally with id) and returns the
// raw response body. Useful for --raw output.
func (c *Client) GetRaw(entity, id string, q Query) ([]byte, error) {
	return c.fetch(c.URL(entity, id, q))
}

// GetList fetches a collection and decodes the OData "value" array into v.
// v should be a pointer to a slice of the target type.
func (c *Client) GetList(entity string, q Query, v any) error {
	raw, err := c.fetch(c.URL(entity, "", q))
	if err != nil {
		return err
	}
	var wrapper struct {
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return fmt.Errorf("decoding OData response: %w", err)
	}
	if err := json.Unmarshal(wrapper.Value, v); err != nil {
		return fmt.Errorf("decoding value array: %w", err)
	}
	return nil
}

// GetEntity fetches a single entity by id and decodes it into v. ODA returns
// the entity at the top level (no "value" wrapper) for single-id requests.
func (c *Client) GetEntity(entity, id string, q Query, v any) error {
	raw, err := c.fetch(c.URL(entity, id, q))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("decoding entity: %w", err)
	}
	return nil
}

// Count returns the total number of rows matching a filter. Implemented via
// $inlinecount on a $top=1 request and reading "odata.count".
func (c *Client) Count(entity string, filter string) (int, error) {
	q := Query{Filter: filter, Top: 1, InlineCount: true}
	raw, err := c.fetch(c.URL(entity, "", q))
	if err != nil {
		return 0, err
	}
	var wrapper struct {
		Count string `json:"odata.count"`
	}
	if err := json.Unmarshal(raw, &wrapper); err != nil {
		return 0, fmt.Errorf("decoding count: %w", err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(wrapper.Count))
	if err != nil {
		return 0, fmt.Errorf("parsing odata.count %q: %w", wrapper.Count, err)
	}
	return n, nil
}

func (c *Client) fetch(u string) ([]byte, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", u, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(body)}
	}
	return body, nil
}

// FetchURL is a low-level helper to GET an arbitrary URL (e.g. a Fil.filurl
// document download). Returns body bytes and the Content-Type header.
func (c *Client) FetchURL(u string) ([]byte, string, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("GET %s: %w", u, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", &APIError{StatusCode: resp.StatusCode, Body: string(body)}
	}
	return body, resp.Header.Get("Content-Type"), nil
}
