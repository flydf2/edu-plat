<template>
  <div class="news-management-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>新闻管理</span>
          <el-button type="primary" size="small" @click="createNews">
            <i class="el-icon-plus"></i> 新建新闻
          </el-button>
        </div>
      </template>
      
      <!-- 搜索和筛选区域 -->
      <div class="search-filter-container">
        <el-row :gutter="20">
          <el-col :span="8">
            <el-input
              v-model="searchParams.keyword"
              placeholder="请输入关键词搜索"
              size="small"
              prefix-icon="Search"
            />
          </el-col>
          <el-col :span="6">
            <el-select
              v-model="searchParams.category"
              placeholder="请选择新闻分类"
              size="small"
              style="width: 100%"
            >
              <el-option label="全部分类" value="" />
              <el-option v-for="(category, key) in newsCategoryOptions" :key="key" :label="category" :value="key" />
            </el-select>
          </el-col>
          <el-col :span="6">
            <el-select
              v-model="searchParams.published"
              placeholder="请选择发布状态"
              size="small"
              style="width: 100%"
            >
              <el-option label="全部状态" value="" />
              <el-option label="已发布" value="true" />
              <el-option label="未发布" value="false" />
            </el-select>
          </el-col>
          <el-col :span="4">
            <el-button type="primary" size="small" @click="fetchNewsList">搜索</el-button>
            <el-button size="small" @click="resetFilters">重置</el-button>
          </el-col>
        </el-row>
      </div>
      
      <!-- 新闻列表表格 -->
      <el-table
        v-loading="loading"
        :data="newsList"
        style="width: 100%"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="title" label="标题" min-width="200">
          <template #default="scope">
            <span class="title-text" @click="viewNewsDetail(scope.row.id)">{{ scope.row.title }}</span>
          </template>
        </el-table-column>
        <el-table-column label="分类" width="120">
          <template #default="scope">
            {{ newsCategoryOptions[scope.row.category as NewsCategory] || '未知分类' }}
          </template>
        </el-table-column>
        <el-table-column label="发布状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.is_published ? 'success' : 'warning'">{{ scope.row.is_published ? '已发布' : '未发布' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="publish_date" label="发布日期" width="160" />
        <el-table-column prop="views" label="浏览量" width="80" />
        <el-table-column prop="updated_at" label="更新时间" width="180" />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="scope">
            <el-button type="primary" size="small" @click="editNews(scope.row.id)">编辑</el-button>
            <el-button
              :type="scope.row.is_published ? 'danger' : 'success'"
              size="small"
              @click="handlePublishToggle(scope.row.id, scope.row.is_published)">
              {{ scope.row.is_published ? '取消发布' : '发布' }}
            </el-button>
            <el-button type="danger" size="small" @click="handleDelete(scope.row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <!-- 分页控件 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="searchParams.page"
          v-model:page-size="searchParams.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="totalCount"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
      
      <!-- 批量操作按钮 -->
      <div class="batch-actions" v-if="selectedRows.length > 0">
        <el-button type="primary" size="small" @click="batchPublish">批量发布</el-button>
        <el-button type="warning" size="small" @click="batchUnpublish">批量取消发布</el-button>
        <el-button type="danger" size="small" @click="batchDelete">批量删除</el-button>
        <span>已选择 {{ selectedRows.length }} 条记录</span>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue';
import { useRouter } from 'vue-router';
import { ElMessage, ElMessageBox } from 'element-plus';
import { getNewsList, deleteNews, publishNews, unpublishNews } from '@/api/news';
import { NewsCategory } from '@/types/news';
import type { News, GetNewsParams } from '@/types/news';

const router = useRouter();

// 状态管理
const loading = ref(false);
const newsList = ref<News[]>([]);
const totalCount = ref(0);
const selectedRows = ref<News[]>([]);
const searchParams = ref<GetNewsParams>({
  page: 1,
  pageSize: 10,
  keyword: '',
  category: undefined, // 修复类型错误
  published: undefined // 修复类型错误
});

// 新闻分类选项
const newsCategoryOptions: Record<NewsCategory, string> = {
  [NewsCategory.FAQ]: '常见问题',
  [NewsCategory.USER_AGREEMENT]: '用户协议',
  [NewsCategory.PRIVACY_POLICY]: '隐私政策',
  [NewsCategory.INDUSTRY_TRENDS]: '行业动态',
  [NewsCategory.HOT_TOPICS]: '实时热点',
  [NewsCategory.ANNOUNCEMENT]: '平台公告',
  [NewsCategory.OTHER]: '其他'
};

// 加载新闻列表
const fetchNewsList = async () => {
  try {
    loading.value = true;
    const response = await getNewsList({
      page: searchParams.value.page,
      pageSize: searchParams.value.pageSize,
      keyword: searchParams.value.keyword || undefined,
      category: searchParams.value.category,
      published: searchParams.value.published
    });
    
    // 正确处理Axios响应数据
    newsList.value = response.data?.list || [];
    totalCount.value = response.data?.total || 0;
  } catch (error) {
    ElMessage.error('获取新闻列表失败');
    console.error('获取新闻列表失败:', error);
  } finally {
    loading.value = false;
  }
};

// 处理选择行变化
const handleSelectionChange = (rows: News[]) => {
  selectedRows.value = rows;
};

// 处理分页大小变化
const handleSizeChange = (size: number) => {
  searchParams.value.pageSize = size;
  fetchNewsList();
};

// 处理当前页变化
const handleCurrentChange = (current: number) => {
  searchParams.value.page = current;
  fetchNewsList();
};

// 重置筛选条件
const resetFilters = () => {
  searchParams.value = {
    page: 1,
    pageSize: 10,
    keyword: '',
    category: undefined, // 修复类型错误
    published: undefined // 修复类型错误
  };
  fetchNewsList();
};

// 查看新闻详情
const viewNewsDetail = (id: number) => {
  router.push({ name: 'NewsDetailAdmin', params: { id } });
};

// 编辑新闻
const editNews = (id: number) => {
  router.push({ name: 'NewsEdit', params: { id } });
};

// 创建新闻
const createNews = () => {
  router.push({ name: 'NewsEdit' });
};

// 处理发布/取消发布
const handlePublishToggle = async (id: number, isPublished: boolean) => {
  try {
    loading.value = true;
    if (isPublished) {
      await unpublishNews(id);
      ElMessage.success('新闻取消发布成功');
    } else {
      await publishNews(id);
      ElMessage.success('新闻发布成功');
    }
    fetchNewsList();
  } catch (error) {
    ElMessage.error('操作失败');
  } finally {
    loading.value = false;
  }
};

// 处理删除
const handleDelete = async (id: number) => {
  try {
    await ElMessageBox.confirm('确定要删除这条新闻吗？删除后将无法恢复。', '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    });
    loading.value = true;
    await deleteNews(id);
    ElMessage.success('新闻删除成功');
    fetchNewsList();
  } catch (error) {
    // 用户取消操作不显示错误
  } finally {
    loading.value = false;
  }
};

// 批量发布
const batchPublish = async () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要发布的新闻');
    return;
  }
  
  try {
    await ElMessageBox.confirm(`确定要发布选中的 ${selectedRows.value.length} 条新闻吗？`, '确认', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'info'
    });
    
    loading.value = true;
    const publishPromises = selectedRows.value.filter(row => !row.is_published).map(row => publishNews(row.id));
    await Promise.all(publishPromises);
    
    ElMessage.success('批量发布成功');
    fetchNewsList();
  } catch (error) {
    // 用户取消操作不显示错误
  } finally {
    loading.value = false;
  }
};

