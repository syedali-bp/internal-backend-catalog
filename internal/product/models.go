package product

import "gorm.io/gorm"
type Product struct{
	ProductId   uint `gorm:"primaryKey"`
	ProductName  string `json:"name"`
	Price float64 `json:"price"`
	
}

func RunMigrate(db *gorm.DB) error{
	return  db.AutoMigrate(&Product{})
}