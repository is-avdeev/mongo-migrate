package migrator

import (
	"context"
	"path"
	"time"

	"github.com/juju/errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	defaultDatabase          = "admin"
	defaultServiceDatabase   = "migrations"
	defaultServiceCollection = "history"
	commandTimeout           = 15 * time.Second
)

// Options configures a Migrator.
type Options struct {
	// DefaultDatabase is used by commands that do not specify a database.
	DefaultDatabase string
	// ServiceDatabase is the database that stores migration history.
	ServiceDatabase string
	// ServiceCollection is the collection that stores migration history.
	ServiceCollection string
	// AdminUser is substituted for $adminUser in migration files.
	AdminUser string
	// ServiceUser is substituted for $serviceUser in migration files.
	ServiceUser string
	// ServicePassword is substituted for $servicePassword in migration files.
	ServicePassword string
	// Logger receives migration progress. Defaults to a no-op logger.
	Logger Logger
}

func (o *Options) setDefaults() {
	if o.DefaultDatabase == "" {
		o.DefaultDatabase = defaultDatabase
	}
	if o.ServiceDatabase == "" {
		o.ServiceDatabase = defaultServiceDatabase
	}
	if o.ServiceCollection == "" {
		o.ServiceCollection = defaultServiceCollection
	}
	if o.Logger == nil {
		o.Logger = NopLogger()
	}
}

// Migrator applies and rolls back MongoDB migrations.
type Migrator struct {
	client  *mongo.Client
	options Options
}

// New creates a Migrator and checks that MongoDB is reachable.
func New(client *mongo.Client, options Options) (*Migrator, error) {
	if client == nil {
		return nil, errors.New("provide non-nil mongoDB client")
	}

	options.setDefaults()

	if err := client.Ping(context.Background(), nil); err != nil {
		return nil, errors.Annotate(err, "failed to ping MongoDB")
	}

	return &Migrator{
		client:  client,
		options: options,
	}, nil
}

// Up applies all migrations from dirPath that have not been applied yet.
func (m *Migrator) Up(ctx context.Context, dirPath string) error {
	if err := ensureDir(dirPath); err != nil {
		return err
	}

	fileList, err := getFilesList(dirPath, purposeUp)
	if err != nil {
		return errors.Annotate(err, "failed to get list of migration files")
	}

	applied, err := m.loadHistory(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to load migration history")
	}

	for _, filename := range fileList {
		cf, err := readCommandFile(path.Join(dirPath, filename), m.options)
		if err != nil {
			m.options.Logger.Warnf("Skipping migration file %s: %v", filename, err)
			continue
		}

		if info, ok := applied[cf.version]; ok && !info.Dirty {
			m.options.Logger.Debugf("Migration %s already applied, skipping", cf.version)
			continue
		}

		dirty, runErr := m.runCommands(ctx, cf)

		info := MigrationInfo{
			Version:   cf.version,
			Dirty:     dirty,
			CreatedAt: time.Now(),
		}
		if err := m.saveHistory(ctx, info); err != nil {
			return errors.Annotatef(err, "failed to save history for migration %s", cf.version)
		}

		if runErr != nil {
			return errors.Annotatef(runErr, "failed to apply migration %s", cf.version)
		}
	}

	return nil
}

// Down rolls back applied migrations from dirPath in reverse order.
func (m *Migrator) Down(ctx context.Context, dirPath string) error {
	if err := ensureDir(dirPath); err != nil {
		return err
	}

	fileList, err := getFilesList(dirPath, purposeDown)
	if err != nil {
		return errors.Annotate(err, "failed to get list of migration files")
	}

	applied, err := m.loadHistory(ctx)
	if err != nil {
		return errors.Annotate(err, "failed to load migration history")
	}

	for i := len(fileList) - 1; i >= 0; i-- {
		filename := fileList[i]

		cf, err := readCommandFile(path.Join(dirPath, filename), m.options)
		if err != nil {
			m.options.Logger.Warnf("Skipping migration file %s: %v", filename, err)
			continue
		}

		if _, ok := applied[cf.version]; !ok {
			m.options.Logger.Debugf("Migration %s is not applied, skipping", cf.version)
			continue
		}

		dirty, runErr := m.runCommands(ctx, cf)
		if runErr != nil {
			info := MigrationInfo{
				Version:   cf.version,
				Dirty:     dirty,
				CreatedAt: time.Now(),
			}
			if err := m.saveHistory(ctx, info); err != nil {
				return errors.Annotatef(err, "failed to save history for migration %s", cf.version)
			}

			return errors.Annotatef(runErr, "failed to roll back migration %s", cf.version)
		}

		if err := m.deleteHistory(ctx, cf.version); err != nil {
			return errors.Annotatef(err, "failed to delete history for migration %s", cf.version)
		}
	}

	return nil
}

func (m *Migrator) runCommands(ctx context.Context, cf *commandFile) (bool, error) {
	dirty := false

	for _, c := range cf.commands {
		if err := c.Run(ctx, m.client, m.options.DefaultDatabase, m.options.Logger); err != nil {
			dirty = true
			if c.HaltOnErr {
				return dirty, err
			}

			m.options.Logger.Warnf("Command in migration %s failed: %v", cf.version, err)
		}
	}

	return dirty, nil
}

func (m *Migrator) historyCollection() *mongo.Collection {
	return m.client.Database(m.options.ServiceDatabase).Collection(m.options.ServiceCollection)
}

func (m *Migrator) loadHistory(ctx context.Context) (map[string]MigrationInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()

	cursor, err := m.historyCollection().Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	history := make([]MigrationInfo, 0)
	if err := cursor.All(ctx, &history); err != nil {
		return nil, err
	}

	result := make(map[string]MigrationInfo, len(history))
	for _, info := range history {
		result[info.Version] = info
	}

	return result, nil
}

func (m *Migrator) saveHistory(ctx context.Context, info MigrationInfo) error {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()

	_, err := m.historyCollection().ReplaceOne(
		ctx,
		bson.M{"version": info.Version},
		info,
		options.Replace().SetUpsert(true),
	)

	return err
}

func (m *Migrator) deleteHistory(ctx context.Context, version string) error {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()

	_, err := m.historyCollection().DeleteOne(ctx, bson.M{"version": version})

	return err
}
