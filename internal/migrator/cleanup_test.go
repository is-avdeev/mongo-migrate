package migrator_test

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

// Clean after series of tests on the Migrator object
func cleanup(t *testing.T, client *mongo.Client) {
	if err := os.RemoveAll(TempFolder); err != nil {
		t.Errorf("Ошибка при удалении директории: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.Disconnect(ctx); err != nil {
		t.Errorf("Disconnect from mongo error: %v", err)
	}
}
