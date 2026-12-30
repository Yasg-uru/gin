package database

import (
	"fmt"
	"gin-learning-api/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func connect(config *config.Config) (*gorm.DB, error) {
data_source_name := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName)
	db , err := gorm.Open(postgres.Open(data_source_name), &gorm.Config{
		SkipDefaultTransaction: false,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}
	sqlDb , err := db.DB()
	if err != nil {
		return nil , fmt.Errorf("failed to get database instance: %v", err)
	}
	if err := sqlDb.Ping(); err !=nil {
		return nil , fmt.Errorf("failed to ping database : %v", err)
	}
	return db, nil
}