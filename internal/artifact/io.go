// Package artifact persists benchmark evidence and renders verified reports.
package artifact

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/satyaorz/flashsale/internal/experiment"
)

// WriteFile publishes a complete file in one rename, even on repeat runs.
func WriteFile(path string, write func(io.Writer) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".flashsale-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	err = write(f)
	if err == nil {
		err = f.Chmod(0644)
	}
	if closeErr := f.Close(); closeErr != nil {
		err = errors.Join(err, closeErr)
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Save also accepts a partial run for postmortem inspection. Load always checks it.
func Save(path string, r *experiment.Run) error {
	return WriteFile(path, func(w io.Writer) error {
		if strings.HasSuffix(path, ".gz") {
			z := gzip.NewWriter(w)
			return errors.Join(json.NewEncoder(z).Encode(r), z.Close())
		}
		return json.NewEncoder(w).Encode(r)
	})
}

func Load(path string) (*experiment.Run, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var src io.Reader = f
	if strings.HasSuffix(path, ".gz") {
		z, err := gzip.NewReader(f)
		if err != nil {
			return nil, err
		}
		defer func() { _ = z.Close() }()
		src = z
	}
	dec := json.NewDecoder(src)
	dec.DisallowUnknownFields()
	var run experiment.Run
	if err := dec.Decode(&run); err != nil {
		return nil, fmt.Errorf("decode evidence: %w", err)
	}
	// Read through EOF to validate the gzip trailer and reject a second run.
	if err := dec.Decode(new(any)); err != io.EOF {
		return nil, errors.New("invalid or trailing evidence data")
	}
	if err := run.Check(); err != nil {
		return nil, err
	}
	return &run, nil
}
