# News Service API 文档

## 1. 项目概述

News Service 是一个提供新闻内容管理和查询功能的服务，支持新闻的创建、更新、删除、查询以及分类和标签管理。

## 2. 基础信息

### 2.1 接口前缀
所有API接口均以 `/api/v1` 开头。

### 2.2 响应格式
所有接口统一使用标准JSON响应格式：

#### 成功响应
```json
{
  "code": 200,
  "message": "success",
  "data": {}
}
```

#### 错误响应
```json
{
  "code": 错误状态码,
  "message": "错误描述",
  "error": {
    "error": "具体错误信息"
  }
}
```

## 3. 分类管理 API

### 3.1 创建分类

**接口路径**：`POST /api/v1/categories`

**请求参数**：
```json
{
  "name": "分类名称",
  "description": "分类描述",
  "sort_order": 排序序号,
  "status": 状态值
}
```

**参数说明**：
- `name`：必填，分类名称，最大长度100
- `description`：选填，分类描述，最大长度500
- `sort_order`：选填，排序序号
- `status`：选填，状态值

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "技术",
    "description": "技术相关新闻",
    "sort_order": 1,
    "status": 1,
    "created_at": "2023-09-01T10:00:00Z",
    "updated_at": "2023-09-01T10:00:00Z"
  }
}
```

### 3.2 获取分类列表

**接口路径**：`GET /api/v1/categories`

**请求参数**：
- `page`：选填，页码，默认为1
- `pageSize`：选填，每页数量，默认为10
- `status`：选填，状态筛选

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "技术",
        "description": "技术相关新闻",
        "sort_order": 1,
        "status": 1,
        "created_at": "2023-09-01T10:00:00Z",
        "updated_at": "2023-09-01T10:00:00Z"
      },
      {
        "id": 2,
        "name": "财经",
        "description": "财经相关新闻",
        "sort_order": 2,
        "status": 1,
        "created_at": "2023-09-01T10:00:00Z",
        "updated_at": "2023-09-01T10:00:00Z"
      }
    ],
    "total": 2,
    "page": 1,
    "pageSize": 10
  }
}
```

### 3.3 获取分类详情

**接口路径**：`GET /api/v1/categories/{id}`

**请求参数**：
- `id`：必填，分类ID

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "技术",
    "description": "技术相关新闻",
    "sort_order": 1,
    "status": 1,
    "created_at": "2023-09-01T10:00:00Z",
    "updated_at": "2023-09-01T10:00:00Z"
  }
}
```

### 3.4 更新分类

**接口路径**：`PUT /api/v1/categories/{id}`

**请求参数**：
```json
{
  "name": "分类名称",
  "description": "分类描述",
  "sort_order": 排序序号,
  "status": 状态值
}
```

**参数说明**：
- `name`：必填，分类名称，最大长度100
- `description`：选填，分类描述，最大长度500
- `sort_order`：选填，排序序号
- `status`：选填，状态值

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "技术更新",
    "description": "技术相关新闻更新",
    "sort_order": 1,
    "status": 1,
    "created_at": "2023-09-01T10:00:00Z",
    "updated_at": "2023-09-02T10:00:00Z"
  }
}
```

### 3.5 删除分类

**接口路径**：`DELETE /api/v1/categories/{id}`

**请求参数**：
- `id`：必填，分类ID

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

## 4. 新闻管理 API

### 4.1 创建新闻

**接口路径**：`POST /api/v1/news`

**请求参数**：
```json
{
  "title": "新闻标题",
  "summary": "新闻摘要",
  "content": "新闻内容",
  "author": "作者",
  "source": "来源",
  "url": "原文链接",
  "category_id": 分类ID,
  "tag_ids": [标签ID列表],
  "cover_image": "封面图片URL",
  "status": 状态值,
  "is_featured": 是否推荐,
  "published_at": "发布时间"
}
```

