<template>
  <div class="collect-list-container">
    <el-card shadow="hover">
      <template #header>
        <div class="card-header">
          <span>我的收藏</span>
          <el-select v-model="content_type" placeholder="选择内容类型" class="content-type-select">
            <el-option label="全部" value=""></el-option>
            <el-option label="课程" value="course"></el-option>
            <el-option label="文章" value="article"></el-option>
            <el-option label="视频" value="video"></el-option>
          </el-select>
        </div>
      </template>

      <el-table v-loading="loading" :data="collectList" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80"></el-table-column>
        <el-table-column prop="title" label="标题" width="250"></el-table-column>
        <el-table-column prop="content_type" label="类型" width="100">
          <template #default="scope">
            <el-tag :type="getTagType(scope.row.content_type)">{{ getTypeName(scope.row.content_type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="收藏时间" width="180"></el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button type="primary" size="small" @click="goToDetail(scope.row)">查看详情</el-button>
            <el-button type="danger" size="small" @click="cancelCollect(scope.row)">取消收藏</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, watch } from 'vue';
import { ElMessage } from 'element-plus';
import router from '../../router';
import { collectAPI } from '../../api/collect';
import type { CollectItem } from '../../api/collect';

// 状态管理
const collectList = ref<CollectItem[]>([]);
const loading = ref(false);
const total = ref(0);
const currentPage = ref(1);
const pageSize = ref(20);
const content_type = ref<'course' | 'article' | 'video' | ''>('');

// 类型名称映射
const typeNames = {
  course: '课程',
  article: '文章',
  video: '视频'
};

// 类型标签样式映射
const tagTypes = {
  course: 'primary',
  article: 'success',
  video: 'warning'
};

// 获取类型名称
const getTypeName = (type: string) => {
  return typeNames[type as keyof typeof typeNames] || type;
};

// 获取标签样式
const getTagType = (type: string) => {
  return tagTypes[type as keyof typeof tagTypes] || 'default';
};

// 加载收藏列表
const loadCollects = async () => {
  loading.value = true;
  try {
    const response = await collectAPI.getCollectList({
      content_type: content_type.value || undefined,
      page: currentPage.value,
      limit: pageSize.value
    });
    collectList.value = response.data.list;
    total.value = response.data.total;
  } catch (error) {
    ElMessage.error('获取收藏列表失败');
    console.error('Failed to get collects:', error);
  } finally {
    loading.value = false;
  }
};

// 处理页码变化
const handleCurrentChange = (page: number) => {
  currentPage.value = page;
  loadCollects();
};

// 处理每页数量变化
const handleSizeChange = (size: number) => {
  pageSize.value = size;
  currentPage.value = 1;
  loadCollects();
};

// 处理类型筛选
watch(content_type, () => {
  currentPage.value = 1;
  loadCollects();
});

// 前往详情页
const goToDetail = (item: CollectItem) => {
  // 根据内容类型跳转到不同的详情页
  switch (item.content_type) {
    case 'course':
      router.push(`/teacher/courses/${item.content_id}`);
      break;
    case 'article':
      router.push(`/articles/${item.content_id}`);
      break;
    case 'video':
      router.push(`/videos/${item.content_id}`);
      break;
    default:
      ElMessage.warning('暂不支持该类型内容的查看');
  }
};

// 取消收藏
const cancelCollect = async (item: CollectItem) => {
  try {
    await collectAPI.deleteCollect(item.content_id, item.content_type);
    ElMessage.success('取消收藏成功');
    // 重新加载列表
    loadCollects();
  } catch (error) {
    ElMessage.error('取消收藏失败');
    console.error('Failed to cancel collect:', error);
  }
};

// 初始加载
onMounted(() => {
  loadCollects();
});
</script>

<style scoped>
.collect-list-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.content-type-select {
  width: 180px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>