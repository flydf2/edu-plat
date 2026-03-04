<template>
  <div class="notification-management-container">
    <h1>通知管理</h1>
    
    <!-- 操作栏 -->
    <el-card class="action-card">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-input v-model="searchQuery" placeholder="搜索通知" prefix-icon="el-icon-search">
            <template #append>
              <el-button type="primary" @click="handleSearch">搜索</el-button>
            </template>
          </el-input>
        </el-col>
        <el-col :span="12" style="text-align: right;">
          <el-button type="primary" @click="createNotification">
            <el-icon><Plus /></el-icon>
            发送通知
          </el-button>
        </el-col>
      </el-row>
    </el-card>
    
    <!-- 通知列表 -->
    <div class="notification-list">
      <el-card v-for="notification in notifications" :key="notification.id" class="notification-card">
        <div class="notification-header">
          <div class="notification-title">{{ notification.title }}</div>
          <div class="notification-meta">
            <el-tag :type="getTagType(notification.type)">{{ notification.type }}</el-tag>
            <span class="notification-time">{{ notification.created_at }}</span>
            <el-tag v-if="!notification.is_read" type="danger">未读</el-tag>
          </div>
        </div>
        <div class="notification-content">{{ notification.content }}</div>
        <div class="notification-actions">
          <el-button type="primary" size="small" @click="viewNotification(notification)">
            查看
          </el-button>
          <el-button type="success" size="small" @click="markAsRead(notification.id)">
            标记已读
          </el-button>
          <el-button type="danger" size="small" @click="deleteNotification(notification.id)">
            删除
          </el-button>
        </div>
      </el-card>
      
      <!-- 空状态 -->
      <el-empty v-if="notifications.length === 0 && !loading" description="暂无通知" />
      
      <!-- 加载状态 -->
      <el-loading v-if="loading" fullscreen text="加载中..." />
      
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
    
    <!-- 通知详情对话框 -->
    <el-dialog
      v-model="notificationDialogVisible"
      :title="isEditing ? '编辑通知' : '发送通知'"
      width="600px"
    >
      <el-form :model="notificationForm" :rules="rules" ref="notificationFormRef" label-width="120px">
        <el-form-item label="通知标题" prop="title">
          <el-input v-model="notificationForm.title" placeholder="请输入通知标题" />
        </el-form-item>
        
        <el-form-item label="通知类型" prop="type">
          <el-select v-model="notificationForm.type" placeholder="请选择通知类型">
            <el-option label="系统通知" value="系统通知" />
            <el-option label="课程通知" value="课程通知" />
            <el-option label="活动通知" value="活动通知" />
            <el-option label="其他通知" value="其他通知" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="通知内容" prop="content">
          <el-input
            v-model="notificationForm.content"
            type="textarea"
            :rows="4"
            placeholder="请输入通知内容"
          />
        </el-form-item>
        
        <el-form-item label="接收对象" prop="recipient">
          <el-select v-model="notificationForm.recipient" placeholder="请选择接收对象">
            <el-option label="所有学生" value="allStudents" />
            <el-option label="特定课程学生" value="specificCourse" />
            <el-option label="特定学生" value="specificStudent" />
          </el-select>
        </el-form-item>
        
        <el-form-item v-if="notificationForm.recipient === 'specificCourse'" label="课程">
          <el-select v-model="notificationForm.courseId" placeholder="请选择课程">
            <el-option label="Vue 3 实战" value="1" />
            <el-option label="TypeScript 入门" value="2" />
            <el-option label="Node.js 高级" value="3" />
            <el-option label="React 基础" value="4" />
          </el-select>
        </el-form-item>
        
        <el-form-item v-if="notificationForm.recipient === 'specificStudent'" label="学生">
          <el-select v-model="notificationForm.studentIds" multiple placeholder="请选择学生">
            <el-option label="张三" value="1" />
            <el-option label="李四" value="2" />
            <el-option label="王五" value="3" />
            <el-option label="赵六" value="4" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="notificationDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleNotificationSubmit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Plus } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { messageApi } from '../../api/message'
import type { Message } from '../../api/message'

// 搜索和分页
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)

// 对话框
const notificationDialogVisible = ref(false)
const isEditing = ref(false)
const notificationFormRef = ref()

// 通知数据
const notifications = ref<Message[]>([])

// 通知表单数据
const notificationForm = reactive({
  id: '',
  title: '',
  type: '',
  content: '',
  recipient: '',
  courseId: '',
  studentIds: [] as string[]
})

