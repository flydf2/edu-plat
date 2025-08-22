<template>
  <div class="tab-content">
    <div class="content-header">
      <h3>🚀 开始工作</h3>
      <p>按约定开始提供优质的教学服务</p>
    </div>
    
    <div v-if="loading" class="loading-container">
      <el-skeleton :rows="6" animated />
    </div>
    
    <div v-else class="working-section">
      <div class="work-schedule">
        <div class="section-header">
          <h4>工作安排</h4>
          <div class="section-actions">
            <el-button size="small" @click="refreshSchedule">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
            <el-button size="small" @click="exportSchedule">
              <el-icon><Download /></el-icon>
              导出
            </el-button>
          </div>
        </div>
        
        <div class="schedule-calendar">
          <el-calendar v-model="currentDate">
            <template #dateCell="{ data }">
              <div class="calendar-cell">
                <span>{{ data.day.split('-').slice(2).join('') }}</span>
                <div v-if="hasClass(data.day)" class="class-indicator">
                  📚
                </div>
                <div v-if="getClassCount(data.day) > 1" class="class-count">
                  {{ getClassCount(data.day) }}
                </div>
              </div>
            </template>
          </el-calendar>
        </div>
        
        <!-- 日期筛选 -->
        <div class="date-filter">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            @change="handleDateRangeChange"
            style="width: 300px;"
          />
        </div>
      </div>
      
      <div class="work-tasks">
        <div class="section-header">
          <h4>今日任务</h4>
          <el-button size="small" @click="refreshTasks">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
        
        <div v-if="todayTasksLoading" class="loading-container">
          <el-skeleton :rows="2" animated />
        </div>
        
        <div v-else-if="todayTasks.length === 0" class="empty-container">
          <el-empty description="今日暂无任务安排" />
        </div>
        
        <div v-else class="task-list">
          <div v-for="task in todayTasks" :key="task.id" class="task-item">
            <div class="task-time">{{ task.start_time }} - {{ task.end_time }}</div>
            <div class="task-content">
              <div class="task-title">{{ task.title }}</div>
              <div class="task-desc">{{ task.description }}</div>
              <div class="task-location">地点: {{ task.location || '线上' }}</div>
            </div>
            <div class="task-status">
              <el-tag :type="getTaskStatusType(task.status)">
                {{ getTaskStatusText(task.status) }}
              </el-tag>
            </div>
            <div class="task-actions">
              <el-button 
                size="small" 
                @click="startTask(task)"
                v-if="task.status === 'scheduled'"
              >
                开始上课
              </el-button>
              <el-button 
                size="small" 
                @click="completeTask(task)"
                v-if="task.status === 'in_progress'"
              >
                完成课程
              </el-button>
              <el-button 
                size="small" 
                @click="viewTaskDetail(task)"
              >
                查看详情
              </el-button>
            </div>
          </div>
        </div>
      </div>
      
      <div class="work-tools">
        <h4>工作工具</h4>
        <div class="tools-grid">
          <div class="tool-item">
            <div class="tool-icon">📝</div>
            <div class="tool-title">课程记录</div>
            <el-button size="small" @click="openCourseRecord">记录课程</el-button>
          </div>
          <div class="tool-item">
            <div class="tool-icon">📊</div>
            <div class="tool-title">进度跟踪</div>
            <el-button size="small" @click="trackProgress">查看进度</el-button>
          </div>
          <div class="tool-item">
            <div class="tool-icon">💬</div>
            <div class="tool-title">沟通交流</div>
            <el-button size="small" @click="openChat">开始聊天</el-button>
          </div>
          <div class="tool-item">
            <div class="tool-icon">📅</div>
            <div class="tool-title">日程管理</div>
            <el-button size="small" @click="manageSchedule">管理日程</el-button>
          </div>
        </div>
      </div>
      
      <!-- 工作进度概览 -->
      <div class="work-progress-overview">
        <h4>工作进度概览</h4>
        <div class="progress-stats">
          <div class="progress-item">
            <div class="progress-number">{{ workProgress.total_sessions }}</div>
            <div class="progress-label">总课程数</div>
          </div>
          <div class="progress-item">
            <div class="progress-number">{{ workProgress.completed_sessions }}</div>
            <div class="progress-label">已完成</div>
          </div>
          <div class="progress-item">
            <div class="progress-number">{{ workProgress.total_hours }}</div>
            <div class="progress-label">总学时</div>
          </div>
          <div class="progress-item">
            <div class="progress-number">{{ workProgress.completed_hours }}</div>
            <div class="progress-label">已完成学时</div>
          </div>
          <div class="progress-item highlight">
            <div class="progress-number">{{ workProgress.progress_percentage }}%</div>
            <div class="progress-label">完成进度</div>
          </div>
        </div>
        
        <div class="progress-bar">
          <el-progress 
            :percentage="workProgress.progress_percentage" 
            :stroke-width="20"
            :show-text="false"
          />
        </div>
      </div>
    </div>

    <!-- 课程记录对话框 -->
    <el-dialog
      v-model="courseRecordDialogVisible"
      title="课程记录"
      width="700px"
      :close-on-click-modal="false"
    >
      <el-form :model="courseRecordForm" :rules="courseRecordRules" ref="courseRecordFormRef" label-width="100px">
        <el-form-item label="课程内容" prop="content">
          <el-input
            v-model="courseRecordForm.content"
            type="textarea"
            :rows="4"
            placeholder="请详细记录本次课程的教学内容..."
          />
        </el-form-item>
        
        <el-form-item label="完成进度" prop="progress">
          <el-slider
            v-model="courseRecordForm.progress"
            :min="0"
            :max="100"
            :step="5"
            show-stops
            show-tooltip
          />
          <span class="progress-text">{{ courseRecordForm.progress }}%</span>
        </el-form-item>
        
        <el-form-item label="学生反馈">
          <el-input
            v-model="courseRecordForm.student_feedback"
            type="textarea"
            :rows="3"
            placeholder="记录学生的反馈和表现..."
          />
        </el-form-item>
        
        <el-form-item label="教师笔记">
          <el-input
            v-model="courseRecordForm.teacher_notes"
            type="textarea"
            :rows="3"
            placeholder="记录教学反思和改进建议..."
          />
        </el-form-item>
        
        <el-form-item label="附件上传">
          <el-upload
            action="#"
            :auto-upload="false"
            :on-change="handleFileChange"
            :file-list="fileList"
            :before-upload="beforeFileUpload"
          >
            <el-button type="primary">选择文件</el-button>
            <template #tip>
              <div class="el-upload__tip">
                可上传课件、作业等相关文件，支持jpg/png/pdf/doc/docx格式
              </div>
            </template>
          </el-upload>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="courseRecordDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitCourseRecord" :loading="submittingRecord">
            提交记录
          </el-button>
        </span>
      </template>
    </el-dialog>

    <!-- 加载状态 -->
    <el-loading v-model:visible="loading" />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed, watch } from 'vue';
