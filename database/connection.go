package database

import (
	"fmt"
	"log"
	"todo-api/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := "haysooze:password123@tcp(127.0.0.1:3306)/todo_db?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal konek DB:", err)
	}

	// Auto migrate model
	err = DB.AutoMigrate(&models.Todo{})
	if err != nil {
		log.Fatal("Gagal migrasi model:", err)
	}

	fmt.Println("✅ Koneksi ke database berhasil!")
}
