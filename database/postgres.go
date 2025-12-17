package database

import (
	"fmt"
	"uas_backend_go/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
    "host=localhost user=postgres password=PASSWORD_KAMU dbname=uas_backend_go port=5432 sslmode=disable")

	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
