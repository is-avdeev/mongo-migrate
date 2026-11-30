package migrator_test

import (
	"context"
	"testing"

	"github.com/go-openapi/testify/v2/assert"
	"github.com/is-avdeev/mongo-migrate/internal/migrator"
	"go.uber.org/zap"
)

const (
	TempFolder       string = "./temp"
	MigrationsFolder string = TempFolder + "/migrations"
)

func TestMigrator(t *testing.T) {
	client, err := prepare(t)
	if err != nil {
		t.Fatalf("Failed to prepare for tests: %v", err)
	}
	defer cleanup(t, client)

	assert.DirExists(t, MigrationsFolder, "%s not exist", MigrationsFolder)

	m, err := migrator.New(client, migrator.Options{
		DefaultDatabase:   "admin",
		ServiceDatabase:   "migrations",
		ServiceCollection: "history",
		ServiceUser:       getEnvString(t, "MONGO_DB_MONGO_USERNAME", ""),
		ServicePassword:   getEnvString(t, "MONGO_DB_MONGO_PASSWORD", ""),
		AdminUser:         getEnvString(t, "MONGO_MIGRATE_DB_USERNAME", ""),
		Logger:            zap.NewExample().Sugar(),
	})
	if err != nil {
		t.Fatal("failed to create Migrator object:", err)
	}

	t.Run("testUp", func(t *testing.T) {
		if err := m.Up(context.Background(), MigrationsFolder); err != nil {
			t.Fatal("Up() failed:", err)
		}
	})
}
