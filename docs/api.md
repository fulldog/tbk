# API 说明

## 统一响应

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

## 搜索商品

`POST /api/v1/search`

请求：

```json
{
  "query": "运动鞋",
  "limit": 10
}
```

响应中的 `products` 已按 `estimated_commission` 倒序排列。

## 用户登录

`POST /api/v1/auth/login`

请求：

```json
{
  "mobile": "13800000000",
  "password": "123456"
}
```

响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "token": "jwt-token",
    "user": {}
  }
}
```

## 管理后台

后台接口需要：

```http
Authorization: Bearer <jwt-token>
```

并且 JWT 中用户角色必须是 `admin`。
