<template>
  <div class="task-edit-page">
    <div class="container">
      <div class="page-header">
        <div class="header-content">
          <h1>编辑教学任务</h1>
        </div>
        <p>修改您已发布的教学任务信息</p>
      </div>

      <el-card class="task-edit-card">
        <el-form
          ref="taskFormRef"
          :model="taskForm"
          :rules="formRules"
          label-width="120px"
          class="task-form"
        >
          <!-- 基本信息 -->
          <el-divider content-position="left">基本信息</el-divider>
          
          <el-form-item label="任务标题" prop="title">
            <el-input
              v-model="taskForm.title"
              placeholder="请输入任务标题"
              maxlength="100"
              show-word-limit
            />
          </el-form-item>

          <div class="form-row">
            <el-form-item label="教学科目" prop="subject">
              <el-select v-model="taskForm.subject" placeholder="请选择教学科目">
                <el-option label="语文" value="chinese"></el-option>
                <el-option label="数学" value="math"></el-option>
                <el-option label="英语" value="english"></el-option>
                <el-option label="物理" value="physics"></el-option>
                <el-option label="化学" value="chemistry"></el-option>
                <el-option label="生物" value="biology"></el-option>
                <el-option label="历史" value="history"></el-option>
                <el-option label="地理" value="geography"></el-option>
                <el-option label="政治" value="politics"></el-option>
                <el-option label="计算机" value="computer"></el-option>
                <el-option label="美术" value="art"></el-option>
                <el-option label="音乐" value="music"></el-option>
                <el-option label="体育" value="sports"></el-option>
                <el-option label="其他" value="other"></el-option>
              </el-select>
            </el-form-item>

            <el-form-item label="课程类型" prop="type">
              <el-select v-model="taskForm.type" placeholder="请选择课程类型">
                <el-option label="学科辅导" value="subject_coaching"></el-option>
                <el-option label="考试备考" value="exam_preparation"></el-option>
                <el-option label="兴趣培养" value="interest_development"></el-option>
                <el-option label="语言学习" value="language_learning"></el-option>
                <el-option label="技能培训" value="skill_training"></el-option>
                <el-option label="其他" value="other"></el-option>
              </el-select>
            </el-form-item>
          </div>

          <div class="form-row">
            <el-form-item label="难度级别" prop="difficulty">
              <el-select v-model="taskForm.difficulty" placeholder="请选择难度级别">
                <el-option label="初级" value="beginner"></el-option>
                <el-option label="中级" value="intermediate"></el-option>
                <el-option label="高级" value="advanced"></el-option>
                <el-option label="专家级" value="expert"></el-option>
              </el-select>
            </el-form-item>

            <el-form-item label="预计人数" prop="expected_students">
              <el-input-number
                v-model="taskForm.expected_students"
                :min="1"
                :max="50"
                label="人数"
              />
            </el-form-item>
          </div>

          <div class="form-row">
            <el-form-item label="总课时" prop="total_hours">
              <el-input-number
                v-model="taskForm.total_hours"
                :min="1"
                :max="200"
                :step="0.5"
                label="课时"
              />
            </el-form-item>

            <el-form-item label="课时费" prop="hourly_price">
              <el-input
                v-model="taskForm.hourly_price"
                placeholder="请输入课时费"
                type="number"
                :min="0"
                prefix-icon="¥"
              />
            </el-form-item>
          </div>

          <!-- 教学内容 -->
          <el-divider content-position="left">教学内容</el-divider>
          
          <el-form-item label="任务描述" prop="description">
            <div class="editor-container">
              <!-- 富文本编辑器 -->
              <div class="editor-placeholder">
                <p>此处将集成富文本编辑器</p>
                <p>请在实际开发中替换为真实的富文本编辑器组件</p>
              </div>
            </div>
          </el-form-item>

          <el-form-item label="适合人群" prop="target_audience">
            <el-input
              v-model="taskForm.target_audience"
              placeholder="请描述适合学习本课程的学生群体"
              type="textarea"
              :rows="3"
            />
          </el-form-item>

          <!-- 教学地点 -->
          <el-divider content-position="left">教学地点</el-divider>
          
          <el-form-item label="教学方式" prop="teaching_method">
            <el-radio-group v-model="taskForm.teaching_method">
              <el-radio label="线下教学">线下教学</el-radio>
              <el-radio label="线上教学">线上教学</el-radio>
              <el-radio label="混合教学">混合教学</el-radio>
            </el-radio-group>
          </el-form-item>

          <el-form-item
            v-if="taskForm.teaching_method !== 'online'"
            label="教学地点"
            prop="location.name"
          >
            <el-input
              v-model="taskForm.location.name"
              placeholder="请输入教学地点名称"
            />
          </el-form-item>

          <el-form-item
            v-if="taskForm.teaching_method !== 'online'"
            label="详细地址"
            prop="location.address"
          >
            <el-input
              v-model="taskForm.location.address"
              placeholder="请输入详细地址"
              type="textarea"
              :rows="2"
            />
          </el-form-item>

          <!-- 联系方式 -->
          <el-divider content-position="left">联系方式</el-divider>
          
          <el-form-item label="联系电话" prop="contact_phone">
            <el-input
              v-model="taskForm.contact_phone"
              placeholder="请输入联系电话"
              maxlength="20"
            />
          </el-form-item>

          <el-form-item label="电子邮箱" prop="contact_email">
            <el-input
              v-model="taskForm.contact_email"
              placeholder="请输入电子邮箱"
            />
          </el-form-item>

          <!-- 其他设置 -->
          <el-divider content-position="left">其他设置</el-divider>
          
          <el-form-item label="任务状态" prop="status">
            <el-select v-model="taskForm.status" placeholder="请选择任务状态">
              <el-option label="招募中" value="active"></el-option>
              <el-option label="关闭招募" value="closed"></el-option>
              <el-option label="保存为草稿" value="draft"></el-option>
            </el-select>
          </el-form-item>

          <el-form-item label="任务标签" prop="tags">
            <el-input
              v-model="tagsInput"
              placeholder="请输入标签，用逗号分隔"
              @change="updateTags"
            />
            <div class="tags-preview">
              <el-tag v-for="tag in taskForm.tags" :key="tag" closable @close="removeTag(tag)">{{ tag }}</el-tag>
            </div>
          </el-form-item>

          <el-form-item>
            <div class="form-actions">
              <el-button type="primary" @click="submitForm" :loading="isSubmitting">保存修改</el-button>
              <el-button @click="cancelEdit">取消</el-button>
              <el-button type="danger" @click="deleteTask" v-if="taskId">删除任务</el-button>
            </div>
          </el-form-item>
        </el-form>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { taskAPI } from '@/api/task'
