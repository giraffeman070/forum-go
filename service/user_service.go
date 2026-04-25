package service

import (
	"errors"
	"forum-go/dao"
	"forum-go/model"
	"forum-go/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)
type UserService struct {
	userDAO *dao.UserDAO
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		userDAO: dao.NewUserDAO(db),
	}
}

func (s *UserService) Register(username, password string) error {

	// 1. 参数校验
	if username == "" || password == "" {
		return errors.New("用户名和密码不能为空")
	}

	// 2. 查用户是否存在
	_, err := s.userDAO.GetByUsername(username)

	if err == nil {
		return errors.New("用户名已存在")
	}

	// 如果不是“查不到”，而是数据库错误
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// 3. 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 4. 构造用户
	user := &model.User{
		Username: username,
		Password: string(hashedPassword),
	}

	// 5. 存数据库
	return s.userDAO.CreateUser(user)
}



func (s *UserService) Login(username, password string) (string, error) {
	// 1. 参数校验
	if username == "" || password == "" {
		return "", errors.New("用户名和密码不能为空")
	}

	// 2. 查用户
	user, err := s.userDAO.GetByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", errors.New("用户不存在")
		}
		return "", err
	}

	// 3. 校验密码
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("密码错误")
	}

	// 4. 生成 token
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		return "", err
	}

	return token, nil
}

// 获取用户列表
func (s *UserService) GetUserList() ([]model.User, error) {
	return s.userDAO.GetUserList()
}