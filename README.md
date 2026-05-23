# Weibo 博客系统

基于 Go + Gin + GORM + MySQL + JWT 的个人博客系统后端 API。

## 运行环境

- Go 1.26+
- MySQL 5.7+ / 8.0+

## 依赖安装

```bash
go mod download
```

## 数据库配置

修改 `config.yaml` 中的 MySQL 连接信息：

```yaml
database:
  host: localhost
  port: 3306
  user: root
  password: "your_password"
  dbname: weibo
  charset: utf8mb4
```

程序启动时会自动创建数据库表，无需手动建表。

## 启动

```bash
mkdir -p logs
go run main.go
```

服务默认监听 `http://localhost:8080`。

## 接口概览

| 接口 | 方法 | 认证 |
|------|------|------|
| `/api/register` | POST | 否 |
| `/api/login` | POST | 否 |
| `/api/profile` | GET | 是 |
| `/api/posts` | GET | 否 |
| `/api/posts/:id` | GET | 否 |
| `/api/posts` | POST | 是 |
| `/api/posts/:id` | PUT | 是（仅作者） |
| `/api/posts/:id` | DELETE | 是（仅作者） |
| `/api/posts/:id/comments` | GET | 否 |
| `/api/posts/:id/comments` | POST | 是 |

认证方式：请求头 `Authorization: Bearer <token>`，登录接口返回 JWT token。

## 统一响应格式

```json
// 成功
{"code": 0, "message": "success", "data": {...}}

// 失败
{"code": 400, "message": "error description", "data": null}
...
```