package migrator

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// TaggedCommand is a command bound to the migration version it came from.
type TaggedCommand struct {
	Command

	Tag string `json:"-"`
}

// Command is a raw MongoDB command read from a migration file.
type Command struct {
	Database  string     `json:"database"`
	Arguments []Argument `json:"arguments"`
	HaltOnErr bool       `json:"halt_on_error"`

	// If the error message contains any slice elements, then this error is ignored
	IgnoredErrors []string `json:"ignored_errors,omitempty"`
}

// ReplaceArgumentsValues replaces template with value in all command arguments.
func (c *Command) ReplaceArgumentsValues(template, value string) {
	for i := 0; i < len(c.Arguments); i++ {
		c.Arguments[i].ReplaceTemplatedStrings(template, value)
	}
}

// Run executes the command against MongoDB.
func (c Command) Run(ctx context.Context, client *mongo.Client, defaultDatabase string, logger Logger) error {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()

	database := c.Database
	if database == "" {
		database = defaultDatabase
	}

	logger.Debugf("Run command in database %q: %+v", database, c)
	result := client.Database(database).RunCommand(ctx, c.build())

	var statusDoc bson.M
	if err := result.Decode(&statusDoc); err != nil {
		logger.Errorf("Result: %v", err)
	} else {
		logger.Debugf("Result: %+v", statusDoc)
	}

	return c.ignore(result.Err())
}

// build converts the JSON arguments into a bson.D command document.
// Note: Value may be an array (bson.A) containing documents (bson.D).
func (c Command) build() bson.D {
	command := bson.D{}
	for _, arg := range c.Arguments {
		value := c.getSubcommand(arg)
		if value == nil {
			continue
		}

		command = append(command, bson.E{
			Key:   arg.Key,
			Value: value,
		})
	}

	return command
}

func (c Command) getSubcommand(arg Argument) any {
	if arg.Value != nil && arg.SubArgs == nil {
		return arg.Value
	}

	if arg.SubArgs != nil && arg.Value == nil {
		subcommand := bson.D{}
		for _, subArg := range arg.SubArgs {
			subcommand = append(subcommand, bson.E{
				Key:   subArg.Key,
				Value: c.getSubcommand(subArg),
			})
		}

		if len(subcommand) == 0 {
			return bson.A{}
		}

		return bson.A{subcommand}
	}

	return nil
}

// ignore returns nil if the error message contains any elements of IgnoredErrors.
func (c Command) ignore(err error) error {
	if err == nil || len(c.IgnoredErrors) == 0 {
		return err
	}

	errText := err.Error()
	for _, substr := range c.IgnoredErrors {
		if strings.Contains(errText, substr) {
			return nil
		}
	}

	return err
}
