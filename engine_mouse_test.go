package main

import (
	"ibus-bamboo/config"
	"sync/atomic"
	"testing"
	"time"
)

// fakeClicks replaces the mouse click counter for a test.
func fakeClicks(t *testing.T) *uint32 {
	t.Helper()
	var n uint32
	old := mouseClicks
	mouseClicks = func() uint32 { return atomic.LoadUint32(&n) }
	t.Cleanup(func() { mouseClicks = old })
	return &n
}

// WPS Office tells the engine nothing when the user clicks elsewhere: no
// reset, no surrounding text. "tieng", a click, then "s" rewrote the old
// word at the clicked spot ("éng"). The key after a click must start a new
// word.
func TestKeyAfterAMouseClickStartsANewWord(t *testing.T) {
	clicks := fakeClicks(t)
	s := newSurroundingScript(t, config.BackspaceForwardingIM)
	s.keys(10, "tieng")
	atomic.AddUint32(clicks, 1)
	s.key(20, 's')
	s.wantBuffer("s")
}

func TestKeysWithoutAClickKeepTheWord(t *testing.T) {
	fakeClicks(t)
	s := newSurroundingScript(t, config.BackspaceForwardingIM)
	s.keys(10, "tieeng")
	s.key(20, 's')
	s.wantBuffer("tiếng")
}

// When the application reports its text, the word before the clicked spot
// is picked up again, as after an arrow key.
func TestClickRebuildsTheWordFromTheReportedText(t *testing.T) {
	clicks := fakeClicks(t)
	s := newSurroundingScript(t, config.BackspaceForwardingIM)
	s.keys(10, "xin chao")
	atomic.AddUint32(clicks, 1)
	s.report(20, "xin chao", 3) // clicked right after "xin"
	s.key(21, 'f')
	s.wantBuffer("xìn")
}

// Clicks made before the engine existed do not count.
func TestClicksBeforeTheEngineStartedAreIgnored(t *testing.T) {
	clicks := fakeClicks(t)
	atomic.AddUint32(clicks, 5)
	s := newSurroundingScript(t, config.BackspaceForwardingIM)
	s.keys(10, "tieeng")
	s.key(20, 's')
	s.wantBuffer("tiếng")
}

// A click the application reported with a Reset keeps the existing
// handling: a browser that keeps the cursor after the word and sends no new
// report still lets the word take its tone.
func TestClickReportedWithAResetKeepsTheWord(t *testing.T) {
	clicks := fakeClicks(t)
	s := newSurroundingScript(t, config.BackspaceForwardingIM)
	s.keys(10, "tieeng")
	s.report(16, "xin tiêng", 9)
	atomic.AddUint32(clicks, 1)
	atomic.StoreInt64(&s.e.lastKeyActivity, time.Now().Add(-10*resetQuietPeriod).UnixNano()) // a pause in typing
	s.e.reset(20)
	s.key(21, 's')
	s.wantBuffer("tiếng")
}

// WPS Office shows no pre-edit text and ignores forwarded keys, so every
// mode types there as the XTestFakeKeyEvent mode does.
func TestModesTypeThroughXTestInWPS(t *testing.T) {
	old := hasX11Display
	t.Cleanup(func() { hasX11Display = old })
	cases := []struct {
		class string
		x11   bool
		want  int
	}{
		{"wps:wps", true, config.XTestFakeKeyEventIM},
		{"et:et", true, config.XTestFakeKeyEventIM},
		{"wpp:wpp", true, config.XTestFakeKeyEventIM},
		{"wps:wps", false, config.PreeditIM}, // XTest needs an X display
		{"gedit:Gedit", true, config.PreeditIM},
		{"", true, config.PreeditIM},
	}
	for _, tc := range cases {
		hasX11Display = tc.x11
		e := newTestEngine(config.PreeditIM)
		e.wmClasses = tc.class
		if got := e.effectiveInputMode(); got != tc.want {
			t.Errorf("%q x11=%v: mode %d, want %d", tc.class, tc.x11, got, tc.want)
		}
		if got := e.inBackspaceWhiteList(); got != (tc.want != config.PreeditIM) {
			t.Errorf("%q x11=%v: backspace mode = %v", tc.class, tc.x11, got)
		}
	}
	hasX11Display = true
	for _, im := range []int{config.SurroundingTextIM, config.BackspaceForwardingIM, config.ShiftLeftForwardingIM, config.ForwardAsCommitIM} {
		e := newTestEngine(im)
		e.wmClasses = "wps:wps"
		if got := e.effectiveInputMode(); got != config.XTestFakeKeyEventIM {
			t.Errorf("mode %d in WPS became %d", im, got)
		}
	}
	// Excluding WPS still turns Vietnamese off there.
	e := newTestEngine(config.UsIM)
	e.wmClasses = "wps:wps"
	if got := e.effectiveInputMode(); got != config.UsIM {
		t.Errorf("excluded WPS became %d", got)
	}
}
