# 课程服务 - 用户创建课程列表接口

## 功能描述
新增接口，允许当前登录用户获取自己创建的课程列表，支持分页、关键字查询和状态筛选。

## 实现细节
1. **路由添加**：在受保护路由组中添加了`/user/created`路由
2. **处理函数**：实现了`GetUserCreatedCourses`方法，该方法：
   - 从上下文中获取用户ID
   - 处理分页参数（page, pageSize）
   - 处理查询参数（keyword, status）
   - 使用`GetCourseList`方法获取用户创建的课程
   - 支持关键字搜索（标题和描述）
3. **响应格式**：遵循项目标准响应格式，包含课程列表、总数、页码和每页大小

## 接口参数
- **分页参数**：
  - page: 页码，默认为1
  - pageSize: 每页数量，默认为10
- **查询参数**：
  - keyword: 搜索关键字，可选
  - status: 课程状态，可选

## 调用示例
```
GET /courses/user/created?page=1&pageSize=10&keyword=编程&status=published
```

## 响应示例
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "title": "Python编程基础",
        "description": "入门级Python编程课程",
        "status": "published",
        "created_at": "2023-05-15T10:00:00Z",
        "updated_at": "2023-05-15T10:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
}
```