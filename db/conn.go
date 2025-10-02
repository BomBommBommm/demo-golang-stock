package db

import (
	"demo-golang-stock/model"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var Conn *gorm.DB

func ConnectDB() {
	dsn := "root@tcp(127.0.0.1:3306)/go_stock?charset=utf8&parseTime=True&loc=Local"
	db, err := gorm.Open(
		mysql.Open(dsn),
		&gorm.Config{Logger: logger.Default.LogMode(logger.Info)},
	)
	if err != nil {
		log.Fatal("Cannot connect to the database")
	}
	Conn = db
	Migrate()
}

func Migrate() {
	Conn.AutoMigrate(
		&model.User{},
	)
}