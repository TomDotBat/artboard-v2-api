package config

import (
	"github.com/joho/godotenv"
	"os"
	"strconv"
)

func Load() error {
	return godotenv.Load()
}

var strPointers = map[string]*string{}

func GetString(key string, fallback string) *string {
	if value, ok := strPointers[key]; ok {
		return value
	} else if value, ok := os.LookupEnv(key); ok {
		strPointers[key] = &value
		return strPointers[key]
	}
	return &fallback
}

var intPointers = map[string]*int{}

func GetInt(key string, fallback int) *int {
	if value, ok := intPointers[key]; ok {
		return value
	} else if value, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(value); err == nil {
			intPointers[key] = &i
			return intPointers[key]
		}
	}
	return &fallback
}

var boolPointers = map[string]*bool{}

func GetBool(key string, fallback bool) *bool {
	if value, ok := boolPointers[key]; ok {
		return value
	} else if value, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(value); err == nil {
			boolPointers[key] = &b
			return boolPointers[key]
		}
	}
	return &fallback
}
