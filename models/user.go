package models

import (
	"time"
	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        int64          `gorm:"primaryKey;autoIncrement;comment:用户ID"`
	Username  string         `gorm:"type:varchar(50);not null;uniqueIndex:uk_username;comment:用户名"`
	Password  string         `gorm:"type:varchar(255);not null;comment:密码（加密存储）"`
	Email     string         `gorm:"type:varchar(100);not null;uniqueIndex:uk_email;comment:邮箱"`
	CreatedBy *int64         `gorm:"comment:创建人ID"`
	CreatedAt time.Time      `gorm:"autoCreateTime;comment:创建时间"`
	UpdatedBy *int64         `gorm:"comment:更新人ID"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;comment:更新时间"`
	Version   int            `gorm:"not null;default:1;comment:乐观锁版本号"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:软删除时间，NULL=未删除"`

	// 关联关系
	Posts    []Post    `gorm:"foreignKey:UserID"`
	Comments []Comment `gorm:"foreignKey:UserID"`
}