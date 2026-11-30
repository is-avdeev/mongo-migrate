package migrator

import (
	"encoding/json"
	"os"
	"path"
	"time"

	"github.com/juju/errors"
)

type commandSequence struct {
	Commands []Command `json:"commands"`
}

// MigrationInfo describes a migration version stored in the service collection.
type MigrationInfo struct {
	Version   string    `bson:"version"`
	Dirty     bool      `bson:"dirty"`
	CreatedAt time.Time `bson:"createdAt"`
}

// commandFile is a parsed migration file bound to a single version.
type commandFile struct {
	version  string
	commands []TaggedCommand
}

// readCommandFile reads and parses a migration file, substituting template
// values ($adminUser, $serviceUser, $servicePassword).
func readCommandFile(filePath string, options Options) (*commandFile, error) {
	filename := path.Base(filePath)
	version, err := extractVersion(filename)
	if err != nil {
		return nil, errors.Annotatef(err, "bad command file name %s", filePath)
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, errors.Annotatef(err, "failed to read file %s", filePath)
	}

	var cs commandSequence
	if err := json.Unmarshal(content, &cs); err != nil {
		return nil, errors.Annotatef(err, "failed to parse file %s", filePath)
	}

	commands := make([]TaggedCommand, 0, len(cs.Commands))
	for _, c := range cs.Commands {
		c.ReplaceArgumentsValues("$adminUser", options.AdminUser)
		c.ReplaceArgumentsValues("$serviceUser", options.ServiceUser)
		c.ReplaceArgumentsValues("$servicePassword", options.ServicePassword)

		commands = append(commands, TaggedCommand{
			Command: c,
			Tag:     version,
		})
	}

	return &commandFile{
		version:  version,
		commands: commands,
	}, nil
}
