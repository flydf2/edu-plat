/**
 * 新闻分类枚举
 */
export enum NewsCategory {
  FAQ = 'faq',           // 常见问题
  USER_AGREEMENT = 'user_agreement',  // 用户协议
  PRIVACY_POLICY = 'privacy_policy',  // 隐私政策
  INDUSTRY_TRENDS = 'industry_trends',  // 行业动态
  HOT_TOPICS = 'hot_topics',  // 实时热点
  ANNOUNCEMENT = 'announcement',  // 平台公告
  OTHER = 'other'  // 其他
}

/**
 * 新闻图片接口
 */
export interface NewsImage {
  id: number;
  url: string;
  alt: string;
  order: number;
}

/**
 * 新闻文件接口
 */
export interface NewsFile {
  id: number;
  name: string;
  url: string;
  size: number;
  type: string;
}

/**
 * 新闻对象接口
 */
export interface News {
  id: number;
  title: string;
  content: string;
  summary: string; // 简述
  category: NewsCategory;
  is_published: boolean;
  publish_date: string;
  created_at: string;
  updated_at: string;
  views: number;
  cover_image: string; // 封面图片
  images: NewsImage[]; // 多图
  files: NewsFile[]; // 文件
  tags: string[]; // 标签
  external_links: string[]; // 外部链接
  author_name: string; // 作者名称
  data_source: string; // 数据来源
}

/**
 * 获取新闻列表请求参数
 */
export interface GetNewsParams {
  page?: number;
  pageSize?: number;
  category?: NewsCategory;
  keyword?: string;
  published?: boolean;
}

/**
 * 获取新闻列表响应数据
 */
export interface GetNewsResponse {
  total: number;
  page: number;
  pageSize: number;
  list: News[];
}

/**
 * 获取新闻详情响应数据
 */
export interface GetNewsDetailResponse extends News {
}

/**
 * 创建新闻请求数据
 */
export interface CreateNewsRequest {
  title: string;
  content: string;
  category: NewsCategory;
  is_published: boolean;
  publish_date?: string;
}

/**
 * 更新新闻请求数据
 */
export interface UpdateNewsRequest extends CreateNewsRequest {
  id: number;
}

/**
 * 响应数据通用接口
 */
export interface NewsResponse {
  success: boolean;
  message: string;
  data?: News;
}

/**
 * 删除新闻响应数据
 */
export interface DeleteNewsResponse {
  success: boolean;
  message: string;
}

/**
 * 健康检查响应数据
 */
export interface HealthCheckResponse {
  status: string;
  message: string;
}