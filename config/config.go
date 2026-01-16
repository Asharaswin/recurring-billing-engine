package config

import (
	"os"
	"strconv"
)

type AppConfig struct {
	GoogleStorageBucketURL string
}

func GetAppConfig() AppConfig {
	return AppConfig{
		GoogleStorageBucketURL: getEnv("https://storage.googleapis.com/pendaftaran-development", "https://storage.googleapis.com/pendaftaran-development"),
	}
}

type App struct {
	Name      string
	Env       string
	Host      string
	ImageName string
}

func GetApp() App {
	return App{
		Name:      getEnv("APP_NAME", "Golang"),
		Env:       getEnv("APP_ENV", "local"),
		Host:      getEnv("APP_HOST", "localhost"),
		ImageName: getEnv("IMAGE_NAME", ""),
	}
}

type Cache struct {
	Host     string
	Port     string
	Database int
	Password string
	Lifetime string
}

func GetCache() Cache {
	database, _ := strconv.Atoi(getEnv("REDIS_DATABASE", "0"))
	return Cache{
		Host:     getEnv("REDIS_HOST", "127.0.0.1"),
		Port:     getEnv("REDIS_PORT", "6379"),
		Database: database,
		Password: getEnv("REDIS_PASSWORD", ""),
		Lifetime: getEnv("REDIS_LIFETIME", "30s"),
	}
}

type Queue struct {
	Active     string
	Limit      int
	TimeSecond int
}

func GetQueue() Queue {
	limit, _ := strconv.Atoi(getEnv("QUEUE_LIMIT", "500"))
	timeSecond, _ := strconv.Atoi(getEnv("QUEUE_SECOND", "5"))
	return Queue{
		Active:     getEnv("QUEUE_ACTIVATE", "false"),
		Limit:      limit,
		TimeSecond: timeSecond,
	}
}

type Database struct {
	Host     string
	Port     string
	Database string
	Username string
	Password string
	Timezone string
}

func GetDatabase() Database {
	return Database{
		Host:     getEnv("DB_HOST", "127.0.0.1"),
		Port:     getEnv("DB_PORT", "5432"),
		Database: getEnv("DB_DATABASE", "golang"),
		Username: getEnv("DB_USERNAME", "root"),
		Password: getEnv("DB_PASSWORD", ""),
		Timezone: getEnv("TIMEZONE", "Asia/Jakarta"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