**参数说明**：
- `title`：必填，新闻标题，最大长度200
- `summary`：选填，新闻摘要，最大长度500
- `content`：必填，新闻内容
- `author`：选填，作者，最大长度100
- `source`：选填，来源，最大长度200
- `url`：选填，原文链接，最大长度500
- `category_id`：必填，分类ID
- `tag_ids`：选填，标签ID列表
- `cover_image`：选填，封面图片URL，最大长度500
- `status`：选填，状态值（1:发布, 0:草稿, 2:下架）
- `is_featured`：选填，是否推荐
- `published_at`：选填，发布时间

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "title": "新闻标题",
    "summary": "新闻摘要",
    "content": "新闻内容",
    "author": "作者",
    "source": "来源",
    "url": "原文链接",
    "category": {
      "id": 1,
      "name": "技术",
      "description": "技术相关新闻",
      "sort_order": 1,
      "status": 1,
      "created_at": "2023-09-01T10:00:00Z",
      "updated_at": "2023-09-01T10:00:00Z"
    },
    "tags": [
      {
        "id": 1,
        "name": "科技",
        "color": "#000000",
        "createdAt": "2023-09-01T10:00:00Z",
        "updatedAt": "2023-09-01T10:00:00Z"
      }
    ],
    "cover_image": "封面图片URL",
    "view_count": 0,
    "like_count": 0,
    "comment_count": 0,
    "status": 1,
    "is_featured": false,
    "published_at": "2023-09-01T10:00:00Z",
    "created_at": "2023-09-01T10:00:00Z",
    "updated_at": "2023-09-01T10:00:00Z"
  }
}
```

### 4.2 获取新闻列表

**接口路径**：`GET /api/v1/news`

**请求参数**：
- `page`：选填，页码，默认为1
- `pageSize`：选填，每页数量，默认为10
- `category_id`：选填，分类筛选
- `status`：选填，状态筛选

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "title": "新闻标题",
        "summary": "新闻摘要",
        "content": "新闻内容",
        "author": "作者",
        "source": "来源",
        "url": "原文链接",
        "category": {
          "id": 1,
          "name": "技术",
          "description": "技术相关新闻",
          "sort_order": 1,
          "status": 1,
          "created_at": "2023-09-01T10:00:00Z",
          "updated_at": "2023-09-01T10:00:00Z"
        },
        "tags": [
          {
            "id": 1,
            "name": "科技",
            "color": "#000000",
            "createdAt": "2023-09-01T10:00:00Z",
            "updatedAt": "2023-09-01T10:00:00Z"
          }
        ],
        "cover_image": "封面图片URL",
        "view_count": 0,
        "like_count": 0,
        "comment_count": 0,
        "status": 1,
        "is_featured": false,
        "published_at": "2023-09-01T10:00:00Z",
        "created_at": "2023-09-01T10:00:00Z",
        "updated_at": "2023-09-01T10:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
}
```

### 4.3 获取新闻详情

**接口路径**：`GET /api/v1/news/{id}`

**请求参数**：
- `id`：必填，新闻ID

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "title": "新闻标题",
    "summary": "新闻摘要",
    "content": "新闻内容",
    "author": "作者",
    "source": "来源",
    "url": "原文链接",
    "category": {
      "id": 1,
      "name": "技术",
      "description": "技术相关新闻",
      "sort_order": 1,
      "status": 1,
      "created_at": "2023-09-01T10:00:00Z",
      "updated_at": "2023-09-01T10:00:00Z"
    },
    "tags": [
      {
        "id": 1,
        "name": "科技",
        "color": "#000000",
        "createdAt": "2023-09-01T10:00:00Z",
        "updatedAt": "2023-09-01T10:00:00Z"
      }
    ],
    "cover_image": "封面图片URL",
    "view_count": 0,
    "like_count": 0,
    "comment_count": 0,
    "status": 1,
    "is_featured": false,
    "published_at": "2023-09-01T10:00:00Z",
    "created_at": "2023-09-01T10:00:00Z",
    "updated_at": "2023-09-01T10:00:00Z"
  }
}
```

### 4.4 获取热门新闻

**接口路径**：`GET /api/v1/news/hot`

**请求参数**：
- `limit`：选填，获取数量，默认为10，最大100

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 1,
      "title": "热门新闻标题",
      "summary": "新闻摘要",
      "content": "新闻内容",
      "author": "作者",
      "source": "来源",
      "url": "原文链接",
      "category": {
        "id": 1,
        "name": "技术",
        "description": "技术相关新闻",
        "sort_order": 1,
        "status": 1,
        "created_at": "2023-09-01T10:00:00Z",
        "updated_at": "2023-09-01T10:00:00Z"
      },
      "tags": [
        {
          "id": 1,
          "name": "科技",
          "color": "#000000",
          "createdAt": "2023-09-01T10:00:00Z",
          "updatedAt": "2023-09-01T10:00:00Z"
        }
      ],
      "cover_image": "封面图片URL",
      "view_count": 100,
      "like_count": 50,
      "comment_count": 10,
      "status": 1,
      "is_featured": true,
      "published_at": "2023-09-01T10:00:00Z",
      "created_at": "2023-09-01T10:00:00Z",
      "updated_at": "2023-09-01T10:00:00Z"
    }
  ]
}
```