import { Refresh, Download } from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus';

const props = defineProps({
  applicationId: {
    type: Number,
    required: false,
    default: undefined
  }
});

const emit = defineEmits([
  'open-course-record',
  'track-progress',
  'open-chat',
  'manage-schedule',
  'task-started',
  'task-completed'
]);

// 响应式数据
const loading = ref(false);
const todayTasksLoading = ref(false);
const submittingRecord = ref(false);
const currentDate = ref(new Date());
const dateRange = ref([]);
const courseRecordDialogVisible = ref(false);
const selectedSchedule = ref(null);
const courseRecordFormRef = ref();

const todayTasks = ref([]);
const workSchedule = ref([]);
const workProgress = reactive({
  total_sessions: 0,
  completed_sessions: 0,
  total_hours: 0,
  completed_hours: 0,
  progress_percentage: 0
});

const courseRecordForm = reactive({
  content: '',
  progress: 0,
  student_feedback: '',
  teacher_notes: '',
  attachments: []
});

const courseRecordRules = {
  content: [
    { required: true, message: '请填写课程内容', trigger: 'blur' },
    { min: 10, message: '课程内容至少需要10个字符', trigger: 'blur' }
  ],
  progress: [
    { required: true, message: '请设置完成进度', trigger: 'change' }
  ]
};

const fileList = ref([]);

// 计算属性
const today = computed(() => {
  return new Date().toISOString().split('T')[0];
});

// 监听日期变化
watch(currentDate, () => {
  fetchTodayTasks();
});

// 组件挂载时获取数据
onMounted(() => {
  fetchWorkSchedule();
  fetchTodayTasks();
  fetchWorkProgress();
});

// 获取工作安排 - 暂时使用模拟数据，因为原API已删除
const fetchWorkSchedule = async () => {
  try {
    loading.value = true;
    
    // 模拟工作安排数据
    workSchedule.value = [
      {
        id: 1,
        task_id: 1,
        application_id: props.applicationId,
        date: '2024-01-15',
        start_time: '14:00',
        end_time: '15:30',
        duration: 90,
        status: 'scheduled',
        notes: '高中数学辅导'
      },
      {
        id: 2,
        task_id: 1,
        application_id: props.applicationId,
        date: '2024-01-17',
        start_time: '14:00',
        end_time: '15:30',
        duration: 90,
        status: 'scheduled',
        notes: '高中数学辅导'
      }
    ];
    
  } catch (error) {
    console.error('获取工作安排失败:', error);
    ElMessage.error('获取工作安排失败，请重试');
  } finally {
    loading.value = false;
  }
};

