package migrator

import (
	"os"
	"sort"
	"strings"
	"time"

	"github.com/juju/errors"
)

const (
	timestampTemplate = "20060102150405"
	purposeUp         = ".up"
	purposeDown       = ".down"
)

// ErrDirNotExist is returned when the migrations directory does not exist.
var ErrDirNotExist = errors.New("dir not exist")

func ensureDir(dirPath string) error {
	exists, err := isDirExists(dirPath)
	if err != nil {
		return errors.Annotate(err, "failed to access migrations folder")
	}

	if !exists {
		return ErrDirNotExist
	}

	return nil
}

func isDirExists(dirPath string) (bool, error) {
	info, err := os.Stat(dirPath)
	if err == nil {
		return info.IsDir(), nil
	}

	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	return false, err // Access error or other unexpected error
}

// getFilesList returns migration filenames for the given purpose sorted by
// version.
func getFilesList(dirPath, purpose string) ([]string, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, errors.Annotate(err, "failed to read dir")
	}

	fileList := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if isPurposedFor(entry.Name(), purpose) {
			fileList = append(fileList, entry.Name())
		}
	}

	sort.Strings(fileList)

	return fileList, nil
}

func isPurposedFor(name, purpose string) bool {
	filename := strings.ToLower(name)
	if !strings.HasSuffix(filename, purpose+".json") {
		return false
	}

	_, err := extractVersion(filename)
	return err == nil
}

// extractVersion returns the timestamp prefix of a migration filename.
func extractVersion(name string) (string, error) {
	timestamp := firstNsymbols(name, len(timestampTemplate))
	if _, err := time.Parse(timestampTemplate, timestamp); err != nil {
		return "", err
	}

	return timestamp, nil
}
