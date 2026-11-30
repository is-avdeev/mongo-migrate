// Command mongo-migrate is a CLI for applying and rolling back MongoDB
// migrations.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/is-avdeev/mongo-migrate/internal/config"
	"github.com/is-avdeev/mongo-migrate/internal/migrator"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "mongo-migrate: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	command := "up"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command = args[0]
		args = args[1:]
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	fs := flag.NewFlagSet("mongo-migrate", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	cfg.BindFlags(fs)

	if err := fs.Parse(args); err != nil {
		return err
	}

	if err := cfg.Validate(); err != nil {
		return err
	}

	logger, err := newLogger(cfg.LogLevel)
	if err != nil {
		return err
	}
	defer func() {
		_ = logger.Sync()
	}()

	client, err := connect(cfg)
	if err != nil {
		return err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_ = client.Disconnect(ctx)
	}()

	m, err := migrator.New(client, migrator.Options{
		DefaultDatabase:   cfg.Database,
		ServiceDatabase:   cfg.ServiceDatabase,
		ServiceCollection: cfg.ServiceCollection,
		AdminUser:         cfg.AdminUser,
		ServiceUser:       cfg.ServiceUser,
		ServicePassword:   cfg.ServicePassword,
		Logger:            logger,
	})
	if err != nil {
		return err
	}

	ctx := context.Background()

	switch command {
	case "up":
		return m.Up(ctx, cfg.MigrationsPath)
	case "down":
		return m.Down(ctx, cfg.MigrationsPath)
	default:
		return fmt.Errorf("unknown command %q (expected up or down)", command)
	}
}

func connect(cfg *config.Config) (*mongo.Client, error) {
	clientOpts := options.Client().
		ApplyURI(cfg.URI).
		SetConnectTimeout(cfg.ConnectTimeout).
		SetServerSelectionTimeout(cfg.SelectionTimeout)

	if cfg.Username != "" || cfg.Password != "" {
		clientOpts.SetAuth(options.Credential{
			AuthSource:    cfg.AuthSource,
			AuthMechanism: cfg.AuthMechanism,
			Username:      cfg.Username,
			Password:      cfg.Password,
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout+cfg.SelectionTimeout)
	defer cancel()

	return mongo.Connect(ctx, clientOpts)
}

func newLogger(level string) (*zap.SugaredLogger, error) {
	var lvl zapcore.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		return nil, fmt.Errorf("invalid log level %q: %w", level, err)
	}

	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(lvl)

	logger, err := cfg.Build()
	if err != nil {
		return nil, err
	}

	return logger.Sugar(), nil
}
