package linssi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const appHTML = `<!doctype html><html><head><title>App</title><style>
body{font:16px sans-serif;margin:0;padding:20px}
#modal{display:none;position:fixed;inset:0;background:rgba(0,0,0,.4)}
#modal .box{background:#fff;margin:100px auto;width:400px;padding:20px}
#cover{position:fixed;left:0;top:0;width:100vw;height:100vh;display:none;background:#fff;z-index:9}
#panel{height:200px;overflow:auto;border:1px solid}
</style></head><body>
<h1>Dashboard</h1>
<nav><a href="#" id="nav-billing">Billing</a> <a href="/next" target="_blank">Open next</a></nav>
<p>Manage your billing details below.</p>
<button id="open">Open settings</button>
<button id="late" disabled>Later</button>
<button id="alert">Delete</button>
<button id="hide-btn">Cover page</button>
<form method="post" action="/done"><label>Email <input name="email" id="email" value="old@x.co"></label>
<label for="plan">Plan</label><select id="plan"><option value="f">Free</option><option value="p">Pro</option></select>
<input type="date" id="when" aria-label="Start date">
<div contenteditable="true" id="notes" aria-label="Notes">draft</div>
<button type="submit">Save</button></form>
<my-widget></my-widget>
<button>Manage seats</button><label>Seats <select onchange="out('seats=' + this.value)"><option>5</option><option>10</option></select></label>
<input id="ro" readonly value="fixed"><input id="num" type="number" value="5">
<button id="x" aria-label="Dismiss" onclick="out('dismissed')"><span style="display:none">Dismiss</span> X</button>
<details><summary>More</summary><p id="folded">Folded text</p></details>
<div id="panel"><div style="height:1000px">top of panel<div style="margin-top:900px" id="deep">Deep row</div></div></div>
<p id="out"></p>
<div id="modal"><div class="box" role="dialog"><h2>Settings</h2><button id="close">Close</button></div></div>
<div id="cover">covering everything</div>
<script>
const out = t => document.getElementById('out').textContent = t;
document.getElementById('open').onclick = () => {
  // Content arrives after a request, like a real app.
  fetch('/slow').then(r => r.text()).then(t => { document.getElementById('modal').style.display = 'block'; out('modal ' + t); });
};
document.getElementById('close').onclick = () => { document.getElementById('modal').style.display = 'none'; out('closed'); };
// Past settle's 2.5s timer cap, so the click step itself must wait for it.
setTimeout(() => { const b = document.getElementById('late'); b.disabled = false; b.onclick = () => out('late clicked'); }, 3000);
document.getElementById('alert').onclick = () => { if (confirm('Really delete?')) out('deleted'); };
document.getElementById('hide-btn').onclick = () => { document.getElementById('cover').style.display = 'block'; };
document.getElementById('email').addEventListener('input', e => out('email=' + e.target.value));
document.getElementById('plan').addEventListener('change', e => out('plan=' + e.target.value));
document.getElementById('when').addEventListener('change', e => out('date=' + e.target.value));
document.getElementById('notes').addEventListener('input', e => out('notes=' + e.target.textContent));
document.addEventListener('keydown', e => { if (e.key === 'k' && e.ctrlKey) out('palette'); if (e.key === 'Escape') out('escaped'); });
customElements.define('my-widget', class extends HTMLElement {
  connectedCallback() { const r = this.attachShadow({mode:'open'}); r.innerHTML = '<button>Shadow action</button>'; r.querySelector('button').onclick = () => out('shadow clicked'); }
});
</script></body></html>`

