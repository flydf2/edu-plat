<template>
  <div class="notifications-section">
    <div v-if="loading" class="loading-state">
      <el-skeleton :rows="3" animated />
    </div>
    
    <div v-else-if="notifications.length > 0" class="notifications-list">
      <div class="notifications-header">
        <h4>工作流程通知</h4>
        <el-button 
          v-if="hasUnreadNotifications" 
          type="text" 
          size="small"
          @click="markAllAsRead"
        >
          全部标记为已读
        </el-button>
      </div>
      
      <el-alert
        v-for="notification in notifications" 
        :key="notification.id"
        :title="notification.title"
        :type="notification.type"
        :description="notification.message"
        :closable="true"
        @close="handleRemove(notification.id)"
        class="notification-item"
        :class="{ 'unread': !notification.is_read }"
      >
        <template #default>
          <div class="notification-content">
            <div class="notification-meta">
              <span class="notification-time">{{ formatTime(notification.created_at) }}</span>
              <span v-if="notification.related_task_id" class="notification-task">
                任务 #{{ notification.related_task_id }}
              </span>
            </div>
            <div v-if="!notification.is_read" class="unread-indicator"></div>
          </div>
        </template>
      </el-alert>
    </div>
    
    <div v-else class="empty-state">
      <el-empty description="暂无通知" />
    </div>
    
    <!-- 分页 -->
    <div v-if="total > pageSize" class="pagination-wrapper">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue';

interface Notification {
  id: string | number;
  title: string;
  message: string;
  type: 'success' | 'warning' | 'info' | 'error';
  closable?: boolean;
  showIcon?: boolean;
  duration?: number;
  is_read?: boolean;
  created_at?: string;
  related_task_id?: number;
}

interface Props {
  notifications?: Notification[];
  autoRefresh?: boolean;
  refreshInterval?: number;
}

const props = withDefaults(defineProps<Props>(), {
  autoRefresh: true,
  refreshInterval: 30000 // 30秒
});

const emit = defineEmits<{
  remove: [id: string | number];
}>();

// 响应式数据
const loading = ref(false);
const currentPage = ref(1);
const pageSize = ref(10);
const total = ref(0);
let refreshTimer: NodeJS.Timeout | null = null;

// 模拟通知数据（实际项目中应该从API获取）
const mockNotifications = ref<Notification[]>([
  {
    id: 1,
    title: '任务申请已提交',
    message: '您的任务申请已成功提交，请等待回复。',
    type: 'success',
    is_read: false,
    created_at: new Date().toISOString(),
    related_task_id: 123
  },
  {
    id: 2,
    title: '申请状态更新',
    message: '您的申请已被接受，请及时确认合作。',
    type: 'info',
    is_read: false,
    created_at: new Date(Date.now() - 3600000).toISOString(),
    related_task_id: 123
  },
  {
    id: 3,
    title: '任务提醒',
    message: '您有一个任务将在明天开始，请做好准备。',
    type: 'warning',
    is_read: true,
    created_at: new Date(Date.now() - 86400000).toISOString(),
    related_task_id: 124
  }
]);

// 计算属性
const notifications = computed(() => {
  // 如果传入了外部通知，优先使用外部通知
  if (props.notifications && props.notifications.length > 0) {
    return props.notifications;
  }
  
  // 否则使用模拟通知数据
  return mockNotifications.value;
});

const hasUnreadNotifications = computed(() => {
  return notifications.value.some(n => !n.is_read);
});

// 方法
const handleRemove = (notificationId: string | number) => {
  // 从模拟数据中移除
  const index = mockNotifications.value.findIndex(n => n.id === notificationId);
  if (index > -1) {
    mockNotifications.value.splice(index, 1);
  }
  
  emit('remove', notificationId);
};

const markAllAsRead = () => {
  mockNotifications.value.forEach(n => {
    n.is_read = true;
  });
};

const handleSizeChange = (newSize: number) => {
  pageSize.value = newSize;
  currentPage.value = 1;
};

const handleCurrentChange = (newPage: number) => {
  currentPage.value = newPage;
};

const formatTime = (timestamp: string | undefined): string => {
  if (!timestamp) return '';
  
  const date = new Date(timestamp);
  const now = new Date();
  const diff = now.getTime() - date.getTime();
  
  if (diff < 60000) { // 1分钟内
    return '刚刚';
  } else if (diff < 3600000) { // 1小时内
    return `${Math.floor(diff / 60000)}分钟前`;
  } else if (diff < 86400000) { // 1天内
    return `${Math.floor(diff / 3600000)}小时前`;
  } else {
    return date.toLocaleDateString();
  }
};

const startAutoRefresh = () => {
  if (props.autoRefresh && props.refreshInterval) {
    refreshTimer = setInterval(() => {
      // 这里可以添加刷新逻辑
      console.log('刷新通知数据...');
    }, props.refreshInterval);
  }
};

const stopAutoRefresh = () => {
  if (refreshTimer) {
    clearInterval(refreshTimer);
    refreshTimer = null;
  }
};

// 监听器
watch(() => props.autoRefresh, (newValue) => {
  if (newValue) {
    startAutoRefresh();
  } else {
    stopAutoRefresh();
  }
});

// 生命周期
onMounted(() => {
  startAutoRefresh();
});

onUnmounted(() => {
  stopAutoRefresh();
});
</script>

<style scoped>
.notifications-section {
  margin-bottom: 20px;
}

.loading-state {
  padding: 20px;
}

.notifications-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.notifications-header h4 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #333;
}

.notifications-list {
  margin-bottom: 20px;
}

.notification-item {
  margin-bottom: 10px;
  position: relative;
}

.notification-item:last-child {
  margin-bottom: 0;
}

.notification-item.unread {
  border-left: 3px solid #409eff;
}

.notification-content {
  margin-top: 8px;
}

.notification-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
  color: #999;
}

.notification-time {
  margin-right: 10px;
}

.notification-task {
  background-color: #f0f9ff;
  color: #409eff;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 11px;
}

.unread-indicator {
  position: absolute;
  top: 10px;
  right: 10px;
  width: 8px;
  height: 8px;
  background-color: #409eff;
  border-radius: 50%;
}

.empty-state {
  padding: 40px 20px;
  text-align: center;
}

.pagination-wrapper {
  margin-top: 20px;
  text-align: center;
}

@media (max-width: 768px) {
  .notifications-section {
    margin-bottom: 15px;
  }
  
  .notifications-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .notification-meta {
    flex-direction: column;
    align-items: flex-start;
    gap: 5px;
  }
  
  .pagination-wrapper {
    margin-top: 15px;
  }
}
</style>
