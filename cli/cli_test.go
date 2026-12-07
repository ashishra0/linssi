package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ashishra0/linssi"
	"github.com/chromedp/cdproto/network"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestParseArgs(t *testing.T) {
	a, err := parseArgs([]string{"example.com", "--full", "-H", "X-A: 1", "--hide", "#a", "--hide", ".b", "other.com"}, &bytes.Buffer{})
	if err != nil || len(a.urls) != 2 || !a.full || a.headers["X-A"] != "1" || len(a.hide) != 2 {
		t.Fatalf("interspersed flags: %+v %v", a, err)
	}
	for _, bad := range [][]string{
		{"x.com", "--selector", "h1", "--full"},
		{"x.com", "--padding", "4"},
		{"x.com", "--connect", "9222", "--storage-state", "a.json"},
		{"x.com", "-H", "nocolon"},
		{"x.com", "--format", "gif"},
		{"x.com", "--size", "big"},
		{"x.com", "-o", "shot.gif"},
		{"a.com", "b.com", "-o", "x.png"},
		{"x.com", "--timeout", "0"},
		{},
	} {
		_, err := parseArgs(bad, &bytes.Buffer{})
		var ue usageError
		if !errors.As(err, &ue) {
			t.Errorf("%v: want a usage error (exit 2), got %v", bad, err)
		}
	}
}

func TestNaming(t *testing.T) {
	if got := derivedName("https://example.com/pricing/"); got != "example.com-pricing" {
		t.Errorf("derivedName = %q", got)
	}
	if got := tilePath("shots/home.png", 2); got != "shots/home-2.png" {
		t.Errorf("tilePath = %q", got)
	}
	// Duplicate URLs must not take a tile's name.
	ts, _, err := resolveOutputs([]target{{url: "https://a.dev/"}, {url: "https://a.dev/"}}, t.TempDir(), "png")
	if err != nil || filepath.Base(ts[1].path) != "a.dev_2.png" {
		t.Errorf("duplicate name: %+v %v", ts, err)
	}
}

// site serves a tall page for the MCP test, and skips the test when no
// browser is installed.
func site(t *testing.T) *httptest.Server {
	t.Helper()
	cam, err := linssi.Launch(os.Getenv("CHROME"))
	if err != nil {
		t.Skipf("no browser: %v", err)
	}
	cam.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "<h1>hello</h1>") })
	mux.HandleFunc("/tall", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<style>body{margin:0}.hero{height:100vh;background:#00f}.rest{height:3760px;background:#f00}</style><div class="hero"></div><div class="rest">tall</div>`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestMCPCaptureTool(t *testing.T) {
	srv := site(t)
	ctx := context.Background()

	pool := &Cameras{slots: make(chan struct{}, 4)}
	defer pool.close()
	serverT, clientT := mcp.NewInMemoryTransports()
	if _, err := newServer(pool, Extension{}).Connect(ctx, serverT, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	tools, err := session.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 1 || tools.Tools[0].Name != "capture" {
		t.Fatalf("tools: %+v %v", tools, err)
	}
	if raw, _ := json.Marshal(tools.Tools[0].InputSchema); !strings.Contains(string(raw), `"enum":["click","type","press","hover","scroll","select","wait"]`) {
		t.Fatalf("schema lacks the step kinds: %s", raw)
	}

	out := filepath.Join(t.TempDir(), "nested", "tall.png")
	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "capture", Arguments: map[string]any{
		"url": srv.URL + "/tall", "full_page": true, "size": "320x240", "scale": 1, "max_pixels": 320 * 1000, "output": out,
	}})
	if err != nil || res.IsError {
		t.Fatalf("capture: %+v %v", res, err)
	}
	images := 0
	for _, c := range res.Content {
		if img, ok := c.(*mcp.ImageContent); ok {
			images++
			if img.MIMEType != "image/png" {
				t.Fatalf("mime %q", img.MIMEType)
			}
		}
	}
	var report map[string]any
	raw, _ := json.Marshal(res.StructuredContent)
	json.Unmarshal(raw, &report)
	if images != 4 || report["status"] != "ok" || report["tiles"] != float64(4) || len(report["files"].([]any)) != 4 {
		t.Fatalf("images %d, report %v", images, report)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(out), "tall-4.png")); err != nil {
		t.Fatal(err)
	}

	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "capture", Arguments: map[string]any{"url": srv.URL, "selector": "h1", "full_page": true}})
	if err != nil || !res.IsError {
		t.Fatalf("conflict not rejected: %+v %v", res, err)
	}
}

