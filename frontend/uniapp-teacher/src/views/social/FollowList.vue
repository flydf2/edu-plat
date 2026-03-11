<template>
  <div class="follow-list-page">
    <div class="container">
      <!-- 页面头部 -->
      <div class="page-header">
        <div class="header-content">
          <h1>我的关注</h1>
          <p>管理您关注的用户</p>
        </div>
      </div>

      <!-- 关注列表 -->
      <el-card class="follow-list-card">
        <el-table
          v-loading="loading"
          :data="followsList"
          style="width: 100%"
          class="follow-table"
          empty-text="暂无关注用户"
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
          <el-table-column prop="created_at" label="关注时间" width="180">
            <template #default="scope">
              {{ formatDate(scope.row.created_at) }}
            </template>
          </el-table-column>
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

// 关注列表数据
const followsList = ref<import('../../api/user').FollowUser[]>([])
// 加载状态
const loading = ref(false)
// 取消关注加载状态
const unfollowLoading = reactive<Record<number, boolean>>({})
// 当前页码
const currentPage = ref(1)
// 每页数量
const pageSize = ref(10)
// 总条数
const total = ref(0)

// 初始化
onMounted(() => {
  fetchFollows()
})

// 格式化日期
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN')
}

// 获取关注列表
const fetchFollows = async () => {
  loading.value = true
  try {
    const response = await userAPI.getMyFollows({
      page: currentPage.value,
      pageSize: pageSize.value
    })
    followsList.value = response.data.list
    total.value = response.data.total
  } catch (error) {
    console.error('获取关注列表失败:', error)
    ElMessage.error('获取关注列表失败')
  } finally {
    loading.value = false
  }
}

// 处理页码变化
const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchFollows()
}

// 处理每页数量变化
const handleSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
  fetchFollows()
}

// 处理取消关注
const handleUnfollow = async (followId: number) => {
  ElMessageBox.confirm('确定要取消关注吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  })
    .then(async () => {
      unfollowLoading[followId] = true
      try {
        await userAPI.unfollowUser(followId)
        ElMessage.success('取消关注成功')
        fetchFollows()
      } catch (error) {
        console.error('取消关注失败:', error)
        ElMessage.error('取消关注失败')
      } finally {
        unfollowLoading[followId] = false
      }
    })
    .catch(() => {
      // 取消操作
    })
}
</script>

<style lang="scss" scoped>
.follow-list-page {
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

.follow-list-card {
  border: none;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  overflow: hidden;

  :deep(.el-card__body) {
    padding: 20px;
  }
}

.follow-table {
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

  .follow-table {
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