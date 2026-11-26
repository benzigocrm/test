// Package exchange is the file side of the service: it reads IN files and writes OUT files.
package exchange

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"bakery_bot/internal/config"
)

// The ERP uploads under a .part name and renames when done, so a match is a complete file.
var inFileName = regexp.MustCompile(`^IN_\d+_\d{8}\.xml$`)

type Exchange struct {
	folders config.Folders
}

func New(folders config.Folders) (*Exchange, error) {
	for _, dir := range []string{folders.Inbound, folders.Archive, folders.Quarantine, folders.Outbound} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("failed to create folder: %w", err)
		}
	}

	return &Exchange{folders: folders}, nil
}

// List returns the names of the IN files, sorted.
func (e *Exchange) List() ([]string, error) {
	entries, err := os.ReadDir(e.folders.Inbound)
	if err != nil {
		return nil, fmt.Errorf("failed to list inbound: %w", err)
	}

	var names []string
	for _, entry := range entries {
		if entry.Type().IsRegular() && inFileName.MatchString(entry.Name()) {
			names = append(names, entry.Name())
		}
	}

	return names, nil
}

func (e *Exchange) Read(name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(e.folders.Inbound, name))
}

// Archive moves a processed IN file out of inbound.
func (e *Exchange) Archive(name string) error {
	return e.move(name, e.folders.Archive)
}

// Quarantine moves an unreadable IN file aside for a person to look at.
func (e *Exchange) Quarantine(name string) error {
	return e.move(name, e.folders.Quarantine)
}

// WriteResult stores the OUT file of an IN file. The logistics company polls the
// folder, so the file only gets its final name once it is complete.
func (e *Exchange) WriteResult(inName string, body []byte) error {
	path := filepath.Join(e.folders.Outbound, "OUT_"+strings.TrimPrefix(inName, "IN_"))
	tmp := path + ".part"

	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return fmt.Errorf("failed to write result: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("failed to publish result: %w", err)
	}

	return nil
}

func (e *Exchange) move(name, dir string) error {
	if err := os.Rename(filepath.Join(e.folders.Inbound, name), filepath.Join(dir, name)); err != nil {
		return fmt.Errorf("failed to move %s: %w", name, err)
	}

	return nil
}
