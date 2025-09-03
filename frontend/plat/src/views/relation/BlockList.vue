<template>
  <div class="block-list-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>我的拉黑</span>
        </div>
      </template>

      <el-table v-loading="loading" :data="blocksList" style="width: 100%">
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
        <el-table-column prop="created_at" label="拉黑时间" width="180"></el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button
              type="primary"
              size="small"
              @click="handleUnblock(scope.row.blocked_id)"
              :loading="unblockLoading[scope.row.blocked_id]"
            >
              取消拉黑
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

// 拉黑列表数据
const blocksList = ref<any[]>([]);
// 加载状态
const loading = ref(false);
// 取消拉黑加载状态
const unblockLoading = reactive<Record<number, boolean>>({});
// 当前页码
const currentPage = ref(1);
// 每页数量
const pageSize = ref(10);
// 总条数
const total = ref(0);

// 初始化
onMounted(() => {
  fetchBlocks();
});

// 获取拉黑列表
const fetchBlocks = async () => {
  loading.value = true;
  try {
    const response = await request({
      url: '/api/v1/blacklists/my',
      method: 'get',
      params: {
        page: currentPage.value,
        page_size: pageSize.value
      }
    });
    if (response.message === 'success') {
      blocksList.value = response.data;
      // 假设API返回的total在响应头或数据中，这里需要根据实际情况调整
      total.value = response.data.length;
    } else {
      ElMessage.error(response.message || '获取拉黑列表失败');
    }
  } catch (error) {
    console.error('Failed to fetch blocks:', error);
    ElMessage.error('网络错误，获取拉黑列表失败');
  } finally {
    loading.value = false;
  }
};

// 处理页码变化
const handleCurrentChange = (current: number) => {
  currentPage.value = current;
  fetchBlocks();
};

// 处理每页数量变化
const handleSizeChange = (size: number) => {
  pageSize.value = size;
  currentPage.value = 1;
  fetchBlocks();
};

// 处理取消拉黑
const handleUnblock = async (blockId: number) => {
  ElMessageBox.confirm('确定要取消拉黑吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  })
    .then(async () => {
      unblockLoading[blockId] = true;
      try {
        const response = await request({
          url: `/api/v1/blacklists/${blockId}`,
          method: 'delete'
        });
        if (response.message === 'success') {
          ElMessage.success('取消拉黑成功');
          // 重新获取列表
          fetchBlocks();
        } else {
          ElMessage.error(response.message || '取消拉黑失败');
        }
      } catch (error) {
        console.error('Failed to unblock:', error);
        ElMessage.error('网络错误，取消拉黑失败');
      } finally {
        unblockLoading[blockId] = false;
      }
    })
    .catch(() => {
      // 取消操作
    });
};
</script>

<style scoped>
.block-list-container {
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