func TestStorageStateExport(t *testing.T) {
	cookies := []*network.Cookie{
		{Name: "sid", Value: "a", Domain: ".mymind.com", Path: "/", Expires: 2e9, HTTPOnly: true, Secure: true, SameSite: network.CookieSameSiteLax},
		{Name: "tmp", Value: "b", Domain: "access.mymind.com", Path: "/", Session: true},
		{Name: "other", Value: "c", Domain: "notmymind.com", Path: "/"},
	}
	data, n := storageState(cookies, []string{"mymind.com"})
	if n != 2 {
		t.Fatalf("kept %d cookies, want 2: %s", n, data)
	}
	// The file must load back through --storage-state.
	s, err := linssi.ParseStorageState(data)
	if err != nil || len(s.Cookies) != 2 {
		t.Fatalf("round trip: %v %+v", err, s)
	}
	if !bytes.Contains(data, []byte(`"expires": -1`)) || bytes.Contains(data, []byte("notmymind")) {
		t.Fatalf("session cookie or domain filter wrong: %s", data)
	}
	if _, n := storageState(cookies, nil); n != 3 {
		t.Fatalf("no filter kept %d, want 3", n)
	}
}

func TestSavedSession(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	save := func(host, sid string) {
		path, _ := sessionPath(host)
		os.MkdirAll(filepath.Dir(path), 0o700)
		data := fmt.Sprintf(`{"cookies":[{"name":"sid","value":%q,"domain":%q,"path":"/","expires":-1}],"origins":[]}`, sid, host)
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// Found from a subdomain; skipped when something else signs the capture in.
	save("example.com", "x")
	var o linssi.Options
	if site, err := useSavedSession("https://app.example.com/x", &o, ""); site != "example.com" || err != nil || o.Storage == nil {
		t.Fatalf("lookup: %q %v", site, err)
	}
	o = linssi.Options{Headers: map[string]string{"Authorization": "x"}}
	if site, _ := useSavedSession("https://example.com", &o, ""); site != "" {
		t.Fatal("saved session used despite headers")
	}
	if site, _ := useSavedSession("https://example.com", &linssi.Options{}, "9222"); site != "" {
		t.Fatal("saved session used despite --connect")
	}

	// A stale session says to sign in again; a fresh one captures signed in.
	srv := site(t)
	mux := srv.Config.Handler.(*http.ServeMux)
	mux.HandleFunc("/app", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("sid"); err == nil && c.Value == "fresh" {
			fmt.Fprint(w, "<h1>Your cards</h1>")
			return
		}
		fmt.Fprint(w, `<h1>Sign in</h1><form><input type="password"></form>`)
	})
	pool := &Cameras{slots: make(chan struct{}, 4)}
	defer pool.close()
	text := func() string {
		res, _, err := pool.capture(context.Background(), CaptureInput{URL: srv.URL + "/app"})
		if err != nil || res.IsError {
			t.Fatalf("capture: %+v %v", res, err)
		}
		return res.Content[len(res.Content)-1].(*mcp.TextContent).Text
	}
	save("127.0.0.1", "stale")
	if got := text(); !strings.Contains(got, "session for 127.0.0.1 expired; run linssi login 127.0.0.1") {
		t.Fatalf("stale session: %s", got)
	}
	save("127.0.0.1", "fresh")
	if got := text(); strings.Contains(got, "Warning") {
		t.Fatalf("fresh session: %s", got)
	}
}

