package service

import (
	"errors"
	"forum-go/dao"
	"forum-go/model"

	"gorm.io/gorm"
)

type PostService struct {
	postDAO *dao.PostDAO
}

// 构造函数
func NewPostService(db *gorm.DB) *PostService {
	return &PostService{
		postDAO: dao.NewPostDAO(db),
	}
}

// 发帖
func (s *PostService) CreatePost(title, content string, userID uint) error {
	// 1. 参数校验
	if title == "" || content == "" {
		return errors.New("标题和内容不能为空")
	}

	// 2. 构造帖子对象
	post := &model.Post{
		Title:   title,
		Content: content,
		UserID:  userID,
	}

	// 3. 调用 DAO 存入数据库
	return s.postDAO.CreatePost(post)
}

// 获取帖子列表
func (s *PostService) GetPostList() ([]model.Post, error) {
	return s.postDAO.GetPostList()
}

// 删除帖子
func (s *PostService) DeletePost(id uint, userID uint) error {
	// 1. 先查这个帖子是否存在
	post, err := s.postDAO.GetPostByID(id)
	if err != nil {
		return err
	}

	// 2. 判断当前登录用户是不是作者本人
	if post.UserID != userID {
		return errors.New("无权限删除该帖子")
	}

	// 3. 是作者才允许删除
	return s.postDAO.DeletePost(id)
}