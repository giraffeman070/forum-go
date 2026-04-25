package model
import "time"

type Post struct {	
	ID uint `gorm:"primaryKey" json:"id"`
	Title string `gorm:"not null" json:"title"`
	Content string `gorm:"type:text" json:"content"`
	UserID uint `gorm:"not null" json:"user_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`}


func (Post) TableName() string {
	return "posts"
}