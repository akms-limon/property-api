package database

import (
	"strings"
	"testing"
)

func TestConnectRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if err := Connect(); err == nil || !strings.Contains(err.Error(), "DATABASE_URL is missing") {
		t.Fatalf("got %v", err)
	}
}

func TestConnectRejectsInvalidDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "://bad-url")
	if err := Connect(); err == nil || !strings.Contains(err.Error(), "invalid database configuration") {
		t.Fatalf("got %v", err)
	}
}

func TestCloseWithNilDB(t *testing.T) {
	old := DB
	DB = nil
	t.Cleanup(func() { DB = old })
	Close()
}
