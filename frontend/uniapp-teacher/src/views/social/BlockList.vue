<template>
  <div class="block-list-page">
    <div class="container">
      <!-- 页面头部 -->
      <div class="page-header">
        <div class="header-content">
          <h1>黑名单管理</h1>
          <p>管理您拉黑的用户</p>
        </div>
      </div>

      <!-- 黑名单列表 -->
      <el-card class="block-list-card">
        <el-table
          v-loading="loading"
          :data="blocksList"
          style="width: 100%"
          class="block-table"
          empty-text="暂无黑名单用户"
        >
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column label="用户信息" min-width="300">
            <template #default="scope">
              <div class="user-info">
                <el-avatar
                  :size="40"
                  :src="scope.row.avatar"
                  :alt="scope.row.name"
                />
                <div class="user-details">
                  <div class="user-name">{{ scope.row.name }}</div>
                  <div class="user-id">ID: {{ scope.row.user_id }}</div>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="拉黑时间" width="180">
            <template #default="scope">
              {{ formatDate(scope.row.created_at) }}
            </template>
          </el-table-column>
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

        <!-- 分页 -->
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
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { userAPI } from '../../api/user'

// 黑名单列表数据
const blocksList = ref<import('../../api/user').BlockUser[]>([])
// 加载状态
const loading = ref(false)
// 取消拉黑加载状态
const unblockLoading = reactive<Record<number, boolean>>({})
// 当前页码
const currentPage = ref(1)
// 每页数量
const pageSize = ref(10)
// 总条数
const total = ref(0)

// 初始化
onMounted(() => {
  fetchBlocks()
})

// 格式化日期
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN')
}

// 获取黑名单列表
const fetchBlocks = async () => {
  loading.value = true
  try {
    const response = await userAPI.getMyBlocks({
      page: currentPage.value,
      pageSize: pageSize.value
    })
    blocksList.value = response.data.list
    total.value = response.data.total
  } catch (error) {
    console.error('获取黑名单列表失败:', error)
    ElMessage.error('获取黑名单列表失败')
  } finally {
    loading.value = false
  }
}

// 处理页码变化
const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchBlocks()
}

// 处理每页数量变化
const handleSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
  fetchBlocks()
}

// 处理取消拉黑
const handleUnblock = async (blockId: number) => {
  ElMessageBox.confirm('确定要取消拉黑吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  })
    .then(async () => {
      unblockLoading[blockId] = true
      try {
        await userAPI.unblockUser(blockId)
        ElMessage.success('取消拉黑成功')
        fetchBlocks()
      } catch (error) {
        console.error('取消拉黑失败:', error)
        ElMessage.error('取消拉黑失败')
      } finally {
        unblockLoading[blockId] = false
      }
    })
    .catch(() => {
      // 取消操作
    })
}
</script>

<style lang="scss" scoped>
.block-list-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.page-header {
  margin-bottom: 30px;

  .header-content {
    h1 {
      font-size: 2rem;
      color: #303133;
      margin-bottom: 8px;
      font-weight: 600;
    }

    p {
      font-size: 1rem;
      color: #606266;
      margin: 0;
    }
  }
}

.block-list-card {
  border: none;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  overflow: hidden;

  :deep(.el-card__body) {
    padding: 20px;
  }
}

.block-table {
  .user-info {
    display: flex;
    align-items: center;
    gap: 12px;

    .user-details {
      .user-name {
        font-weight: 500;
        color: #303133;
        margin-bottom: 4px;
      }

      .user-id {
        font-size: 0.9rem;
        color: #909399;
      }
    }
  }

  :deep(.el-table__header-wrapper) {
    background-color: #f5f7fa;
  }
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

@media (max-width: 768px) {
  .container {
    padding: 0 16px;
  }

  .page-header {
    .header-content {
      h1 {
        font-size: 1.6rem;
      }
    }
  }

  .block-table {
    .user-info {
      flex-direction: column;
      align-items: flex-start;
      gap: 8px;

      .user-details {
        .user-name {
          font-size: 0.9rem;
        }

        .user-id {
          font-size: 0.8rem;
        }
      }
    }
  }
}
</style>