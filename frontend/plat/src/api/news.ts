/**
 * 新闻API
 * 文档地址: /System/Volumes/Data/webcode/service-edt-plat/frontend/docs/api/news-service_api.md
 */
import type {
  GetNewsParams,
  GetNewsResponse,
  GetNewsDetailResponse,
  CreateNewsRequest,
  UpdateNewsRequest,
  NewsResponse,
  DeleteNewsResponse,
  HealthCheckResponse
} from '@/types/news';
import type {
  CategoryResponse,
  CategoryListResponse,
  CreateCategoryRequest,
  UpdateCategoryRequest,
  TagResponse,
  TagListResponse,
  CreateTagRequest,
  UpdateTagRequest,
  DeleteTagResponse,
  SearchNewsParams,
  LikeNewsParams
} from '@/types/common';
import request from '@/utils/request';

/**
 * 健康检查
 * @returns 健康检查结果
 */
export const healthCheck = async () => {
  return request.get<HealthCheckResponse>('/api/v1/health');
};

// 分类管理 API

/**
 * 创建分类
 * @param data 分类数据
 * @returns 创建结果
 */
export const createCategory = async (data: CreateCategoryRequest) => {
  return request.post<CategoryResponse>('/api/v1/categories', data);
};

/**
 * 获取分类列表
 * @param params 查询参数
 * @returns 分类列表
 */
export const getCategoryList = async (params?: { page?: number; pageSize?: number; status?: number }) => {
  return request.get<CategoryListResponse>('/api/v1/categories', { params });
};

/**
 * 获取分类详情
 * @param id 分类ID
 * @returns 分类详情
 */
export const getCategoryDetail = async (id: number) => {
  return request.get<CategoryResponse>(`/api/v1/categories/${id}`);
};

/**
 * 更新分类
 * @param id 分类ID
 * @param data 分类数据
 * @returns 更新结果
 */
export const updateCategory = async (id: number, data: UpdateCategoryRequest) => {
  return request.put<CategoryResponse>(`/api/v1/categories/${id}`, data);
};

/**
 * 删除分类
 * @param id 分类ID
 * @returns 删除结果
 */
export const deleteCategory = async (id: number) => {
  return request.delete<{ code: number; message: string; data: null }>(`/api/v1/categories/${id}`);
};

// 新闻管理 API

/**
 * 创建新闻
 * @param data 新闻数据
 * @returns 创建结果
 */
export const createNews = async (data: CreateNewsRequest) => {
  return request.post<NewsResponse>('/api/v1/news', data);
};

/**
 * 获取新闻列表
 * @param params 查询参数
 * @returns 新闻列表
 */
export const getNewsList = async (params?: GetNewsParams) => {
  return request.get<GetNewsResponse>('/api/v1/news', { params });
};

/**
 * 获取新闻详情
 * @param id 新闻ID
 * @returns 新闻详情
 */
export const getNewsDetail = async (id: number) => {
  return request.get<GetNewsDetailResponse>(`/api/v1/news/${id}`);
};

/**
 * 获取热门新闻
 * @param params 查询参数
 * @returns 热门新闻列表
 */
export const getHotNews = async (params?: { limit?: number }) => {
  return request.get<NewsResponse[]>(`/api/v1/news/hot`, { params });
};

/**
 * 获取分类下的新闻
 * @param categoryId 分类ID
 * @param params 查询参数
 * @returns 分类下的新闻列表
 */
export const getNewsByCategory = async (categoryId: number, params?: { page?: number; pageSize?: number }) => {
  return request.get<GetNewsResponse>(`/api/v1/news/category/${categoryId}`, { params });
};

/**
 * 获取标签下的新闻
 * @param tagId 标签ID
 * @param params 查询参数
 * @returns 标签下的新闻列表
 */
export const getNewsByTag = async (tagId: number, params?: { page?: number; pageSize?: number }) => {
  return request.get<GetNewsResponse>(`/api/v1/news/tag/${tagId}`, { params });
};

/**
 * 搜索新闻
 * @param params 搜索参数
 * @returns 搜索结果
 */
export const searchNews = async (params: SearchNewsParams) => {
  return request.get<GetNewsResponse>(`/api/v1/news/search`, { params });
};

/**
 * 更新新闻
 * @param id 新闻ID
 * @param data 新闻数据
 * @returns 更新结果
 */
export const updateNews = async (id: number, data: UpdateNewsRequest) => {
  return request.put<NewsResponse>(`/api/v1/news/${id}`, data);
};

/**
 * 删除新闻
 * @param id 新闻ID
 * @returns 删除结果
 */
export const deleteNews = async (id: number) => {
  return request.delete<DeleteNewsResponse>(`/api/v1/news/${id}`);
};

/**
 * 获取推荐新闻
 * @param params 查询参数
 * @returns 推荐新闻列表
 */
export const getFeaturedNews = async (params?: { limit?: number }) => {
  return request.get<NewsResponse[]>(`/api/v1/news/featured`, { params });
};

/**
 * 更新新闻浏览量
 * @param id 新闻ID
 * @returns 操作结果
 */
export const updateNewsView = async (id: number) => {
  return request.put<{ code: number; message: string; data: null }>(`/api/v1/news/${id}/view`);
};

/**
 * 更新新闻点赞数
 * @param id 新闻ID
 * @param params 操作参数
 * @returns 操作结果
 */
export const updateNewsLike = async (id: number, params?: LikeNewsParams) => {
  return request.put<{ code: number; message: string; data: null }>(`/api/v1/news/${id}/like`, { params });
};

/**
 * 发布新闻
 * @param id 新闻ID
 * @returns 发布结果
 */
export const publishNews = async (id: number) => {
  return request.put<NewsResponse>(`/api/v1/news/${id}/publish`);
};

/**
 * 取消发布新闻
 * @param id 新闻ID
 * @returns 取消发布结果
 */
export const unpublishNews = async (id: number) => {
  return request.put<NewsResponse>(`/api/v1/news/${id}/unpublish`);
};

// 标签管理 API

/**
 * 创建标签
 * @param data 标签数据
 * @returns 创建结果
 */
export const createTag = async (data: CreateTagRequest) => {
  return request.post<TagResponse>('/api/v1/tags', data);
};

/**
 * 获取标签列表
 * @param params 查询参数
 * @returns 标签列表
 */
export const getTagList = async (params?: { page?: number; pageSize?: number; keyword?: string }) => {
  return request.get<TagListResponse>('/api/v1/tags', { params });
};

/**
 * 获取标签详情
 * @param id 标签ID
 * @returns 标签详情
 */
export const getTagDetail = async (id: number) => {
  return request.get<TagResponse>(`/api/v1/tags/${id}`);
};

/**
 * 更新标签
 * @param id 标签ID
 * @param data 标签数据
 * @returns 更新结果
 */
export const updateTag = async (id: number, data: UpdateTagRequest) => {
  return request.put<TagResponse>(`/api/v1/tags/${id}`, data);
};

/**
 * 删除标签
 * @param id 标签ID
 * @returns 删除结果
 */
export const deleteTag = async (id: number) => {
  return request.delete<DeleteTagResponse>(`/api/v1/tags/${id}`);
};