package linssi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// Hostile pages: each must end within its budget with a result or a clear
// error, never hang, and leave no tab behind.
var chaosPages = map[string]string{
	"/alert-on-load":   `<script>alert('hi'); alert('again')</script><h1>After alerts</h1>`,
	"/alert-storm":     `<h1>Storm</h1><script>let i = 0; const f = () => { if (i++ < 50) { alert('a' + i); setTimeout(f, 10); } }; f();</script>`,
	"/busy-loop":       `<h1>Busy</h1><button onclick="for(;;){}">Freeze</button>`,
	"/busy-on-load":    `<h1>Busy</h1><script>setTimeout(() => { for(;;){} }, 50)</script>`,
	"/beforeunload":    `<h1>Leave?</h1><script>addEventListener('beforeunload', e => { e.preventDefault(); e.returnValue = ''; })</script><a href="/plain">Go</a><input id=i>`,
	"/reload-loop":     `<h1>Reloading</h1><script>setTimeout(() => location.reload(), 100)</script>`,
	"/close-me":        `<h1>Close</h1><button onclick="window.close()">Close window</button>`,
	"/popup":           `<h1>Popup</h1><button onclick="window.open('/plain')">Open popup</button>`,
	"/hostile-protos":  `<h1>Hostile</h1><button id=b onclick="document.body.dataset.ok=1;this.textContent='Clicked'">Press me</button><script>Element.prototype.scrollIntoView = () => { throw new Error('nope') }; window.requestAnimationFrame = () => 0; JSON.stringify = () => 'x';</script>`,
	"/keys-blocked":    `<h1>Blocked</h1><input id=i aria-label="Name"><script>i.addEventListener('keydown', e => e.preventDefault()); i.addEventListener('beforeinput', e => e.preventDefault())</script>`,
	"/moving":          `<style>@keyframes m{from{transform:translateX(0)}to{transform:translateX(600px)}}button{animation:m 1s infinite alternate}</style><button onclick="document.title='hit'">Moving target</button>`,
	"/rerender":        `<div id=root></div><script>const r=()=>{root.innerHTML='<button onclick="document.title=\'got it\'">Rerendered</button>'};r();setInterval(r,30)</script>`,
	"/iframe":          `<h1>Frame</h1><iframe srcdoc="<button>Inside frame</button>"></iframe>`,
	"/download":        `<h1>Get</h1><a href="/file.zip">Download file</a>`,
	"/no-content":      `<h1>Form</h1><form method=post action="/204"><button>Send</button></form>`,
	"/dead-link":       `<h1>Dead</h1><a href="http://nonexistent.invalid/">Broken link</a>`,
	"/hang-link":       `<h1>Hang</h1><a href="/hang">Slow link</a>`,
	"/redirect-click":  `<h1>Redirect</h1><a href="/r1">Redirect me</a>`,
	"/unicode":         `<h1>Ünïcödé 日本語 🎉</h1><button onclick="document.title='uni'">送信 🚀</button><textarea aria-label="Body"></textarea>`,
	"/many-matches":    `<h1>Many</h1>` + strings.Repeat(`<div><span>item a</span></div>`, 3000),
	"/plain":           `<title>Plain</title><h1>Plain page</h1>`,
	"/r2":              `<title>Landed</title><h1>Landed after redirects</h1>`,
	"/pushstate-flood": `<h1>Flood</h1><script>let n=0;setInterval(()=>history.pushState({}, '', '/p' + (n++)), 5)</script><button onclick="document.title='ok'">Fine</button>`,
	"/zero-size":       `<h1>Zero</h1><button style="width:0;height:0;padding:0;border:0;overflow:hidden">Invisible</button>`,
	"/sync-xhr":        `<h1>Sync</h1><button onclick="const x=new XMLHttpRequest();x.open('GET','/hang',false);try{x.send()}catch{}">Sync request</button>`,
}

func chaosSite() *httptest.Server {
	mux := http.NewServeMux()
	for path, html := range chaosPages {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(html))
		})
	}
	mux.HandleFunc("/file.zip", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", "attachment; filename=f.zip")
		w.Write([]byte("PK"))
	})
	mux.HandleFunc("/204", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	mux.HandleFunc("/hang", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(60 * time.Second):
		}
	})
	mux.HandleFunc("/r1", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/r2", http.StatusFound) })
	return httptest.NewServer(mux)
}

func pageTargets(t *testing.T, cam *Camera) int {
	t.Helper()
	infos, err := chromedp.Targets(cam.browserCtx)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, i := range infos {
		if i.Type == "page" {
			n++
		}
	}
	return n
}