func appSite() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(appHTML)) })
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond)
		w.Write([]byte("loaded"))
	})
	mux.HandleFunc("/next", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<title>Next</title><h1>Next page</h1>`))
	})
	mux.HandleFunc("/done", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		time.Sleep(200 * time.Millisecond)
		w.Write([]byte(`<title>Saved</title><h1>Saved ` + r.Form.Get("email") + `</h1>`))
	})
	return httptest.NewServer(mux)
}

func TestBrowserActions(t *testing.T) {
	cam := camera(t)
	srv := appSite()
	defer srv.Close()
	run := func(name string, actions []Action, expect string) *Capture {
		t.Helper()
		o := opts("viewport")
		o.Actions, o.ExpectText = actions, expect
		shot, err := cam.Capture(context.Background(), srv.URL, o)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return shot
	}
	run("click waits for the fetch and modal", []Action{{Do: "click", Text: "Open settings"}}, "modal loaded")
	run("click then close", []Action{{Do: "click", Text: "open settings"}, {Do: "click", Selector: "#close"}}, "closed")
	run("type by label replaces text", []Action{{Do: "type", Text: "Email", Value: "new@y.co"}}, "email=new@y.co")
	run("click field then type", []Action{{Do: "click", Selector: "#email"}, {Do: "type", Value: "+more"}}, "old@x.co+more")
	run("select by label", []Action{{Do: "select", Text: "Plan", Value: "Pro"}}, "plan=p")
	run("date input", []Action{{Do: "type", Text: "Start date", Value: "2026-03-04"}}, "date=2026-03-04")
	run("contenteditable", []Action{{Do: "type", Text: "Notes", Value: "final"}}, "notes=final")
	run("shadow DOM", []Action{{Do: "click", Text: "Shadow action"}}, "shadow clicked")
	run("disabled button becomes enabled", []Action{{Do: "click", Text: "Later"}}, "late clicked")
	shot := run("confirm is accepted", []Action{{Do: "click", Text: "Delete"}}, "deleted")
	if !hasWarning(shot, "confirm dialog") {
		t.Errorf("confirm: no dialog warning in %q", shot.Page.Warnings)
	}
	run("key with modifier", []Action{{Do: "press", Value: "Control+k"}}, "palette")
	run("escape", []Action{{Do: "press", Value: "Escape"}}, "escaped")
	shot = run("form post navigates", []Action{{Do: "type", Selector: "#email", Value: "z@z.co"}, {Do: "press", Value: "Enter"}}, "Saved z@z.co")
	if !strings.HasSuffix(shot.Page.FinalURL, "/done") {
		t.Errorf("form post: final URL %s", shot.Page.FinalURL)
	}
	shot = run("click submit", []Action{{Do: "click", Text: "Save"}}, "Saved old@x.co")
	shot = run("target=_blank opens here", []Action{{Do: "click", Text: "Open next"}}, "Next page")
	if !strings.HasSuffix(shot.Page.FinalURL, "/next") {
		t.Errorf("new tab link: final URL %s", shot.Page.FinalURL)
	}
	run("scroll to an element inside a panel", []Action{{Do: "scroll", Text: "Deep row"}, {Do: "click", Text: "Deep row"}}, "Deep row")
	shot = run("scroll by pixels", []Action{{Do: "scroll", Y: 400}}, "")
	shot = run("partial text prefers exact", []Action{{Do: "click", Text: "billing"}}, "")
	if hasWarning(shot, "match") {
		t.Errorf("exact match should win quietly: %q", shot.Page.Warnings)
	}
	run("a label beats a button mentioning its words", []Action{{Do: "select", Text: "Seats", Value: "10"}}, "seats=10")
	run("label with a hidden copy of its text", []Action{{Do: "click", Text: "Dismiss"}}, "dismissed")
	shot = run("rejected text is noted", []Action{{Do: "type", Selector: "#num", Value: "abc"}}, "")
	if !hasWarning(shot, `the field shows ""`) {
		t.Errorf("number field: %q", shot.Page.Warnings)
	}
	run("wait for text", []Action{{Do: "click", Text: "Open settings"}, {Do: "wait", Text: "Settings"}}, "")
}

func TestBrowserActionFailures(t *testing.T) {
	cam := camera(t)
	srv := appSite()
	defer srv.Close()
	fail := func(name string, actions []Action, want string) {
		t.Helper()
		o := opts("viewport")
		o.Actions, o.Timeout = actions, 15*time.Second
		_, err := cam.Capture(context.Background(), srv.URL, o)
		var step *StepError
		if !errors.As(err, &step) {
			t.Fatalf("%s: want a StepError, got %v", name, err)
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %q doesn't say %q", name, err, want)
		}
		if step.Shot == nil || len(step.Shot.Images) != 1 {
			t.Errorf("%s: no picture of where it stopped", name)
		}
	}
	fail("missing text", []Action{{Do: "click", Text: "No such button"}}, `step 1 (click text "No such button"): no visible element matches`)
	fail("covered", []Action{{Do: "click", Text: "Cover page"}, {Do: "click", Text: "Open settings"}}, "covered by <div#cover>")
	fail("not a field", []Action{{Do: "type", Text: "Dashboard", Value: "x"}}, "not a text field")
	fail("not a select", []Action{{Do: "select", Selector: "#email", Value: "x"}}, "not a <select>")
	fail("no option", []Action{{Do: "select", Selector: "#plan", Value: "Enterprise"}}, `no option "Enterprise"`)
	fail("bad selector", []Action{{Do: "click", Selector: "##"}}, "invalid selector")
	fail("read-only field", []Action{{Do: "type", Selector: "#ro", Value: "x"}}, "is read-only")
	fail("typing with nothing focused", []Action{{Do: "type", Value: "x"}}, "nothing that takes text has focus")
	fail("wait never", []Action{{Do: "wait", Text: "never shows"}}, "expected text never appeared")
	// The capture's own wait failing after good steps isn't a step's fault.
	o := opts("viewport")
	o.Actions, o.ExpectText, o.Timeout = []Action{{Do: "wait", MS: 1}}, "never on the page", 4*time.Second
	if _, err := cam.Capture(context.Background(), srv.URL, o); err == nil || !strings.HasPrefix(err.Error(), "after the steps: ") {
		t.Errorf("final wait: %v", err)
	}
	// A note from an earlier step survives a later failure.
	o = opts("viewport")
	o.Actions, o.Timeout = []Action{{Do: "click", Selector: "button"}, {Do: "click", Text: "No such button"}}, 15*time.Second
	_, err := cam.Capture(context.Background(), srv.URL, o)
	var step *StepError
	if !errors.As(err, &step) || step.Shot == nil || !hasWarning(step.Shot, "step 1: ") {
		t.Errorf("ambiguity note lost on failure: %v", err)
	}
}

func TestCheckActions(t *testing.T) {
	bad := []Action{
		{Do: "click"},
		{Do: "click", Selector: "a", Text: "b"},
		{Do: "jump"},
		{},
		{Do: "press"},
		{Do: "press", Value: "Hyper+x"},
		{Do: "press", Value: "NotAKey"},
		{Do: "wait"},
		{Do: "wait", MS: 5, Text: "x"},
		{Do: "wait", MS: 70_000},
		{Do: "scroll"},
		{Do: "select", Selector: "x"},
		{Do: "click", Text: "   "},
	}
	for _, a := range bad {
		if err := CheckActions([]Action{a}); err == nil {
			t.Errorf("%+v: want an error", a)
		}
	}
	good := []Action{
		{Do: "click", Text: "Save"}, {Do: "type", Value: "x"}, {Do: "type", Selector: "#a", Value: ""},
		{Do: "press", Value: "Enter"}, {Do: "press", Value: "Shift+Tab"}, {Do: "press", Value: "Control++"},
		{Do: "press", Value: "a"}, {Do: "press", Value: "PageDown"}, {Do: "scroll", Y: -200},
		{Do: "wait", MS: 100}, {Do: "select", Text: "Plan", Value: "Pro"},
	}
	if err := CheckActions(good); err != nil {
		t.Error(err)
	}
	if err := CheckActions(make([]Action, MaxActions+1)); err == nil {
		t.Error("want an error past MaxActions")
	}
	if r, m, _ := parseKey("Control++"); r != '+' || m == 0 {
		t.Errorf("Control++: %q %v", r, m)
	}
}

func TestBrowserElementInClosedDetails(t *testing.T) {
	srv := appSite()
	defer srv.Close()
	o := opts("element")
	o.Selector = "#folded"
	if _, err := camera(t).Capture(context.Background(), srv.URL, o); err == nil || !strings.Contains(err.Error(), "hidden") {
		t.Fatalf("want a hidden-element error, got %v", err)
	}
}

func TestBrowserTabCarriesOn(t *testing.T) {
	cam := camera(t)
	srv := appSite()
	defer srv.Close()
	tab, err := cam.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer tab.Close()
	o := opts("viewport")
	if _, err := tab.Capture(context.Background(), "", o); err == nil {
		t.Fatal("a fresh tab with no URL should fail")
	}
	if _, err := tab.Capture(context.Background(), srv.URL, o); err != nil {
		t.Fatal(err)
	}
	o.Actions = []Action{{Do: "click", Text: "Open settings"}}
	if _, err := tab.Capture(context.Background(), "", o); err != nil {
		t.Fatal(err)
	}
	// The modal is still open on the next call, with no actions.
	o.Actions, o.ExpectText = nil, "modal loaded"
	if _, err := tab.Capture(context.Background(), "", o); err != nil {
		t.Fatal(err)
	}
	// What one shot hides or masks is back for the next.
	o.ExpectText, o.Mask, o.Hide = "", []string{"h1"}, []string{"nav"}
	if _, err := tab.Capture(context.Background(), "", o); err != nil {
		t.Fatal(err)
	}
	o.ExpectText, o.Mask, o.Hide = "Open next", nil, nil
	if _, err := tab.Capture(context.Background(), "", o); err != nil {
		t.Fatalf("hide carried over: %v", err)
	}
}

func TestBrowserTabHeadersDontCarryOver(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<h1>auth=" + r.Header.Get("Authorization") + ";</h1>"))
	}))
	defer srv.Close()
	tab, err := camera(t).Open()
	if err != nil {
		t.Fatal(err)
	}
	defer tab.Close()
	o := opts("viewport")
	o.Headers, o.ExpectText = map[string]string{"Authorization": "Bearer s3cret"}, "auth=Bearer s3cret;"
	if _, err := tab.Capture(context.Background(), srv.URL, o); err != nil {
		t.Fatal(err)
	}
	o.Headers, o.ExpectText = nil, "auth=;"
	if _, err := tab.Capture(context.Background(), srv.URL, o); err != nil {
		t.Fatalf("header carried over to the next call: %v", err)
	}
}

func hasWarning(c *Capture, s string) bool {
	for _, w := range c.Page.Warnings {
		if strings.Contains(w, s) {
			return true
		}
	}
	return false
}