// 获取今日任务 - 暂时使用模拟数据，因为原API已删除
const fetchTodayTasks = async () => {
  try {
    todayTasksLoading.value = true;
    
    // 模拟今日任务数据
    todayTasks.value = [
      {
        id: 1,
        task_id: 1,
        application_id: props.applicationId,
        date: today.value,
        start_time: '14:00',
        end_time: '15:30',
        duration: 90,
        status: 'scheduled',
        notes: '高中数学辅导'
      }
    ];
    
  } catch (error) {
    console.error('获取今日任务失败:', error);
    ElMessage.error('获取今日任务失败，请重试');
  } finally {
    todayTasksLoading.value = false;
  }
};

// 获取工作进度 - 暂时使用模拟数据，因为原API已删除
const fetchWorkProgress = async () => {
  try {
    // 模拟工作进度数据
    Object.assign(workProgress, {
      total_sessions: 10,
      completed_sessions: 3,
      total_hours: 15,
      completed_hours: 4.5,
      progress_percentage: 30
    });
  } catch (error) {
    console.error('获取工作进度失败:', error);
  }
};

// 刷新工作安排
const refreshSchedule = () => {
  fetchWorkSchedule();
};

// 导出日程
const exportSchedule = async () => {
  try {
    ElMessage.info('导出功能开发中...');
  } catch (error) {
    console.error('导出失败:', error);
  }
};

// 刷新任务
const refreshTasks = () => {
  fetchTodayTasks();
};

// 日期范围变化处理
const handleDateRangeChange = () => {
  fetchWorkSchedule();
};

// 检查指定日期是否有课程
const hasClass = (date) => {
  return workSchedule.value.some(schedule => schedule.date === date);
};

// 获取指定日期的课程数量
const getClassCount = (date) => {
  return workSchedule.value.filter(schedule => schedule.date === date).length;
};

// 开始任务
const startTask = async (task) => {
  try {
    await ElMessageBox.confirm(
      '确定要开始这节课吗？',
      '开始上课',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'info'
      }
    );
    
    // 这里可以调用API更新任务状态
    // await workflowAPI.updateTaskStatus(task.id, 'in_progress');
    
    ElMessage.success('课程已开始');
    emit('task-started', task);
    
    // 刷新数据
    await fetchTodayTasks();
    await fetchWorkProgress();
    
  } catch (error) {
    if (error !== 'cancel') {
      console.error('开始任务失败:', error);
      ElMessage.error('开始任务失败，请重试');
    }
  }
};

// 完成任务
const completeTask = async (task) => {
  try {
    await ElMessageBox.confirm(
      '确定要完成这节课吗？',
      '完成课程',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'info'
      }
    );
    
    // 这里可以调用API更新任务状态
    // await workflowAPI.updateTaskStatus(task.id, 'completed');
    
    ElMessage.success('课程已完成');
    emit('task-completed', task);
    
    // 刷新数据
    await fetchTodayTasks();
    await fetchWorkProgress();
    
  } catch (error) {
    if (error !== 'cancel') {
      console.error('完成任务失败:', error);
      ElMessage.error('完成任务失败，请重试');
    }
  }
};

// 查看任务详情
const viewTaskDetail = (task) => {
  ElMessage.info('任务详情功能开发中...');
};

// 打开课程记录
const openCourseRecord = () => {
  // 如果没有选中的课程，提示用户先选择
  if (todayTasks.value.length === 0) {
    ElMessage.warning('今日暂无课程安排');
    return;
  }
  
  // 默认选择第一个课程
  selectedSchedule.value = todayTasks.value[0];
  courseRecordDialogVisible.value = true;
  resetCourseRecordForm();
};

// 提交课程记录
const submitCourseRecord = async () => {
  if (!courseRecordFormRef.value) return;
  
  try {
    await courseRecordFormRef.value.validate();
    
    if (!selectedSchedule.value) {
      ElMessage.warning('请先选择一个课程');
      return;
    }
    
    submittingRecord.value = true;
    
    const data = {
      content: courseRecordForm.content,
      progress: courseRecordForm.progress,
      student_feedback: courseRecordForm.student_feedback,
      teacher_notes: courseRecordForm.teacher_notes,
      attachments: fileList.value.map(file => file.raw || file)
    };
    
    // 模拟提交课程记录
    console.log('模拟提交课程记录:', data);
    ElMessage.success('课程记录提交成功！');
    courseRecordDialogVisible.value = false;
    
    // 刷新数据
    await fetchWorkProgress();
    
  } catch (error) {
    console.error('提交课程记录失败:', error);
    ElMessage.error('提交课程记录失败，请重试');
  } finally {
    submittingRecord.value = false;
  }
};