// 批量删除
const batchDelete = async () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要删除的新闻');
    return;
  }

  try {
    await ElMessageBox.confirm(`确定要删除选中的 ${selectedRows.value.length} 条新闻吗？删除后将无法恢复。`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    });

    loading.value = true;
    const deletePromises = selectedRows.value.map(row => deleteNews(row.id));
    const results = await Promise.allSettled(deletePromises);

    // 检查是否有删除成功的项
    const successfulDeletes = results.filter(result => result.status === 'fulfilled').length;
    
    if (successfulDeletes > 0) {
      ElMessage.success(`成功删除 ${successfulDeletes} 条新闻`);
      fetchNewsList();
    }
    
    // 检查是否有删除失败的项
    const failedDeletes = results.filter(result => result.status === 'rejected').length;
    if (failedDeletes > 0) {
      ElMessage.error(`有 ${failedDeletes} 条新闻删除失败`);
    }
  } catch (error) {
    // 用户取消操作不显示错误
  } finally {
    loading.value = false;
  }
};

// 批量取消发布
const batchUnpublish = async () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要取消发布的新闻');
    return;
  }

  try {
    await ElMessageBox.confirm(`确定要取消发布选中的 ${selectedRows.value.length} 条新闻吗？`, '确认', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'info'
    });

    loading.value = true;
    const unpublishPromises = selectedRows.value.filter(row => row.is_published).map(row => unpublishNews(row.id));
    await Promise.all(unpublishPromises);

    ElMessage.success('批量取消发布成功');
    fetchNewsList();
  } catch (error) {
    // 用户取消操作不显示错误
  } finally {
    loading.value = false;
  }
};

// 组件挂载时加载新闻列表
onMounted(() => {
  fetchNewsList();
});
</script>

<style lang="scss" scoped>
.news-management-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.search-filter-container {
  margin-bottom: 20px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.batch-actions {
  margin-top: 15px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  background-color: #f5f5f5;
  border-radius: 4px;
}

.title-text {
  color: #1890ff;
  cursor: pointer;
  text-decoration: underline;
}

.title-text:hover {
  color: #40a9ff;
}

/* 表格行悬停效果优化 */
.el-table__row:hover {
  background-color: #f0f9ff !important;
}

/* 分页控件样式优化 */
.pagination-container .el-pagination {
  margin-top: 15px;
}

/* 按钮组间距优化 */
.el-button + .el-button {
  margin-left: 10px;
}

/* 搜索筛选区域的响应式调整 */
@media screen and (max-width: 1200px) {
  .search-filter-container .el-row {
    flex-direction: column;
  }
  
  .search-filter-container .el-col {
    width: 100% !important;
    margin-bottom: 10px;
  }
}
</style>