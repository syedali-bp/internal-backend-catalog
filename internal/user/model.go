package user

import "gorm.io/gorm"

type User struct {
	UserId   uint   `gorm:"primary_key"`
	UserName string 
	Email    string 
	Password string 
}

func RunMigration(db *gorm.DB) error {
	return db.AutoMigrate(&User{})
}