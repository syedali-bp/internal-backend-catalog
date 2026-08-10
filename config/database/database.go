package database

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)
func Connection() *gorm.DB{
	db,err:=gorm.Open(sqlite.Open("catalog.db"),&gorm.Config{})
	if err !=nil{
		log.Fatal("Failed to connect with the dv")
	}
	return db

}