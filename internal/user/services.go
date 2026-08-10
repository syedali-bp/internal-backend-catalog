package user

import (
	"errors"

	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db: db,
	}
}

var ErrInvalidCredentials = errors.New("invalid email or password")

func (s *Service) GetAllUser() ([]User, error) {
	var users []User
	err := s.db.Find(&users).Error
	return users, err
}

type UserRegisterRequest struct {
	Name     string `json:"name" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

var ErrUserAlreadyRegistered = errors.New("User is already registered")

func (s *Service) AddUser(req *UserRegisterRequest) (*User, error) {
	var existing User
	err := s.db.Where("email = ?", req.Email).First(&existing).Error
	if err == nil {
		return nil, ErrUserAlreadyRegistered
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err 
	}

	user := User{
		UserName: req.Name,
		Email:    req.Email,
		Password: req.Password, // TODO: bcrypt hash
	}
	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

type UserLoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (s *Service) LoginUser(req *UserLoginRequest) (*User, error) {
	var user User
	if err := s.db.Where("email = ?", req.Email).First(&user).Error; err == nil {
		return nil, err
	}
	if user.Password != req.Password {
		return nil, ErrInvalidCredentials
	}
	return &user, nil
}