### 4.5 获取分类下的新闻

**接口路径**：`GET /api/v1/news/category/{category_id}`

**请求参数**：
- `category_id`：必填，分类ID
- `page`：选填，页码，默认为1
- `pageSize`：选填，每页数量，默认为10

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "title": "分类下的新闻标题",
        "summary": "新闻摘要",
        "content": "新闻内容",
        "author": "作者",
        "source": "来源",
        "url": "原文链接",
        "category": {
          "id": 1,
          "name": "技术",
          "description": "技术相关新闻",
          "sort_order": 1,
          "status": 1,
          "created_at": "2023-09-01T10:00:00Z",
          "updated_at": "2023-09-01T10:00:00Z"
        },
        "tags": [
          {
            "id": 1,
            "name": "科技",
            "color": "#000000",
            "createdAt": "2023-09-01T10:00:00Z",
            "updatedAt": "2023-09-01T10:00:00Z"
          }
        ],
        "cover_image": "封面图片URL",
        "view_count": 0,
        "like_count": 0,
        "comment_count": 0,
        "status": 1,
        "is_featured": false,
        "published_at": "2023-09-01T10:00:00Z",
        "created_at": "2023-09-01T10:00:00Z",
        "updated_at": "2023-09-01T10:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
}
```

### 4.6 获取标签下的新闻

**接口路径**：`GET /api/v1/news/tag/{tag_id}`

**请求参数**：
- `tag_id`：必填，标签ID
- `page`：选填，页码，默认为1
- `pageSize`：选填，每页数量，默认为10

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "title": "标签下的新闻标题",
        "summary": "新闻摘要",
        "content": "新闻内容",
        "author": "作者",
        "source": "来源",
        "url": "原文链接",
        "category": {
          "id": 1,
          "name": "技术",
          "description": "技术相关新闻",
          "sort_order": 1,
          "status": 1,
          "created_at": "2023-09-01T10:00:00Z",
          "updated_at": "2023-09-01T10:00:00Z"
        },
        "tags": [
          {
            "id": 1,
            "name": "科技",
            "color": "#000000",
            "createdAt": "2023-09-01T10:00:00Z",
            "updatedAt": "2023-09-01T10:00:00Z"
          }
        ],
        "cover_image": "封面图片URL",
        "view_count": 0,
        "like_count": 0,
        "comment_count": 0,
        "status": 1,
        "is_featured": false,
        "published_at": "2023-09-01T10:00:00Z",
        "created_at": "2023-09-01T10:00:00Z",
        "updated_at": "2023-09-01T10:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
}
```

### 4.7 搜索新闻

**接口路径**：`GET /api/v1/news/search`

