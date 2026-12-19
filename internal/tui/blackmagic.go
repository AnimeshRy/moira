package tui

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strings"

	"github.com/AnimeshRy/moira/internal/idevice"
)

const (
	blackmagicApp = "com.blackmagic-design.DaVinciCamera"
	blackmagicDir = "/Documents/Media"
)

// ExportBlackmagic copies the Blackmagic Camera app's recordings into
// <out>/Blackmagic, after listing them and asking for a literal y.
func ExportBlackmagic(ctx context.Context, udid, out string, in io.Reader, w io.Writer) error {
	files, err := idevice.AppFiles(ctx, udid, blackmagicApp, blackmagicDir)
	if err != nil {
		return fmt.Errorf("read Blackmagic Camera storage: %w", err)
	}
	var items []exportItem
	var total int64
	for _, f := range files {
		remote := idevice.AppPath(blackmagicApp, path.Join(blackmagicDir, f.Name))
		items = append(items, exportItem{Remote: remote, Name: f.Name, Bytes: f.Bytes, Local: true})
		total += f.Bytes
		fmt.Fprintf(w, "  %-32s %8.1f MB\n", f.Name, float64(f.Bytes)/1e6)
	}
	dir := filepath.Join(out, "Blackmagic")
	fmt.Fprintf(w, "\nCopy %d files (%.2f GB) to %s? Nothing on the iPhone is changed. [y/N] ", len(items), float64(total)/1e9, dir)
	answer, _ := bufio.NewReader(in).ReadString('\n')
	if strings.TrimSpace(answer) != "y" {
		fmt.Fprintln(w, "\nNothing copied.")
		return nil
	}

	ch := make(chan progressMsg)
	go export(ctx, udid, dir, items, ch)
	var last progressMsg
	for p := range ch {
		if !p.Finished {
			fmt.Fprintf(w, "\n[%d/%d] %s", p.Done+1, p.Total, p.Current)
		}
		last = p
	}
	failed := len(last.Errors)
	fmt.Fprintf(w, "\n\n%d copied, %d skipped (already there), %d failed\n", last.Done-last.Skipped-failed, last.Skipped, failed)
	for _, e := range last.Errors {
		fmt.Fprintln(w, "  "+e)
	}
	if failed > 0 {
		return fmt.Errorf("%d files failed", failed)
	}
	return nil
}
