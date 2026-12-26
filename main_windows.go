// click-scheduler は指定時刻にマウスの左クリックを 1 回行う。
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

// maxDelay を超えて遅れた場合 (スリープ復帰後など) は誤クリック防止のため中止する。
const maxDelay = 5 * time.Second

func main() {
	posFlag := flag.String("pos", "", "クリックする座標 x,y (省略時はその時点のカーソル位置)")
	dryRun := flag.Bool("dry-run", false, "待機のみ行い、クリックしない")
	flag.Usage = func() {
		fmt.Fprint(os.Stderr, `使い方: click-scheduler [オプション] [時刻]

時刻: 9:30 / 12:00:00 / 12:00:00.250 / "2026-01-31 12:00:00"
      時刻のみで既に過ぎている場合は翌日になります。
      省略すると対話形式で入力します。

オプション:
`)
		flag.PrintDefaults()
	}
	flag.Parse()

	interactive := flag.NArg() == 0
	stdin := bufio.NewReader(os.Stdin)
	err := run(strings.Join(flag.Args(), " "), *posFlag, *dryRun, interactive, stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
	}
	if interactive {
		// ダブルクリック起動時に結果を読めるようにする。
		fmt.Print("Enter キーで終了します。")
		stdin.ReadString('\n')
	}
	if err != nil {
		os.Exit(1)
	}
}

func run(timeStr, posStr string, dryRun, interactive bool, stdin *bufio.Reader) error {
	runtime.LockOSThread()
	enableDPIAwareness()

	if interactive {
		fmt.Print("クリックする時刻 (例: 12:00:00): ")
		line, err := stdin.ReadString('\n')
		if err != nil && line == "" {
			return errors.New("時刻が入力されませんでした")
		}
		timeStr = line
	}
	target, err := parseTarget(timeStr, time.Now())
	if err != nil {
		return err
	}

	var pos *point
	if posStr != "" {
		p, err := parsePos(posStr)
		if err != nil {
			return err
		}
		pos = &p
	}

	fmt.Println("予約時刻:", target.Format("2006-01-02 15:04:05.000"))
	if pos != nil {
		fmt.Printf("クリック位置: %d,%d\n", pos.x, pos.y)
	} else {
		fmt.Println("クリック位置: 予約時刻のカーソル位置")
	}
	fmt.Println("中止するには Ctrl+C を押してください。")

	keepAwake()
	wait(target)
	if late := remaining(target); late < -maxDelay {
		return fmt.Errorf("予約時刻を %v 過ぎたため中止しました", (-late).Round(time.Second))
	}

	if !dryRun {
		if pos != nil {
			if err := moveCursor(*pos); err != nil {
				return err
			}
		}
		if err := leftClick(); err != nil {
			return err
		}
	}
	done := time.Now()
	msg := "クリックしました"
	if dryRun {
		msg = "dry-run のためクリックは省略しました"
	}
	fmt.Printf("\n%s: %s\n", msg, done.Format("15:04:05.000"))
	return nil
}

// remaining は壁時計での残り時間を返す。
// Round(0) で単調時計を外し、待機中の時刻合わせやスリープにも追従させる。
func remaining(target time.Time) time.Duration {
	return target.Sub(time.Now().Round(0))
}

// wait は残り時間と現在のカーソル座標を表示しながら target まで待つ。
func wait(target time.Time) {
	const spin = 5 * time.Millisecond // 直前はビジーループで精度を確保する
	for {
		left := remaining(target)
		if left <= 0 {
			return
		}
		if left <= spin {
			continue
		}
		if left > 300*time.Millisecond {
			status := fmt.Sprintf("残り %v", left.Truncate(time.Second))
			if p, err := cursorPos(); err == nil {
				status += fmt.Sprintf("  カーソル: %d,%d", p.x, p.y)
			}
			fmt.Printf("\r%s          ", status)
		}
		time.Sleep(min(remaining(target)-spin, 200*time.Millisecond))
	}
}
