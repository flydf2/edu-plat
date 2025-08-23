<template>
  <div class="notification-list-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>{{ title }}</span>
          <div class="card-header-buttons">
            <el-button
              type="primary"
              size="small"
              @click="markAllAsRead"
              v-if="!isAdmin"
            >
              全部标为已读
            </el-button>
            <el-dropdown v-if="isAdmin">
              <el-button size="small" type="primary">
                批量操作 <el-icon class="el-icon--right"><arrow-down /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item @click="markAllAsRead">全部标为已读</el-dropdown-item>
                  <el-dropdown-item @click="deleteSelected">删除选中</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </div>
      </template>

      <div class="filter-container">
        <el-row :gutter="20">
          <el-col :span="4">
            <el-select
              v-model="searchParams.type"
              placeholder="请选择通知类型"
              size="small"
              clearable
            >
              <el-option label="全部类型" value="" />
              <el-option
                v-for="(type, key) in noticeTypeOptions"
                :key="key"
                :label="type"
                :value="key"
              />
            </el-select>
          </el-col>
          <el-col :span="4">
            <el-select
              v-model="searchParams.read"
              placeholder="请选择阅读状态"
              size="small"
              clearable
            >
              <el-option label="全部状态" value="" />
              <el-option label="已读" value="true" />
              <el-option label="未读" value="false" />
            </el-select>
          </el-col>
          <el-col :span="6">
            <el-input
              v-model="searchParams.keyword"
              placeholder="搜索通知标题或内容"
              size="small"
              clearable
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
          </el-col>
          <el-col :span="8">
            <el-button
              type="primary"
              size="small"
              @click="fetchNotices"
            >
              筛选
            </el-button>
            <el-button
              size="small"
              @click="resetFilters"
            >
              重置
            </el-button>
          </el-col>
        </el-row>
      </div>

      <el-table
        v-loading="loading"
        :data="notices.list"
        style="width: 100%"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" v-if="isAdmin" />
        <el-table-column prop="title" label="通知标题" width="180" show-overflow-tooltip />
        <el-table-column label="通知类型" width="100">
          <template #default="scope">
            <el-tag
              :type="getTypeTagType(scope.row.type)"
              size="small"
            >
              {{ noticeTypeOptions[scope.row.type as keyof typeof noticeTypeOptions] }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="发送者ID" width="90">
          <template #default="scope">
            <el-tag size="small" type="info">{{ scope.row.user_id }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="目标用户ID" width="90">
          <template #default="scope">
            <el-tag size="small" type="primary">{{ scope.row.target_user_id || '-' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="数据类型" width="100">
          <template #default="scope">
            <el-tag size="small" type="warning">{{ scope.row.target_type || '-' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="数据ID" width="90">
          <template #default="scope">
            <el-tag size="small" type="success">{{ scope.row.target_id || '-' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="内容预览" width="150" show-overflow-tooltip>
          <template #default="scope">
            <span class="content-preview">{{ scope.row.content }}</span>
          </template>
        </el-table-column>
        <el-table-column
          prop="created_at"
          label="创建时间"
          width="180"
        >
          <template #default="scope">
            {{ formatDate(scope.row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="阅读状态" width="100">
          <template #default="scope">
            <el-tag
              :type="scope.row.is_read ? 'success' : 'danger'"
              size="small"
            >
              {{ scope.row.is_read ? '已读' : '未读' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button
              type="primary"
              size="small"
              @click="viewDetail(scope.row.id)"
              :disabled="!scope.row.id"
            >
              查看
            </el-button>
            <el-button
              type="danger"
              size="small"
              @click="deleteNotice(scope.row.id)"
              :disabled="!scope.row.id"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="searchParams.page"
          v-model:page-size="searchParams.pageSize"
          :page-sizes="[5, 10, 20, 50]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="notices.total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import {
  getNotices,
  markNoticeAsRead,
  markAllNoticesAsRead,
  deleteNotice as deleteNoticeApi,
} from '@/api/notice';
import { NoticeType } from '@/types/notice';
import type {
  GetNoticesParams,
  GetNoticesResponse,
  Notice,
} from '@/types/notice';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Search, ArrowDown } from '@element-plus/icons-vue';

// 路由和导航
const route = useRoute();
const router = useRouter();

// 状态管理
const loading = ref(false);
const notices = ref<GetNoticesResponse>({ list: [], total: 0, page: 1, pageSize: 10 });
const selectedNotices = ref<Notice[]>([]);
const searchParams = ref<GetNoticesParams & { keyword?: string }>({
  page: 1,
  pageSize: 10,
  type: undefined,
  read: undefined,
  keyword: '',
});

// 计算属性 - 是否为管理员
const isAdmin = computed(() => {
  return route.path.includes('/admin');
});

// 计算属性 - 页面标题
const title = computed(() => {
  return isAdmin.value ? '通知管理' : '我的通知';
});

// 通知类型选项
const noticeTypeOptions = {
  [NoticeType.SYSTEM]: '系统通知',
  [NoticeType.ACTIVITY]: '活动通知',
  [NoticeType.MESSAGE]: '消息通知',
  [NoticeType.REMINDER]: '提醒通知',
  [NoticeType.WARNING]: '警告通知',
  [NoticeType.OTHER]: '其他通知',
  [NoticeType.COMMENT]: '评论通知',
  [NoticeType.LIKE]: '点赞通知',
  [NoticeType.COLLECT]: '收藏通知',
  [NoticeType.FOLLOW]: '关注通知',
  [NoticeType.BLOCK]: '黑名单通知',
  [NoticeType.COMMENT_REPLY]: '评论回复通知',
  [NoticeType.LIKE_REPLY]: '点赞回复通知',
  [NoticeType.COURSE]: '课程通知',
  [NoticeType.COMMENT_LIKE]: '评论点赞通知',
};

// 根据通知类型获取标签类型
const getTypeTagType = (type: NoticeType) => {
  switch (type) {
    case NoticeType.SYSTEM:
      return 'primary';
    case NoticeType.ACTIVITY:
      return 'success';
    case NoticeType.MESSAGE:
      return 'info';
    case NoticeType.REMINDER:
      return 'warning';
    case NoticeType.WARNING:
      return 'danger';
    default:
      return 'default';
  }
};

// 格式化日期
const formatDate = (dateString: string) => {
  const date = new Date(dateString);
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  });
};

// 获取通知列表
const fetchNotices = async () => {
  loading.value = true;
  try {
    const response = await getNotices(searchParams.value);
    notices.value = response.data;
  } catch (error) {
    ElMessage.error('获取通知列表失败');
    console.error('Failed to fetch notices:', error);
  } finally {
    loading.value = false;
  }
};

// 处理分页大小变化
const handleSizeChange = (size: number) => {
  searchParams.value.pageSize = size;
  fetchNotices();
};

// 处理当前页变化
const handleCurrentChange = (current: number) => {
  searchParams.value.page = current;
  fetchNotices();
};

// 重置筛选条件
const resetFilters = () => {
  searchParams.value = {
    page: 1,
    pageSize: 10,
    type: undefined,
    read: undefined,
    keyword: '',
  };
  fetchNotices();
};

// 查看通知详情
const viewDetail = (id: number) => {
  // 导航到详情页，同时标记为已读
  markNoticeAsRead(id)
    .then(() => {
      router.push({
        path: `${route.path}/${id}`,
      });
      // 刷新当前列表
      fetchNotices();
    })
    .catch((error) => {
      ElMessage.error('标记已读失败');
      console.error('Failed to mark notice as read:', error);
    });
};

// 标记所有通知为已读
const markAllAsRead = () => {
  ElMessageBox.confirm('确定要将所有通知标记为已读吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  })
    .then(() => {
      markAllNoticesAsRead()
        .then((response) => {
          ElMessage.success('所有通知已标记为已读');
          fetchNotices();
        })
        .catch((error) => {
          ElMessage.error('标记所有通知为已读失败');
          console.error('Failed to mark all notices as read:', error);
        });
    })
    .catch(() => {
      // 用户取消操作
    });
};

// 删除通知
const deleteNotice = (id: number) => {
  ElMessageBox.confirm('确定要删除这条通知吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  })
    .then(() => {
      deleteNoticeApi(id)
        .then((response) => {
          ElMessage.success('通知已删除');
          fetchNotices();
        })
        .catch((error) => {
          ElMessage.error('删除通知失败');
          console.error('Failed to delete notice:', error);
        });
    })
    .catch(() => {
      // 用户取消操作
    });
};

// 处理选中项变化
const handleSelectionChange = (val: Notice[]) => {
  selectedNotices.value = val;
};

// 删除选中的通知
const deleteSelected = () => {
  if (selectedNotices.value.length === 0) {
    ElMessage.warning('请先选择要删除的通知');
    return;
  }

  ElMessageBox.confirm('确定要删除选中的通知吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning',
  })
    .then(() => {
      const deletePromises = selectedNotices.value.map((notice) =>
        deleteNoticeApi(notice.id)
      );

      Promise.all(deletePromises)
        .then(() => {
          ElMessage.success('选中通知已删除');
          fetchNotices();
        })
        .catch((error) => {
          ElMessage.error('删除选中通知失败');
          console.error('Failed to delete selected notices:', error);
        });
    })
    .catch(() => {
      // 用户取消操作
    });
};

// 初始化
onMounted(() => {
  fetchNotices();
});
</script>

<style scoped>
.notification-list-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header-buttons {
  display: flex;
  gap: 10px;
}

.filter-container {
  margin: 20px 0;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.content-preview {
  color: #666;
  font-size: 13px;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 字段标签样式 */
.el-table .el-tag {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
}

/* 表格内容垂直居中 */
.el-table .cell {
  display: flex;
  align-items: center;
  justify-content: center;
}

/* 标题列左对齐 */
.el-table .el-table__cell:has(.content-preview) .cell {
  justify-content: flex-start;
}
</style>