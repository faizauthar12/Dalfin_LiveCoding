package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Configuration struct {
	App struct {
		Port int
	}
	Token string
}

var cfg Configuration

func GetEnvString(key string, dflt string) string {
	value := os.Getenv(key)
	if value == "" {
		return dflt
	}
	return value
}

func GetEnvSliceString(key string, dflt string) []string {
	values := os.Getenv(key)
	if values == "" {
		return strings.Split(dflt, ",")
	}
	return strings.Split(values, ",")
}

func GetEnvInt(key string, dflt int) int {
	value := os.Getenv(key)
	i, err := strconv.ParseInt(value, 10, 64)
	if value == "" && err != nil {
		return dflt
	}
	return int(i)
}

func GetEnvBool(key string, dflt bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return dflt
	}
	b, err := strconv.ParseBool(value)
	if err != nil {
		return dflt
	}
	return b
}

func GetEnvFloat64(key string, dflt float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return dflt
	}
	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return dflt
	}
	return f
}

func Get() Configuration {
	return cfg
}

func InitConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file")
	}

	// App
	cfg.App.Port = GetEnvInt("PORT", 8001)

	cfg.Token = GetEnvString("TOKEN", "")
}
