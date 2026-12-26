package main

import (
	"fmt"
	"strings"
	"time"
)

// parseTarget は時刻文字列を now 以降の時刻に変換する。
// 時刻のみの指定で既に過ぎている場合は翌日とみなす。
// 秒には小数 (例: 12:00:00.250) も指定できる。
func parseTarget(s string, now time.Time) (time.Time, error) {
	s = strings.TrimSpace(s)
	loc := now.Location()

	for _, layout := range []string{"15:04:05", "15:04"} {
		t, err := time.ParseInLocation(layout, s, loc)
		if err != nil {
			continue
		}
		at := func(day int) time.Time {
			return time.Date(now.Year(), now.Month(), day,
				t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
		}
		target := at(now.Day())
		if !target.After(now) {
			target = at(now.Day() + 1)
		}
		return target, nil
	}

	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04"} {
		t, err := time.ParseInLocation(layout, s, loc)
		if err != nil {
			continue
		}
		if !t.After(now) {
			return time.Time{}, fmt.Errorf("指定日時は既に過ぎています: %s", s)
		}
		return t, nil
	}
	return time.Time{}, fmt.Errorf("時刻の形式が不正です: %q (例: 9:30, 12:00:00, \"2026-01-31 12:00:00\")", s)
}

// parsePos は "x,y" 形式の座標を解釈する。
func parsePos(s string) (point, error) {
	var p point
	var rest string
	n, _ := fmt.Sscanf(s, "%d,%d%s", &p.x, &p.y, &rest)
	if n != 2 {
		return p, fmt.Errorf("座標の形式が不正です: %q (例: 800,600)", s)
	}
	return p, nil
}

type point struct{ x, y int32 }
