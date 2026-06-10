package repository

import (
	"intern-energy-station/server/internal/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByID(id uint) (model.User, error) {
	var user model.User
	return user, r.db.First(&user, id).Error
}

func (r *UserRepository) FindByEmail(email string) (model.User, error) {
	var user model.User
	return user, r.db.Where("email = ?", email).First(&user).Error
}

func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) Save(user *model.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) List() ([]model.User, error) {
	var users []model.User
	return users, r.db.Order("id asc").Find(&users).Error
}
