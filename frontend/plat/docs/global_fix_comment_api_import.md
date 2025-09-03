# 修复评论API导入路径问题

## 问题描述
在CourseDetail.vue文件中，评论API的导入路径不正确，导致Vite无法解析模块：
```
[plugin:vite:import-analysis] Failed to resolve import "@/api/comment/index" from "src/views/student/CourseDetail.vue". Does the file exist?
```

## 问题分析
1. 检查项目结构后发现，评论API实际位于`@/api/comment.ts`文件中
2. 代码中错误地尝试从`@/api/comment/index`导入，而该路径不存在

## 解决方案
将导入路径从`@/api/comment/index`修改为`@/api/comment`：
```diff
- import { commentAPI } from '@/api/comment/index'
- import type { Comment } from '@/api/comment/index'
+ import { commentAPI } from '@/api/comment'
+ import type { Comment } from '@/api/comment'
```

## 验证结果
- 服务器成功启动，没有再报告导入错误
- 浏览器中没有发现相关错误

## 修复日期
2023-11-15