package dao

import (
	"forum-go/model"
	"gorm.io/gorm"
)

type PostDAO struct {
	db *gorm.DB
}

func NewPostDAO(db *gorm.DB) *PostDAO {
	return &PostDAO{db: db}
}

func (d *PostDAO) CreatePost(post *model.Post) error {
	return d.db.Create(post).Error
}

func (d *PostDAO) GetPostList() ([]model.Post, error) {
	var posts []model.Post
	err := d.db.Find(&posts).Error
	return posts, err
}

func (d *PostDAO) GetPostByID(id uint) (*model.Post, error) {
	var post model.Post
	err := d.db.First(&post, id).Error
	return &post, err
}

func (d *PostDAO) DeletePost(id uint) error {
	return d.db.Delete(&model.Post{}, id).Error
}