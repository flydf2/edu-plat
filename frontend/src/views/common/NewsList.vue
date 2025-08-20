<template>
  <div class="news-list-container">
    <div class="banner">
      <div class="banner-content">
        <h1>新闻资讯</h1>
        <p>获取最新的平台公告、行业动态和常见问题解答</p>
      </div>
    </div>
    
    <div class="main-content">
      <div class="sidebar">
        <div class="category-filter">
          <h3>新闻分类</h3>
          <ul>
            <li :class="{ 'active': currentCategory === '' }" @click="setCategory('')">全部</li>
            <li v-for="(category, key) in newsCategoryOptions" :key="key" :class="{ 'active': currentCategory === key }" @click="setCategory(key)">
              {{ category }}
            </li>
          </ul>
        </div>
        
        <div class="hot-news">
          <h3>热门新闻</h3>
          <ul>
            <li v-for="(item, index) in hotNews" :key="index" @click="goToNewsDetail(item.id)">
              <span class="rank">{{ index + 1 }}</span>
              <span class="title">{{ item.title }}</span>
            </li>
          </ul>
        </div>
      </div>
      
      <div class="news-content">
        <div class="search-bar">
          <el-input
            v-model="keyword"
            placeholder="搜索新闻"
            prefix-icon="Search"
            @keyup.enter="fetchNews"
          />
          <el-button type="primary" @click="fetchNews">搜索</el-button>
        </div>
        
        <div class="news-list">
          <div v-for="news in newsList" :key="news.id" class="news-item" @click="goToNewsDetail(news.id)">
            <div class="news-item-content">
              <!-- 封面图片 -->
              <div v-if="news.cover_image" class="news-cover">
                <img :src="news.cover_image" :alt="news.title" class="cover-image">
              </div>
              
              <div class="news-text-content">
                <h2 class="news-title">{{ news.title }}</h2>
                <p class="news-excerpt">{{ news.summary }}</p>
                <div class="news-meta">
                  <span class="category">{{ newsCategoryOptions[news.category] }}</span>
                  <span class="date">{{ formatDate(news.publish_date) }}</span>
                  <span class="views">{{ news.views }} 浏览</span>
                  <span class="author" v-if="news.author_name">作者：{{ news.author_name }}</span>
                </div>
                
                <!-- 标签展示 -->
                <div class="news-tags" v-if="news.tags && news.tags.length > 0">
                  <span v-for="tag in news.tags.slice(0, 3)" :key="tag" class="tag-item">{{ tag }}</span>
                  <span v-if="news.tags.length > 3" class="tag-more">+{{ news.tags.length - 3 }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
        
        <!-- 分页控件 -->
        <div class="pagination-container">
          <el-pagination
            v-model:current-page="pagination.currentPage"
            v-model:page-size="pagination.pageSize"
            :page-sizes="[10, 20, 50]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="totalCount"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
        
        <!-- 加载状态 -->
        <div v-if="loading" class="loading-container">
          <el-loading v-loading="loading" element-loading-text="加载中..." />
        </div>
        
        <!-- 无数据状态 -->
        <div v-if="!loading && newsList.length === 0" class="empty-container">
          <el-empty description="暂无相关新闻" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import { getNewsList } from '@/api/news';
import { NewsCategory } from '@/types/news';
import type { News, GetNewsParams } from '@/types/news';

const router = useRouter();

// 状态管理
const loading = ref(false);
const newsList = ref<News[]>([]);
const hotNews = ref<News[]>([]);
const totalCount = ref(0);
const currentCategory = ref('');
const keyword = ref('');
const pagination = ref({
  currentPage: 1,
  pageSize: 10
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

// 生成摘要（保留原有函数以兼容可能的调用）
// eslint-disable-next-line @typescript-eslint/no-unused-vars
const _generateExcerpt = (content: string, length: number = 150) => {
  // 移除HTML标签
  const plainText = content.replace(/<[^>]*>/g, '');
  // 移除多余的空格和换行
  const trimmedText = plainText.trim().replace(/\s+/g, ' ');
  // 截取指定长度的文本
  if (trimmedText.length > length) {
    return trimmedText.slice(0, length) + '...';
  }
  return trimmedText;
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

// 获取新闻列表
const fetchNews = async () => {
  try {
    loading.value = true;
    const params: GetNewsParams = {
      page: pagination.value.currentPage,
      pageSize: pagination.value.pageSize,
      keyword: keyword.value || undefined,
      category: currentCategory.value as NewsCategory | undefined,
      published: true // 只获取已发布的新闻
    };
    
    const response = await getNewsList(params);
    newsList.value = response.data.list;
    totalCount.value = response.data.total;
  } catch (error) {
    ElMessage.error('获取新闻列表失败');
    console.error('获取新闻列表失败:', error);
  } finally {
    loading.value = false;
  }
};

// 获取热门新闻
const fetchHotNews = async () => {
  try {
    const response = await getNewsList({
      page: 1,
      pageSize: 5,
      published: true,
      // 假设API支持按浏览量排序，实际项目中可能需要调整
      // sortBy: 'views',
      // sortOrder: 'desc'
    });
    hotNews.value = response.data.list;
  } catch (error) {
    console.error('获取热门新闻失败:', error);
    // 不影响主流程
  }
};

// 设置分类
const setCategory = (category: string) => {
  currentCategory.value = category;
  pagination.value.currentPage = 1;
  fetchNews();
};

// 处理分页大小变化
const handleSizeChange = (size: number) => {
  pagination.value.pageSize = size;
  fetchNews();
};

// 处理当前页变化
const handleCurrentChange = (current: number) => {
  pagination.value.currentPage = current;
  fetchNews();
};

// 跳转到新闻详情
const goToNewsDetail = (id: number) => {
  router.push(`/news/${id}`);
};

// 组件挂载时加载数据
onMounted(() => {
  fetchNews();
  fetchHotNews();
});
</script>

<style lang="scss" scoped>
.news-list-container {
  min-height: 100vh;
}

.banner {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 60px 0;
  text-align: center;
}

.banner-content {
  max-width: 800px;
  margin: 0 auto;
}

.banner-content h1 {
  font-size: 36px;
  margin-bottom: 16px;
  font-weight: 600;
}

.banner-content p {
  font-size: 18px;
  opacity: 0.9;
}

.main-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 40px 20px;
  display: flex;
  gap: 40px;
}

.sidebar {
  width: 280px;
  flex-shrink: 0;
}

.category-filter {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.08);
  margin-bottom: 24px;
}

.category-filter h3 {
  font-size: 18px;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid #f0f0f0;
}

.category-filter ul {
  list-style: none;
  padding: 0;
}

.category-filter li {
  padding: 10px 0;
  cursor: pointer;
  transition: all 0.3s;
  color: #606266;
  &:hover {
    color: #409EFF;
  }
  &.active {
    color: #409EFF;
    font-weight: 500;
  }
}

.hot-news {
  background-color: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.08);
}

.hot-news h3 {
  font-size: 18px;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid #f0f0f0;
}

.hot-news ul {
  list-style: none;
  padding: 0;
}

.hot-news li {
  display: flex;
  align-items: flex-start;
  padding: 10px 0;
  cursor: pointer;
  transition: all 0.3s;
  &:hover {
    color: #409EFF;
  }
}

.hot-news .rank {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  background-color: #f5f5f5;
  border-radius: 4px;
  margin-right: 10px;
  font-size: 12px;
  color: #606266;
}

.hot-news .title {
  flex: 1;
  font-size: 14px;
  color: #606266;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.news-content {
  flex: 1;
}

.search-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
}