**请求参数**：
- `keyword`：必填，搜索关键词
- `page`：选填，页码，默认为1
- `pageSize`：选填，每页数量，默认为10

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "title": "搜索到的新闻标题",
        "summary": "新闻摘要",
        "content": "包含关键词的新闻内容",
        "author": "作者",
        "source": "来源",
        "url": "原文链接",
        "category": {
          "id": 1,
          "name": "技术",
          "description": "技术相关新闻",
          "sort_order": 1,
          "status": 1,
          "created_at": "2023-09-01T10:00:00Z",
          "updated_at": "2023-09-01T10:00:00Z"
        },
        "tags": [
          {
            "id": 1,
            "name": "科技",
            "color": "#000000",
            "createdAt": "2023-09-01T10:00:00Z",
            "updatedAt": "2023-09-01T10:00:00Z"
          }
        ],
        "cover_image": "封面图片URL",
        "view_count": 0,
        "like_count": 0,
        "comment_count": 0,
        "status": 1,
        "is_featured": false,
        "published_at": "2023-09-01T10:00:00Z",
        "created_at": "2023-09-01T10:00:00Z",
        "updated_at": "2023-09-01T10:00:00Z"
      }
    ],
    "total": 1,
    "page": 1,
    "pageSize": 10
  }
}
```

### 4.8 更新新闻

**接口路径**：`PUT /api/v1/news/{id}`

**请求参数**：
```json
{
  "title": "新闻标题",
  "summary": "新闻摘要",
  "content": "新闻内容",
  "author": "作者",
  "source": "来源",
  "url": "原文链接",
  "category_id": 分类ID,
  "tag_ids": [标签ID列表],
  "cover_image": "封面图片URL",
  "status": 状态值,
  "is_featured": 是否推荐,
  "published_at": "发布时间"
}
```

**参数说明**：
- `title`：必填，新闻标题，最大长度200
- `summary`：选填，新闻摘要，最大长度500
- `content`：必填，新闻内容
- `author`：选填，作者，最大长度100
- `source`：选填，来源，最大长度200
- `url`：选填，原文链接，最大长度500
- `category_id`：必填，分类ID
- `tag_ids`：选填，标签ID列表
- `cover_image`：选填，封面图片URL，最大长度500
- `status`：选填，状态值（1:发布, 0:草稿, 2:下架）
- `is_featured`：选填，是否推荐
- `published_at`：选填，发布时间

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "title": "更新后的新闻标题",
    "summary": "更新后的新闻摘要",
    "content": "更新后的新闻内容",
    "author": "作者",
    "source": "来源",
    "url": "原文链接",
    "category": {
      "id": 1,
      "name": "技术",
      "description": "技术相关新闻",
      "sort_order": 1,
      "status": 1,
      "created_at": "2023-09-01T10:00:00Z",
      "updated_at": "2023-09-01T10:00:00Z"
    },
    "tags": [
      {
        "id": 1,
        "name": "科技",
        "color": "#000000",
        "createdAt": "2023-09-01T10:00:00Z",
        "updatedAt": "2023-09-01T10:00:00Z"
      }
    ],
    "cover_image": "封面图片URL",
    "view_count": 0,
    "like_count": 0,
    "comment_count": 0,
    "status": 1,
    "is_featured": false,
    "published_at": "2023-09-01T10:00:00Z",
    "created_at": "2023-09-01T10:00:00Z",
    "updated_at": "2023-09-02T10:00:00Z"
  }
}
```

### 4.9 删除新闻

**接口路径**：`DELETE /api/v1/news/{id}`

**请求参数**：
- `id`：必填，新闻ID

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

### 4.10 获取推荐新闻

**接口路径**：`GET /api/v1/news/featured`

**请求参数**：
- `limit`：选填，获取数量，默认为10，最大100

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 1,
      "title": "推荐新闻标题",
      "summary": "新闻摘要",
      "content": "新闻内容",
      "author": "作者",
      "source": "来源",
      "url": "原文链接",
      "category": {
        "id": 1,
        "name": "技术",
        "description": "技术相关新闻",
        "sort_order": 1,
        "status": 1,
        "created_at": "2023-09-01T10:00:00Z",
        "updated_at": "2023-09-01T10:00:00Z"
      },
      "tags": [
        {
          "id": 1,
          "name": "科技",
          "color": "#000000",
          "createdAt": "2023-09-01T10:00:00Z",
          "updatedAt": "2023-09-01T10:00:00Z"
        }
      ],
      "cover_image": "封面图片URL",
      "view_count": 50,
      "like_count": 20,
      "comment_count": 5,
      "status": 1,
      "is_featured": true,
      "published_at": "2023-09-01T10:00:00Z",
      "created_at": "2023-09-01T10:00:00Z",
      "updated_at": "2023-09-01T10:00:00Z"
    }
  ]
}
```

### 4.11 更新新闻浏览量

**接口路径**：`PUT /api/v1/news/{id}/view`

**请求参数**：
- `id`：必填，新闻ID

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

### 4.12 更新新闻点赞数

**接口路径**：`PUT /api/v1/news/{id}/like`

**请求参数**：
- `id`：必填，新闻ID
- `increment`：选填，是否增加点赞数，默认为true

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

## 5. 标签管理 API

### 5.1 创建标签

**接口路径**：`POST /api/v1/tags`

**请求参数**：
```json
{
  "name": "标签名称",
  "color": "标签颜色"
}
```

**参数说明**：
- `name`：必填，标签名称，最大长度50
- `color`：选填，标签颜色，最大长度20

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "科技",
    "color": "#000000",
    "createdAt": "2023-09-01T10:00:00Z",
    "updatedAt": "2023-09-01T10:00:00Z"
  }
}
```

