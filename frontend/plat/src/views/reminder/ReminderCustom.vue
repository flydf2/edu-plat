<template>
  <div class="reminder-container">
    <div class="reminder-header">
      <h2>日程提醒</h2>
      <div class="header-actions">
        <el-button type="primary" @click="openCreateDialog">创建日程</el-button>
        <el-button type="info" @click="createTestData">加载示例数据</el-button>
        <el-select v-model="currentMonth" @change="generateCalendar">
          <el-option 
            v-for="month in months" 
            :key="month.value" 
            :label="month.label" 
            :value="month.value"
          />
        </el-select>
      </div>
    </div>

    <div class="reminder-content">
      <!-- 自制日历 -->
      <div class="custom-calendar">
        <div class="calendar-header">
          <h3>{{ currentYear }}年{{ months.find(m => m.value === currentMonth)?.label }}</h3>
        </div>
        
        <div class="calendar-grid">
          <!-- 星期标题 -->
          <div class="weekdays">
            <div v-for="day in weekdays" :key="day" class="weekday">{{ day }}</div>
          </div>
          
          <!-- 日期网格 -->
          <div class="days-grid">
            <div 
              v-for="day in calendarDays" 
              :key="`${day.date}-${day.isCurrentMonth}`"
              :class="[
                'day-cell',
                { 
                  'other-month': !day.isCurrentMonth,
                  'today': day.isToday,
                  'has-events': day.events.length > 0
                }
              ]"
              @click="handleDateClick(day)"
            >
              <div class="day-number">{{ day.day }}</div>
              <div class="day-events">
                <div 
                  v-for="event in day.events.slice(0, 2)" 
                  :key="event.id"
                  :class="['event-item', `event-${event.priority}`]"
                  @click.stop="handleEventClick(event)"
                >
                  {{ event.title }}
                </div>
                <div v-if="day.events.length > 2" class="more-events">
                  +{{ day.events.length - 2 }} 更多
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 创建日程弹窗 -->
    <el-dialog v-model="showFormDialog" title="创建日程" width="500px">
      <el-form :model="reminderForm" label-width="80px">
        <el-form-item label="标题">
          <el-input v-model="reminderForm.title"></el-input>
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="reminderForm.description" type="textarea"></el-input>
        </el-form-item>
        <el-form-item label="日期">
          <el-date-picker
            v-model="reminderForm.date"
            type="date"
            placeholder="选择日期"
            format="YYYY-MM-DD"
            value-format="YYYY-MM-DD"
          />
        </el-form-item>
        <el-form-item label="优先级">
          <el-select v-model="reminderForm.priority">
            <el-option label="低" value="low"></el-option>
            <el-option label="中" value="medium"></el-option>
            <el-option label="高" value="high"></el-option>
            <el-option label="紧急" value="urgent"></el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showFormDialog = false">取消</el-button>
        <el-button type="primary" @click="saveReminder">保存</el-button>
      </template>
    </el-dialog>

    <!-- 事件详情弹窗 -->
    <el-dialog v-model="showDetailDialog" title="日程详情" width="400px">
      <div v-if="selectedEvent">
        <p><strong>标题：</strong>{{ selectedEvent.title }}</p>
        <p><strong>描述：</strong>{{ selectedEvent.description || '无' }}</p>
        <p><strong>日期：</strong>{{ selectedEvent.date }}</p>
        <p><strong>优先级：</strong>{{ getPriorityText(selectedEvent.priority) }}</p>
      </div>
      <template #footer>
        <el-button @click="showDetailDialog = false">关闭</el-button>
        <el-button type="danger" @click="deleteEvent">删除</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue';
import { ElMessage } from 'element-plus';

// 接口定义
interface ReminderEvent {
  id: string;
  title: string;
  description?: string;
  date: string;
  priority: 'low' | 'medium' | 'high' | 'urgent';
}

interface CalendarDay {
  day: number;
  date: string;
  isCurrentMonth: boolean;
  isToday: boolean;
  events: ReminderEvent[];
}

// 状态
const showFormDialog = ref(false);
const showDetailDialog = ref(false);
const selectedEvent = ref<ReminderEvent | null>(null);
const currentYear = ref(new Date().getFullYear());
const currentMonth = ref(new Date().getMonth() + 1);

// 日程数据
const events = ref<ReminderEvent[]>([]);

// 表单数据
const reminderForm = reactive({
  title: '',
  description: '',
  date: '',
  priority: 'medium' as 'low' | 'medium' | 'high' | 'urgent'
});

// 常量
const weekdays = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];
const months = [
  { value: 1, label: '1月' }, { value: 2, label: '2月' }, { value: 3, label: '3月' },
  { value: 4, label: '4月' }, { value: 5, label: '5月' }, { value: 6, label: '6月' },
  { value: 7, label: '7月' }, { value: 8, label: '8月' }, { value: 9, label: '9月' },
  { value: 10, label: '10月' }, { value: 11, label: '11月' }, { value: 12, label: '12月' }
];

