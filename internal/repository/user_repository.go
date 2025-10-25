package repository

import (
	"ecommerce-api/internal/repository/model"

	"gorm.io/gorm"
)

type UserRepository interface {
	Save(user model.User) (model.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (u *userRepository) Save(user model.User) (model.User, error) {
	err := u.db.Create(&user).Error
	if err != nil {
		return user, err
	}
	return user, nil
}
