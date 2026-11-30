package migrator_test

import (
	"os"
	"strconv"
	"testing"
	"time"
)

func getEnvString(t *testing.T, key string, value string) string {
	val := os.Getenv(key)
	if val == "" {
		if value == "" {
			t.Skipf("%s not set, skipping integration test", key)
		}

		return value
	}

	return val
}

func getEnvUint64(t *testing.T, key string, value uint64) uint64 {
	val := os.Getenv(key)
	if val == "" {
		return value
	}

	res, err := strconv.ParseUint(val, 10, 64)
	if err != nil {
		t.Fatalf("failed parse uint64: %v", err)
	}

	return res
}

func getEnvDuration(t *testing.T, key string, value time.Duration) time.Duration {
	val := os.Getenv(key)
	if val == "" {
		return value
	}

	res, err := time.ParseDuration(val)
	if err != nil {
		t.Fatalf("failed parse duration: %v", err)
	}

	return res
}
