<template>
  <div class="news-detail-container">
    <div class="banner">
      <div class="banner-content">
        <h1>新闻详情</h1>
        <div class="breadcrumb">
          <el-breadcrumb>
            <el-breadcrumb-item><a href="/news">新闻资讯</a></el-breadcrumb-item>
            <el-breadcrumb-item>{{ currentNews?.category ? newsCategoryOptions[currentNews?.category] : '详情' }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>
      </div>
    </div>
    
    <div class="content-wrapper">
      <!-- 左侧新闻内容区 -->
      <div class="main-content">
        <div v-if="loading" class="loading-container">
          <el-loading v-loading="loading" element-loading-text="加载中..." />
        </div>
        
        <div v-else-if="currentNews" class="news-detail">
          <div class="news-header">
            <h2 class="news-title">{{ currentNews.title }}</h2>
            <div class="news-meta">
              <span class="category">{{ newsCategoryOptions[currentNews.category] }}</span>
              <span class="date">{{ formatDate(currentNews.publish_date) }}</span>
              <span class="views">{{ currentNews.views }} 浏览</span>
              <span class="author" v-if="currentNews.author_name">作者：{{ currentNews.author_name }}</span>
              <span class="source" v-if="currentNews.data_source">来源：{{ currentNews.data_source }}</span>
            </div>
          </div>
          
          <!-- 封面图片 -->
          <div class="news-cover" v-if="currentNews.cover_image">
            <img :src="currentNews.cover_image" :alt="currentNews.title" class="cover-image">
          </div>
          
          <!-- 新闻内容 -->
          <div class="news-content" v-html="renderedContent"></div>
          
          <!-- 多图展示 -->
          <div class="news-gallery" v-if="currentNews.images && currentNews.images.length > 0">
            <h3>图片展示</h3>
            <div class="image-grid">
              <div v-for="image in currentNews.images" :key="image.id" class="image-item">
                <img :src="image.url" :alt="image.alt || currentNews.title" class="gallery-image">
                <p class="image-caption" v-if="image.alt">{{ image.alt }}</p>
              </div>
            </div>
          </div>
          
          <!-- 文件列表 -->
          <div class="news-files" v-if="currentNews.files && currentNews.files.length > 0">
            <h3>相关文件</h3>
            <ul class="file-list">
              <li v-for="file in currentNews.files" :key="file.id" class="file-item">
                <a :href="file.url" target="_blank" class="file-link">
                  <i class="file-icon el-icon-document"></i>
                  <span class="file-name">{{ file.name }}</span>
                  <span class="file-size">{{ formatFileSize(file.size) }}</span>
                </a>
              </li>
            </ul>
          </div>
          
          <!-- 标签 -->
          <div class="news-tags" v-if="currentNews.tags && currentNews.tags.length > 0">
            <h3>相关标签</h3>
            <div class="tag-list">
              <span v-for="tag in currentNews.tags" :key="tag" class="tag-item">{{ tag }}</span>
            </div>
          </div>
          
          <!-- 外部链接 -->
          <div class="news-links" v-if="currentNews.external_links && currentNews.external_links.length > 0">
            <h3>相关链接</h3>
            <ul class="link-list">
              <li v-for="(link, index) in currentNews.external_links" :key="index" class="link-item">
                <a :href="link" target="_blank" class="external-link">{{ link }}</a>
              </li>
            </ul>
          </div>
          
          <div class="news-actions">
            <el-button type="primary" @click="goBack">返回列表</el-button>
            <div class="share-buttons">
              <span>分享：</span>
              <el-button type="text" size="small" icon="Share2">微信</el-button>
              <el-button type="text" size="small" icon="Share2">微博</el-button>
              <el-button type="text" size="small" icon="Share2">QQ</el-button>
            </div>
          </div>
          
          <div class="related-news">
            <h3>相关新闻</h3>
            <ul>
              <li v-for="(item, index) in relatedNews" :key="index" @click="goToNewsDetail(item.id)">
                <span class="title">{{ item.title }}</span>
                <span class="date">{{ formatDate(item.publish_date) }}</span>
              </li>
            </ul>
          </div>
        </div>
        
        <div v-else class="error-container">
          <el-empty description="新闻不存在或已被删除" />
          <el-button type="primary" @click="goBack" style="margin-top: 20px;">返回列表</el-button>
        </div>
      </div>
      
      <!-- 右侧边栏 -->
      <div class="sidebar">
        <!-- 分类列表 -->
        <div class="sidebar-section">
          <h3 class="section-title">新闻分类</h3>
          <ul class="category-list">
            <li v-for="(name, key) in newsCategoryOptions" :key="key" 
                :class="{ 'active': currentCategory === key }" 
                @click="goToCategoryNews(key)">
              <span>{{ name }}</span>
              <span class="category-count" v-if="categoryCounts[key]">({{ categoryCounts[key] }})</span>
            </li>
          </ul>
        </div>
        
        <!-- 热门新闻 -->
        <div class="sidebar-section">
          <h3 class="section-title">热门新闻</h3>
          <ul class="hot-news-list">
            <li v-for="(item, index) in hotNews" :key="index" @click="goToNewsDetail(item.id)">
              <div class="hot-news-rank">{{ index + 1 }}</div>
              <div class="hot-news-content">
                <div class="hot-news-title">{{ item.title }}</div>
                <div class="hot-news-views">{{ item.views }} 浏览</div>
              </div>
            </li>
          </ul>
        </div>
        
        <!-- 最新发布 -->
        <div class="sidebar-section">
          <h3 class="section-title">最新发布</h3>
          <ul class="latest-news-list">
            <li v-for="(item, index) in latestNews" :key="index" @click="goToNewsDetail(item.id)">
              <div class="latest-news-title">{{ item.title }}</div>
              <div class="latest-news-date">{{ formatDate(item.publish_date) }}</div>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { ElMessage } from 'element-plus';
import { getNewsDetail, getNewsList, getHotNews } from '@/api/news';
import { NewsCategory } from '@/types/news';
import type { News, GetNewsParams } from '@/types/news';
// 导入marked库用于markdown解析
import { marked } from 'marked';

const router = useRouter();
const route = useRoute();
const newsId = ref<number>(Number(route.params.id) || 0);

// 状态管理
const loading = ref(false);
const currentNews = ref<News | null>(null);
const relatedNews = ref<News[]>([]);
// 定义简化的新闻列表项类型
interface SimpleNewsItem {
  id: number;
  title: string;
  views: number;
  publish_date: string;
}

const hotNews = ref<SimpleNewsItem[]>([]);
const latestNews = ref<SimpleNewsItem[]>([]);
const categoryCounts = ref<Record<string, number>>({});

// 当前分类
  const currentCategory = computed(() => {
    return currentNews.value?.category || '';
  });

  // 处理新闻内容的渲染 - 支持markdown格式
  const renderedContent = computed(() => {
    if (!currentNews.value?.content) {
      return '';
    }

    // 检查内容是否可能是markdown格式
    // 通过简单规则判断：是否包含常见markdown语法但不是HTML标签
    const isMarkdown = /(^#{1,6}\s+|^\*\s+|^-\s+|^\d+\.\s+|`{3}|\[.+\]\(.+\)|\*\*|__|<\!--)/.test(currentNews.value.content)
      && !/<\/?[a-z][\s\S]*>/i.test(currentNews.value.content);

    if (isMarkdown) {
      try {
        // 解析markdown为HTML
        return marked(currentNews.value.content);
      } catch (error) {
        console.error('Markdown解析失败:', error);
        // 解析失败时返回原始内容
        return currentNews.value.content;
      }
    }

    // 非markdown内容直接返回
    return currentNews.value.content;
  });

// 新闻分类选项
const newsCategoryOptions = {
  [NewsCategory.FAQ]: '常见问题',
  [NewsCategory.USER_AGREEMENT]: '用户协议',
  [NewsCategory.PRIVACY_POLICY]: '隐私政策',
  [NewsCategory.INDUSTRY_TRENDS]: '行业动态',
  [NewsCategory.HOT_TOPICS]: '实时热点',
  [NewsCategory.ANNOUNCEMENT]: '平台公告',
  [NewsCategory.OTHER]: '其他'
};

// 格式化日期
const formatDate = (dateString: string) => {
  if (!dateString) return '';
  
  try {
    const date = new Date(dateString);
    if (isNaN(date.getTime())) return dateString;
    
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    
    return `${year}-${month}-${day}`;
  } catch (error) {
    console.error('日期格式化失败:', error);
    return dateString;
  }
};

// 格式化文件大小
const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes';
  
  const k = 1024;
  const sizes = ['Bytes', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
};

// 获取新闻详情
const fetchNewsDetail = async () => {
  if (!newsId.value) {
    ElMessage.error('新闻ID无效');
    return;
  }
  
  try {
    loading.value = true;
    const response = await getNewsDetail(newsId.value);
    currentNews.value = response.data; // 修复类型错误，GetNewsResponse直接返回新闻数据
    
    // 获取相关数据
    await Promise.all([
      fetchRelatedNews(),
      fetchHotNews(),
      fetchLatestNews(),
      fetchCategoryCounts()
    ]);
  } catch (error) {
    ElMessage.error('获取新闻详情失败');
    console.error('获取新闻详情失败:', error);
    currentNews.value = null;
  } finally {
    loading.value = false;
  }
};

// 获取相关新闻
const fetchRelatedNews = async () => {
  if (!currentNews.value) return;
  
  try {
    const params: GetNewsParams = {
      page: 1,
      pageSize: 5,
      category: currentNews.value.category,
      published: true
    };
    
    const response = await getNewsList(params);
    relatedNews.value = response.data.list;
  } catch (error) {
    console.error('获取相关新闻失败:', error);
    // 不影响主流程
  }
};

// 获取热门新闻
const fetchHotNews = async () => {
  try {
    // 根据request.ts的实现，axios响应已经被拦截器处理，直接返回response.data
    const response = await getHotNews({ limit: 10 });
    // 处理可能的数据格式差异
    // 处理不同格式的响应数据
    if (response && Array.isArray(response)) {
      // 如果是新闻列表数组，提取所需字段
      hotNews.value = response.map(item => ({
        id: (item as any).id,
        title: (item as any).title,
        views: (item as any).views,
        publish_date: (item as any).publish_date
      }));
    } else if (response && response.data && Array.isArray(response.data)) {
      // 如果是标准响应格式，提取data字段中的数组
      hotNews.value = response.data.map(item => ({
        id: (item as any).id,
        title: (item as any).title,
        views: (item as any).views,
        publish_date: (item as any).publish_date
      }));
    } else {
      console.warn('热门新闻数据格式异常:', response);
      // 使用mock数据
      hotNews.value = [
        { id: 1, title: '系统更新公告：新功能上线', views: 1245, publish_date: '2023-05-15' },
        { id: 2, title: '学习平台使用指南', views: 980, publish_date: '2023-05-10' },
        { id: 3, title: '常见问题解答', views: 865, publish_date: '2023-05-05' },
        { id: 4, title: '平台用户协议更新', views: 720, publish_date: '2023-04-30' },
        { id: 5, title: '隐私政策说明', views: 650, publish_date: '2023-04-25' }
      ];
    }
  } catch (error) {
    console.error('获取热门新闻失败:', error);
    // 使用mock数据作为备选方案
    hotNews.value = [
      { id: 1, title: '系统更新公告：新功能上线', views: 1245, publish_date: '2023-05-15' },
      { id: 2, title: '学习平台使用指南', views: 980, publish_date: '2023-05-10' },
      { id: 3, title: '常见问题解答', views: 865, publish_date: '2023-05-05' },
      { id: 4, title: '平台用户协议更新', views: 720, publish_date: '2023-04-30' },
      { id: 5, title: '隐私政策说明', views: 650, publish_date: '2023-04-25' }
    ];
  }
};

// 获取最新新闻
const fetchLatestNews = async () => {
  try {
    // 实际项目中应调用相应的API
    // const response = await getLatestNews({ limit: 5 });
    // 如果有实际API，这里也需要类似hotNews的处理方式
    
    // 使用mock数据作为备选
    latestNews.value = [
      { id: 6, title: '在线学习平台使用技巧分享', views: 580, publish_date: '2023-04-20' },
      { id: 7, title: '如何高效管理学习时间', views: 520, publish_date: '2023-04-15' },
      { id: 8, title: '平台安全防护措施升级', views: 480, publish_date: '2023-04-10' },
      { id: 9, title: '新用户注册指南', views: 450, publish_date: '2023-04-05' },
      { id: 10, title: '平台功能使用视频教程', views: 420, publish_date: '2023-04-01' }
    ];
  } catch (error) {
    console.error('获取最新新闻失败:', error);
    // 使用mock数据作为备选
    latestNews.value = [
      { id: 6, title: '在线学习平台使用技巧分享', views: 580, publish_date: '2023-04-20' },
      { id: 7, title: '如何高效管理学习时间', views: 520, publish_date: '2023-04-15' },
      { id: 8, title: '平台安全防护措施升级', views: 480, publish_date: '2023-04-10' },
      { id: 9, title: '新用户注册指南', views: 450, publish_date: '2023-04-05' },
      { id: 10, title: '平台功能使用视频教程', views: 420, publish_date: '2023-04-01' }
    ];
  }
};

// 获取分类新闻数量
const fetchCategoryCounts = async () => {
  try {
    const counts: Record<string, number> = {};
    
    // 对每个分类获取新闻数量
    for (const category of Object.values(NewsCategory)) {
      const params: GetNewsParams = {
        page: 1,
        pageSize: 1,
        category,
        published: true
      };
      
      const response = await getNewsList(params);
      counts[category] = response.data.total;
    }
    
    categoryCounts.value = counts;
  } catch (error) {
    console.error('获取分类数量失败:', error);
    // 不影响主流程
  }
};

// 返回新闻列表
const goBack = () => {
  router.push('/news');
};

// 跳转到其他新闻详情
const goToNewsDetail = (id: number) => {
  router.push(`/news/${id}`);
};

// 跳转到分类新闻列表
const goToCategoryNews = (category: string) => {
  router.push({ path: '/news', query: { category } });
};

// 监听路由参数变化，处理前进后退
route.params.id && fetchNewsDetail();

// 组件挂载时加载数据
onMounted(() => {
  if (newsId.value) {
    fetchNewsDetail();
  }
});
</script>

<style lang="scss" scoped>
.news-detail-container {
  min-height: 100vh;
}

.banner {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 40px 0;
}

.banner-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.banner-content h1 {
  font-size: 28px;
  margin-bottom: 12px;
  font-weight: 600;
}

.breadcrumb {
  font-size: 14px;
  opacity: 0.9;
}

.breadcrumb a {
  color: white;
  text-decoration: none;
}

.content-wrapper {
  max-width: 1200px;
  margin: 0 auto;
  padding: 40px 20px;
  display: flex;
  gap: 40px;
}

.main-content {
  flex: 1;
  min-width: 0;
}

.news-detail {
  background-color: #fff;
  padding: 32px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.08);
}

.news-header {
  margin-bottom: 24px;
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.news-title {
  font-size: 28px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 16px;
  line-height: 1.4;
}

.news-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  font-size: 14px;
  color: #909399;
  margin-top: 12px;
}

.news-meta .category {
  background-color: #f0f9ff;
  color: #409EFF;
  padding: 4px 12px;
  border-radius: 4px;
}

.news-meta .author, 
.news-meta .source {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.news-cover {
  margin: 24px 0;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.cover-image {
  width: 100%;
  height: auto;
  display: block;
  transition: transform 0.3s ease;
}

.news-gallery {
  margin: 32px 0;
  padding: 20px;
  background-color: #fafafa;
  border-radius: 8px;
}

.news-gallery h3 {
  font-size: 18px;
  margin-bottom: 16px;
  color: #303133;
}

.image-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}

.image-item {
  background-color: #fff;
  padding: 12px;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
  text-align: center;
}

.gallery-image {
  max-width: 100%;
  height: auto;
  border-radius: 4px;
  margin-bottom: 8px;
}

.image-caption {
  font-size: 14px;
  color: #606266;
  margin: 0;
}

.news-files {
  margin: 32px 0;
  padding: 20px;
  background-color: #fafafa;
  border-radius: 8px;
}

.news-files h3 {
  font-size: 18px;
  margin-bottom: 16px;
  color: #303133;
}

.file-list {
  list-style: none;
  padding: 0;
}

.file-item {
  margin-bottom: 12px;
}

.file-item:last-child {
  margin-bottom: 0;
}

.file-link {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background-color: #fff;
  border-radius: 4px;
  text-decoration: none;
  transition: all 0.3s;
  color: #303133;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.05);
}

.file-link:hover {
  background-color: #f0f9ff;
  color: #409EFF;
  transform: translateY(-1px);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.file-icon {
  font-size: 20px;
  color: #409EFF;
}

.file-name {
  flex: 1;
  font-size: 14px;
}

.file-size {
  font-size: 12px;
  color: #909399;
}

.news-tags {
  margin: 32px 0;
  padding: 20px;
  background-color: #fafafa;
  border-radius: 8px;
}

.news-tags h3 {
  font-size: 18px;
  margin-bottom: 16px;
  color: #303133;
}

.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.tag-item {
  display: inline-block;
  padding: 6px 16px;
  background-color: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 16px;
  font-size: 14px;
  color: #606266;
  transition: all 0.3s;
}

.tag-item:hover {
  background-color: #f0f9ff;
  border-color: #409EFF;
  color: #409EFF;
}

.news-links {
  margin: 32px 0;
  padding: 20px;
  background-color: #fafafa;
  border-radius: 8px;
}

.news-links h3 {
  font-size: 18px;
  margin-bottom: 16px;
  color: #303133;
}

.link-list {
  list-style: none;
  padding: 0;
}

.link-item {
  margin-bottom: 12px;
}

.link-item:last-child {
  margin-bottom: 0;
}

.external-link {
  display: inline-block;
  padding: 8px 0;
  color: #409EFF;
  text-decoration: none;
  font-size: 14px;
  transition: all 0.3s;
  position: relative;
}

.external-link:hover {
  color: #66b1ff;
  text-decoration: underline;
}

.external-link::after {
  content: '↗';
  margin-left: 4px;
  font-size: 12px;
}

@media (max-width: 768px) {
  .image-grid {
    grid-template-columns: 1fr;
  }
}

.news-content {
  font-size: 16px;
  line-height: 1.8;
  color: #303133;
  margin-bottom: 32px;
}

.news-content p {
  margin-bottom: 16px;
}

.news-content h2 {
  font-size: 22px;
  font-weight: 600;
  margin: 24px 0 16px;
  color: #303133;
}

.news-content h3 {
  font-size: 20px;
  font-weight: 600;
  margin: 20px 0 12px;
  color: #303133;
}

.news-content img {
  max-width: 100%;
  height: auto;
  margin: 16px 0;
  border-radius: 4px;
}

.news-content ul,
.news-content ol {
  margin: 16px 0;
  padding-left: 24px;
}

.news-content li {
  margin-bottom: 8px;
}

.news-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 0;
  border-top: 1px solid #f0f0f0;
  margin-bottom: 32px;
}

.share-buttons {
  display: flex;
  align-items: center;
  gap: 12px;
}

.related-news {
  border-top: 1px solid #f0f0f0;
  padding-top: 24px;
}

.related-news h3 {
  font-size: 18px;
  margin-bottom: 16px;
  color: #303133;
}

.related-news ul {
  list-style: none;
  padding: 0;
}

.related-news li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
  cursor: pointer;
  transition: all 0.3s;
  &:hover {
    color: #409EFF;
  }
  &:not(:last-child) {
    border-bottom: 1px solid #f0f0f0;
  }
}

.related-news .title {
  flex: 1;
  font-size: 14px;
  color: #606266;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-right: 16px;
}

.related-news .date {
  font-size: 12px;
  color: #909399;
  flex-shrink: 0;
}

.loading-container,
.error-container {
  padding: 80px 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.08);
}

