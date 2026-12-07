package logging

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDailyFileAppendsAndChangesDate(t *testing.T) {
	dir := t.TempDir()
	day := time.Date(2026, 12, 7, 23, 59, 59, 0, time.Local)
	w := dailyFile{dir: dir, now: func() time.Time { return day }}
	for _, msg := range []string{"first\n", "second\n", "third\n"} {
		if _, err := w.Write([]byte(msg)); err != nil {
			t.Fatal(err)
		}
		if msg == "second\n" {
			day = day.Add(time.Second)
		}
	}
	for name, want := range map[string]string{"20261207.log": "first\nsecond\n", "20261208.log": "third\n"} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != want {
			t.Fatalf("%s = %q, %v", name, got, err)
		}
	}
}
