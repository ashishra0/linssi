package linssi

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// Action is one step run on the page before the shot: a click, typing, a key
// press and so on. Each step waits for the page to settle before the next.
type Action struct {
	Do       string `json:"do" jsonschema:"click, type, press, hover, scroll, select or wait"`
	Selector string `json:"selector,omitempty" jsonschema:"target the first visible element matching this CSS selector"`
	Text     string `json:"text,omitempty" jsonschema:"target the element whose visible text, label, placeholder or aria-label matches (exact match preferred, case-insensitive); for wait, the text to wait for"`
	Value    string `json:"value,omitempty" jsonschema:"type: the text to enter (replaces the field's text); press: a key such as Enter, Escape, ArrowDown or Control+A; select: the option's label or value"`
	MS       int    `json:"ms,omitempty" jsonschema:"wait: milliseconds to pause"`
	Y        int    `json:"y,omitempty" jsonschema:"scroll: CSS pixels to scroll down (negative scrolls up) when no target is given"`
}

// MaxActions caps the steps one capture runs.
const MaxActions = 50

// locateWait is how long a step waits for its target to show up and be
// clickable. The page has already settled, so this only covers stragglers.
// ponytail: fixed 5s, add a per-step timeout if real apps need longer
// (a wait step already covers slower content).
const locateWait = 5 * time.Second

func (a Action) String() string {
	var b strings.Builder
	b.WriteString(a.Do)
	switch {
	case a.Selector != "":
		fmt.Fprintf(&b, " %s", a.Selector)
	case a.Text != "":
		fmt.Fprintf(&b, " text %q", a.Text)
	}
	switch {
	case a.Value != "" && a.Do == "type":
		fmt.Fprintf(&b, " %q", a.Value)
	case a.Value != "":
		fmt.Fprintf(&b, " %s", a.Value)
	case a.MS != 0:
		fmt.Fprintf(&b, " %dms", a.MS)
	case a.Y != 0:
		fmt.Fprintf(&b, " %dpx", a.Y)
	}
	return b.String()
}

// CheckActions rejects malformed steps before a browser is involved.
func CheckActions(actions []Action) error {
	if len(actions) > MaxActions {
		return fmt.Errorf("too many actions: %d (at most %d)", len(actions), MaxActions)
	}
	for i, a := range actions {
		if err := a.check(); err != nil {
			return fmt.Errorf("action %d (%s): %w", i+1, a.Do, err)
		}
	}
	return nil
}

func (a Action) check() error {
	sel, text := strings.TrimSpace(a.Selector), strings.TrimSpace(a.Text)
	target := sel != "" || text != ""
	switch {
	case a.Selector != "" && sel == "", a.Text != "" && text == "":
		return errors.New("selector and text must not be blank")
	case sel != "" && text != "":
		return errors.New("give selector or text, not both")
	case a.MS < 0 || a.MS > 60_000:
		return errors.New("ms must be between 0 and 60000")
	}
	switch a.Do {
	case "click", "hover":
		if !target {
			return errors.New("needs a selector or text")
		}
	case "type":
		// No target types into whatever has focus, like a person would.
	case "press":
		if _, _, err := parseKey(a.Value); err != nil {
			return err
		}
	case "select":
		if !target || a.Value == "" {
			return errors.New("needs a selector or text, and the option as value")
		}
	case "scroll":
		if target == (a.Y != 0) {
			return errors.New("needs a selector or text to scroll to, or y pixels to scroll by (not both)")
		}
	case "wait":
		n := 0
		for _, set := range []bool{sel != "", text != "", a.MS > 0} {
			if set {
				n++
			}
		}
		if n != 1 {
			return errors.New("needs exactly one of selector, text or ms")
		}
	case "":
		return errors.New("missing do: use click, type, press, hover, scroll, select or wait")
	default:
		return fmt.Errorf("unknown do %q: use click, type, press, hover, scroll, select or wait", a.Do)
	}
	return nil
}

// spot is where locateJS found a step's element, in viewport CSS px.
type spot struct {
	X, Y    float64
	Matches int    `json:"matches"`
	Tag     string `json:"tag"`
	Partial bool   `json:"partial"`
}