// 计算日历天数
const calendarDays = computed(() => {
  const days: CalendarDay[] = [];
  const firstDay = new Date(currentYear.value, currentMonth.value - 1, 1);
  const lastDay = new Date(currentYear.value, currentMonth.value, 0);
  const today = new Date();
  
  // 获取第一天是星期几（转换为周一开始）
  let startWeekday = firstDay.getDay();
  startWeekday = startWeekday === 0 ? 6 : startWeekday - 1;
  
  // 添加上个月的末尾几天
  const prevMonth = new Date(currentYear.value, currentMonth.value - 2, 0);
  for (let i = startWeekday - 1; i >= 0; i--) {
    const day = prevMonth.getDate() - i;
    const date = `${currentYear.value}-${String(currentMonth.value - 1).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
    days.push({
      day,
      date,
      isCurrentMonth: false,
      isToday: false,
      events: getEventsForDate(date)
    });
  }
  
  // 添加当前月的所有天
  for (let day = 1; day <= lastDay.getDate(); day++) {
    const date = `${currentYear.value}-${String(currentMonth.value).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
    const isToday = today.getFullYear() === currentYear.value && 
                   today.getMonth() + 1 === currentMonth.value && 
                   today.getDate() === day;
    
    days.push({
      day,
      date,
      isCurrentMonth: true,
      isToday,
      events: getEventsForDate(date)
    });
  }
  
  // 补充下个月的开头几天，确保总共42天（6行）
  const nextMonthDays = 42 - days.length;
  for (let day = 1; day <= nextMonthDays; day++) {
    const nextMonth = currentMonth.value === 12 ? 1 : currentMonth.value + 1;
    const nextYear = currentMonth.value === 12 ? currentYear.value + 1 : currentYear.value;
    const date = `${nextYear}-${String(nextMonth).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
    
    days.push({
      day,
      date,
      isCurrentMonth: false,
      isToday: false,
      events: getEventsForDate(date)
    });
  }
  
  return days;
});

// 获取指定日期的事件
const getEventsForDate = (date: string) => {
  return events.value.filter(event => event.date === date);
};

// 生成日历
const generateCalendar = () => {
  // 日历会自动重新计算
};

// 处理日期点击
const handleDateClick = (day: CalendarDay) => {
  reminderForm.date = day.date;
  reminderForm.title = '';
  reminderForm.description = '';
  reminderForm.priority = 'medium';
  showFormDialog.value = true;
};

// 处理事件点击
const handleEventClick = (event: ReminderEvent) => {
  selectedEvent.value = event;
  showDetailDialog.value = true;
};

// 创建日程
const openCreateDialog = () => {
  reminderForm.date = new Date().toISOString().split('T')[0];
  reminderForm.title = '';
  reminderForm.description = '';
  reminderForm.priority = 'medium';
  showFormDialog.value = true;
};

// 保存日程
const saveReminder = () => {
  if (!reminderForm.title || !reminderForm.date) {
    ElMessage.warning('请填写标题和日期');
    return;
  }
  
  const newEvent: ReminderEvent = {
    id: Date.now().toString(),
    title: reminderForm.title,
    description: reminderForm.description,
    date: reminderForm.date,
    priority: reminderForm.priority
  };
  
  events.value.push(newEvent);
  showFormDialog.value = false;
  ElMessage.success('日程创建成功');
};

// 删除事件
const deleteEvent = () => {
  if (selectedEvent.value) {
    const index = events.value.findIndex(e => e.id === selectedEvent.value!.id);
    if (index > -1) {
      events.value.splice(index, 1);
      ElMessage.success('日程删除成功');
    }
  }
  showDetailDialog.value = false;
};

// 创建测试数据
const createTestData = () => {
  const testEvents: ReminderEvent[] = [
    {
      id: '1',
      title: '团队会议',
      description: '每周团队例会',
      date: new Date().toISOString().split('T')[0],
      priority: 'medium'
    },
    {
      id: '2',
      title: '项目截止日期',
      description: '前端项目开发完成',
      date: new Date(Date.now() + 3 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
      priority: 'high'
    },
    {
      id: '3',
      title: '客户演示',
      description: '向客户展示最新功能',
      date: new Date(Date.now() + 7 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
      priority: 'urgent'
    }
  ];
  
  events.value.push(...testEvents);
  ElMessage.success(`已加载 ${testEvents.length} 条测试数据`);
};

// 获取优先级文本
const getPriorityText = (priority: string) => {
  const priorityMap = {
    'low': '低',
    'medium': '中',
    'high': '高',
    'urgent': '紧急'
  };
  return priorityMap[priority as keyof typeof priorityMap] || priority;
};

// 初始化
onMounted(() => {
  generateCalendar();
});
</script>

<style scoped>
.reminder-container {
  padding: 20px;
}

.reminder-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.reminder-content {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  border: 2px solid #10B981; /* 绿色边框表示成功 */
}

.custom-calendar {
  width: 100%;
}

.calendar-header {
  text-align: center;
  margin-bottom: 20px;
}

.calendar-grid {
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  overflow: hidden;
}

.weekdays {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  background: #f5f5f5;
}

.weekday {
  padding: 10px;
  text-align: center;
  font-weight: bold;
  border-right: 1px solid #e0e0e0;
}

.weekday:last-child {
  border-right: none;
}

.days-grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
}

.day-cell {
  min-height: 100px;
  border-right: 1px solid #e0e0e0;
  border-bottom: 1px solid #e0e0e0;
  padding: 8px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.day-cell:hover {
  background-color: #f0f9ff;
}

.day-cell:nth-child(7n) {
  border-right: none;
}

.day-cell.other-month {
  color: #ccc;
  background-color: #fafafa;
}

.day-cell.today {
  background-color: #e3f2fd;
}

.day-cell.has-events {
  background-color: #f0f9ff;
}

.day-number {
  font-weight: bold;
  margin-bottom: 4px;
}

.day-events {
  font-size: 12px;
}

.event-item {
  background: #3B82F6;
  color: white;
  padding: 2px 4px;
  margin-bottom: 2px;
  border-radius: 3px;
  cursor: pointer;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.event-low {
  background: #10B981;
}

.event-medium {
  background: #3B82F6;
}

.event-high {
  background: #F59E0B;
}

.event-urgent {
  background: #EF4444;
}

.more-events {
  color: #666;
  font-size: 11px;
  margin-top: 2px;
}
</style>
