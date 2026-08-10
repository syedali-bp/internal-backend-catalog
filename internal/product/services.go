package product

import (
	"gorm.io/gorm"
)
type Service struct{
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service{
	return &Service{
		db:db,
	}
}
func(s *Service)GetProducts()([]Product,error){
     var products  []Product
	err:= s.db.Find(&products).Error
	return  products, err
}

func (s *Service)AddProductDetails(product *Product)error{
	return s.db.Create(&product).Error
}