// act runs one step and reports a note for the warnings, if any. It returns
// after the step's input is delivered; the caller settles the page.
func act(ctx context.Context, a Action) (string, error) {
	switch a.Do {
	case "wait":
		return "", wait(ctx, a)
	case "press":
		if a.Selector != "" || a.Text != "" {
			if _, err := locate(ctx, a, "focus"); err != nil {
				return "", err
			}
		}
		return "", press(ctx, a.Value)
	case "type":
		if a.Selector == "" && a.Text == "" {
			// Type where the focus is, but only if something there takes text.
			if _, err := eval[any](ctx, focusedFieldJS); err != nil {
				return "", err
			}
			if _, err := chromedp.Call(ctx, input.InsertText, input.InsertTextParams{Text: a.Value}); err != nil {
				return "", err
			}
			return typedNote(ctx, a.Value, false)
		}
	}
	purpose := map[string]string{"click": "click", "hover": "click", "type": "field", "select": "select", "scroll": "scroll"}[a.Do]
	if a.Do == "scroll" && a.Selector == "" && a.Text == "" {
		_, err := eval[any](ctx, scrollByJS(a.Y))
		return "", err
	}
	t, err := locate(ctx, a, purpose)
	if err != nil {
		return "", err
	}
	note := ""
	if t.Matches > 1 {
		what := a.Selector
		if what == "" {
			what = fmt.Sprintf("text %q", a.Text)
		}
		note = fmt.Sprintf("%d visible elements match %s; used the first (<%s>)", t.Matches, what, t.Tag)
	} else if t.Partial && a.Text != "" {
		note = fmt.Sprintf("nothing shows exactly %q; used <%s>, which contains it", a.Text, t.Tag)
	}
	switch a.Do {
	case "click":
		if _, err = chromedp.Run(ctx, chromedp.MouseEvent(chromedp.MouseMoved, t.X, t.Y)); err == nil {
			_, err = chromedp.Run(ctx, chromedp.MouseClickXY(t.X, t.Y))
		}
	case "hover":
		_, err = chromedp.Run(ctx, chromedp.MouseEvent(chromedp.MouseMoved, t.X, t.Y))
	case "select":
		_, err = eval[any](ctx, selectJS(a.Value))
	case "type":
		var native bool
		if native, err = eval[bool](ctx, fillJS(a.Value)); err == nil && !native {
			if a.Value == "" {
				_, err = chromedp.Run(ctx, chromedp.KeyEvent(kb.Delete))
			} else {
				_, err = chromedp.Call(ctx, input.InsertText, input.InsertTextParams{Text: a.Value})
			}
		}
		if err == nil {
			var typed string
			if typed, err = typedNote(ctx, a.Value, true); typed != "" {
				note = strings.TrimPrefix(note+"; "+typed, "; ")
			}
		}
	}
	return note, err
}

// focusedFieldJS fails unless the focused element takes typed text.
const focusedFieldJS = `(() => {
  let el = document.activeElement;
  while (el?.shadowRoot?.activeElement) el = el.shadowRoot.activeElement;
  if (!el || el === document.body || !(el.isContentEditable || el.matches('input, textarea'))) {
    throw new Error('nothing that takes text has focus; give a selector or text to type into, or click the field first');
  }
  if (el.readOnly || el.disabled) throw new Error('the focused field is read-only or disabled');
  window.__linssiTarget = el;
})()`

