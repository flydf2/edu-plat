<template>
  <div class="schedule-management-container">
    <h1>日程提醒</h1>
    
    <!-- 操作栏 -->
    <el-card class="action-card">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-date-picker
            v-model="selectedDate"
            type="date"
            placeholder="选择日期"
            style="width: 200px; margin-right: 20px;"
          />
          <el-button type="primary" @click="navigateToToday">今天</el-button>
        </el-col>
        <el-col :span="12" style="text-align: right;">
          <el-button type="primary" @click="createEvent">
            <el-icon><Plus /></el-icon>
            添加日程
          </el-button>
        </el-col>
      </el-row>
    </el-card>
    
    <!-- 日历视图 -->
    <el-card class="calendar-card">
      <template #header>
        <div class="calendar-header">
          <el-button @click="prevMonth" size="small">
            <el-icon><ArrowLeft /></el-icon>
          </el-button>
          <h3>{{ currentYear }}年{{ currentMonth }}月</h3>
          <el-button @click="nextMonth" size="small">
            <el-icon><ArrowRight /></el-icon>
          </el-button>
        </div>
      </template>
      <div class="calendar-container">
        <!-- 星期标题 -->
        <div class="calendar-weekdays">
          <div v-for="day in weekdays" :key="day" class="weekday">{{ day }}</div>
        </div>
        <!-- 日历格子 -->
        <div class="calendar-days">
          <div v-for="(day, index) in calendarDays" :key="index" class="calendar-day" :class="{ 'today': day.isToday, 'other-month': day.isOtherMonth, 'has-event': day.hasEvent }">
            <div class="day-number">{{ day.day }}</div>
            <div v-if="day.hasEvent" class="event-indicator"></div>
          </div>
        </div>
      </div>
    </el-card>
    
    <!-- 今日日程 -->
    <el-card class="today-events-card">
      <template #header>
        <h3>今日日程</h3>
      </template>
      <el-list>
        <el-list-item v-for="event in todayEvents" :key="event.id">
          <template #prefix>
            <div class="event-time">{{ event.time }}</div>
          </template>
          <div class="event-content">
            <div class="event-title">{{ event.title }}</div>
            <div class="event-description">{{ event.description }}</div>
          </div>
          <template #suffix>
            <el-button type="primary" size="small" @click="viewEvent(event)">
              查看
            </el-button>
          </template>
        </el-list-item>
        <el-empty v-if="todayEvents.length === 0" description="今日无日程" />
      </el-list>
    </el-card>
    
    <!-- 日程详情对话框 -->
    <el-dialog
      v-model="eventDialogVisible"
      :title="isEditing ? '编辑日程' : '添加日程'"
      width="600px"
    >
      <el-form :model="eventForm" :rules="rules" ref="eventFormRef" label-width="120px">
        <el-form-item label="日程标题" prop="title">
          <el-input v-model="eventForm.title" placeholder="请输入日程标题" />
        </el-form-item>
        
        <el-form-item label="日期" prop="date">
          <el-date-picker
            v-model="eventForm.date"
            type="date"
            placeholder="选择日期"
            style="width: 100%"
          />
        </el-form-item>
        
        <el-form-item label="时间" prop="time">
          <el-time-picker
            v-model="eventForm.time"
            placeholder="选择时间"
            style="width: 100%"
          />
        </el-form-item>
        
        <el-form-item label="类型" prop="type">
          <el-select v-model="eventForm.type" placeholder="请选择日程类型">
            <el-option label="教学" value="teaching" />
            <el-option label="会议" value="meeting" />
            <el-option label="面试" value="interview" />
            <el-option label="其他" value="other" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="描述" prop="description">
          <el-input
            v-model="eventForm.description"
            type="textarea"
            :rows="4"
            placeholder="请输入日程描述"
          />
        </el-form-item>
        
        <el-form-item label="提醒" prop="reminder">
          <el-select v-model="eventForm.reminder" placeholder="请选择提醒时间">
            <el-option label="不提醒" value="none" />
            <el-option label="10分钟前" value="10min" />
            <el-option label="30分钟前" value="30min" />
            <el-option label="1小时前" value="1h" />
            <el-option label="1天前" value="1d" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="eventDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleEventSubmit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { Plus, ArrowLeft, ArrowRight } from '@element-plus/icons-vue'

// 日期和时间
const selectedDate = ref(new Date())
const currentDate = ref(new Date())

// 对话框
const eventDialogVisible = ref(false)
const isEditing = ref(false)
const eventFormRef = ref()

// 日程表单数据
const eventForm = reactive({
  id: '',
  title: '',
  date: new Date(),
  time: '',
  type: '',
  description: '',
  reminder: '10min'
})

// 表单验证规则
const rules = {
  title: [
    { required: true, message: '请输入日程标题', trigger: 'blur' }
  ],
  date: [
    { required: true, message: '请选择日期', trigger: 'change' }
  ],
  time: [
    { required: true, message: '请选择时间', trigger: 'change' }
  ],
  type: [
    { required: true, message: '请选择日程类型', trigger: 'change' }
  ]
}

// 星期标题
const weekdays = ['日', '一', '二', '三', '四', '五', '六']

