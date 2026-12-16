package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeService mirrors the xiao-mag-lora host service REST contract
// (server.py), including nullable fields. The JSON bodies below were copied
// from the running service in sim mode, not invented.
func fakeService(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		// sim service with full heartbeat fields:
		fmt.Fprint(w, `{"online":true,"timeout_s":10.0,"source":"sim",`+
			`"last_contact_age_s":0.2,"clock":"gnss","vbat_pct":87,"snr":8.2,"rssi":-68}`)
	})
	mux.HandleFunc("/api/status-bare", func(w http.ResponseWriter, r *http.Request) {
		// node reported no optional fields (e.g. XIAO board: no vbat):
		fmt.Fprint(w, `{"online":false,"timeout_s":10.0,"source":"serial:/dev/ttyACM0",`+
			`"last_contact_age_s":34.7,"clock":"local","vbat_pct":null,"snr":null,"rssi":null}`)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		seriesN := r.URL.Query().Get("series_n")
		if seriesN == "" {
			http.Error(w, `{"detail":[{"loc":["query","series_n"],"msg":"field required"}]}`, 422)
			return
		}
		fmt.Fprint(w, `{"rx":123,"lost":2,"lost_pct":1.6,"crc_err":0,"backlog":10,`+
			`"clock":"gnss","snr":8.2,"rssi":-68,"vbat_pct":87,"seq_last":123,`+
			`"last_frame_age_s":0.9,"frames_stored":124,"hb_series":[]}`)
	})
	mux.HandleFunc("/api/frames", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("last")
		if q != "" && q != "3" {
			http.Error(w, `{"detail":"wrong last"}`, 400)
			return
		}
		fmt.Fprint(w, `[
  {"type":"data","seq":1,"ts":1797353721,"ts_iso":"2026-12-15T16:55:21Z","rt":21.649,"x":118.583,"y":-11.359,"z":43.542},
  {"type":"data","seq":2,"ts":1797353722,"ts_iso":"2026-12-15T16:55:22Z","rt":21.66,"x":118.467,"y":-11.306,"z":43.551},
  {"type":"data","seq":3,"ts":1797353723,"ts_iso":"2026-12-15T16:55:23Z","rt":21.672,"x":118.354,"y":-11.252,"z":43.561}
]`)
	})
	mux.HandleFunc("/api/control", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"detail":"method not allowed"}`, 405)
			return
		}
		var b struct {
			Action string `json:"action"`
		}
		json.NewDecoder(r.Body).Decode(&b)
		switch b.Action {
		case "test", "sleep", "config":
			fmt.Fprintf(w, `{"ok":true,"action":%q,"hex":"a55a00000400...","note":"config frame written to serial; node answers on the same port"}`, b.Action)
		case "":
			http.Error(w, `{"detail":"action must be one of: test, sleep, config"}`, 400)
		default:
			http.Error(w, `{"detail":"action must be one of: test, sleep, config"}`, 400)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestStatus(t *testing.T) {
	srv := fakeService(t)
	c := New(srv.URL, time.Second)

	s, err := c.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !s.Online || s.Source != "sim" || s.Clock != "gnss" {
		t.Fatalf("unexpected status: %+v", s)
	}
	if s.VbatPct == nil || *s.VbatPct != 87 || s.Snr == nil || *s.Snr != 8.2 || s.Rssi == nil || *s.Rssi != -68 {
		t.Fatalf("nullable fields not decoded: %+v", s)
	}

	// Now the variant with null optionals (XIAO board: no vbat), via the
	// same client against the status-bare handler:
	var s2 Status
	if err := c.get(context.Background(), "/api/status-bare", &s2); err != nil {
		t.Fatal(err)
	}
	if s2.Online {
		t.Fatal("expected offline")
	}
	if s2.VbatPct != nil || s2.Snr != nil || s2.Rssi != nil {
		t.Fatalf("expected nil optionals, got %+v", s2)
	}
}

func TestHealth(t *testing.T) {
	srv := fakeService(t)
	c := New(srv.URL, time.Second)
	h, err := c.Health(context.Background(), 120)
	if err != nil {
		t.Fatal(err)
	}
	if h.Rx != 123 || h.Lost != 2 || h.LostPct != 1.6 {
		t.Fatalf("unexpected health: %+v", h)
	}
	if h.SeqLast == nil || *h.SeqLast != 123 {
		t.Fatalf("seq_last not decoded: %+v", h)
	}
}

func TestFrames(t *testing.T) {
	srv := fakeService(t)
	c := New(srv.URL, time.Second)
	f, err := c.Frames(context.Background(), 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != 3 {
		t.Fatalf("want 3 frames, got %d", len(f))
	}
	// Oldest first: the first element is seq=1.
	if f[0].Type != "data" || f[0].Seq != 1 || f[0].Ts != 1797353721 {
		t.Fatalf("unexpected first frame: %+v", f[0])
	}
	if f[2].Type != "data" || f[2].Seq != 3 || f[2].Y != -11.252 || f[2].Z != 43.561 {
		t.Fatalf("unexpected last frame: %+v", f[2])
	}
	if f[0].TsISO == nil || *f[0].TsISO != "2026-12-15T16:55:21Z" {
		t.Fatalf("ts_iso not decoded: %+v", f[0])
	}
}

func TestControl(t *testing.T) {
	srv := fakeService(t)
	c := New(srv.URL, time.Second)
	r, err := c.Control(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}
	if !r.OK || r.Action != "test" || r.Note == "" {
		t.Fatalf("unexpected control result: %+v", r)
	}

	// Unknown action -> 400 with the service's detail.
	_, err = c.Control(context.Background(), "boom")
	if err == nil {
		t.Fatal("expected error for unknown action")
	}
	ae, ok := err.(*APIError)
	if !ok || ae.Status != 400 || !strings.Contains(ae.Detail, "action must be one of") {
		t.Fatalf("expected 400 APIError with detail, got %v", err)
	}
}

func TestAPIErrorFormat(t *testing.T) {
	e := &APIError{Status: 501, Detail: "control unavailable: no serial source (run with -p PORT)"}
	want := "host service: HTTP 501: control unavailable: no serial source (run with -p PORT)"
	if e.Error() != want {
		t.Fatalf("got %q", e.Error())
	}
}

func TestValidateHost(t *testing.T) {
	for _, ok := range []string{"http://127.0.0.1:8077", "http://10.0.0.20:8077/"} {
		if err := ValidateHost(ok); err != nil {
			t.Fatalf("expected ok for %q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "localhost:8077", "://nope"} {
		if err := ValidateHost(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}