// typedNote checks that the field shows what was typed. Masks and
// maxlength change text legitimately, so a difference is a note, not an
// error. whole means the typing replaced the field's text.
func typedNote(ctx context.Context, value string, whole bool) (string, error) {
	shown, err := eval[string](ctx, `(() => { const el = window.__linssiTarget; return el ? (el.isContentEditable ? el.innerText : el.value) ?? '' : ''; })()`)
	if err != nil {
		if isNavErr(err) {
			return "", nil
		}
		return "", err
	}
	norm := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	if (whole && norm(shown) == norm(value)) || (!whole && strings.Contains(norm(shown), norm(value))) {
		return "", nil
	}
	if len(shown) > 80 {
		shown = shown[:80] + "…"
	}
	return fmt.Sprintf("typed %q, but the field shows %q (it rejected or reformatted the text)", truncate(value, 80), shown), nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

// scrollByJS scrolls what a person's mouse wheel would at the middle of the
// screen: the nearest scrollable panel there (app shells scroll inside one),
// else the page.
func scrollByJS(y int) string {
	return fmt.Sprintf(`(async () => {`+waitsJS+`
  const dy = %d;
  const scrolls = el => el.scrollHeight > el.clientHeight + 1 && /auto|scroll|overlay/.test(getComputedStyle(el).overflowY);
  let el = document.elementFromPoint(innerWidth / 2, innerHeight / 2);
  while (el && el !== document.body && el !== document.documentElement && !scrolls(el)) el = el.parentElement;
  if (!el || el === document.body || el === document.documentElement) el = document.scrollingElement ?? document.documentElement;
  el.scrollBy({ top: dy, behavior: 'instant' });
  await frames();
})()`, y)
}

func wait(ctx context.Context, a Action) error {
	switch {
	case a.MS > 0:
		select {
		case <-time.After(time.Duration(a.MS) * time.Millisecond):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	case a.Text != "":
		_, err := eval[any](ctx, expectTextJS(a.Text, budgetMS(ctx)))
		return err
	default:
		_, err := eval[any](ctx, waitForJS(a.Selector, budgetMS(ctx), false))
		return err
	}
}

// budgetMS is what's left of ctx's deadline, less half a second so a wait
// fails with its own message instead of a timeout.
func budgetMS(ctx context.Context) int64 {
	d, ok := ctx.Deadline()
	if !ok {
		return 30_000
	}
	return max(time.Until(d).Milliseconds()-500, 0)
}

func locate(ctx context.Context, a Action, purpose string) (spot, error) {
	ms := min(locateWait.Milliseconds(), budgetMS(ctx))
	return eval[spot](ctx, locateJS(a.Selector, a.Text, purpose, ms))
}

// keyNames maps lower-cased key names such as "enter" and "arrowdown" to the
// rune chromedp's kb package encodes them from.
var keyNames = func() map[string]rune {
	m := map[string]rune{"space": ' ', "esc": '\u001b', "return": '\r'}
	for r, k := range kb.Keys {
		if utf8.RuneCountInString(k.Key) > 1 {
			if _, ok := m[strings.ToLower(k.Key)]; !ok || r < m[strings.ToLower(k.Key)] {
				m[strings.ToLower(k.Key)] = r
			}
		}
	}
	return m
}()

// parseKey reads "Enter", "a", "Shift+Tab" or "Control+Shift+K".
func parseKey(s string) (rune, kb.Modifier, error) {
	if s == "" {
		return 0, 0, errors.New("needs a key as value, such as Enter, Escape, Tab, ArrowDown or Control+A")
	}
	parts := strings.Split(s, "+")
	if strings.HasSuffix(s, "++") || s == "+" { // the plus key itself
		parts = append(parts[:len(parts)-2], "+")
	}
	var mods kb.Modifier
	for _, m := range parts[:len(parts)-1] {
		switch strings.ToLower(m) {
		case "control", "ctrl":
			mods |= kb.ModifierCtrl
		case "shift":
			mods |= kb.ModifierShift
		case "alt", "option":
			mods |= kb.ModifierAlt
		case "meta", "cmd", "command":
			mods |= kb.ModifierMeta
		default:
			return 0, 0, fmt.Errorf("unknown modifier %q in %q: use Control, Shift, Alt or Meta", m, s)
		}
	}
	key := parts[len(parts)-1]
	if utf8.RuneCountInString(key) == 1 {
		r, _ := utf8.DecodeRuneInString(key)
		return r, mods, nil
	}
	if r, ok := keyNames[strings.ToLower(key)]; ok {
		return r, mods, nil
	}
	return 0, 0, fmt.Errorf("unknown key %q: use a single character or a name such as Enter, Tab, Escape, Backspace, ArrowDown, PageDown or F5", key)
}

func press(ctx context.Context, key string) error {
	r, mods, err := parseKey(key)
	if err != nil {
		return err
	}
	_, err = chromedp.Run(ctx, chromedp.KeyEvent(string(r), chromedp.KeyModifiers(mods)))
	return err
}

// locateJS finds a step's element, waiting up to ms for one that is visible,
// enabled and not covered, scrolls it to the screen's middle and returns
// where to click. It keeps the element in window.__linssiTarget for the
// steps that edit it. purpose is click, field, select, focus or scroll.
func locateJS(selector, text, purpose string, ms int64) string {
	return fmt.Sprintf(`(async () => {`+waitsJS+`
  const selector = %s, text = %s, purpose = %s, deadline = Date.now() + %d;
  const norm = s => (s ?? '').replace(/\s+/g, ' ').trim().toLowerCase();
  const want = norm(text);
  const all = (root = document, out = []) => {
    for (const el of root.querySelectorAll('*')) { out.push(el); if (el.shadowRoot) all(el.shadowRoot, out); }
    return out;
  };
  const visible = el => {
    const r = el.getBoundingClientRect();
    return r.width > 0 && r.height > 0 &&
      (!el.checkVisibility || el.checkVisibility({ opacityProperty: true, visibilityProperty: true }));
  };
  const clickable = 'a[href], button, input, textarea, select, label, summary, option, [contenteditable=""], [contenteditable=true], ' +
    '[role=button], [role=link], [role=tab], [role=menuitem], [role=option], [role=checkbox], [role=radio], [role=switch], [role=combobox], [role=textbox], [onclick], [tabindex]';
  const isField = el => el.matches('textarea, select, [contenteditable=""], [contenteditable=true], [role=textbox]') ||
    (el.matches('input') && !/^(button|submit|reset|checkbox|radio|file|image|hidden)$/i.test(el.type));
  // The control a matched element stands for: a label's input, a field inside a wrapper.
  const resolve = el => {
    if (purpose === 'field' || purpose === 'select' || purpose === 'focus') {
      if (el.matches('label') && el.control) return el.control;
      const by = el.id && document.querySelector('[aria-labelledby~="' + CSS.escape(el.id) + '"]');
      if (by) return by;
      if (purpose === 'focus' || (purpose === 'select' ? el.matches('select') : isField(el))) return el;
      const inner = [...el.querySelectorAll(purpose === 'select' ? 'select' : 'input, textarea, [contenteditable=""], [contenteditable=true], [role=textbox]')].filter(e => isField(e) || e.matches('select'));
      return inner.length === 1 ? inner[0] : el;
    }
    if (purpose === 'click') return el.closest(clickable) ?? el;
    return el;
  };
  const names = el => {
    const n = [el.getAttribute('aria-label'), el.getAttribute('placeholder'), el.getAttribute('title'), el.getAttribute('alt')];
    if (el.matches('input[type=button], input[type=submit], input[type=reset]')) n.push(el.value);
    // A label's own words, without the text of the control inside it (a select's options).
    if (el.matches('label') && el.control && el.contains(el.control)) n.push(el.textContent.replace(el.control.textContent, ''));
    return n.filter(Boolean).map(norm);
  };
  let partialOnly = false;
  const byText = () => {
    // Innermost first, then visible: a hidden button must not make its
    // visible container (or <body>) the match.
    const exact = [], partial = [];
    for (const el of all()) {
      if (el.matches('script, style, noscript, template, head, head *')) continue;
      const own = names(el);
      if (own.includes(want)) { exact.push(el); continue; }
      const content = norm(el.textContent);
      if (!own.some(s => s.includes(want)) && !content.includes(want)) continue;
      if (content === want || norm(el.innerText) === want) exact.push(el);
      else partial.push(el);
    }
    const innermost = list => list.filter(el => !list.some(o => o !== el && el.contains(o)));
    // An exact match by label (aria-label) can contain a hidden copy of its
    // text; visible first, so the hidden copy can't hide the button.
    let pick = innermost(exact.filter(visible));
    partialOnly = !pick.length;
    if (partialOnly) pick = innermost([...exact, ...partial]).filter(visible).filter(el => norm(el.innerText).includes(want) || names(el).some(s => s.includes(want)));
    // Prefer what a person would act on: controls before plain text.
    return [...pick.filter(el => el.matches(clickable)), ...pick.filter(el => !el.matches(clickable))];
  };
  const bySelector = () => {
    try { document.querySelector(selector); } catch { throw new Error('invalid selector: ' + selector); }
    return all().filter(el => el.matches(selector) && visible(el));
  };
  const describe = el => {
    let s = el.tagName.toLowerCase();
    if (el.id) s += '#' + el.id;
    else if (typeof el.className === 'string' && el.className.trim()) s += '.' + el.className.trim().split(/\s+/).slice(0, 2).join('.');
    return s;
  };
  const what = selector ? 'selector ' + selector : 'text ' + JSON.stringify(text);
  // Does the click at (x, y) land on el? Walk the composed tree, so shadow DOM counts.
  const hits = (el, x, y) => {
    let hit = document.elementFromPoint(x, y);
    while (hit?.shadowRoot) { const h = hit.shadowRoot.elementFromPoint(x, y); if (!h || h === hit) break; hit = h; }
    for (let n = hit; n; n = n.parentNode ?? n.host) if (n === el) return true;
    return !!(hit && hit.matches('label') && hit.control === el);
  };
  let why = 'no visible element matches ' + what;
  for (;;) {
    let found = (selector ? bySelector() : byText()).map(resolve).filter((el, i, a) => a.indexOf(el) === i);
    // Typing or choosing wants a field: a match that is one beats a button that merely mentions the words.
    const fits = el => purpose === 'select' ? el.matches('select') : purpose === 'field' ? isField(el) : true;
    found = [...found.filter(fits), ...found.filter(el => !fits(el))];
    const el = found[0];
    if (el) {
      if (purpose === 'field' && !isField(el)) {
        throw new Error(what + ' is a <' + describe(el) + '>, not a text field; target the input itself');
      }
      if (purpose === 'select' && !el.matches('select')) {
        throw new Error(what + ' is a <' + describe(el) + '>, not a <select>; for a custom dropdown, click it and then click the option');
      }
      if (el.disabled || el.closest('fieldset[disabled]') || el.getAttribute('aria-disabled') === 'true') {
        why = what + ' is disabled';
      } else if (purpose === 'field' && (el.readOnly || el.getAttribute('aria-readonly') === 'true')) {
        why = what + ' is read-only';
      } else {
        try { el.scrollIntoView({ block: 'center', inline: 'center' }); } catch {}
        await frames();
        const r = el.getBoundingClientRect();
        // The middle of the part on screen.
        const x = (Math.max(r.left, 0) + Math.min(r.right, innerWidth)) / 2;
        const y = (Math.max(r.top, 0) + Math.min(r.bottom, innerHeight)) / 2;
        if (r.width === 0 || r.height === 0) why = what + ' has no size';
        else if (purpose !== 'click' || hits(el, x, y)) {
          window.__linssiTarget = el;
          if (purpose === 'focus' || purpose === 'field') el.focus();
          if (el.tagName === 'A' && el.target && el.target !== '_self') el.target = '_self'; // keep the click in this tab
          for (const t of [el.closest('a[target]'), el.form?.target ? el.form : null]) if (t && t.target !== '_self') t.target = '_self';
          return { X: x, Y: y, matches: found.length, tag: describe(el), partial: partialOnly };
        } else {
          let hit = document.elementFromPoint(x, y);
          why = what + ' is covered by <' + (hit ? describe(hit) : 'nothing') + '>';
        }
      }
    }
    if (Date.now() > deadline) {
      if (!found.length && document.querySelector('iframe')) why += '; if it is inside an iframe, steps can\'t reach it: capture the frame\'s own URL';
      throw new Error(why);
    }
    await sleep(100);
  }
})()`, quote(selector), quote(text), quote(purpose), ms)
}

// fillJS prepares window.__linssiTarget for typing: it selects the current
// text so the typed text replaces it. Inputs a keyboard can't fill (date,
// color, range) get the value set directly; it reports true for those.
func fillJS(value string) string {
	return fmt.Sprintf(`(() => {
  const el = window.__linssiTarget, value = %s;
  if (!el) throw new Error('the field is gone');
  el.focus();
  if (el.matches('input') && /^(date|time|datetime-local|month|week|color|range)$/i.test(el.type)) {
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(el, value);
    el.dispatchEvent(new Event('input', { bubbles: true }));
    el.dispatchEvent(new Event('change', { bubbles: true }));
    if (value && el.value === '') throw new Error('the ' + el.type + ' field rejected ' + JSON.stringify(value));
    return true;
  }
  if (el.matches('input, textarea')) el.select();
  else {
    const range = document.createRange();
    range.selectNodeContents(el);
    const s = getSelection(); s.removeAllRanges(); s.addRange(range);
  }
  return false;
})()`, quote(value))
}

// selectJS picks the option of window.__linssiTarget whose label or value
// matches, the way a person choosing from the list would.
func selectJS(value string) string {
	return fmt.Sprintf(`(() => {
  const el = window.__linssiTarget, want = %s;
  const norm = s => (s ?? '').replace(/\s+/g, ' ').trim().toLowerCase();
  const opts = [...el.options];
  const opt = opts.find(o => o.value === want) ?? opts.find(o => norm(o.label) === norm(want)) ?? opts.find(o => norm(o.label).includes(norm(want)));
  if (!opt) throw new Error('no option ' + JSON.stringify(want) + '; options are ' + opts.map(o => JSON.stringify(o.label)).slice(0, 10).join(', '));
  if (opt.disabled) throw new Error('option ' + JSON.stringify(opt.label) + ' is disabled');
  el.focus();
  Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value').set.call(el, opt.value);
  el.dispatchEvent(new Event('input', { bubbles: true }));
  el.dispatchEvent(new Event('change', { bubbles: true }));
})()`, quote(value))
}

// ParseTarget reads a CLI target: "text=Sign up" targets by visible text,
// anything else is a CSS selector, as in Playwright.
func ParseTarget(s string) (selector, text string) {
	if t, ok := strings.CutPrefix(s, "text="); ok {
		return "", strings.Trim(t, `"'`)
	}
	return s, ""
}

// ParseScroll reads a CLI scroll: a number of pixels, or a target.
func ParseScroll(s string) Action {
	if y, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
		return Action{Do: "scroll", Y: y}
	}
	sel, text := ParseTarget(s)
	return Action{Do: "scroll", Selector: sel, Text: text}
}
