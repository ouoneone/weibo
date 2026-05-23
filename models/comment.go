package models

import (
	"time"
	"gorm.io/gorm"
)

// Comment 评论模型
type Comment struct {
	ID        int64          `gorm:"primaryKey;autoIncrement;comment:评论ID"`
	Content   string         `gorm:"type:text;not null;comment:评论内容"`
	UserID    int64          `gorm:"not null;index:idx_user_id;comment:评论者ID"`
	PostID    int64          `gorm:"not null;index:idx_post_id;comment:所属文章ID"`
	CreatedBy *int64         `gorm:"comment:创建人ID"`
	CreatedAt time.Time      `gorm:"autoCreateTime;comment:创建时间"`
	UpdatedBy *int64         `gorm:"comment:更新人ID"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;comment:更新时间"`
	Version   int            `gorm:"not null;default:1;comment:乐观锁版本号"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间，NULL=未删除"`

	// 关联关系
	User User `gorm:"foreignKey:UserID"`
	Post Post `gorm:"foreignKey:PostID"`
}