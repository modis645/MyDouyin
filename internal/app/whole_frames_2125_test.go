package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 防花屏整窗重绘 turned off is kept, as the line internal/wholeframes looks
// for before settings can be parsed (#2125).
func TestPartialFramesKept2125(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "settings.json")
	a := &app{settingsFile: file, partialFrames: true}
	if err := a.flushSettings(); err != nil {
		t.Fatal(err)
	}
	loaded := &app{}
	loaded.loadSettings(file)
	raw, _ := os.ReadFile(file)
	if !loaded.partialFrames || !loaded.current().equal(a.current()) || !strings.Contains(string(raw), "\n  \"partialFrames\": true") {
		t.Fatalf("not kept: %s", raw)
	}
}
