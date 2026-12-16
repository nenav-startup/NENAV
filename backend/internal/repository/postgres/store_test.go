package postgres_test

import (
	"testing"

	"github.com/nenav/nenav/backend/internal/repository"
	"github.com/nenav/nenav/backend/internal/repository/postgres"
)

func TestPostgresStoreImplementsInterface(t *testing.T) {
	var _ repository.Store = (*postgres.DB)(nil)
}
