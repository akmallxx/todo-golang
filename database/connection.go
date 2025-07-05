package database

import (
	"fmt"
	"log"
	"todo-api/config"
	"todo-api/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	// Load konfigurasi
	config.LoadConfig()

	// Bangun DSN dari config
	cfg := config.AppConfig
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Gagal konek DB: %v", err)
	}

	// Auto-migrate
	if err := DB.AutoMigrate(&models.Todo{}); err != nil {
		log.Fatalf("❌ Gagal migrasi model: %v", err)
	}

	fmt.Println("✅ Koneksi ke database berhasil!")
}
