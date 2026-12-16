// Command maglora is the field client for the mag-lora node (REQ-012).
//
// It talks to the xiao-mag-lora host service over HTTP and renders node
// state for a field operator: liveness, live telemetry tail, link health,
// and node control. Stdlib-only, built as a single static binary
// (CGO_ENABLED=0) for boring portability across Debian/Ubuntu/Fedora/Arch/
// RHEL.
//
//	$ maglora --host http://127.0.0.1:8077 status
//	$ maglora --host http://127.0.0.1:8077 tail --duration 30s
//	$ maglora --host http://127.0.0.1:8077 health
//	$ maglora --host http://127.0.0.1:8077 control test
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"maglora/internal/api"
)

// version is set at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	var (
		host    = flag.String("host", "http://127.0.0.1:8077", "host service base URL")
		jsonOut = flag.Bool("json", false, "print raw JSON instead of a table")
		timeout = flag.Duration("timeout", 5*time.Second, "HTTP timeout")
	)
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	cmd, rest := args[0], args[1:]

	// Global commands that don't need the service:
	switch cmd {
	case "version", "-version", "--version":
		fmt.Println("maglora", version)
		return
	case "help", "-h", "--help":
		usage()
		return
	}

	if err := api.ValidateHost(*host); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	c := api.New(*host, *timeout)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch cmd {
	case "status":
		err = doStatus(ctx, c, *jsonOut)
	case "health":
		err = doHealth(ctx, c, *jsonOut)
	case "frames":
		err = doFrames(ctx, c, rest, *jsonOut)
	case "control":
		err = doControl(ctx, c, rest)
	case "tail":
		err = doTail(ctx, c, rest)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `maglora — field client for the xiao-mag-lora host service (REQ-012)

Usage:
  maglora [flags] <command> [args]

Commands:
  status               node liveness + last heartbeat fields
  frames [N]           show the last N decoded frames (default 20)
  tail [--duration D]  live-tail new frames for D (default until Ctrl-C)
  health               link health aggregates (rx/lost/loss%/crc/backlog)
  control <action>     send a control frame: test | sleep | config
  version              print the client version

Flags:
`)
	flag.PrintDefaults()
}

func doStatus(ctx context.Context, c *api.Client, jsonOut bool) error {
	s, err := c.Status(ctx)
	if err != nil {
		return err
	}
	if jsonOut {
		return printJSON(s)
	}
	state := "OFFLINE"
	if s.Online {
		state = "ONLINE"
	}
	fmt.Printf("node:    %s (%s)\n", state, s.Source)
	fmt.Printf("contact: %.1fs ago (timeout %.0fs)\n", s.LastContactAgeS, s.TimeoutS)
	fmt.Printf("clock:   %s\n", dash(s.Clock))
	fmt.Printf("vbat:    %s\n", pct(s.VbatPct))
	fmt.Printf("snr:     %s\n", dB(s.Snr))
	fmt.Printf("rssi:    %s\n", dB(s.Rssi))
	return nil
}

func doFrames(ctx context.Context, c *api.Client, args []string, jsonOut bool) error {
	n := 20
	if len(args) > 0 {
		v, err := strconv.Atoi(args[0])
		if err != nil || v < 1 {
			return fmt.Errorf("invalid frame count %q", args[0])
		}
		n = v
	}
	f, err := c.Frames(ctx, n)
	if err != nil {
		return err
	}
	if jsonOut {
		return printJSON(f)
	}
	if len(f) == 0 {
		fmt.Println("(no frames stored)")
		return nil
	}
	for _, fr := range f {
		printFrameLine(fr)
	}
	return nil
}

func doHealth(ctx context.Context, c *api.Client, jsonOut bool) error {
	h, err := c.Health(ctx, 120)
	if err != nil {
		return err
	}
	if jsonOut {
		return printJSON(h)
	}
	fmt.Printf("rx:     %d\n", h.Rx)
	fmt.Printf("lost:   %d (%.2f%%)\n", h.Lost, h.LostPct)
	fmt.Printf("crc:    %s\n", intOrNil(h.CrcErr))
	fmt.Printf("backlog:%s\n", intOrNil(h.Backlog))
	fmt.Printf("clock:  %s\n", dashPtr(h.Clock))
	fmt.Printf("snr:    %s\n", dB(h.Snr))
	fmt.Printf("rssi:   %s\n", dB(h.Rssi))
	fmt.Printf("vbat:   %s\n", pct(h.VbatPct))
	fmt.Printf("seq:    %s\n", intOrNil(h.SeqLast))
	fmt.Printf("last:   %s\n", age(h.LastFrameAgeS))
	return nil
}

func doControl(ctx context.Context, c *api.Client, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: maglora control <test|sleep|config>")
	}
	r, err := c.Control(ctx, args[0])
	if err != nil {
		return err
	}
	fmt.Printf("action: %s -> ok\n", r.Action)
	if r.Hex != "" {
		fmt.Printf("frame:  %s\n", r.Hex)
	}
	if r.Note != "" {
		fmt.Printf("note:   %s\n", r.Note)
	}
	return nil
}

// doTail polls /api/frames at 1 Hz and prints frames it has not shown yet.
// The node transmits at 1 Hz, so a 1 Hz poll loses nothing.
func doTail(ctx context.Context, c *api.Client, args []string) error {
	fs := flag.NewFlagSet("tail", flag.ExitOnError)
	duration := fs.Duration("duration", 0, "how long to tail (0 = until Ctrl-C)")
	fs.Parse(args)
	start := time.Now()

	seen := make(map[string]bool)
	// Seed with the current tail so we start from "now" and only show new.
	if f, err := c.Frames(ctx, 1000); err == nil {
		for _, fr := range f {
			seen[frameKey(fr)] = true
		}
	}
	fmt.Println("tailing frames (Ctrl-C to stop)...")
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
		f, err := c.Frames(ctx, 64)
		if err != nil {
			// The service may restart / be briefly unreachable in the field;
			// a tail should survive transient errors rather than abort.
			fmt.Fprintf(os.Stderr, "(tail) %v\n", err)
			continue
		}
		for _, fr := range f {
			k := frameKey(fr)
			if !seen[k] {
				seen[k] = true
				printFrameLine(fr)
			}
		}
		if *duration > 0 && time.Since(start) > *duration {
			return nil
		}
	}
}

func frameKey(fr api.Frame) string {
	return fmt.Sprintf("%s/%d/%d", fr.Type, fr.Seq, fr.Ts)
}

// --- formatting helpers ---------------------------------------------------

func printJSON(v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

func printFrameLine(fr api.Frame) {
	ts := "—"
	if fr.TsISO != nil {
		ts = *fr.TsISO
	}
	fmt.Printf("%-20s %-9s seq=%-5d rt=%-8.3f x=%-9.3f y=%-9.3f z=%-8.3f\n",
		ts, fr.Type, fr.Seq, fr.Rt, fr.X, fr.Y, fr.Z)
}

func dash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func dashPtr(p *string) string {
	if p == nil || *p == "" {
		return "—"
	}
	return *p
}

func pct(p *float64) string {
	if p == nil {
		return "—"
	}
	return fmt.Sprintf("%.0f%%", *p)
}

func dB(p *float64) string {
	if p == nil {
		return "—"
	}
	return fmt.Sprintf("%.1f dB", *p)
}

func intOrNil(p *int) string {
	if p == nil {
		return "—"
	}
	return strconv.Itoa(*p)
}

func age(p *float64) string {
	if p == nil {
		return "never"
	}
	return fmt.Sprintf("%.1fs ago", *p)
}
