# 学生报名接口响应数据结构文档

## 接口概述
`getStudentEnrollments`接口位于`/System/Volumes/Data/webcode/service-edt-plat/frontend/src/api/enrollment.ts`文件第132-140行，用于获取学生的课程报名信息。

## 接口定义
```typescript
getStudentEnrollments: (studentId: number) => {
  return enrollmentRequest<{
    list: Enrollment[],
    total: number
  }>({
    url: `/api/v1/courses/students/${studentId}`,
    method: 'get'
  })
},
```

## 实际返回数据结构
根据提供的API响应数据，实际返回结构如下：

```typescript
{
  code: number,
  message: string,
  data: {
    list: [{
      ID: number,
      CreatedAt: string,
      UpdatedAt: string,
      DeletedAt: null | string,
      created_at: string,
      updated_at: string,
      deleted_at: null | string,
      id: number,
      user_id: number,
      course_id: number,
      order_id: number,
      status: string,
      expires_at: string,
      course: {
        ID: number,
        CreatedAt: string,
        UpdatedAt: string,
        DeletedAt: null | string,
        created_at: string,
        updated_at: string,
        deleted_at: null | string,
        id: number,
        title: string,
        description: string,
        cover_image: string,
        price: number,
        original_price: number,
        category_id: number,
        teacher_id: number,
        level: string,
        duration: number,
        status: string,
        start_date: string,
        end_date: string
      }
    }],
    page: number,
    pageSize: number,
    total: number
  }
}
```

## 字段说明

### 顶级字段
- `code`: 响应状态码（200表示成功）
- `message`: 响应消息
- `data`: 包含报名数据的对象

### data字段
- `list`: 报名记录数组
- `page`: 当前页码
- `pageSize`: 每页记录数
- `total`: 总记录数

### Enrollment字段（list中的元素）
- `ID`: 数据库ID
- `CreatedAt`: 创建时间（UTC格式）
- `UpdatedAt`: 更新时间（UTC格式）
- `DeletedAt`: 删除时间（UTC格式，null表示未删除）
- `created_at`: 创建时间（本地格式）
- `updated_at`: 更新时间（本地格式）
- `deleted_at`: 删除时间（本地格式，null表示未删除）
- `id`: 报名ID
- `user_id`: 学生ID
- `course_id`: 课程ID
- `order_id`: 订单ID
- `status`: 报名状态（如'active'表示激活）
- `expires_at`: 过期时间
- `course`: 课程详情对象

### Course字段
- `ID`: 课程数据库ID
- `CreatedAt`: 课程创建时间（UTC格式）
- `UpdatedAt`: 课程更新时间（UTC格式）
- `DeletedAt`: 课程删除时间（UTC格式，null表示未删除）
- `created_at`: 课程创建时间（本地格式）
- `updated_at`: 课程更新时间（本地格式）
- `deleted_at`: 课程删除时间（本地格式，null表示未删除）
- `id`: 课程ID
- `title`: 课程标题
- `description`: 课程描述
- `cover_image`: 课程封面图片URL
- `price`: 课程价格
- `original_price`: 课程原价
- `category_id`: 课程分类ID
- `teacher_id`: 授课教师ID
- `level`: 课程难度（如'beginner', 'intermediate'）
- `duration`: 课程时长（分钟）
- `status`: 课程状态
- `start_date`: 课程开始时间
- `end_date`: 课程结束时间

## 类型定义建议
基于实际返回数据，建议更新`Enrollment`接口定义如下：

```typescript
interface Enrollment {
  ID: number;
  CreatedAt: string;
  UpdatedAt: string;
  DeletedAt: null | string;
  created_at: string;
  updated_at: string;
  deleted_at: null | string;
  id: number;
  user_id: number;
  course_id: number;
  order_id: number;
  status: string;
  expires_at: string;
  course: Course;
}

interface Course {
  ID: number;
  CreatedAt: string;
  UpdatedAt: string;
  DeletedAt: null | string;
  created_at: string;
  updated_at: string;
  deleted_at: null | string;
  id: number;
  title: string;
  description: string;
  cover_image: string;
  price: number;
  original_price: number;
  category_id: number;
  teacher_id: number;
  level: string;
  duration: number;
  status: string;
  start_date: string;
  end_date: string;
}
```

## 注意事项
1. 响应数据中同时包含了UTC格式和本地格式的时间字段，使用时需注意区分。
2. `DeletedAt`和`deleted_at`字段可能为null，表示记录未被删除。
3. 接口返回的`data`对象中包含分页信息（`page`, `pageSize`, `total`），使用时需考虑分页需求。