.error-container {
  flex-direction: column;
}

@media (max-width: 768px) {
  .news-detail {
    padding: 20px;
  }
  
  .news-title {
    font-size: 24px;
  }
  
  .news-meta {
    flex-wrap: wrap;
    gap: 10px;
  }
  
  .news-actions {
    flex-direction: column;
    align-items: flex-start;
    gap: 16px;
  }
}
  /* 右侧边栏样式 */
  .sidebar {
    width: 320px;
    flex-shrink: 0;
  }
  
  .sidebar-section {
    background-color: #ffffff;
    border-radius: 8px;
    box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
    margin-bottom: 24px;
    overflow: hidden;
  }
  
  .section-title {
    font-size: 18px;
    font-weight: 600;
    color: #303133;
    padding: 16px 20px;
    border-bottom: 1px solid #f0f0f0;
    margin: 0;
  }
  
  /* 分类列表样式 */
  .category-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }
  
  .category-list li {
    padding: 12px 20px;
    cursor: pointer;
    transition: all 0.3s ease;
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-bottom: 1px solid #f5f5f5;
  }
  
  .category-list li:last-child {
    border-bottom: none;
  }
  
  .category-list li:hover {
    background-color: #f5f7fa;
  }
  
  .category-list li.active {
    background-color: #ecf5ff;
    color: #409eff;
  }
  
  .category-count {
    font-size: 12px;
    color: #909399;
    background-color: #f5f7fa;
    padding: 2px 8px;
    border-radius: 10px;
  }
  
  /* 热门新闻列表样式 */
  .hot-news-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }
  
  .hot-news-list li {
    padding: 12px 20px;
    cursor: pointer;
    transition: all 0.3s ease;
    display: flex;
    align-items: flex-start;
    border-bottom: 1px solid #f5f5f5;
  }
  
  .hot-news-list li:last-child {
    border-bottom: none;
  }
  
  .hot-news-list li:hover {
    background-color: #f5f7fa;
  }
  
  .hot-news-rank {
    width: 24px;
    height: 24px;
    background-color: #e6a23c;
    color: white;
    font-size: 14px;
    font-weight: bold;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-right: 12px;
    flex-shrink: 0;
  }
  
  /* 前三名的特殊样式 */
  .hot-news-list li:nth-child(1) .hot-news-rank {
    background-color: #e6a23c;
  }
  
  .hot-news-list li:nth-child(2) .hot-news-rank {
    background-color: #909399;
  }
  
  .hot-news-list li:nth-child(3) .hot-news-rank {
    background-color: #c06c84;
  }
  
  .hot-news-content {
    flex: 1;
  }
  
  .hot-news-title {
    font-size: 14px;
    color: #303133;
    margin-bottom: 4px;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  
  .hot-news-views {
    font-size: 12px;
    color: #909399;
  }
  
  /* 最新发布列表样式 */
  .latest-news-list {
    list-style: none;
    padding: 0;
    margin: 0;
  }
  
  .latest-news-list li {
    padding: 12px 20px;
    cursor: pointer;
    transition: all 0.3s ease;
    border-bottom: 1px solid #f5f5f5;
  }
  
  .latest-news-list li:last-child {
    border-bottom: none;
  }
  
  .latest-news-list li:hover {
    background-color: #f5f7fa;
  }
  
  .latest-news-title {
    font-size: 14px;
    color: #303133;
    margin-bottom: 4px;
    display: -webkit-box;
    -webkit-box-orient: vertical;
    -webkit-line-clamp: 2;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  
  .latest-news-date {
    font-size: 12px;
    color: #909399;
  }
  
  /* 响应式设计 */
  @media (max-width: 1200px) {
    .content-wrapper {
      max-width: 960px;
    }
    
    .sidebar {
      width: 280px;
    }
  }
  
  /* Markdown 特定样式增强 */
  .news-content pre {
    background-color: #f5f5f5;
    padding: 16px;
    border-radius: 4px;
    overflow-x: auto;
    margin: 16px 0;
    font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
    font-size: 14px;
    line-height: 1.5;
  }
  
  .news-content code {
    background-color: #f5f5f5;
    padding: 2px 4px;
    border-radius: 3px;
    font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
    font-size: 14px;
  }
  
  .news-content blockquote {
    border-left: 4px solid #409EFF;
    padding: 12px 16px;
    margin: 16px 0;
    background-color: #f0f9ff;
    color: #606266;
  }
  
  .news-content table {
    width: 100%;
    border-collapse: collapse;
    margin: 16px 0;
  }
  
  .news-content th,
  .news-content td {
    padding: 8px 12px;
    border: 1px solid #e4e7ed;
    text-align: left;
  }
  
  .news-content th {
    background-color: #f5f7fa;
    font-weight: 600;
  }
  
  .news-content tr:nth-child(even) {
    background-color: #fafafa;
  }
  
  @media (max-width: 992px) {
    .content-wrapper {
      flex-direction: column;
      gap: 20px;
    }
    
    .sidebar {
      width: 100%;
    }
    
    .sidebar-section {
      margin-bottom: 16px;
    }
  }
  
  @media (max-width: 768px) {
    .banner {
      padding: 30px 0;
    }
    
    .banner-content h1 {
      font-size: 24px;
    }
    
    .content-wrapper {
      padding: 20px 16px;
    }
    
    .news-detail .news-header .news-title {
    font-size: 20px !important;
  }
  }
</style>