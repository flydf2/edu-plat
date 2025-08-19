# 用户服务 - 待审核教师认证申请列表接口

## 接口描述
获取待审核教师认证申请列表，支持分页和搜索功能

## 请求地址
`GET /api/v1/teachers/certifications/pending`

## 请求参数
| 参数名    | 类型   | 位置   | 描述                     | 必须 | 示例值   |
|-----------|--------|--------|--------------------------|------|----------|
| page      | number | query  | 页码，默认为1            | 否   | 1        |
| pageSize  | number | query  | 每页条数，默认为10       | 否   | 10       |
| query     | string | query  | 搜索关键词，可选         | 否   | 张三     |

## 响应参数
| 参数名   | 类型   | 描述                     |
|----------|--------|--------------------------|
| code     | number | 状态码，200表示成功      |
| message  | string | 响应信息                 |
| data     | object | 响应数据                 |
| items    | array  | 待审核教师认证申请列表   |
| total    | number | 总记录数                 |
| page     | number | 当前页码                 |
| size     | number | 每页条数                 |

## 响应示例
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "items": [
      {
        "id": 123,
        "name": "张三",
        "email": "zhangsan@example.com",
        "phone": "13800138000",
        "subjects": ["数学", "物理"],
        "applyTime": "2023-06-15T08:30:00Z",
        "status": "pending"
      }
    ],
    "total": 1,
    "page": 1,
    "size": 10
  }
}
```

## 错误响应
```json
{
  "code": 500,
  "message": "获取待审核列表失败",
  "errors": {
    "error": "数据库连接错误"
  }
}
```

## 权限要求
需要管理员权限

## 接口变更记录
- 2023-06-15: 初始创建接口