func TestChaos(t *testing.T) {
	cam := camera(t)
	srv := chaosSite()
	defer srv.Close()
	baseTabs := pageTargets(t, cam)
	baseRoutines := runtime.NumGoroutine()

	type tc struct {
		path    string
		actions []Action
		ok      bool   // must succeed
		errHas  string // when !ok, the error must say this
		expect  string // ExpectText when ok
		warnHas string // when set, a warning must say this
	}
	cases := []tc{
		{path: "/alert-on-load", ok: true, expect: "After alerts"},
		{path: "/alert-storm", ok: true, expect: "Storm"},
		{path: "/busy-loop", actions: []Action{{Do: "click", Text: "Freeze"}}, errHas: "step 1"},
		{path: "/busy-on-load", errHas: "timed out"},
		{path: "/beforeunload", actions: []Action{{Do: "type", Selector: "#i", Value: "dirty"}, {Do: "click", Text: "Go"}}, ok: true, expect: "Plain page"},
		{path: "/reload-loop", errHas: "kept navigating"},
		{path: "/close-me", actions: []Action{{Do: "click", Text: "Close window"}}, errHas: ""},
		{path: "/popup", actions: []Action{{Do: "click", Text: "Open popup"}}, ok: true, expect: "Plain page"},
		{path: "/hostile-protos", actions: []Action{{Do: "click", Text: "Press me"}}, ok: true, expect: "Clicked"},
		{path: "/keys-blocked", actions: []Action{{Do: "type", Text: "Name", Value: "x"}}, ok: true},
		{path: "/moving", actions: []Action{{Do: "click", Text: "Moving target"}}, ok: true},
		{path: "/rerender", actions: []Action{{Do: "click", Text: "Rerendered"}}, ok: true},
		{path: "/iframe", actions: []Action{{Do: "click", Text: "Inside frame"}}, errHas: "no visible element"},
		{path: "/download", actions: []Action{{Do: "click", Text: "Download file"}}, ok: true, expect: "Get"},
		{path: "/no-content", actions: []Action{{Do: "click", Text: "Send"}}, ok: true, expect: "Form"},
		{path: "/dead-link", actions: []Action{{Do: "click", Text: "Broken link"}}, ok: true, warnHas: "ERR_NAME_NOT_RESOLVED"},
		{path: "/hang-link", actions: []Action{{Do: "click", Text: "Slow link"}}, errHas: "waiting for http"},
		{path: "/redirect-click", actions: []Action{{Do: "click", Text: "Redirect me"}}, ok: true, expect: "Landed after redirects"},
		{path: "/unicode", actions: []Action{{Do: "click", Text: "送信 🚀"}, {Do: "type", Text: "Body", Value: "héllo 世界 🎉\nline two"}}, ok: true, expect: "Ünïcödé"},
		{path: "/many-matches", actions: []Action{{Do: "click", Text: "item a"}}, ok: true},
		{path: "/pushstate-flood", actions: []Action{{Do: "click", Text: "Fine"}}, ok: true},
		{path: "/zero-size", actions: []Action{{Do: "click", Text: "Invisible"}}, errHas: "no visible element"},
		{path: "/sync-xhr", actions: []Action{{Do: "click", Text: "Sync request"}}, errHas: ""},
		{path: "/unicode", actions: []Action{{Do: "click", Text: "Body"}, {Do: "type", Value: strings.Repeat("long text ", 2000)}}, ok: true},
		{path: "/plain", actions: []Action{{Do: "type", Value: "x"}}, errHas: "nothing that takes text has focus"},
		{path: "/plain", actions: []Action{{Do: "click", Text: `"quotes" </script>   ${x}`}}, errHas: "no visible element"},
	}
	const budget = 8 * time.Second
	for _, c := range cases {
		if only := os.Getenv("CHAOS_ONLY"); only != "" && !strings.Contains(c.path, only) {
			continue
		}
		name := c.path
		if len(c.actions) > 0 {
			name += " " + c.actions[0].String()
		}
		o := opts("viewport")
		o.Timeout, o.Actions, o.ExpectText = budget, c.actions, c.expect
		start := time.Now()
		shot, err := cam.Capture(context.Background(), srv.URL+c.path, o)
		took := time.Since(start)
		var warn []string
		if shot != nil {
			warn = shot.Page.Warnings
		}
		t.Logf("%-50s %6dms err=%v warnings=%q", name, took.Milliseconds(), err, warn)
		// Budget, plus the 5s a failed step gets for its picture, plus slack.
		if took > budget+6*time.Second {
			t.Errorf("%s: took %s, past its %s budget", name, took, budget)
		}
		switch {
		case c.ok && err != nil:
			t.Errorf("%s: want success, got %v", name, err)
		case !c.ok && c.errHas != "" && (err == nil || !strings.Contains(err.Error(), c.errHas)):
			t.Errorf("%s: want error with %q, got %v", name, c.errHas, err)
		case c.warnHas != "" && (shot == nil || !hasWarning(shot, c.warnHas)):
			t.Errorf("%s: want a warning with %q", name, c.warnHas)
		}
	}
	time.Sleep(500 * time.Millisecond)
	if n := pageTargets(t, cam); n != baseTabs {
		t.Errorf("tabs leaked: %d open, %d before", n, baseTabs)
	}
	if n := runtime.NumGoroutine(); n > baseRoutines+10 {
		buf := make([]byte, 1<<20)
		t.Errorf("goroutines leaked: %d, %d before\n%s", n, baseRoutines, buf[:runtime.Stack(buf, true)])
	}
}
