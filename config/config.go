package config

// Config 应用配置
type Config struct {
	Database DatabaseConfig `yaml:"database" json:"database"`
	JWTSecret string       `yaml:"jwt_secret" json:"jwt_secret"`
}