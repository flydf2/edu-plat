<template>
  <div class="news-detail-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>新闻详情</span>
          <el-button type="primary" size="small" @click="editNews">
            <i class="el-icon-edit"></i> 编辑
          </el-button>
        </div>
      </template>
      
      <div v-if="newsDetail" class="news-content">
        <!-- 新闻基本信息 -->
        <div class="news-header">
          <h1 class="news-title">{{ newsDetail.title }}</h1>
          <div class="news-meta">
            <span class="meta-item">
              <i class="el-icon-folder"></i>
              <span>{{ newsCategoryOptions[newsDetail.category] }}</span>
            </span>
            <span class="meta-item">
              <i class="el-icon-calendar"></i>
              <span>{{ formatDate(newsDetail.publish_date) }}</span>
            </span>
            <span class="meta-item">
              <i class="el-icon-eye"></i>
              <span>{{ newsDetail.views }} 浏览</span>
            </span>
            <span class="meta-item">
              <i class="el-icon-time"></i>
              <span>{{ formatDate(newsDetail.updated_at, true) }}</span>
            </span>
            <span class="meta-item">
              <el-tag :type="newsDetail.is_published ? 'success' : 'warning'">
                {{ newsDetail.is_published ? '已发布' : '未发布' }}
              </el-tag>
            </span>
          </div>
        </div>
        
        <!-- 新闻内容 -->
        <div class="news-body" v-html="newsDetail.content"></div>
        
        <!-- 操作按钮 -->
        <div class="news-actions">
          <el-button type="primary" @click="backToList">返回列表</el-button>
          <el-button :type="newsDetail.is_published ? 'danger' : 'success'" @click="handlePublishToggle">
            {{ newsDetail.is_published ? '取消发布' : '发布' }}
          </el-button>
          <el-button type="danger" @click="handleDelete">删除</el-button>
        </div>
      </div>
      
      <!-- 加载中 -->
      <div v-else-if="loading" class="loading-container">
        <el-loading v-loading="loading" element-loading-text="加载中..." />
      </div>
      
      <!-- 加载失败 -->
      <div v-else class="error-container">
        <el-empty description="无法加载新闻详情"></el-empty>
        <el-button type="primary" @click="loadNewsDetail">重新加载</el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { ElMessage, ElMessageBox } from 'element-plus';
import { getNewsDetail, deleteNews, publishNews, unpublishNews, incrementNewsViews } from '@/api/news';
import { NewsCategory } from '@/types/news';
import type { News } from '@/types/news';

const router = useRouter();
const route = useRoute();
const newsId = computed(() => {
  const id = route.params.id;
  return id ? Number(id) : null;
});

// 状态管理
const loading = ref(false);
const newsDetail = ref<News | null>(null);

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
const formatDate = (dateString: string, showTime: boolean = false) => {
  if (!dateString) return '';
  
  try {
    const date = new Date(dateString);
    if (isNaN(date.getTime())) return dateString;
    
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    
    if (showTime) {
      const hours = String(date.getHours()).padStart(2, '0');
      const minutes = String(date.getMinutes()).padStart(2, '0');
      const seconds = String(date.getSeconds()).padStart(2, '0');
      return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`;
    }
    
    return `${year}-${month}-${day}`;
  } catch (error) {
    console.error('日期格式化失败:', error);
    return dateString;
  }
};

// 加载新闻详情
const loadNewsDetail = async () => {
  if (!newsId.value) {
    ElMessage.error('无效的新闻ID');
    router.push('/admin/news');
    return;
  }
  
  try {
    loading.value = true;
    const response = await getNewsDetail(newsId.value);
    newsDetail.value = response;
    
    // 增加浏览量
    try {
      await incrementNewsViews(newsId.value);
      // 更新本地浏览量
      if (newsDetail.value) {
        newsDetail.value.views += 1;
      }
    } catch (error) {
      console.error('增加浏览量失败:', error);
      // 不影响主流程
    }
  } catch (error) {
    ElMessage.error('加载新闻详情失败');
    console.error('加载新闻详情失败:', error);
    newsDetail.value = null;
  } finally {
    loading.value = false;
  }
};

// 编辑新闻
const editNews = () => {
  if (newsId.value) {
    router.push({ name: 'AdminNewsEdit', params: { id: newsId.value } });
  }
};

// 返回列表
const backToList = () => {
  router.push('/admin/news');
};

// 处理发布/取消发布
const handlePublishToggle = async () => {
  if (!newsId.value || !newsDetail.value) return;
  
  try {
    loading.value = true;
    if (newsDetail.value.is_published) {
      await unpublishNews(newsId.value);
      newsDetail.value.is_published = false;
      ElMessage.success('新闻取消发布成功');
    } else {
      await publishNews(newsId.value);
      newsDetail.value.is_published = true;
      ElMessage.success('新闻发布成功');
    }
  } catch (error) {
    ElMessage.error(`操作失败: ${(error as Error).message || '未知错误'}`);
  } finally {
    loading.value = false;
  }
};

// 处理删除
const handleDelete = async () => {
  if (!newsId.value) return;
  
  try {
    await ElMessageBox.confirm('确定要删除这条新闻吗？删除后将无法恢复。', '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    });
    
    loading.value = true;
    await deleteNews(newsId.value);
    ElMessage.success('新闻删除成功');
    router.push('/admin/news');
  } catch (error) {
    if ((error as Error).message !== 'cancel') {
      ElMessage.error(`删除失败: ${(error as Error).message || '未知错误'}`);
    }
  } finally {
    loading.value = false;
  }
};

// 组件挂载时加载新闻详情
onMounted(() => {
  loadNewsDetail();
});
</script>

<style lang="scss" scoped>
.news-detail-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.news-content {
  max-width: 800px;
  margin: 0 auto;
}

.news-header {
  margin-bottom: 24px;
  padding-bottom: 16px;
  border-bottom: 1px solid #e4e7ed;
}

.news-title {
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 16px;
  color: #303133;
}

.news-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  color: #606266;
  font-size: 14px;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
}

.news-body {
  font-size: 16px;
  line-height: 1.8;
  color: #303133;
  padding: 16px 0;
  
  // 正文样式
  p {
    margin-bottom: 16px;
  }
  
  h2 {
    font-size: 20px;
    margin: 24px 0 16px;
    color: #303133;
  }
  
  h3 {
    font-size: 18px;
    margin: 20px 0 14px;
    color: #303133;
  }
  
  ul, ol {
    margin-left: 24px;
    margin-bottom: 16px;
  }
  
  li {
    margin-bottom: 8px;
  }
  
  img {
    max-width: 100%;
    height: auto;
    margin: 16px 0;
  }
  
  a {
    color: #409EFF;
    text-decoration: none;
    &:hover {
      text-decoration: underline;
    }
  }
}

.news-actions {
  margin-top: 32px;
  display: flex;
  gap: 12px;
  justify-content: flex-end;
  padding-top: 16px;
  border-top: 1px solid #e4e7ed;
}

.loading-container,
.error-container {
  padding: 60px 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.error-container {
  min-height: 300px;
}
</style>