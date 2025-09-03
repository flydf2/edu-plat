<template>
  <div class="follow-list-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>我的关注</span>
        </div>
      </template>

      <el-table v-loading="loading" :data="followsList" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80"></el-table-column>
        <el-table-column label="用户信息" width="300">
          <template #default="scope">
            <div class="user-info">
              <el-avatar :src="scope.row.avatar" size="medium"></el-avatar>
              <div class="user-details">
                <div class="user-name">{{ scope.row.name }}</div>
                <div class="user-id">ID: {{ scope.row.user_id }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="关注时间" width="180"></el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button
              type="danger"
              size="small"
              @click="handleUnfollow(scope.row.follow_id)"
              :loading="unfollowLoading[scope.row.follow_id]"
            >
              取消关注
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
import { ref, onMounted, reactive } from 'vue';
import request from '@/utils/request';
import { ElMessage, ElMessageBox } from 'element-plus';

// 关注列表数据
const followsList = ref<any[]>([]);
// 加载状态
const loading = ref(false);
// 取消关注加载状态
const unfollowLoading = reactive<Record<number, boolean>>({});
// 当前页码
const currentPage = ref(1);
// 每页数量
const pageSize = ref(10);
// 总条数
const total = ref(0);

// 初始化
onMounted(() => {
  fetchFollows();
});

// 获取关注列表
const fetchFollows = async () => {
  loading.value = true;
  try {
    const response = await request({
      url: '/api/v1/follows/my',
      method: 'get',
      params: {
        page: currentPage.value,
        page_size: pageSize.value
      }
    });
    if (response.message === 'success') {
      followsList.value = response.data;
      // 假设API返回的total在响应头或数据中，这里需要根据实际情况调整
      total.value = response.data.length;
    } else {
      ElMessage.error(response.message || '获取关注列表失败');
    }
  } catch (error) {
    console.error('Failed to fetch follows:', error);
    ElMessage.error('网络错误，获取关注列表失败');
  } finally {
    loading.value = false;
  }
};

// 处理页码变化
const handleCurrentChange = (current: number) => {
  currentPage.value = current;
  fetchFollows();
};

// 处理每页数量变化
const handleSizeChange = (size: number) => {
  pageSize.value = size;
  currentPage.value = 1;
  fetchFollows();
};

// 处理取消关注
const handleUnfollow = async (followId: number) => {
  ElMessageBox.confirm('确定要取消关注吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  })
    .then(async () => {
      unfollowLoading[followId] = true;
      try {
        const response = await request({
          url: `/api/v1/follows/${followId}`,
          method: 'delete'
        });
        if (response.message === 'success') {
          ElMessage.success('取消关注成功');
          // 重新获取列表
          fetchFollows();
        } else {
          ElMessage.error(response.message || '取消关注失败');
        }
      } catch (error) {
        console.error('Failed to unfollow:', error);
        ElMessage.error('网络错误，取消关注失败');
      } finally {
        unfollowLoading[followId] = false;
      }
    })
    .catch(() => {
      // 取消操作
    });
};
</script>

<style scoped>
.follow-list-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.user-info {
  display: flex;
  align-items: center;
}

.user-details {
  margin-left: 10px;
}

.user-name {
  font-weight: bold;
}

.user-id {
  color: #888;
  font-size: 12px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>