// 重置课程记录表单
const resetCourseRecordForm = () => {
  courseRecordForm.content = '';
  courseRecordForm.progress = 0;
  courseRecordForm.student_feedback = '';
  courseRecordForm.teacher_notes = '';
  fileList.value = [];
  
  if (courseRecordFormRef.value) {
    courseRecordFormRef.value.resetFields();
  }
};

// 文件上传处理
const handleFileChange = (file) => {
  fileList.value.push(file);
};

const beforeFileUpload = (file) => {
  const isValidType = [
    'image/jpeg', 'image/png', 'application/pdf',
    'application/msword', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
  ].includes(file.type);
  const isLt20M = file.size / 1024 / 1024 < 20;
  
  if (!isValidType) {
    ElMessage.error('只能上传JPG/PNG/PDF/DOC/DOCX格式的文件!');
    return false;
  }
  if (!isLt20M) {
    ElMessage.error('文件大小不能超过20MB!');
    return false;
  }
  return true;
};

// 进度跟踪
const trackProgress = () => {
  emit('track-progress');
};

// 打开聊天
const openChat = () => {
  emit('open-chat');
};

// 管理日程
const manageSchedule = () => {
  emit('manage-schedule');
};

// 获取任务状态类型
const getTaskStatusType = (status) => {
  const typeMap = {
    'scheduled': 'info',
    'in_progress': 'warning',
    'completed': 'success',
    'cancelled': 'danger'
  };
  return typeMap[status] || 'default';
};

// 获取任务状态文本
const getTaskStatusText = (status) => {
  const textMap = {
    'scheduled': '已安排',
    'in_progress': '进行中',
    'completed': '已完成',
    'cancelled': '已取消'
  };
  return textMap[status] || status;
};
</script>

<style scoped>
.content-header {
  text-align: center;
  margin-bottom: 30px;
}

.content-header h3 {
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin-bottom: 10px;
}

.content-header p {
  font-size: 16px;
  color: #666;
}

.working-section {
  display: grid;
  gap: 30px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.section-header h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin: 0;
}

.section-actions {
  display: flex;
  gap: 10px;
}

.work-schedule {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.work-schedule h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.calendar-cell {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  position: relative;
}

.class-indicator {
  position: absolute;
  bottom: 2px;
  font-size: 12px;
}

.class-count {
  position: absolute;
  top: 2px;
  right: 2px;
  background-color: #1890ff;
  color: white;
  border-radius: 50%;
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: bold;
  z-index: 1;
}

.date-filter {
  margin-top: 20px;
  text-align: center;
}

.work-tasks {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.work-tasks h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.loading-container {
  padding: 20px;
  text-align: center;
}

.empty-container {
  padding: 40px 20px;
  text-align: center;
}

.task-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.task-item {
  display: flex;
  align-items: center;
  gap: 15px;
  background-color: white;
  border-radius: 8px;
  padding: 15px;
  border: 1px solid #e9ecef;
}

.task-time {
  font-weight: bold;
  color: #1890ff;
  min-width: 100px;
}

.task-content {
  flex: 1;
}

.task-title {
  font-weight: bold;
  color: #333;
  margin-bottom: 5px;
}

.task-desc {
  font-size: 14px;
  color: #666;
}

.task-location {
  font-size: 14px;
  color: #999;
  margin-top: 5px;
}

.task-status {
  margin-top: 10px;
}

.task-actions {
  margin-top: 10px;
  display: flex;
  gap: 10px;
}

.work-tools {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.work-tools h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.tools-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
}

.tool-item {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
  border: 1px solid #e9ecef;
}

.tool-icon {
  font-size: 32px;
  margin-bottom: 10px;
}

.tool-title {
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.work-progress-overview {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
  margin-top: 30px;
}

.work-progress-overview h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.progress-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 20px;
  margin-bottom: 20px;
}

.progress-item {
  text-align: center;
}

.progress-number {
  font-size: 28px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 5px;
}

.progress-label {
  font-size: 16px;
  color: #666;
}

.progress-item.highlight .progress-number {
  color: #52c41a;
  font-size: 32px;
}

.progress-bar {
  margin-top: 20px;
}

.progress-text {
  margin-left: 10px;
  color: #1890ff;
  font-weight: bold;
}

@media (max-width: 768px) {
  .tools-grid {
    grid-template-columns: 1fr;
  }
  
  .section-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .task-item {
    flex-direction: column;
    align-items: flex-start;
  }
  
  .task-actions {
    width: 100%;
    justify-content: flex-start;
  }
}
</style>