import type { Task } from '@/api/task'

const router = useRouter()
const route = useRoute()
const taskId = Number(route.params.id) || 0
const taskFormRef = ref<any>(null)
const isSubmitting = ref(false)

// 标签输入框和标签数组
const tagsInput = ref('')

// 表单数据模型
const taskForm = reactive({
  id: taskId,
  title: '',
  subject: '',
  type: '',
  difficulty: '',
  expected_students: 1,
  total_hours: 10,
  hourly_price: 0,
  description: '',
  target_audience: '',
  teaching_method: 'offline',
  location: {
    name: '',
    address: '',
    latitude: 0,
    longitude: 0
  },
  contact_phone: '',
  contact_email: '',
  status: 'active',
  tags: []
})

// 表单验证规则
const formRules = {
  title: [
    { required: true, message: '请输入任务标题', trigger: 'blur' },
    { min: 5, max: 100, message: '标题长度在 5 到 100 个字符之间', trigger: 'blur' }
  ],
  subject: [
    { required: true, message: '请选择教学科目', trigger: 'change' }
  ],
  type: [
    { required: true, message: '请选择课程类型', trigger: 'change' }
  ],
  difficulty: [
    { required: true, message: '请选择难度级别', trigger: 'change' }
  ],
  total_hours: [
    { required: true, message: '请输入总课时', trigger: 'blur' },
    { type: 'number', min: 1, message: '总课时至少为 1', trigger: 'blur' }
  ],
  hourly_price: [
    { required: true, message: '请输入课时费', trigger: 'blur' },
    { type: 'number', min: 0, message: '课时费不能为负数', trigger: 'blur' }
  ],
  description: [
    { required: true, message: '请输入任务描述', trigger: 'blur' },
    { min: 20, message: '描述长度至少为 20 个字符', trigger: 'blur' }
  ],
  teaching_method: [
    { required: true, message: '请选择教学方式', trigger: 'change' }
  ],
  'location.name': [
    { required: () => taskForm.teaching_method !== 'online', message: '请输入教学地点名称', trigger: 'blur' }
  ],
  'location.address': [
    { required: () => taskForm.teaching_method !== 'online', message: '请输入详细地址', trigger: 'blur' }
  ],
  contact_phone: [
    { required: true, message: '请输入联系电话', trigger: 'blur' }
  ],
  contact_email: [
    { required: true, message: '请输入电子邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱地址', trigger: ['blur', 'change'] }
  ],
  status: [
    { required: true, message: '请选择任务状态', trigger: 'change' }
  ]
}

