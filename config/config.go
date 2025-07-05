package config

import (
	"encoding/json"
	"log"
	"os"
)

type Config struct {
	DBUser     string `json:"db_user"`
	DBPassword string `json:"db_password"`
	DBHost     string `json:"db_host"`
	DBPort     string `json:"db_port"`
	DBName     string `json:"db_name"`
}

var AppConfig Config

func LoadConfig() {
	file, err := os.Open("config.json")
	if err != nil {
		log.Fatalf("Gagal membuka file konfigurasi: %v", err)
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(&AppConfig)
	if err != nil {
		log.Fatalf("Gagal decode konfigurasi: %v", err)
	}
}
