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
      
      <div v-if="loading" class="loading-container">
        <el-loading v-loading="loading" element-loading-text="加载中..." />
      </div>
      
      <div v-else-if="newsDetail" class="news-content">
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
        
        <!-- 新闻标签 -->
        <div v-if="newsDetail.tags && newsDetail.tags.length > 0" class="news-tags">
          <span class="tag-label">标签：</span>
          <el-tag v-for="tag in newsDetail.tags" :key="tag" size="small" style="margin-right: 8px;">
            {{ tag }}
          </el-tag>
        </div>
        
        <!-- 封面图片 -->
        <div v-if="newsDetail.cover_image" class="news-cover">
          <img :src="newsDetail.cover_image" alt="封面图片" class="cover-image">
        </div>
        
        <!-- 新闻内容 -->
        <div class="news-body" v-html="newsDetail.content"></div>
        
        <!-- 新闻图片集 -->
        <div v-if="newsDetail.images && newsDetail.images.length > 0" class="news-image-gallery">
          <h3 class="gallery-title">图片集</h3>
          <div class="image-grid">
            <el-image 
              v-for="image in newsDetail.images" 
              :key="image.id"
              :src="image.url"
              :alt="image.alt || '新闻图片'"
              class="gallery-image"
              :preview-src-list="[image.url]"
            />
          </div>
        </div>
        
        <!-- 新闻附件 -->
        <div v-if="newsDetail.files && newsDetail.files.length > 0" class="news-attachments">
          <h3 class="attachments-title">附件</h3>
          <el-table :data="newsDetail.files" style="width: 100%">
            <el-table-column prop="name" label="文件名"></el-table-column>
            <el-table-column prop="type" label="文件类型"></el-table-column>
            <el-table-column prop="size" label="文件大小" :formatter="formatFileSize"></el-table-column>
            <el-table-column label="操作">
              <template #default="scope">
                <el-button type="text" @click="downloadFile(scope.row.url, scope.row.name)">
                  <i class="el-icon-download"></i> 下载
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
        
        <!-- 作者和来源信息 -->
        <div class="news-source-info">
          <p><span class="info-label">作者：</span>{{ newsDetail.author_name || '平台管理员' }}</p>
          <p><span class="info-label">来源：</span>{{ newsDetail.data_source || '官方发布' }}</p>
        </div>
        
        <!-- 操作按钮 -->
        <div class="news-actions">
          <el-button type="primary" @click="backToList">返回列表</el-button>
          <el-button :type="newsDetail.is_published ? 'danger' : 'success'" @click="handlePublishToggle">
            {{ newsDetail.is_published ? '取消发布' : '发布' }}
          </el-button>
          <el-button type="danger" @click="handleDelete">删除</el-button>
        </div>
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
import { getNewsDetail, deleteNews, publishNews, unpublishNews } from '@/api/news';
import { NewsCategory } from '@/types/news';
import type { News, NewsFile } from '@/types/news';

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
function formatDate(dateString: string | undefined, showTime = false) {
  if (!dateString) return '';
  const date = new Date(dateString);
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  
  if (showTime) {
    const hours = String(date.getHours()).padStart(2, '0');
    const minutes = String(date.getMinutes()).padStart(2, '0');
    return `${year}-${month}-${day} ${hours}:${minutes}`;
  }
  
  return `${year}-${month}-${day}`;
}

// 格式化文件大小
function formatFileSize(row: NewsFile) {
  if (!row.size) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(row.size) / Math.log(k));
  return parseFloat((row.size / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

// 下载文件
function downloadFile(url: string, fileName: string) {
  const link = document.createElement('a');
  link.href = url;
  link.download = fileName;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
}

// 加载新闻详情
async function loadNewsDetail() {
  if (!newsId.value) {
    ElMessage.error('无效的新闻ID');
    return;
  }
  
  try {
    loading.value = true;
    const res = await getNewsDetail(newsId.value);
    newsDetail.value = res.data;
  } catch (error) {
    ElMessage.error('加载新闻详情失败');
  } finally {
    loading.value = false;
  }
}

// 编辑新闻
function editNews() {
  if (!newsId.value) return;
  router.push({ name: 'NewsEdit', params: { id: newsId.value } });
}

// 返回列表
function backToList() {
  router.push({ name: 'NewsList' });
}

// 切换发布状态
async function handlePublishToggle() {
  if (!newsId.value || !newsDetail.value) return;
  
  try {
    const action = newsDetail.value.is_published ? unpublishNews : publishNews;
    await action(newsId.value);
    newsDetail.value.is_published = !newsDetail.value.is_published;
    ElMessage.success(newsDetail.value.is_published ? '发布成功' : '取消发布成功');
  } catch (error) {
    ElMessage.error('操作失败');
  }
}

// 删除新闻
async function handleDelete() {
  if (!newsId.value) return;
  
  try {
    await ElMessageBox.confirm(
      '确定要删除这条新闻吗？此操作不可撤销。',
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    );
    
    await deleteNews(newsId.value);
    ElMessage.success('删除成功');
    backToList();
  } catch (error) {
    // 用户取消操作
  }
}

// 页面加载时获取新闻详情
onMounted(() => {
  loadNewsDetail();
});
</script>

<style scoped>
.news-detail-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.news-content {
  padding: 20px 0;
}

.news-header {
  margin-bottom: 20px;
}

.news-title {
  font-size: 24px;
  font-weight: bold;
  margin-bottom: 16px;
  line-height: 1.5;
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
  gap: 5px;
}

.news-tags {
  margin-bottom: 20px;
  padding: 15px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.tag-label {
  font-weight: bold;
  margin-right: 10px;
}

.news-cover {
  margin-bottom: 20px;
  text-align: center;
}

.cover-image {
  max-width: 100%;
  max-height: 400px;
  object-fit: contain;
  border-radius: 4px;
}

.news-body {
  margin-bottom: 20px;
  line-height: 1.8;
  font-size: 16px;
}

.news-body img {
  max-width: 100%;
  height: auto;
}

.news-image-gallery {
  margin-bottom: 20px;
}

.gallery-title {
  margin-bottom: 15px;
  font-size: 18px;
  font-weight: bold;
}

.image-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 10px;
}

.gallery-image {
  width: 100%;
  height: 150px;
  object-fit: cover;
  border-radius: 4px;
}

.news-attachments {
  margin-bottom: 20px;
}

.attachments-title {
  margin-bottom: 15px;
  font-size: 18px;
  font-weight: bold;
}

.news-source-info {
  margin-bottom: 20px;
  padding: 15px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.info-label {
  font-weight: bold;
  margin-right: 5px;
}

.news-actions {
  display: flex;
  gap: 10px;
  margin-top: 20px;
}

.loading-container,
.error-container {
  padding: 40px 0;
  text-align: center;
}
</style>