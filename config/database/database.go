package database

import (
	"fmt"
	"os"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

const defaultSQLitePath = "catalog.db"

// Connection opens the configured SQLite database. DB_PATH can override the
// project default and DB_TYPE, when supplied, must be "sqlite".
func Connection() (*gorm.DB, error) {
	dbType := strings.TrimSpace(os.Getenv("DB_TYPE"))
	if dbType != "" && !strings.EqualFold(dbType, "sqlite") {
		return nil, fmt.Errorf("unsupported DB_TYPE %q: only sqlite is configured", dbType)
	}

	path := strings.TrimSpace(os.Getenv("DB_PATH"))
	if path == "" {
		path = defaultSQLitePath
	}

	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open SQLite database %q: %w", path, err)
	}
	return db, nil

}
