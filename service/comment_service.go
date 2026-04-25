package service

import (
	"errors"
	"forum-go/dao"
	"forum-go/model"

	"gorm.io/gorm"
)

type CommentService struct {
	commentDAO *dao.CommentDAO
	postDAO    *dao.PostDAO
}

func NewCommentService(db *gorm.DB) *CommentService {
	return &CommentService{
		commentDAO: dao.NewCommentDAO(db),
		postDAO:    dao.NewPostDAO(db),
	}
}

// 发表评论
func (s *CommentService) CreateComment(postID uint, userID uint, content string) error {
	if content == "" {
		return errors.New("评论内容不能为空")
	}

	// 先检查帖子是否存在
	_, err := s.postDAO.GetPostByID(postID)
	if err != nil {
		return errors.New("帖子不存在")
	}

	comment := &model.Comment{
		PostID:  postID,
		UserID:  userID,
		Content: content,
	}

	return s.commentDAO.CreateComment(comment)
}

// 获取某个帖子的评论列表
func (s *CommentService) GetCommentsByPostID(postID uint) ([]model.Comment, error) {
	// 先检查帖子是否存在
	_, err := s.postDAO.GetPostByID(postID)
	if err != nil {
		return nil, errors.New("帖子不存在")
	}

	return s.commentDAO.GetCommentsByPostID(postID)
}