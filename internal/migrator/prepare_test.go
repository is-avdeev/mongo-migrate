package migrator_test

import (
	"context"
	"fmt"
	"os"
	"path"
	"testing"
	"time"

	"github.com/juju/errors"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Preparation for a series of tests on the Migrator object
func prepare(t *testing.T) (*mongo.Client, error) {
	if err := os.MkdirAll(MigrationsFolder, 0777); err != nil {
		if !os.IsExist(err) {
			return nil, errors.Annotatef(err,
				"failed to make directory: %v", MigrationsFolder)
		}
	}

	makeJsonFiles(t)

	var (
		connectTimeout   = getEnvDuration(t, "MONGO_MIGRATE_DB_CONNECT_TIMEOUT", time.Second*10)
		selectionTimeout = getEnvDuration(t, "MONGO_MIGRATE_DB_SELECTION_TIMEOUT", time.Second*5)
	)

	credential := options.Credential{
		AuthSource:    getEnvString(t, "MONGO_MIGRATE_DB_AUTH_DB", ""),
		AuthMechanism: getEnvString(t, "MONGO_MIGRATE_DB_AUTH_MECHANISM", ""),
		Username:      getEnvString(t, "MONGO_MIGRATE_DB_USERNAME", ""),
		Password:      getEnvString(t, "MONGO_MIGRATE_DB_PASSWORD", ""),
	}

	clientOpts := options.Client().
		ApplyURI(fmt.Sprintf("mongodb://%s:%d",
			getEnvString(t, "MONGO_MIGRATE_DB_HOST", ""),
			getEnvUint64(t, "MONGO_MIGRATE_DB_PORT", 27017))).
		SetAuth(credential).
		SetMaxPoolSize(getEnvUint64(t, "MONGO_MIGRATE_DB_MAX_POOL_SIZE", 200)).
		SetConnectTimeout(connectTimeout).
		SetServerSelectionTimeout(selectionTimeout)

	return mongo.Connect(context.Background(), clientOpts)
}

func makeJsonFiles(t *testing.T) {
	content := []byte(`{
	"commands": [{
			"database": "admin",
			"arguments": [{"key": "hello", "value": 1}],
			"halt_on_error": true
		},{
			"database": "admin",
			"arguments": [{"key": "abracadabra", "value": -1}],
			"halt_on_error": false
		},{
			"database": "admin",
			"arguments": [
				{"key": "grantRolesToUser", "value": "$adminUser"},
				{"key": "roles", "values": [
					{"key": "role", "value": "readWrite"},
					{"key": "db", "value": "migrations"}
				]
			}],
			"halt_on_error": true
		},{
			"database": "admin",
			"arguments": [
				{"key": "createUser", "value": "$serviceUser"},
				{"key": "pwd", "value": "$servicePassword"},
				{"key": "roles", "values": []
			}],
			"halt_on_error": true,
			"ignored_errors": ["Location51003", "already exists"]
		},{
			"database": "admin",
			"arguments": [
				{"key": "grantRolesToUser", "value": "$serviceUser"},
				{"key": "roles", "values": [
					{"key": "role", "value": "dbOwner"},
					{"key": "db", "value": "notExistedDb"}
				]
			}],
			"halt_on_error": true
		}
	]}`)

	filePath := path.Join(MigrationsFolder, "20261012190011_Second_file.up.json")
	makeJsonFile(t, filePath, content)

	filePath = path.Join(MigrationsFolder, "2026.up.json")
	makeJsonFile(t, filePath, []byte("hello"))

	content = []byte(`{
	"database": "passports",
   "arguments": [],
   "halt_on_error": true
}`)

	filePath = path.Join(MigrationsFolder, "20261012180011_FIRST_file.up.json")
	makeJsonFile(t, filePath, content)

	filePath = path.Join(MigrationsFolder, "202610121900111111111.up.json")
	makeJsonFile(t, filePath, []byte("nothing"))
}

// Creates first file by timestamp
func makeJsonFile(t *testing.T, filePath string, content []byte) {
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		t.Fatalf("Ошибка при записи файла: %v", err)
	}
}
