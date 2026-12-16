// Package api is a small, stdlib-only HTTP client for the xiao-mag-lora
// host service (kicad/xiao-mag-lora/src/host/service/server.py).
//
// The contract it implements is the service's REST API, verified against
// the running service in sim mode:
//
//	GET  /api/status  -> node liveness + last heartbeat fields
//	GET  /api/health  -> link health aggregates + hb_series
//	GET  /api/frames  -> recent decoded frames (?last=N)
//	POST /api/control -> node control ({"action": test|sleep|config})
//
// Deliberately stdlib-only (no third-party deps): security- and
// portability-first per REQ-012, and it keeps the static-binary build
// boring. Live tailing is a 1 Hz poll of /api/frames, not a WebSocket —
// the field client needs the same data rate the node itself produces.
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to one host service instance.
type Client struct {
	baseURL string
	hc      *http.Client
}

// New returns a Client for the service at baseURL (e.g.
// "http://127.0.0.1:8077"). Trailing slashes are tolerated.
func New(baseURL string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		hc:      &http.Client{Timeout: timeout},
	}
}

// APIError is a non-2xx response from the service; Detail is the "detail"
// field of FastAPI's JSON error body when present.
type APIError struct {
	Status int
	Code   int // HTTP status code (alias of Status, for readability)
	Detail string
}

func (e *APIError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("host service: HTTP %d: %s", e.Status, e.Detail)
	}
	return fmt.Sprintf("host service: HTTP %d", e.Status)
}

// Status mirrors GET /api/status. Pointer fields are nullable on the wire
// (the node may not report them, e.g. vbat_pct on the XIAO board).
type Status struct {
	Online          bool     `json:"online"`
	TimeoutS        float64  `json:"timeout_s"`
	Source          string   `json:"source"`
	LastContactAgeS float64  `json:"last_contact_age_s"`
	Clock           string   `json:"clock"`
	VbatPct         *float64 `json:"vbat_pct"`
	Snr             *float64 `json:"snr"`
	Rssi            *float64 `json:"rssi"`
}

// Health mirrors GET /api/health (hb_series omitted — the CLI doesn't use
// the raw series; the SPA renders the sparkline from it).
type Health struct {
	Rx            int      `json:"rx"`
	Lost          int      `json:"lost"`
	LostPct       float64  `json:"lost_pct"`
	CrcErr        *int     `json:"crc_err"`
	Backlog       *int     `json:"backlog"`
	Clock         *string  `json:"clock"`
	Snr           *float64 `json:"snr"`
	Rssi          *float64 `json:"rssi"`
	VbatPct       *float64 `json:"vbat_pct"`
	SeqLast       *int     `json:"seq_last"`
	LastFrameAgeS *float64 `json:"last_frame_age_s"`
	FramesStored  *int     `json:"frames_stored"`
}

// Frame mirrors one element of GET /api/frames (see
// docs/payload_format.md in the xiao repo for the 26-byte wire spec).
type Frame struct {
	Type  string  `json:"type"` // data | ack | keepalive | config
	Seq   int     `json:"seq"`
	Ts    int64   `json:"ts"` // Unix epoch seconds (0 if absent)
	TsISO *string `json:"ts_iso"`
	Rt    float64 `json:"rt"` // temperature, ×1000 scaled on the wire
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Z     float64 `json:"z"`
}

// ControlResult mirrors POST /api/control.
type ControlResult struct {
	OK     bool   `json:"ok"`
	Action string `json:"action"`
	Hex    string `json:"hex"`
	Note   string `json:"note"`
}

// get performs a GET and decodes the JSON body into out.
func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("host service %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &APIError{Status: resp.StatusCode, Code: resp.StatusCode, Detail: parseDetail(body)}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("host service: decoding %s: %w", path, err)
	}
	return nil
}

// Status fetches node liveness.
func (c *Client) Status(ctx context.Context) (Status, error) {
	var s Status
	err := c.get(ctx, "/api/status", &s)
	return s, err
}

// Health fetches link health; seriesN limits the (unused) hb_series length
// server-side (1..2000).
func (c *Client) Health(ctx context.Context, seriesN int) (Health, error) {
	if seriesN <= 0 || seriesN > 2000 {
		seriesN = 120
	}
	var h Health
	err := c.get(ctx, "/api/health?series_n="+itoa(seriesN), &h)
	return h, err
}

// Frames returns the most recent n decoded frames, oldest first.
func (c *Client) Frames(ctx context.Context, n int) ([]Frame, error) {
	if n <= 0 || n > 1000 {
		n = 50
	}
	var f []Frame
	err := c.get(ctx, "/api/frames?last="+itoa(n), &f)
	return f, err
}

// Control sends a node control action: "test" | "sleep" | "config".
func (c *Client) Control(ctx context.Context, action string) (ControlResult, error) {
	payload, _ := json.Marshal(map[string]string{"action": action})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/api/control", strings.NewReader(string(payload)))
	if err != nil {
		return ControlResult{}, err
	}
	req.Header.Set("content-type", "application/json")
	resp, err := c.hc.Do(req)
	if err != nil {
		return ControlResult{}, fmt.Errorf("host service %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return ControlResult{}, &APIError{Status: resp.StatusCode, Code: resp.StatusCode, Detail: parseDetail(body)}
	}
	var r ControlResult
	if err := json.Unmarshal(body, &r); err != nil {
		return ControlResult{}, fmt.Errorf("host service: decoding control response: %w", err)
	}
	return r, nil
}

// parseDetail extracts FastAPI's {"detail": "..."} from an error body.
func parseDetail(body []byte) string {
	var e struct {
		Detail any `json:"detail"`
	}
	if err := json.Unmarshal(body, &e); err != nil {
		return ""
	}
	switch d := e.Detail.(type) {
	case string:
		return d
	case float64:
		return fmt.Sprintf("%.0f", d)
	default:
		if e.Detail != nil {
			b, _ := json.Marshal(e.Detail)
			return string(b)
		}
		return ""
	}
}

func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}

// ValidateHost checks that the base URL is well-formed (used by the CLI to
// fail fast with a readable message).
func ValidateHost(baseURL string) error {
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return fmt.Errorf("invalid --host %q (want e.g. http://127.0.0.1:8077)", baseURL)
	}
	return nil
}
