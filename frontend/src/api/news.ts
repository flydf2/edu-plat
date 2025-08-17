/**
 * 新闻API
 * 文档地址: /System/Volumes/Data/webcode/service-edt-plat/frontend/docs/api/news_api.md
 */
import type {
  GetNewsParams,
  GetNewsResponse,
  GetNewsDetailResponse,
  CreateNewsRequest,
  UpdateNewsRequest,
  NewsResponse,
  DeleteNewsResponse,
  HealthCheckResponse,
  News
} from '@/types/news';
import { NewsCategory } from '@/types/news';
import request from '@/utils/request';

// 模拟数据生成函数
const generateMockNews = (id: number): News => {
  const categories = Object.values(NewsCategory);
  const category = categories[Math.floor(Math.random() * categories.length)];
  const titles = [
    '教育平台全新升级公告',
    '2023年度教育行业发展趋势分析',
    '如何有效提升在线学习效率',
    '平台用户协议更新说明',
    '数据隐私保护政策解读',
    '最新行业研究报告发布',
    '常见问题解答：账号安全篇',
    '在线教育的未来发展方向'
  ];
  const title = titles[Math.floor(Math.random() * titles.length)];
  const authors = ['教育专家', '平台管理员', '行业分析师', '技术团队', '内容编辑'];
  const author = authors[Math.floor(Math.random() * authors.length)];
  const sources = ['官方发布', '行业研究中心', '平台数据部', '合作伙伴提供'];
  const source = sources[Math.floor(Math.random() * sources.length)];
  const tags = ['教育', '在线学习', '平台公告', '行业动态', '用户指南', '技术更新', '数据分析'];
  
  // 随机选择3-5个标签
  const selectedTags = [...tags].sort(() => 0.5 - Math.random()).slice(0, Math.floor(Math.random() * 3) + 3);
  
  // 生成随机日期（过去3个月内）
  const now = new Date();
  const randomDays = Math.floor(Math.random() * 90);
  const publishDate = new Date(now.getTime() - randomDays * 24 * 60 * 60 * 1000);
  const createdDate = new Date(publishDate.getTime() - Math.floor(Math.random() * 7) * 24 * 60 * 60 * 1000);
  
  // 格式化日期
  const formatDate = (date: Date) => {
    return date.toISOString().split('T')[0];
  };
  
  return {
    id,
    title,
    content: `<p>这是一篇关于${title}的详细内容。本文将深入探讨相关主题，为读者提供有价值的信息和见解。</p><p>随着教育行业的不断发展，我们面临着许多新的机遇和挑战。通过本文，您将了解到最新的行业动态和最佳实践。</p><h3>主要内容概述</h3><ul><li>行业最新趋势分析</li><li>实用技巧和方法分享</li><li>常见问题解答</li><li>未来发展预测</li></ul><p>我们希望本文能够为您提供有价值的参考，帮助您更好地理解和应对当前教育领域的各种问题。</p><p>如有任何疑问或建议，欢迎随时联系我们的客服团队。</p>`,
    summary: `本文主要讨论了${title}的相关内容，包括最新趋势、实用技巧和未来发展方向。`,
    category,
    is_published: true,
    publish_date: formatDate(publishDate),
    created_at: formatDate(createdDate),
    updated_at: formatDate(new Date()),
    views: Math.floor(Math.random() * 10000),
    cover_image: `https://picsum.photos/id/${id + 10}/800/450`,
    images: [
      { id: 1, url: `https://picsum.photos/id/${id + 20}/800/500`, alt: '新闻图片1', order: 1 },
      { id: 2, url: `https://picsum.photos/id/${id + 30}/800/500`, alt: '新闻图片2', order: 2 }
    ],
    files: [
      { id: 1, name: '相关研究报告.pdf', url: '#', size: 2048, type: 'application/pdf' },
      { id: 2, name: '数据统计表格.xlsx', url: '#', size: 1024, type: 'application/vnd.ms-excel' }
    ],
    tags: selectedTags,
    external_links: ['https://example.com/related-news-1', 'https://example.com/related-news-2'],
    author_name: author,
    data_source: source
  };
};

// 生成模拟新闻列表
const generateMockNewsList = (params?: GetNewsParams): GetNewsResponse => {
  const page = params?.page || 1;
  const pageSize = params?.pageSize || 10;
  const total = 50; // 模拟总共有50条新闻
  const list: News[] = [];
  
  // 生成当前页的新闻数据
  for (let i = 0; i < pageSize; i++) {
    const id = (page - 1) * pageSize + i + 1;
    if (id <= total) {
      list.push(generateMockNews(id));
    }
  }
  
  return {
    total,
    page,
    pageSize,
    list
  };
};

// 模拟API延迟
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

/**
 * 健康检查
 * @returns 健康检查结果
 */
export const healthCheck = async () => {
  return request.get<HealthCheckResponse>('/api/v1/health');
};

/**
 * 获取新闻列表
 * @param params 查询参数
 * @returns 新闻列表
 */
export const getNewsList = async (params?: GetNewsParams) => {
  // 使用模拟数据代替实际API调用
  await delay(500); // 模拟网络延迟
  
  // 根据参数过滤模拟数据
  let mockData = generateMockNewsList(params);
  
  // 应用关键词过滤
  if (params?.keyword) {
    const keyword = params.keyword.toLowerCase();
    mockData.list = mockData.list.filter(news => 
      news.title.toLowerCase().includes(keyword) || 
      news.content.toLowerCase().includes(keyword) || 
      news.summary.toLowerCase().includes(keyword)
    );
    mockData.total = mockData.list.length;
  }
  
  // 应用分类过滤
  if (params?.category) {
    mockData.list = mockData.list.filter(news => news.category === params.category);
    mockData.total = mockData.list.length;
  }
  
  // 应用发布状态过滤
  if (params?.published !== undefined) {
    mockData.list = mockData.list.filter(news => news.is_published === params.published);
    mockData.total = mockData.list.length;
  }
  
  return mockData;
};

/**
 * 获取新闻详情
 * @param id 新闻ID
 * @returns 新闻详情
 */
export const getNewsDetail = async (id: number) => {
  // 使用模拟数据代替实际API调用
  await delay(300); // 模拟网络延迟
  
  const mockNews = generateMockNews(id);
  return {
    data: mockNews
  };
};

/**
 * 创建新闻
 * @param data 新闻数据
 * @returns 创建结果
 */
export const createNews = async (data: CreateNewsRequest) => {
  return request.post<NewsResponse>('/api/v1/news', data);
};

/**
 * 更新新闻
 * @param data 新闻数据
 * @returns 更新结果
 */
export const updateNews = async (data: UpdateNewsRequest) => {
  return request.put<NewsResponse>(`/api/v1/news/${data.id}`, data);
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

/**
 * 增加新闻浏览量
 * @param id 新闻ID
 * @returns 操作结果
 */
export const incrementNewsViews = async (id: number) => {
  return request.put<{ success: boolean }>(`/api/v1/news/${id}/views`);
};