### 5.2 获取标签列表

**接口路径**：`GET /api/v1/tags`

**请求参数**：
- `page`：选填，页码，默认为1
- `pageSize`：选填，每页数量，默认为10

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "科技",
        "color": "#000000",
        "createdAt": "2023-09-01T10:00:00Z",
        "updatedAt": "2023-09-01T10:00:00Z"
      },
      {
        "id": 2,
        "name": "财经",
        "color": "#FF0000",
        "createdAt": "2023-09-01T10:00:00Z",
        "updatedAt": "2023-09-01T10:00:00Z"
      }
    ],
    "total": 2,
    "page": 1,
    "pageSize": 10
  }
}
```

### 5.3 获取标签详情

**接口路径**：`GET /api/v1/tags/{id}`

**请求参数**：
- `id`：必填，标签ID

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "科技",
    "color": "#000000",
    "createdAt": "2023-09-01T10:00:00Z",
    "updatedAt": "2023-09-01T10:00:00Z"
  }
}
```

### 5.4 更新标签

**接口路径**：`PUT /api/v1/tags/{id}`

**请求参数**：
```json
{
  "name": "标签名称",
  "color": "标签颜色"
}
```

**参数说明**：
- `name`：必填，标签名称，最大长度50
- `color`：选填，标签颜色，最大长度20

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "科技更新",
    "color": "#000000",
    "createdAt": "2023-09-01T10:00:00Z",
    "updatedAt": "2023-09-02T10:00:00Z"
  }
}
```

### 5.5 删除标签

**接口路径**：`DELETE /api/v1/tags/{id}`

**请求参数**：
- `id`：必填，标签ID

**响应示例**：
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

## 6. 数据模型

### 6.1 分类模型 (Category)

| 字段名 | 类型 | 描述 |
|-------|------|------|
| id | uint | 主键 |
| name | string | 分类名称 (唯一，最大长度100) |
| description | string | 分类描述 (最大长度500) |
| sort_order | int | 排序序号 (默认0) |
| status | int | 状态 (默认1:启用, 0:禁用) |
| created_at | time.Time | 创建时间 |
| updated_at | time.Time | 更新时间 |
| deleted_at | time.Time | 删除时间 (软删除) |
| news | []News | 关联的新闻列表 |

### 6.2 新闻模型 (News)

| 字段名 | 类型 | 描述 |
|-------|------|------|
| id | uint | 主键 |
| title | string | 新闻标题 (最大长度200) |
| summary | string | 新闻摘要 (最大长度500) |
| content | string | 新闻内容 (长文本) |
| author | string | 作者 (最大长度100) |
| source | string | 来源 (最大长度200) |
| url | string | 原文链接 (最大长度500) |
| category_id | uint | 分类ID |
| category | Category | 关联的分类 |
| tags | []Tag | 关联的标签列表 |
| cover_image | string | 封面图片URL (最大长度500) |
| view_count | int | 浏览量 (默认0) |
| like_count | int | 点赞数 (默认0) |
| comment_count | int | 评论数 (默认0) |
| status | int | 状态 (默认1:发布, 0:草稿, 2:下架) |
| is_featured | bool | 是否推荐 (默认false) |
| published_at | time.Time | 发布时间 |
| created_at | time.Time | 创建时间 |
| updated_at | time.Time | 更新时间 |
| deleted_at | time.Time | 删除时间 (软删除) |
| news_images | []string | 新闻图片列表 (JSON格式) |
| news_files | []string | 新闻文件列表 (JSON格式) |
| external_links | []string | 外部链接列表 (JSON格式) |

### 6.3 标签模型 (Tag)

| 字段名 | 类型 | 描述 |
|-------|------|------|
| id | uint | 主键 |
| name | string | 标签名称 (唯一，最大长度50) |
| color | string | 标签颜色 (最大长度20) |
| created_at | time.Time | 创建时间 |
| updated_at | time.Time | 更新时间 |
| deleted_at | time.Time | 删除时间 (软删除) |
| news | []News | 关联的新闻列表 |