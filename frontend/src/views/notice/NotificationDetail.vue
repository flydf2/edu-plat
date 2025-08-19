<template>
  <div class="notification-detail-container">
    <el-card shadow="never">
      <template #header>
        <div class="card-header">
          <span>{{ notice?.title || '通知详情' }}</span>
          <div class="card-header-buttons">
            <el-button
              type="primary"
              size="small"
              @click="goBack"
            >
              返回列表
            </el-button>
          </div>
        </div>
      </template>

      <div v-if="notice" class="notice-detail-content">
        <div class="notice-meta">
          <span class="notice-type">
            <el-tag :type="getTypeTagType(notice.type)">
            {{ noticeTypeOptions[notice.type as keyof typeof noticeTypeOptions] }}

              </el-tag>
          </span>
          <span class="notice-time">{{ formatDate(notice.created_at) }}</span>
        </div>

        <div class="notice-content" v-html="notice.content"></div>
      </div>

      <div v-else class="empty-state" v-loading="loading">
        <el-empty description="加载中..." />
      </div>
    </el-card>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { getNoticeDetail } from '@/api/notice';
import { NoticeType } from '@/types/notice';
import type {
  Notice,
  GetNoticeDetailResponse
} from '@/types/notice';
import { ElMessage } from 'element-plus';

// 路由和导航
const route = useRoute();
const router = useRouter();

// 状态管理
const loading = ref(true);
const notice = ref<Notice | null>(null);

// 通知类型选项
const noticeTypeOptions = {
  [NoticeType.SYSTEM]: '系统通知',
  [NoticeType.ACTIVITY]: '活动通知',
  [NoticeType.MESSAGE]: '消息通知',
  [NoticeType.REMINDER]: '提醒通知',
  [NoticeType.WARNING]: '警告通知',
  [NoticeType.OTHER]: '其他通知',
};

// 获取通知详情
const fetchNoticeDetail = async () => {
  const id = route.params.id;
  if (!id) {
    ElMessage.error('通知ID不存在');
    loading.value = false;
    return;
  }

  loading.value = true;
  try {
    const response = await getNoticeDetail(Number(id));
    notice.value = response.data;
  } catch (error) {
    ElMessage.error('获取通知详情失败');
    console.error('Failed to fetch notice detail:', error);
  } finally {
    loading.value = false;
  }
};

// 返回列表页
const goBack = () => {
  router.go(-1);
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
  return date.toLocaleString();
};

// 初始化
onMounted(() => {
  fetchNoticeDetail();
});
</script>

<style scoped>
.notification-detail-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.notice-detail-content {
  padding: 20px 0;
}

.notice-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #eee;
}

.notice-type {
  margin-right: 10px;
}

.notice-content {
  line-height: 1.6;
  font-size: 14px;
  color: #333;
}

.empty-state {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 300px;
}
</style>