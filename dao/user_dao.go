package dao

import (
	"forum-go/model"
	"gorm.io/gorm"
)

type UserDAO struct {
	db *gorm.DB
}

func NewUserDAO(db *gorm.DB) *UserDAO {
	return &UserDAO{db: db}
}

// 创建用户
func (d *UserDAO) CreateUser(user *model.User) error {
	result := d.db.Create(user)
	return result.Error
}

// 根据用户名查用户
func (d *UserDAO) GetByUsername(username string) (*model.User, error) {
	var user model.User

	result := d.db.Where("username = ?", username).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

// 根据ID查用户
func (d *UserDAO) GetUserByID(id int64) (*model.User, error) {
	var user model.User

	result := d.db.First(&user, id)
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

// 查询所有用户
func (d *UserDAO) GetUserList() ([]model.User, error) {
	var users []model.User

	result := d.db.Find(&users)
	if result.Error != nil {
		return nil, result.Error
	}

	return users, nil
}