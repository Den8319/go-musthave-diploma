package config

import (
	"flag"
	"os"
)

const (
	envServerAddress     = "SERVER_ADDRESS"
	flagServerAddress    = "a"
	defaultServerAddress = ":8080"

	envBaseAddress     = "BASE_URL"
	flagBaseAddress    = "b"
	defaultBaseAddress = "http://localhost:8080"

	envLogLevel     = "LOG_LEVEL"
	flagLogLevel    = "l"
	defaultLogLevel = "Info"

	envDatabaseDSN     = "DATABASE_DSN"
	flagDatabaseDSN    = "d"
	defaultDatabaseDSN = ""

	envSecretKey     = "SECRET_KEY"
	flagSecretKey    = "k"
	defaultSecretKey = "$2a$10$zygYyzKxBHs@##457YaGF2OE5o.EgklY7bjduzMG827.0v9.TWIq3dDIyK"
)

type Config struct {
	ServerAddress   string
	BaseURL         string
	LogLevel        string
	FileStoragePath string
	DatabaseDSN     string
	SecretKey       string
}

func getParam(envName, flagValue string) string {
	if envValue, exists := os.LookupEnv(envName); exists && envValue != "" {
		return envValue
	}

	return flagValue
}

func New() *Config {
	serverAddr := flag.String(flagServerAddress, defaultServerAddress, "")
	baseURL := flag.String(flagBaseAddress, defaultBaseAddress, "")
	logLevel := flag.String(flagLogLevel, defaultLogLevel, "")
	databaseDSN := flag.String(flagDatabaseDSN, defaultDatabaseDSN, "")
	secretKey := flag.String(flagSecretKey, defaultSecretKey, "")

	flag.Parse()

	cfg := &Config{
		ServerAddress:   getParam(envServerAddress, *serverAddr),
		BaseURL:         getParam(envBaseAddress, *baseURL),
		LogLevel:        getParam(envLogLevel, *logLevel),
		DatabaseDSN:     getParam(envDatabaseDSN, *databaseDSN),
		SecretKey:       getParam(envSecretKey, *secretKey),
	}

	return cfg
}
