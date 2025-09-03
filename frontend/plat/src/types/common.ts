/**
 * 通用类型定义
 */

/**
 * 分类对象接口
 */
export interface Category {
  id: number;
  name: string;
  description: string;
  status: number;
  created_at: string;
  updated_at: string;
}

/**
 * 分类响应接口
 */
export interface CategoryResponse {
  success: boolean;
  message: string;
  data?: Category;
}

/**
 * 分类列表响应接口
 */
export interface CategoryListResponse {
  total: number;
  page: number;
  pageSize: number;
  list: Category[];
}

/**
 * 创建分类请求数据
 */
export interface CreateCategoryRequest {
  name: string;
  description?: string;
  status?: number;
}

/**
 * 更新分类请求数据
 */
export interface UpdateCategoryRequest extends CreateCategoryRequest {
  id: number;
}

/**
 * 标签对象接口
 */
export interface Tag {
  id: number;
  name: string;
  description: string;
  created_at: string;
  updated_at: string;
}

/**
 * 标签响应接口
 */
export interface TagResponse {
  success: boolean;
  message: string;
  data?: Tag;
}

/**
 * 标签列表响应接口
 */
export interface TagListResponse {
  total: number;
  page: number;
  pageSize: number;
  list: Tag[];
}

/**
 * 创建标签请求数据
 */
export interface CreateTagRequest {
  name: string;
  description?: string;
}

/**
 * 更新标签请求数据
 */
export interface UpdateTagRequest extends CreateTagRequest {
  id: number;
}

/**
 * 删除标签响应数据
 */
export interface DeleteTagResponse {
  success: boolean;
  message: string;
}

/**
 * 搜索新闻请求参数
 */
export interface SearchNewsParams {
  keyword: string;
  page?: number;
  pageSize?: number;
  category?: number;
}

/**
 * 新闻点赞请求参数
 */
export interface LikeNewsParams {
  action: 'like' | 'unlike';
}