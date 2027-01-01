package update

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestUpdateRecovery(t *testing.T) {
	dir := t.TempDir()
	current, next := filepath.Join(dir, "current"), filepath.Join(dir, "next")
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(path, want string) {
		t.Helper()
		if got, err := os.ReadFile(path); err != nil || string(got) != want {
			t.Fatalf("%s = %q, want %q, err=%v", path, got, want, err)
		}
	}
	write(current, "old")
	if err := replaceExecutable(current, next); err == nil {
		t.Fatal("missing download accepted")
	}
	check(current, "old")
	write(next, "new")
	failed := errors.New("start failed")
	err := replaceAndRestart(current, next, func(path string) error {
		check(path, "new")
		return failed
	})
	if !errors.Is(err, failed) {
		t.Fatalf("start error = %v", err)
	}
	check(current, "old")
	if _, err := os.Stat(current + ".old"); !os.IsNotExist(err) {
		t.Fatalf("backup after rollback: %v", err)
	}
	write(current+".old", "saved")
	if err := replaceExecutable(current, next); err == nil {
		t.Fatal("retry overwrote backup")
	}
	check(current, "old")
	check(current+".old", "saved")
}
