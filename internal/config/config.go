// Package config loads mongo-migrate configuration from environment variables
// and allows overriding it with command-line flags.
package config

import (
	"flag"
	"os"
	"time"

	"github.com/juju/errors"
)

const (
	defaultURI               = "mongodb://localhost:27017"
	defaultDatabase          = "admin"
	defaultMigrationsPath    = "migrations"
	defaultServiceDatabase   = "migrations"
	defaultServiceCollection = "history"
	defaultConnectTimeout    = 10 * time.Second
	defaultSelectionTimeout  = 5 * time.Second
	defaultLogLevel          = "info"
)

// Config holds all settings required to run migrations.
type Config struct {
	URI               string
	Database          string
	MigrationsPath    string
	ServiceDatabase   string
	ServiceCollection string
	AdminUser         string
	ServiceUser       string
	ServicePassword   string
	AuthSource        string
	AuthMechanism     string
	Username          string
	Password          string
	ConnectTimeout    time.Duration
	SelectionTimeout  time.Duration
	LogLevel          string
}

// Load reads configuration from environment variables, applying defaults for
// missing values.
func Load() (*Config, error) {
	cfg := &Config{
		URI:               env("MONGO_MIGRATE_URI", defaultURI),
		Database:          env("MONGO_MIGRATE_DB", defaultDatabase),
		MigrationsPath:    env("MONGO_MIGRATE_PATH", defaultMigrationsPath),
		ServiceDatabase:   env("MONGO_MIGRATE_SERVICE_DB", defaultServiceDatabase),
		ServiceCollection: env("MONGO_MIGRATE_SERVICE_COLLECTION", defaultServiceCollection),
		AdminUser:         env("MONGO_MIGRATE_ADMIN_USER", ""),
		ServiceUser:       env("MONGO_MIGRATE_SERVICE_USER", ""),
		ServicePassword:   env("MONGO_MIGRATE_SERVICE_PASSWORD", ""),
		AuthSource:        env("MONGO_MIGRATE_AUTH_SOURCE", ""),
		AuthMechanism:     env("MONGO_MIGRATE_AUTH_MECHANISM", ""),
		Username:          env("MONGO_MIGRATE_USERNAME", ""),
		Password:          env("MONGO_MIGRATE_PASSWORD", ""),
		LogLevel:          env("MONGO_MIGRATE_LOG_LEVEL", defaultLogLevel),
	}

	var err error

	cfg.ConnectTimeout, err = envDuration("MONGO_MIGRATE_CONNECT_TIMEOUT", defaultConnectTimeout)
	if err != nil {
		return nil, err
	}

	cfg.SelectionTimeout, err = envDuration("MONGO_MIGRATE_SELECTION_TIMEOUT", defaultSelectionTimeout)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

// BindFlags registers configuration flags on fs. Current values are used as
// defaults, so environment variables are overridden only when a flag is set.
func (c *Config) BindFlags(fs *flag.FlagSet) {
	fs.StringVar(&c.URI, "uri", c.URI, "MongoDB connection URI")
	fs.StringVar(&c.Database, "db", c.Database, "default database for commands without an explicit database")
	fs.StringVar(&c.MigrationsPath, "path", c.MigrationsPath, "path to migration files")
	fs.StringVar(&c.ServiceDatabase, "service-db", c.ServiceDatabase, "database for migration history")
	fs.StringVar(&c.ServiceCollection, "service-collection", c.ServiceCollection, "collection for migration history")
	fs.StringVar(&c.AdminUser, "admin-user", c.AdminUser, "value for the $adminUser template")
	fs.StringVar(&c.ServiceUser, "service-user", c.ServiceUser, "value for the $serviceUser template")
	fs.StringVar(&c.ServicePassword, "service-password", c.ServicePassword, "value for the $servicePassword template")
	fs.StringVar(&c.AuthSource, "auth-source", c.AuthSource, "authentication database")
	fs.StringVar(&c.AuthMechanism, "auth-mechanism", c.AuthMechanism, "authentication mechanism")
	fs.StringVar(&c.Username, "username", c.Username, "connection username")
	fs.StringVar(&c.Password, "password", c.Password, "connection password")
	fs.DurationVar(&c.ConnectTimeout, "connect-timeout", c.ConnectTimeout, "connection timeout")
	fs.DurationVar(&c.SelectionTimeout, "selection-timeout", c.SelectionTimeout, "server selection timeout")
	fs.StringVar(&c.LogLevel, "log-level", c.LogLevel, "log level: debug, info, warn, error")
}

// Validate checks that required configuration values are present.
func (c *Config) Validate() error {
	if c.URI == "" {
		return errors.New("empty MongoDB URI")
	}
	if c.Database == "" {
		return errors.New("empty default database")
	}
	if c.MigrationsPath == "" {
		return errors.New("empty migrations path")
	}
	if c.ServiceDatabase == "" {
		return errors.New("empty service database")
	}
	if c.ServiceCollection == "" {
		return errors.New("empty service collection")
	}

	return nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}

	return fallback
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, errors.Annotatef(err, "invalid %s", key)
	}

	return parsed, nil
}