// 表单验证规则
const rules = {
  title: [
    { required: true, message: '请输入通知标题', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择通知类型', trigger: 'change' }
  ],
  content: [
    { required: true, message: '请输入通知内容', trigger: 'blur' }
  ],
  recipient: [
    { required: true, message: '请选择接收对象', trigger: 'change' }
  ]
}

// 获取带已读状态的通知列表
const fetchNotifications = async () => {
  loading.value = true
  try {
    const response = await messageApi.getNotificationsWithReadStatus({
      page: currentPage.value,
      pageSize: pageSize.value
    })
    notifications.value = response.data.list
    total.value = response.data.total
  } catch (error) {
    console.error('获取通知列表失败:', error)
    ElMessage.error('获取通知列表失败')
  } finally {
    loading.value = false
  }
}

// 搜索通知
const handleSearch = () => {
  // 实际项目中这里会调用 API 搜索通知
  console.log('Searching for:', searchQuery.value)
  currentPage.value = 1
  fetchNotifications()
}

// 分页处理
const handleSizeChange = (size: number) => {
  pageSize.value = size
  fetchNotifications()
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  fetchNotifications()
}

// 创建通知
const createNotification = () => {
  isEditing.value = false
  Object.assign(notificationForm, {
    id: '',
    title: '',
    type: '',
    content: '',
    recipient: '',
    courseId: '',
    studentIds: [] as string[]
  })
  notificationDialogVisible.value = true
}



// 查看通知
const viewNotification = (notification: any) => {
  isEditing.value = false
  Object.assign(notificationForm, notification)
  notificationDialogVisible.value = true
  // 标记为已读
  if (!notification.is_read) {
    markAsRead(notification.id)
  }
}

// 标记为已读
const markAsRead = async (id: number) => {
  try {
    await messageApi.markAsRead(id.toString())
    ElMessage.success('标记已读成功')
    fetchNotifications()
  } catch (error) {
    console.error('标记已读失败:', error)
    ElMessage.error('标记已读失败')
  }
}

// 删除通知
const deleteNotification = (id: number) => {
  ElMessageBox.confirm('确定要删除这条通知吗？', '删除通知', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      await messageApi.deleteMessage(id.toString())
      ElMessage.success('删除通知成功')
      fetchNotifications()
    } catch (error) {
      console.error('删除通知失败:', error)
      ElMessage.error('删除通知失败')
    }
  }).catch(() => {
    // 取消删除
  })
}

// 提交通知表单
const handleNotificationSubmit = async () => {
  if (!notificationFormRef.value) return
  notificationFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      try {
        // 实际项目中这里会调用 API 保存通知
        console.log('Notification form submitted:', notificationForm)
        ElMessage.success(isEditing.value ? '更新通知成功' : '发送通知成功')
        notificationDialogVisible.value = false
        fetchNotifications()
      } catch (error) {
        console.error('保存通知失败:', error)
        ElMessage.error('保存通知失败')
      }
    } else {
      console.log('Form validation failed')
      return false
    }
  })
}

// 获取标签类型
const getTagType = (type: string) => {
  switch (type) {
    case '系统通知':
      return 'primary'
    case '课程通知':
      return 'success'
    case '活动通知':
      return 'warning'
    default:
      return 'info'
  }
}

// 初始加载数据
onMounted(() => {
  fetchNotifications()
})
</script>

<style scoped>
.notification-management-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.notification-management-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.action-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.notification-list {
  margin-bottom: 20px;
}

.notification-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.notification-card:hover {
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.15);
  transform: translateY(-2px);
}

.notification-header {
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #e4e7ed;
}

.notification-title {
  font-size: 1.1rem;
  font-weight: bold;
  margin-bottom: 10px;
  color: #303133;
}

.notification-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 0.9rem;
  color: #909399;
}

.notification-time {
  flex: 1;
}

.notification-content {
  margin-bottom: 15px;
  line-height: 1.5;
  color: #606266;
}

.notification-actions {
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

/* 移动端样式 */
@media screen and (max-width: 768px) {
  .notification-management-container {
    padding: 10px;
  }
  
  .notification-management-container h1 {
    font-size: 1.5rem;
    margin-bottom: 20px;
  }
  
  .action-card {
    margin-bottom: 15px;
  }
  
  .notification-card {
    margin-bottom: 15px;
    padding: 15px;
  }
  
  .notification-header {
    margin-bottom: 10px;
  }
  
  .notification-title {
    font-size: 1rem;
    margin-bottom: 5px;
  }
  
  .notification-meta {
    font-size: 0.8rem;
    flex-wrap: wrap;
  }
  
  .notification-content {
    font-size: 0.9rem;
    margin-bottom: 10px;
  }
  
  .notification-actions {
    gap: 5px;
  }
  
  .notification-actions .el-button {
    font-size: 0.8rem;
    padding: 4px 8px;
  }
  
  .pagination-container {
    margin-top: 15px;
  }
  
  .el-pagination {
    font-size: 0.8rem;
  }
}
</style>