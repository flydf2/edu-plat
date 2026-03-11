<template>
  <div class="message-center-container">
    <h1>消息中心</h1>
    
    <!-- 消息分类标签 -->
    <el-card class="message-tabs-card">
      <el-tabs v-model="activeTab" @tab-click="handleTabClick">
        <el-tab-pane label="全部" name="all" />
        <el-tab-pane label="系统通知" name="system" />
        <el-tab-pane label="学生消息" name="student" />
        <el-tab-pane label="交易通知" name="transaction" />
        <el-tab-pane label="面试通知" name="interview" />
      </el-tabs>
    </el-card>
    
    <!-- 消息列表 -->
    <div class="message-list-container">
      <div v-for="message in messages" :key="message.id" class="message-card">
        <div class="message-card-header">
          <div class="message-sender">{{ message.sender }}</div>
          <div class="message-meta">
            <span class="message-time">{{ message.time }}</span>
            <el-tag :type="message.status === 'unread' ? 'warning' : 'info'" class="message-status">
              {{ message.status === 'unread' ? '未读' : '已读' }}
            </el-tag>
          </div>
        </div>
        <div class="message-content">{{ message.content }}</div>
        <div class="message-actions">
          <el-button type="primary" size="small" @click="viewMessage(message)">
            查看
          </el-button>
          <el-button v-if="message.status === 'unread'" type="success" size="small" @click="markAsRead(message.id)">
            标记已读
          </el-button>
        </div>
      </div>
      
      <!-- 空状态 -->
      <el-empty v-if="messages.length === 0" description="暂无消息" />
      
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
    </div>
    

  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { messageApi } from '../../api/message'
import { ElMessage } from 'element-plus'

// 活跃标签
const router = useRouter()
const activeTab = ref('all')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(100)
const loading = ref(false)

// 消息数据
const messages = reactive<any[]>([])

// 加载消息列表
const loadMessages = async () => {
  loading.value = true
  try {
    const params: any = {
      page: currentPage.value,
      pageSize: pageSize.value
    }
    
    // 根据标签筛选
    if (activeTab.value !== 'all') {
      params.type = activeTab.value
    }
    
    const response = await messageApi.getMessageList(params)
    
    // 转换消息数据格式
    messages.length = 0
    response.data.data.list.forEach((msg: any) => {
      messages.push({
        id: msg.id.toString(),
        content: msg.content,
        sender: '系统',
        time: msg.created_at,
        status: msg.is_read ? 'read' : 'unread',
        type: msg.type
      })
    })
    
    total.value = response.data.data.total
  } catch (error: any) {
    ElMessage.error(error.message || '获取消息列表失败')
    console.error('获取消息列表失败:', error)
  } finally {
    loading.value = false
  }
}

// 处理标签点击
const handleTabClick = (tab: any) => {
  activeTab.value = tab.props.name
  currentPage.value = 1
  loadMessages()
}

// 查看消息
const viewMessage = async (message: any) => {
  // 标记为已读
  if (message.status === 'unread') {
    try {
      await messageApi.markAsRead(Number(message.id))
      message.status = 'read'
    } catch (error) {
      console.error('标记已读失败:', error)
    }
  }
  // 跳转到通知详情页面
  router.push(`/teacher/messages/${message.id}`)
}

// 标记为已读
const markAsRead = async (id: string) => {
  try {
    await messageApi.markAsRead(Number(id))
    const message = messages.find(msg => msg.id === id)
    if (message) {
      message.status = 'read'
    }
    ElMessage.success('标记已读成功')
  } catch (error: any) {
    ElMessage.error(error.message || '标记已读失败')
    console.error('标记已读失败:', error)
  }
}

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size
  loadMessages()
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  loadMessages()
}

// 组件挂载时加载消息
onMounted(() => {
  loadMessages()
})
</script>

<style scoped>
.message-center-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.message-center-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.message-tabs-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.message-list-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.message-detail {
  padding: 20px 0;
}

.message-detail-item {
  margin-bottom: 15px;
}

.message-detail-item .label {
  font-weight: bold;
  color: #606266;
  margin-right: 10px;
}

.message-detail-item .content {
  margin-top: 10px;
  line-height: 1.6;
  color: #303133;
}

/* 消息卡片样式 */
.message-list-container {
  margin-bottom: 30px;
}

.message-card {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  padding: 20px;
  margin-bottom: 15px;
  transition: all 0.3s ease;
}

.message-card:hover {
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.15);
  transform: translateY(-2px);
}

.message-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.message-sender {
  font-weight: 600;
  color: #303133;
  font-size: 14px;
}

.message-meta {
  display: flex;
  align-items: center;
  gap: 10px;
}

.message-time {
  font-size: 12px;
  color: #909399;
}

.message-status {
  font-size: 12px;
}

.message-content {
  margin-bottom: 15px;
  line-height: 1.6;
  color: #606266;
}

.message-actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}

/* 响应式设计 */
@media screen and (max-width: 768px) {
  .message-card {
    padding: 15px;
  }
  
  .message-card-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .message-meta {
    width: 100%;
    justify-content: space-between;
  }
  
  .message-actions {
    flex-wrap: wrap;
  }
  
  .message-actions .el-button {
    font-size: 12px;
    padding: 4px 8px;
  }
}
</style>