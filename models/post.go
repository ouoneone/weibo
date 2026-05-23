package models

import (
	"time"
	"gorm.io/gorm"
)

// Post 文章模型
type Post struct {
	ID        int64          `gorm:"primaryKey;autoIncrement;comment:文章ID"`
	Title     string         `gorm:"type:varchar(200);not null;comment:文章标题"`
	Content   string         `gorm:"type:text;comment:文章内容"`
	UserID    int64          `gorm:"not null;index:idx_user_id;comment:作者ID"`
	CreatedBy *int64         `gorm:"comment:创建人ID"`
	CreatedAt time.Time      `gorm:"autoCreateTime;comment:创建时间"`
	UpdatedBy *int64         `gorm:"comment:更新人ID"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;comment:更新时间"`
	Version   int            `gorm:"not null;default:1;comment:乐观锁版本号"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间，NULL=未删除"`

	// 关联关系
	User     User      `gorm:"foreignKey:UserID"`
	Comments []Comment `gorm:"foreignKey:PostID"`
}