func TestMCPSessionsAndSteps(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<title>Counter</title><button onclick="n.textContent = +n.textContent + 1">Add one</button> count <b id="n">0</b>`))
	}))
	defer srv.Close()
	ctx := context.Background()
	pool := &Cameras{slots: make(chan struct{}, 4)}
	defer pool.close()
	serverT, clientT := mcp.NewInMemoryTransports()
	if _, err := newServer(pool, Extension{}).Connect(ctx, serverT, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	call := func(args map[string]any) (*mcp.CallToolResult, string) {
		t.Helper()
		args["size"] = "320x240"
		res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "capture", Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		return res, res.Content[len(res.Content)-1].(*mcp.TextContent).Text
	}
	click := []map[string]any{{"do": "click", "text": "Add one"}}

	if res, text := call(map[string]any{"session": "s1"}); !res.IsError || !strings.Contains(text, "no session") {
		t.Fatalf("unknown session without url: %v %s", res.IsError, text)
	}
	if res, text := call(map[string]any{}); !res.IsError || !strings.Contains(text, "url is required") {
		t.Fatalf("no url, no session: %s", text)
	}
	if res, text := call(map[string]any{"url": srv.URL, "session": "s1", "actions": click}); res.IsError {
		t.Fatal(text)
	}
	// Carrying on keeps the count; each click adds one more.
	if res, text := call(map[string]any{"session": "s1", "actions": click, "expect_text": "count 2"}); res.IsError {
		t.Fatal(text)
	}
	// A fresh capture, with no session, starts from scratch.
	if res, text := call(map[string]any{"url": srv.URL, "actions": click, "expect_text": "count 1"}); res.IsError {
		t.Fatal(text)
	}
	// A bad step is rejected before the browser, with the step named.
	if res, text := call(map[string]any{"url": srv.URL, "actions": []map[string]any{{"do": "tap"}}}); !res.IsError || !strings.Contains(text, `tap does not equal any of`) {
		t.Fatalf("bad step: %s", text)
	}
	// A failed step comes back with a picture of the page.
	res, text := call(map[string]any{"session": "s1", "actions": []map[string]any{{"do": "click", "text": "Nope"}}, "timeout_seconds": 10})
	if !res.IsError || !strings.Contains(text, `step 1 (click text "Nope")`) {
		t.Fatalf("failed step: %s", text)
	}
	if _, ok := res.Content[0].(*mcp.ImageContent); !ok {
		t.Fatalf("failed step has no image: %+v", res.Content)
	}
	// Past maxSessions, the least recently used session closes.
	for i := range maxSessions {
		if res, text := call(map[string]any{"url": srv.URL, "session": fmt.Sprint("x", i)}); res.IsError {
			t.Fatal(text)
		}
	}
	if res, text := call(map[string]any{"session": "s1"}); !res.IsError || !strings.Contains(text, "no session") {
		t.Fatalf("s1 should have been closed: %s", text)
	}
	if n := len(pool.sessions); n != maxSessions {
		t.Fatalf("%d sessions open", n)
	}
}

// TestMCPChaos hammers the server: one session from many callers at once,
// more sessions than allowed, cancelled calls, and a browser that dies.
func TestMCPChaos(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			time.Sleep(3 * time.Second)
		}
		w.Write([]byte(`<title>Counter</title><button onclick="n.textContent = +n.textContent + 1">Add one</button> count <b id="n">0</b>`))
	}))
	defer srv.Close()
	ctx := context.Background()
	pool := &Cameras{slots: make(chan struct{}, 4)}
	defer pool.close()
	serverT, clientT := mcp.NewInMemoryTransports()
	if _, err := newServer(pool, Extension{}).Connect(ctx, serverT, nil); err != nil {
		t.Fatal(err)
	}
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	call := func(ctx context.Context, args map[string]any) (*mcp.CallToolResult, string, error) {
		args["size"] = "320x240"
		res, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "capture", Arguments: args})
		if err != nil {
			return nil, "", err
		}
		return res, res.Content[len(res.Content)-1].(*mcp.TextContent).Text, nil
	}
	click := []map[string]any{{"do": "click", "text": "Add one"}}

	// Ten callers clicking in one session at once: every click lands, one at a time.
	if res, text, _ := call(ctx, map[string]any{"url": srv.URL, "session": "shared"}); res.IsError {
		t.Fatal(text)
	}
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if res, text, err := call(ctx, map[string]any{"session": "shared", "actions": click}); err != nil || res.IsError {
				t.Errorf("parallel click: %v %s", err, text)
			}
		})
	}
	wg.Wait()
	if res, text, _ := call(ctx, map[string]any{"session": "shared", "expect_text": "count 10", "timeout_seconds": 3}); res.IsError {
		t.Fatalf("after 10 parallel clicks: %s", text)
	}

	// Twenty sessions at once, against a limit of eight: all succeed.
	for i := range 20 {
		wg.Go(func() {
			if res, text, err := call(ctx, map[string]any{"url": srv.URL, "session": fmt.Sprint("many", i), "actions": click}); err != nil || res.IsError {
				t.Errorf("session %d: %v %s", i, err, text)
			}
		})
	}
	wg.Wait()
	pool.mu.Lock()
	open := len(pool.sessions)
	pool.mu.Unlock()
	if open > maxSessions {
		t.Fatalf("%d sessions open, limit %d", open, maxSessions)
	}

	// A busy session survives eviction: start a slow load, then open eight more.
	slow := make(chan string, 1)
	go func() {
		res, text, err := call(ctx, map[string]any{"url": srv.URL + "/slow", "session": "slow"})
		if err != nil || res.IsError {
			slow <- fmt.Sprint(err, text)
		}
		close(slow)
	}()
	time.Sleep(300 * time.Millisecond)
	for i := range maxSessions {
		if res, text, _ := call(ctx, map[string]any{"url": srv.URL, "session": fmt.Sprint("evict", i)}); res.IsError {
			t.Fatal(text)
		}
	}
	if msg := <-slow; msg != "" {
		t.Fatalf("busy session was closed under it: %s", msg)
	}

	// A cancelled call leaves the session usable.
	cctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	call(cctx, map[string]any{"url": srv.URL + "/slow", "session": "cancel"})
	cancel()
	if res, text, _ := call(ctx, map[string]any{"url": srv.URL, "session": "cancel", "actions": click, "expect_text": "count 1"}); res.IsError {
		t.Fatalf("after cancel: %s", text)
	}

	// A page stuck in a script ends its session; the next call with a url starts fresh.
	freeze := []map[string]any{{"do": "press", "value": "Enter"}}
	stuck := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<h1>Stuck</h1><script>addEventListener('keydown', () => { for (;;) {} })</script>`))
	}))
	defer stuck.Close()
	call(ctx, map[string]any{"url": stuck.URL, "session": "stuck"})
	if res, text, _ := call(ctx, map[string]any{"session": "stuck", "actions": freeze, "timeout_seconds": 3}); !res.IsError || !strings.Contains(text, "stopped responding") {
		t.Fatalf("stuck page: %s", text)
	}
	if res, text, _ := call(ctx, map[string]any{"url": srv.URL, "session": "stuck", "timeout_seconds": 10}); res.IsError {
		t.Fatalf("after a stuck page: %s", text)
	}

	// The browser dies: sessions say so, and the next call recovers.
	pool.mu.Lock()
	pool.cam.Close()
	pool.mu.Unlock()
	if res, text, _ := call(ctx, map[string]any{"session": "cancel"}); !res.IsError || !strings.Contains(text, "session") {
		t.Fatalf("lost session: %v %s", res.IsError, text)
	}
	if res, text, _ := call(ctx, map[string]any{"url": srv.URL, "session": "cancel", "actions": click, "expect_text": "count 1"}); res.IsError {
		t.Fatalf("after browser restart: %s", text)
	}
}
