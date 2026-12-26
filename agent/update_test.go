package agent

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/henrygd/beszel/internal/ghupdate"
)

func TestUpdateDisabledDoesNotTouchDataDir(t *testing.T) {
	if os.Getenv("TNYLAB_UPDATE_TEST_HELPER") == "1" {
		_ = Update(false)
		os.Exit(0)
	}

	dataDir := t.TempDir()
	marker := filepath.Join(dataDir, ".write-test")
	want := []byte("existing user data must remain intact")
	if err := os.WriteFile(marker, want, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BESZEL_AGENT_DATA_DIR", dataDir)
	t.Setenv("TNYLAB_UPDATE_TEST_HELPER", "1")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, "-test.run=^TestUpdateDisabledDoesNotTouchDataDir$")
	output, err := cmd.CombinedOutput()
	var exitError *exec.ExitError
	if !errors.As(err, &exitError) || exitError.ExitCode() == 0 {
		t.Fatalf("disabled update should fail: err=%v output=%s", err, output)
	}
	if !bytes.Contains(output, []byte(ghupdate.ErrSelfUpdateDisabled.Error())) {
		t.Fatalf("unexpected refusal: %s", output)
	}
	got, err := os.ReadFile(marker)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("disabled update changed the data directory: content=%q err=%v", got, err)
	}
	entries, err := os.ReadDir(dataDir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("disabled update changed the data directory entries: count=%d err=%v", len(entries), err)
	}
}
