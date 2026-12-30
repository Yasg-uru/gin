package config

import (
	"fmt"
	"gin-learning-api/internal/config"
	"os"
)


type Config struct {
	Env string 
	Port string 
	DBHost string 
	DBPort string 
	DBUser string 
	DBPassword string 
	DBName string 

}
func LoadConfig() (*Config, error) {
	_ = getdotenv.Load(".env")
	cnfig := &Config{
		Env : getEnv("ENV", "development"),
		Port : getEnv("PORT", "8080"),
		DBHost : getEnv("DB_HOST", "localhost"),
		DBPort : getEnv("DB_PORT", "5432"),
		DBUser : getEnv("DB_USER", "postgres"),
		DBPassword : getEnv("DB_PASSWORD", "password"),
		DBName : getEnv("DB_NAME", "mydb"),
	}
	if config.DBPassword == ""{
		return nil , fmt.Errorf("DB_PASSWORD is required")
	}
	return cnfig, nil
}

func getEnv(key string , defaultValue string )string {
	value := os.Getenv(key)
	if value != ""{
		return value 
	}
	return defaultValue 
}