.search-bar .el-input {
  flex: 1;
}

.news-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.news-item {
  background-color: #fff;
  padding: 24px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.08);
  cursor: pointer;
  transition: all 0.3s;
  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.12);
  }
}

.news-item-content {
  display: flex;
  gap: 20px;
  align-items: flex-start;
}

.news-cover {
  flex-shrink: 0;
  width: 180px;
  height: 120px;
  border-radius: 6px;
  overflow: hidden;
  background-color: #f5f5f5;
}

.cover-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.news-item:hover .cover-image {
  transform: scale(1.05);
}

.news-text-content {
  flex: 1;
  min-width: 0;
}

.news-title {
  font-size: 20px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 12px;
  line-height: 1.4;
  transition: color 0.3s ease;
}

.news-item:hover .news-title {
  color: #409EFF;
}

.news-excerpt {
  font-size: 14px;
  color: #606266;
  line-height: 1.6;
  margin-bottom: 16px;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
}

.news-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  font-size: 13px;
  color: #909399;
  margin-bottom: 8px;
  gap: 12px;
}

.news-meta .category {
  background-color: #f0f9ff;
  color: #409EFF;
  padding: 2px 8px;
  border-radius: 4px;
}

.news-meta .author {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.news-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.tag-item {
  display: inline-block;
  padding: 2px 10px;
  background-color: #f0f0f0;
  border-radius: 12px;
  font-size: 12px;
  color: #606266;
}

.tag-more {
  display: inline-block;
  font-size: 12px;
  color: #909399;
}

@media (max-width: 768px) {
  .news-item-content {
    flex-direction: column;
  }
  
  .news-cover {
    width: 100%;
    height: 180px;
  }
  
  .news-title {
    font-size: 16px;
  }
}

.pagination-container {
  margin-top: 32px;
  display: flex;
  justify-content: flex-end;
}

.loading-container,
.empty-container {
  padding: 60px 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

@media (max-width: 1024px) {
  .main-content {
    flex-direction: column;
  }
  
  .sidebar {
    width: 100%;
  }
  
  .category-filter ul {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }
  
  .category-filter li {
    padding: 6px 12px;
    background-color: #f5f5f5;
    border-radius: 4px;
  }
}
</style>