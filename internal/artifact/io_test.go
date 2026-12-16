package artifact

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/satyaorz/flashsale/internal/experiment"
)

func TestNoPartialReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dir", "raw.json")
	if err := Save(path, &experiment.Run{ID: "partial"}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeError := errors.New("interrupted")
	if err := WriteFile(path, func(w io.Writer) error {
		_, _ = io.WriteString(w, "x")
		return writeError
	}); !errors.Is(err, writeError) {
		t.Fatal(err)
	}
	if after, err := os.ReadFile(path); err != nil || string(after) != string(before) {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("accepted incomplete evidence")
	}
}

func TestRejectInvalidArtifacts(t *testing.T) {
	for _, suffix := range []string{".json", ".json.gz"} {
		path := filepath.Join(t.TempDir(), "run"+suffix)
		if err := Save(path, &experiment.Run{}); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("empty run accepted")
		}
		if err := os.WriteFile(path, []byte("{}{}"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Fatal("invalid run accepted")
		}
	}
}
