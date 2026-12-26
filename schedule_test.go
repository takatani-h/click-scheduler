package main

import (
	"testing"
	"time"
)

func TestParseTarget(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.Local)
	d := func(y, m, day, h, mi, s, ms int) time.Time {
		return time.Date(y, time.Month(m), day, h, mi, s, ms*1e6, time.Local)
	}
	ok := map[string]time.Time{
		"12:30":               d(2026, 12, 31, 12, 30, 0, 0),
		"12:00:01.250":        d(2026, 12, 31, 12, 0, 1, 250),
		"9:05":                d(2027, 1, 1, 9, 5, 0, 0),
		"12:00":               d(2027, 1, 1, 12, 0, 0, 0),
		"2027-02-03 04:05:06": d(2027, 2, 3, 4, 5, 6, 0),
	}
	for in, want := range ok {
		if got, err := parseTarget(in, now); err != nil || !got.Equal(want) {
			t.Errorf("%q: got %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{"", "25:00", "abc", "2026-12-31 11:59"} {
		if _, err := parseTarget(in, now); err == nil {
			t.Errorf("%q: エラーになるべき", in)
		}
	}
}

func TestParsePos(t *testing.T) {
	if p, err := parsePos("-100,200"); err != nil || p != (point{-100, 200}) {
		t.Errorf("got %v, %v", p, err)
	}
	for _, in := range []string{"", "1", "1,a", "1,2,3"} {
		if _, err := parsePos(in); err == nil {
			t.Errorf("%q: エラーになるべき", in)
		}
	}
}
