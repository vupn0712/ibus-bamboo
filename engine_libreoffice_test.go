package main

import (
	"sync/atomic"
	"testing"

	"ibus-bamboo/config"
)

func TestPreeditTypesThroughSurroundingTextInLibreOffice(t *testing.T) {
	cases := []struct {
		class    string
		reported bool
		want     int
	}{
		{"libreoffice:libreoffice-writer", true, config.SurroundingTextIM},
		{"libreoffice:libreoffice-calc", true, config.SurroundingTextIM},
		{"libreoffice-writer", true, config.SurroundingTextIM}, // GNOME Shell, Wayland
		{"soffice:Soffice", true, config.SurroundingTextIM},
		{"libreoffice:libreoffice-writer", false, config.BackspaceForwardingIM},
		{"gedit:Gedit", true, config.PreeditIM},
		{"", true, config.PreeditIM},
	}
	for _, tc := range cases {
		e := newTestEngine(config.PreeditIM)
		e.wmClasses = tc.class
		if tc.reported {
			atomic.StoreInt32(&e.surroundingReported, 1)
		}
		if got := e.effectiveInputMode(); got != tc.want {
			t.Errorf("%q reported=%v: mode %d, want %d", tc.class, tc.reported, got, tc.want)
		}
	}
}

func TestOtherModesAreKeptInLibreOffice(t *testing.T) {
	for _, im := range []int{config.SurroundingTextIM, config.ShiftLeftForwardingIM, config.XTestFakeKeyEventIM, config.UsIM} {
		e := newTestEngine(im)
		e.wmClasses = "libreoffice:libreoffice-writer"
		atomic.StoreInt32(&e.surroundingReported, 1)
		if got := e.effectiveInputMode(); got != im {
			t.Errorf("mode %d became %d", im, got)
		}
	}
}
