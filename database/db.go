package database

import (
	"fmt"
	"log/slog"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"weibo/config"
	"weibo/models"
)

var DB *gorm.DB

// slogWriter 适配slog到GORM的logger.Writer接口
type slogWriter struct{}

func (w slogWriter) Printf(format string, args ...interface{}) {
	slog.Info(fmt.Sprintf(format, args...))
}

// InitDB 初始化数据库连接
func InitDB(cfg *config.Config) error {
	// 构建数据源名称 (DSN)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
		cfg.Database.Charset,
	)

	// 配置GORM日志，通过slog输出
	gormLogger := logger.New(
		slogWriter{},
		logger.Config{
			SlowThreshold:             0,            // 慢SQL阈值(禁用)
			LogLevel:                  logger.Warn,  // 只记录警告及以上级别
			IgnoreRecordNotFoundError: true,         // 忽略记录未找到错误
			Colorful:                  false,        // 不使用彩色打印
		},
	)

	// 连接数据库
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return fmt.Errorf("failed to connect database: %v", err)
	}

	DB = db

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %v", err)
	}
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.Database.ConnMaxLifetime) * time.Second)

	slog.Info("database connected successfully",
		"max_idle_conns", cfg.Database.MaxIdleConns,
		"max_open_conns", cfg.Database.MaxOpenConns,
		"conn_max_lifetime", cfg.Database.ConnMaxLifetime,
	)
	return nil
}

// AutoMigrateTables 自动迁移表结构
func AutoMigrateTables() error {
	err := DB.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.Comment{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate database tables: %v", err)
	}

	slog.Info("database tables migrated successfully")
	return nil
}