// 当前年份和月份
const currentYear = computed(() => currentDate.value.getFullYear())
const currentMonth = computed(() => currentDate.value.getMonth() + 1)

// 生成日历天数
const calendarDays = computed(() => {
  const year = currentDate.value.getFullYear()
  const month = currentDate.value.getMonth()
  
  // 当月第一天
  const firstDay = new Date(year, month, 1)
  // 当月最后一天
  const lastDay = new Date(year, month + 1, 0)
  // 当月第一天是星期几
  const firstDayOfWeek = firstDay.getDay()
  // 当月天数
  const daysInMonth = lastDay.getDate()
  
  const days = []
  
  // 上个月的天数
  const prevMonthLastDay = new Date(year, month, 0).getDate()
  
  // 填充上个月的日期
  for (let i = firstDayOfWeek - 1; i >= 0; i--) {
    days.push({
      day: prevMonthLastDay - i,
      isOtherMonth: true,
      isToday: false,
      hasEvent: false
    })
  }
  
  // 填充当月的日期
  const today = new Date()
  for (let i = 1; i <= daysInMonth; i++) {
    const date = new Date(year, month, i)
    days.push({
      day: i,
      isOtherMonth: false,
      isToday: date.toDateString() === today.toDateString(),
      hasEvent: Math.random() > 0.7 // 模拟有事件
    })
  }
  
  // 填充下个月的日期
  const remainingDays = 42 - days.length // 6行7列
  for (let i = 1; i <= remainingDays; i++) {
    days.push({
      day: i,
      isOtherMonth: true,
      isToday: false,
      hasEvent: false
    })
  }
  
  return days
})

// 今日日程
const todayEvents = reactive([
  { id: '1', title: 'Vue 3 实战课程', time: '09:00-11:00', description: '第三章：Composition API', type: 'teaching' },
  { id: '2', title: '教学会议', time: '14:00-15:00', description: '讨论新课程计划', type: 'meeting' },
  { id: '3', title: '学生面试', time: '16:00-17:00', description: '面试学生 李四', type: 'interview' }
])

// 导航到今天
const navigateToToday = () => {
  currentDate.value = new Date()
  selectedDate.value = new Date()
}

// 上个月
const prevMonth = () => {
  currentDate.value = new Date(currentDate.value.getFullYear(), currentDate.value.getMonth() - 1, 1)
}

// 下个月
const nextMonth = () => {
  currentDate.value = new Date(currentDate.value.getFullYear(), currentDate.value.getMonth() + 1, 1)
}

// 创建日程
const createEvent = () => {
  isEditing.value = false
  Object.assign(eventForm, {
    id: '',
    title: '',
    date: new Date(),
    time: '',
    type: '',
    description: '',
    reminder: '10min'
  })
  eventDialogVisible.value = true
}

// 查看日程
const viewEvent = (event: any) => {
  isEditing.value = false
  Object.assign(eventForm, event)
  eventDialogVisible.value = true
}

// 提交通程表单
const handleEventSubmit = () => {
  eventFormRef.value.validate((valid: boolean) => {
    if (valid) {
      // 实际项目中这里会调用 API 保存日程
      console.log('Event form submitted:', eventForm)
      if (isEditing.value) {
        // 更新现有日程
        const index = todayEvents.findIndex(e => e.id === eventForm.id)
        if (index !== -1) {
          todayEvents[index] = { ...eventForm }
        }
      } else {
        // 创建新日程
        todayEvents.push({
          ...eventForm,
          id: String(todayEvents.length + 1)
        })
      }
      eventDialogVisible.value = false
    } else {
      console.log('Form validation failed')
      return false
    }
  })
}

// 初始化
onMounted(() => {
  // 实际项目中这里会调用 API 获取日程数据
})
</script>

<style scoped>
.schedule-management-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.schedule-management-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.action-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.calendar-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.calendar-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.calendar-header h3 {
  margin: 0;
  color: #303133;
}

.calendar-container {
  padding: 20px;
}

.calendar-weekdays {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 10px;
  margin-bottom: 10px;
}

.weekday {
  text-align: center;
  font-weight: bold;
  color: #606266;
  padding: 10px 0;
}

.calendar-days {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 10px;
}

.calendar-day {
  aspect-ratio: 1;
  border-radius: 8px;
  background-color: #f9f9f9;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  position: relative;
  cursor: pointer;
  transition: all 0.3s ease;
}

.calendar-day:hover {
  background-color: #ecf5ff;
}

.calendar-day.today {
  background-color: #409eff;
  color: white;
}

.calendar-day.other-month {
  color: #c0c4cc;
}

.calendar-day.has-event .event-indicator {
  position: absolute;
  bottom: 5px;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background-color: #409eff;
}

.today-events-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.today-events-card h3 {
  margin: 0;
  color: #303133;
}

.event-time {
  min-width: 100px;
  font-weight: bold;
  color: #409eff;
}

.event-content {
  flex: 1;
  margin-left: 20px;
}

.event-title {
  font-weight: bold;
  color: #303133;
  margin-bottom: 5px;
}

.event-description {
  color: #606266;
  font-size: 14px;
}
</style>