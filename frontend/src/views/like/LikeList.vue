<template>
  <div class="like-list-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>我的点赞</span>
          <el-select v-model="targetType" placeholder="选择类型" style="width: 150px; margin-left: 20px;">
            <el-option label="全部" value=""></el-option>
            <el-option label="评论" value="comment"></el-option>
            <el-option label="文章" value="article"></el-option>
            <el-option label="课程" value="course"></el-option>
          </el-select>
        </div>
      </template>

      <el-table v-loading="loading" :data="likesList" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80"></el-table-column>
        <el-table-column label="目标类型" width="120">
          <template #default="scope">
            <el-tag :type="getTargetTypeTagType(scope.row.target_type)">
              {{ getTargetTypeName(scope.row.target_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="目标ID" width="100" prop="target_id"></el-table-column>
        <el-table-column label="点赞时间" width="180" prop="created_at"></el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button
              type="danger"
              size="small"
              @click="handleUnlike(scope.row.id, scope.row.target_type)"
              :loading="unlikeLoading[scope.row.id]"
            >
              取消点赞
            </el-button>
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

<script setup lang="ts">
import { ref, onMounted, reactive, watchEffect } from 'vue';
import { getUserLikes, unlike } from '@/api/like';
import type {
  UserLikeListResponse,
  UserLikeItem,
  LikeTargetType,
  LikeResponse
} from '@/types/like';
import { ElMessage, ElMessageBox } from 'element-plus';

// 点赞列表数据
const likesList = ref<UserLikeItem[]>([]);
// 加载状态
const loading = ref(false);
// 取消点赞加载状态
const unlikeLoading = reactive<Record<number, boolean>>({});
// 当前页码
const currentPage = ref(1);
// 每页数量
const pageSize = ref(10);
// 总条数
const total = ref(0);
// 目标类型筛选
const targetType = ref<LikeTargetType | ''>('');

// 初始化
onMounted(() => {
  fetchLikes();
});

// 获取点赞列表
const fetchLikes = async () => {
  loading.value = true;
  try {
    const response: AxiosResponse<UserLikeListResponse> = await getUserLikes(
      currentPage.value,
      pageSize.value,
      targetType.value || undefined
    );
    if (response.data.code === 200) {
      likesList.value = response.data.data.likes;
      total.value = response.data.data.total;
    } else {
      ElMessage.error(response.data.message || '获取点赞列表失败');
    }
  } catch (error) {
    console.error('Failed to fetch likes:', error);
    ElMessage.error('网络错误，获取点赞列表失败');
  } finally {
    loading.value = false;
  }
};

// 处理页码变化
const handleCurrentChange = (current: number) => {
  currentPage.value = current;
  fetchLikes();
};

// 处理每页数量变化
const handleSizeChange = (size: number) => {
  pageSize.value = size;
  currentPage.value = 1;
  fetchLikes();
};

// 处理取消点赞
const handleUnlike = async (targetId: number, targetType: LikeTargetType) => {
  ElMessageBox.confirm('确定要取消点赞吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  })
    .then(async () => {
      unlikeLoading[targetId] = true;
      try {
        const response: AxiosResponse<LikeResponse> = await unlike(targetId, targetType);
        if (response.data.code === 200 && response.data.data.success) {
          ElMessage.success('取消点赞成功');
          // 重新获取列表
          fetchLikes();
        } else {
          ElMessage.error(response.data.data.error || '取消点赞失败');
        }
      } catch (error) {
        console.error('Failed to unlike:', error);
        ElMessage.error('网络错误，取消点赞失败');
      } finally {
        unlikeLoading[targetId] = false;
      }
    })
    .catch(() => {
      // 取消操作
    });
};

// 根据目标类型获取标签类型
const getTargetTypeTagType = (type: LikeTargetType) => {
  switch (type) {
    case 'comment':
      return 'primary';
    case 'article':
      return 'success';
    case 'course':
      return 'warning';
    default:
      return 'default';
  }
};

// 根据目标类型获取中文名称
const getTargetTypeName = (type: LikeTargetType) => {
  switch (type) {
    case 'comment':
      return '评论';
    case 'article':
      return '文章';
    case 'course':
      return '课程';
    default:
      return '未知';
  }
};

// 监听目标类型变化
watchEffect(() => {
  currentPage.value = 1;
  fetchLikes();
});
</script>

<style scoped>
.like-list-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>