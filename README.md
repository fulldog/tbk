# 淘宝客佣金系统

基于 Go + Gin + MySQL 的淘宝客佣金系统。用户可以输入商品名称、关键词或商品链接，系统会检索淘宝、天猫、京东、拼多多四个平台的商品、优惠券和佣金信息，并按预估佣金倒序返回。

## 功能

- 公共搜索接口：`POST /api/v1/search`
- 用户注册登录：`POST /api/v1/auth/register`、`POST /api/v1/auth/login`
- 商品详情接口：`GET /api/v1/products/:platform/:item_id`
- 管理后台 API：用户列表、用户佣金明细、平台配置
- zap 记录原始请求、响应、状态码和响应时间
- 平台适配器支持 mock 和真实 HTTP 客户端两种模式

## 启动

1. 创建 MySQL 数据库：

```sql
CREATE DATABASE tbk DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

2. 执行迁移：

```bash
mysql -uroot -p tbk < migrations/001_init.sql
```

3. 配置环境变量或修改本地配置文件：

```bash
export MYSQL_DSN='root:password@tcp(127.0.0.1:3306)/tbk?charset=utf8mb4&parseTime=True&loc=Local'
export JWT_SECRET='replace-with-random-secret'
export ADMIN_MOBILE='13800000000'
export ADMIN_PASSWORD='change-me'
```

4. 启动服务：

```bash
go run ./cmd/server -config configs/config.yaml
```

## 搜索示例

```bash
curl -X POST http://127.0.0.1:8080/api/v1/search \
  -H 'Content-Type: application/json' \
  -d '{"query":"运动鞋","limit":5}'
```

默认配置中四个平台均为 `mock: true`，可以直接跑通聚合、排序、日志和响应格式。准备好各平台签名与字段映射后，将对应平台的 `mock` 改为 `false` 并配置密钥。

## 管理后台

后台接口统一使用 Bearer Token，且用户角色必须为 `admin`。
启动时配置 `ADMIN_MOBILE` 和 `ADMIN_PASSWORD` 会自动创建首个管理员；如果该手机号已存在，则不会覆盖原用户。

- `GET /admin/users`
- `GET /admin/users/:id/commissions`
- `GET /admin/platforms`
- `PUT /admin/platforms/:platform`

## 测试

```bash
go test ./...
```
