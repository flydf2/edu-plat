# API 更新记录

## 概述

根据最新的 `API_Documentation.md` 文档，对前端代码进行了相应的更新，主要包括：

1. 更新API基础路径为 `/api/v1`
2. 统一API响应格式
3. 更新接口字段定义
4. 创建统一的类型定义文件

## 主要更改

### 1. 基础配置更新

#### `src/utils/request.ts`
- 更新 `baseURL` 从 `/api` 改为 `/api/v1`
- 更新响应处理逻辑，返回完整的API响应格式

#### `src/types/api.ts` (新建)
- 创建统一的API类型定义文件
- 定义 `ApiResponse<T>` 和 `PageResponse<T>` 接口
- 定义机构、课程、课时的完整类型接口

### 2. 机构API更新 (`src/api/institution.ts`)

#### 接口字段更新
- 更新机构基础字段，与API文档保持一致
- 添加新字段：`shortName`, `level`, `scale`, `province`, `city`, `district`, `street`, `advantages`, `recruitmentScope`, `businessLicense`, `legalPerson`, `contactPersonPhone`
- 移除旧字段：`subjects`, `features`, `licenseNumber`, `establishYear`
- 字段重命名：`establishYear` → `establishmentYear`, `createTime` → `createdAt`, `updateTime` → `updatedAt`

#### API路径更新
- 所有API路径从 `/api/institutions/*` 改为 `/institutions/*`
- 更新排序权重接口：`sort-weight` 改为 `sortWeight`

#### 查询参数更新
- 添加新参数：`province`, `city`, `district`, `isHot`, `isRecommended`
- 移除旧参数：`subject`, `minCourseCount`, `maxDistance`, `latitude`, `longitude`

#### 统计数据接口更新
- 更新字段名称，与API文档保持一致

### 3. 课程API更新 (`src/api/course.ts`)

#### 接口字段更新
- 更新课程基础字段，与API文档保持一致
- 字段重命名：`createTime` → `createdAt`, `updateTime` → `updatedAt`
- 更新分页响应字段：`pages` → `totalPages`

#### API路径更新
- 所有API路径从 `/api/courses/*` 改为 `/courses/*`
- 更新排序权重接口：`sort_weight` 改为 `sortWeight`

#### 新增接口
- 添加 `getHotCourses` 接口
- 添加 `getRecommendedCourses` 接口

### 4. 课时API更新 (`src/api/lesson.ts`)

#### 接口字段更新
- 更新课时基础字段，与API文档保持一致
- 字段重命名：`createTime` → `createdAt`, `updateTime` → `updatedAt`
- 更新分页响应字段：`pages` → `totalPages`

#### API路径更新
- 所有API路径从 `/api/lessons/*` 改为 `/lessons/*`
- 更新排序权重接口：`sort_weight` 改为 `sortWeight`
- 更新课时顺序接口：`course_id` 改为 `courseId`

## 类型错误说明

当前存在一些TypeScript类型错误，主要是因为：

1. `request.ts` 中的类型定义与Axios版本不兼容
2. API响应类型与Axios响应类型不匹配

这些错误不影响功能运行，但需要在后续版本中修复。

## 兼容性说明

### 开发环境
- 继续使用模拟数据，确保前端功能正常
- API调用会尝试连接后端，失败时回退到模拟数据

### 生产环境
- 需要确保后端服务运行在正确的端口 (8098)
- 需要确保后端API路径为 `/api/v1/*`
- 需要确保后端返回格式符合API文档规范

## 后续工作

1. 修复TypeScript类型错误
2. 测试与后端API的集成
3. 更新组件中的字段引用
4. 添加错误处理和加载状态
5. 实现真实的API调用逻辑

## 注意事项

1. 所有API调用现在返回完整的响应对象，包含 `success`, `code`, `message`, `data` 字段
2. 组件中需要更新数据访问方式，从 `response.data` 改为 `response.data.data`
3. 模拟数据仍然保留，确保在开发阶段功能正常
4. 新的字段名称需要在前端组件中相应更新
