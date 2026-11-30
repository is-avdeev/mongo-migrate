// Package migrate provides a public API for applying MongoDB migrations.
//
// The package is a thin wrapper around internal/migrator and can be imported by
// other projects:
//
//	migrate.RunMigrations(db, "./migrations")
package migrate

import (
	"context"

	"github.com/is-avdeev/mongo-migrate/internal/migrator"
	"github.com/juju/errors"
	"go.mongodb.org/mongo-driver/mongo"
)

// Logger is the logging interface accepted by Options. It is compatible with
// *zap.SugaredLogger.
type Logger = migrator.Logger

// Options configures RunMigrations and RollbackMigrations.
type Options struct {
	// ServiceDatabase is the database that stores migration history.
	// Defaults to "migrations".
	ServiceDatabase string
	// ServiceCollection is the collection that stores migration history.
	// Defaults to "history".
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

// RunMigrations applies all pending migrations from path.
//
// History is stored in the "migrations" database, "history" collection by
// default. Use RunMigrationsContext to customize it.
func RunMigrations(db *mongo.Database, path string) error {
	return RunMigrationsContext(context.Background(), db, path, Options{})
}

// RunMigrationsContext is like RunMigrations but accepts a context and options.
func RunMigrationsContext(ctx context.Context, db *mongo.Database, path string, opts Options) error {
	m, err := newMigrator(db, opts)
	if err != nil {
		return err
	}

	return m.Up(ctx, path)
}

// RollbackMigrations rolls back applied migrations from path in reverse order.
func RollbackMigrations(db *mongo.Database, path string) error {
	return RollbackMigrationsContext(context.Background(), db, path, Options{})
}

// RollbackMigrationsContext is like RollbackMigrations but accepts a context
// and options.
func RollbackMigrationsContext(ctx context.Context, db *mongo.Database, path string, opts Options) error {
	m, err := newMigrator(db, opts)
	if err != nil {
		return err
	}

	return m.Down(ctx, path)
}

func newMigrator(db *mongo.Database, opts Options) (*migrator.Migrator, error) {
	if db == nil {
		return nil, errors.New("provide non-nil mongo database")
	}

	logger := opts.Logger
	if logger == nil {
		logger = migrator.NopLogger()
	}

	return migrator.New(db.Client(), migrator.Options{
		DefaultDatabase:   db.Name(),
		ServiceDatabase:   opts.ServiceDatabase,
		ServiceCollection: opts.ServiceCollection,
		AdminUser:         opts.AdminUser,
		ServiceUser:       opts.ServiceUser,
		ServicePassword:   opts.ServicePassword,
		Logger:            logger,
	})
}