// 加载任务数据
const loadTaskData = async () => {
  if (!taskId) {
    return
  }

  try {
    const response = await taskAPI.getTaskDetail(taskId)
    
    // 填充表单数据
    taskForm.id = response.id
    taskForm.title = response.title
    taskForm.subject = response.subject
    taskForm.type = response.type
    taskForm.difficulty = response.difficulty
    taskForm.expected_students = response.expected_students || 1
    taskForm.total_hours = response.total_hours || 10
    taskForm.hourly_price = response.hourly_price || 0
    taskForm.description = response.description || ''
    taskForm.target_audience = response.target_audience || ''
    taskForm.teaching_method = response.teaching_method || 'offline'
    
    // 处理地点信息
    if (response.location) {
      taskForm.location = {
        name: response.location.name || '',
        address: response.location.address || '',
        latitude: response.location.latitude || 0,
        longitude: response.location.longitude || 0
      }
    }
    
    taskForm.contact_phone = response.contact_phone || ''
    taskForm.contact_email = response.contact_email || ''
    taskForm.status = response.status || 'active'
    taskForm.tags = response.tags || []
    
    // 更新标签输入框
    tagsInput.value = taskForm.tags.join(', ')
  } catch (error: any) {
    ElMessage.error('加载任务数据失败：' + (error.message || '未知错误'))
    router.push('/teacher/tasks')
  }
}

// 更新标签
const updateTags = () => {
  if (!tagsInput.value.trim()) {
    taskForm.tags = []
    return
  }
  
  const newTags = tagsInput.value.split(',').map(tag => tag.trim()).filter(tag => tag)
  taskForm.tags = [...new Set(newTags)] // 去重
}

// 移除标签
const removeTag = (tag: string) => {
  const index = taskForm.tags.indexOf(tag)
  if (index > -1) {
    taskForm.tags.splice(index, 1)
  }
  // 更新输入框内容
  tagsInput.value = taskForm.tags.join(', ')
}

// 提交表单
const submitForm = async () => {
  try {
    // 表单验证
    await taskFormRef.value.validate()
    
    isSubmitting.value = true
    
    // 准备提交数据
    const submitData = {
      ...taskForm,
      // 确保标签是数组
      tags: taskForm.tags || []
    }
    
    if (taskId) {
      // 更新任务
      await taskAPI.updateTask(taskId, submitData)
      ElMessage.success('任务更新成功')
    } else {
      // 创建任务
      await taskAPI.createTask(submitData)
      ElMessage.success('任务创建成功')
    }
    
    // 跳转到任务详情页或任务列表页
    if (taskId) {
      router.push(`/teacher/tasks/${taskId}`)
    } else {
      router.push('/teacher/tasks')
    }
  } catch (error: any) {
    if (error.name === 'Error') {
      // 表单验证通过但API请求失败
      ElMessage.error('提交失败：' + (error.message || '未知错误'))
    } else if (error === false) {
      // 表单验证失败，Element Plus会自动显示错误提示
      ElMessage.warning('请检查表单中的错误项')
    }
  } finally {
    isSubmitting.value = false
  }
}

// 取消编辑
const cancelEdit = () => {
  if (taskId) {
    router.push(`/teacher/tasks/${taskId}`)
  } else {
    router.push('/teacher/tasks')
  }
}

// 删除任务
const deleteTask = () => {
  ElMessageBox.confirm(
    '确定要删除这个任务吗？删除后将无法恢复。',
    '确认删除',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  )
    .then(async () => {
      try {
        await taskAPI.deleteTask(taskId)
        ElMessage.success('任务删除成功')
        router.push('/teacher/tasks')
      } catch (error: any) {
        ElMessage.error('任务删除失败：' + (error.message || '未知错误'))
      }
    })
    .catch(() => {
      // 用户取消删除
    })
}

// 组件挂载时加载数据
onMounted(() => {
  if (taskId) {
    loadTaskData()
  }
})
</script>

<style scoped lang="scss">
.task-edit-page {
  min-height: 100vh;
  background-color: #f5f7fa;
}

.container {
  max-width: 1000px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
  .header-content {
    h1 {
      font-size: 24px;
      font-weight: 600;
      color: #303133;
      margin: 0;
    }
  }
  p {
    font-size: 14px;
    color: #606266;
  }
}

.task-edit-card {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
}

.task-form {
  .form-row {
    display: flex;
    gap: 20px;
    margin-bottom: 20px;
    &:last-child {
      margin-bottom: 0;
    }
    .el-form-item {
      flex: 1;
      margin-bottom: 0;
    }
  }
  .editor-container {
    border: 1px solid #dcdfe6;
    border-radius: 4px;
    min-height: 300px;
    .editor-placeholder {
      padding: 20px;
      text-align: center;
      color: #909399;
      background-color: #f5f7fa;
      min-height: 300px;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
    }
  }
  .tags-preview {
    margin-top: 10px;
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .form-actions {
    display: flex;
    gap: 10px;
    justify-content: flex-start;
    padding-top: 20px;
    border-top: 1px solid #ebeef5;
  }
}

.el-divider {
  margin: 20px 0;
}

@media (max-width: 768px) {
  .container {
    padding: 15px;
  }
  .task-edit-card {
    padding: 15px;
  }
  .form-row {
    flex-direction: column !important;
    gap: 15px !important;
  }
  .form-actions {
    flex-direction: column;
  }
  .el-form-item {
    width: 100%;
  }
}
</style>