package dao

import (
	"forum-go/model"

	"gorm.io/gorm"
)

type CommentDAO struct {
	db *gorm.DB
}

func NewCommentDAO(db *gorm.DB) *CommentDAO {
	return &CommentDAO{db: db}
}

func (d *CommentDAO) CreateComment(comment *model.Comment) error {
	return d.db.Create(comment).Error
}

func (d *CommentDAO) GetCommentsByPostID(postID uint) ([]model.Comment, error) {
	var comments []model.Comment
	err := d.db.Where("post_id = ?", postID).Order("id asc").Find(&comments).Error
	return comments, err
}