<template>
  <div class="reminder-container">
    <div class="reminder-header">
      <h2>日程提醒</h2>
      <div class="header-actions">
        <el-button type="primary" @click="openCreateDialog">创建日程</el-button>
        <el-button type="info" @click="createTestData">加载示例数据</el-button>
        <el-select v-model="viewMode" @change="changeView">
          <el-option label="月视图" value="month"></el-option>
          <el-option label="周视图" value="week"></el-option>
          <el-option label="日视图" value="day"></el-option>
        </el-select>
      </div>
    </div>

    <div class="reminder-content">
      <!-- 加载状态 -->
      <div v-if="isLoading && !calendarInitialized" class="loading-overlay">
        <el-loading 
          :loading="true"
          text="正在加载日历..."
          background="rgba(255, 255, 255, 0.8)"
        />
      </div>
      <template>
        
        
      <!-- 日历组件 -->
       <FullCalendar ></FullCalendar>
      <FullCalendar
        ref="calendarRef"
        :plugins="calendarPlugins"
        :initialView="currentView"
        :headerToolbar="headerToolbar"
        :events="calendarEvents"
        :height="'auto'"
        :aspectRatio="1.35"
        :locale="'zh-cn'"
        :firstDay="1"
        :nowIndicator="true"
        :dayMaxEvents="3"
        :moreLinkClick="'popover'"
        :eventDisplay="'block'"
        :displayEventTime="true"
        :displayEventEnd="false"
        :weekends="true"
        :selectable="true"
        :selectMirror="true"
        :dayHeaders="true"
        :eventMouseEnter="handleEventMouseEnter"
        :eventMouseLeave="handleEventMouseLeave"
        @dateClick="handleDateClick"
        @eventClick="handleEventClick"
        @select="handleDateSelect"
        @viewDidMount="handleCalendarMount"
      />
      </template>
      <!-- 空状态提示 -->
      <div v-if="!isLoading && calendarInitialized && reminders.length === 0" class="empty-state">
        <el-empty description="暂无日程安排">
          <el-button type="primary" @click="openCreateDialog">创建第一个日程</el-button>
          <el-button type="info" @click="createTestData">加载示例数据</el-button>
        </el-empty>
      </div>
    </div>

    <!-- 日程详情弹窗 -->
    <el-dialog v-model="showDetailDialog" title="日程详情" width="500px">
      <div v-if="selectedReminder" class="reminder-detail">
        <h3>{{ selectedReminder.title }}</h3>
        <p class="detail-item"><span class="label">时间:</span> {{ formatDateTime(selectedReminder.start_time) }} - {{ formatDateTime(selectedReminder.end_time) }}</p>
        <p class="detail-item"><span class="label">地点:</span> {{ selectedReminder.location || '无' }}</p>
        <p class="detail-item"><span class="label">优先级:</span> <span :class="'priority-' + selectedReminder.priority">{{ getPriorityText(selectedReminder.priority) }}</span></p>
        <p class="detail-item"><span class="label">描述:</span> {{ selectedReminder.description || '无' }}</p>
        <p class="detail-item"><span class="label">状态:</span> {{ getStatusText(selectedReminder.status) }}</p>
        <p class="detail-item" v-if="selectedReminder.repeat_type !== 'none'"><span class="label">重复:</span> {{ getRepeatText(selectedReminder) }}</p>
        <div class="detail-item" v-if="selectedReminder.participants && selectedReminder.participants.length > 0">
          <span class="label">参与者:</span>
          <div class="participants">
            <span v-for="participant in selectedReminder.participants" :key="participant.id" class="participant-tag">{{ participant.user_name }} ({{ getRoleText(participant.role) }})</span>
          </div>
        </div>
        <div class="detail-item" v-if="selectedReminder.attachments && selectedReminder.attachments.length > 0">
          <span class="label">附件:</span>
          <div class="attachments">
            <a v-for="attachment in selectedReminder.attachments" :key="attachment.id" :href="attachment.file_url" target="_blank" class="attachment-link">{{ attachment.file_name }}</a>
          </div>
        </div>
      </div>
      <div slot="footer" class="dialog-footer">
        <el-button @click="showDetailDialog = false">关闭</el-button>
        <el-button type="primary" @click="editReminder">编辑</el-button>
        <el-button type="danger" @click="handleDeleteReminder">删除</el-button>
      </div>
    </el-dialog>

    <!-- 创建/编辑日程弹窗 -->
    <el-dialog v-model="showFormDialog" :title="isEditing ? '编辑日程' : '创建日程'" width="600px">
      <el-form ref="reminderFormRef" :model="reminderForm" :rules="reminderRules" label-width="100px">
        <el-form-item label="标题" prop="title">
          <el-input v-model="reminderForm.title"></el-input>
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="reminderForm.description" type="textarea"></el-input>
        </el-form-item>
        <el-form-item label="开始时间" prop="start_time">
          <el-date-picker
            v-model="reminderForm.start_time"
            type="datetime"
            placeholder="选择开始时间"
            format="yyyy-MM-dd HH:mm"
            value-format="yyyy-MM-dd'T'HH:mm:ss'Z'"
          ></el-date-picker>
        </el-form-item>
        <el-form-item label="结束时间" prop="end_time">
          <el-date-picker
            v-model="reminderForm.end_time"
            type="datetime"
            placeholder="选择结束时间"
            format="yyyy-MM-dd HH:mm"
            value-format="yyyy-MM-dd'T'HH:mm:ss'Z'"
          ></el-date-picker>
        </el-form-item>
        <el-form-item label="全天事件">
          <el-switch v-model="reminderForm.all_day" @change="handleAllDayChange"></el-switch>
        </el-form-item>
        <el-form-item label="重复类型">
          <el-select v-model="reminderForm.repeat_type">
            <el-option label="不重复" value="none"></el-option>
            <el-option label="每日" value="daily"></el-option>
            <el-option label="每周" value="weekly"></el-option>
            <el-option label="每月" value="monthly"></el-option>
            <el-option label="每年" value="yearly"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item v-if="reminderForm.repeat_type !== 'none'" label="重复间隔">
          <el-input v-model="reminderForm.repeat_interval" type="number" min="1"></el-input>
        </el-form-item>
        <el-form-item v-if="reminderForm.repeat_type !== 'none'" label="结束日期">
          <el-date-picker
            v-model="reminderForm.repeat_end_date"
            type="date"
            placeholder="选择结束日期"
            format="yyyy-MM-dd"
            value-format="yyyy-MM-dd"
          ></el-date-picker>
        </el-form-item>
        <el-form-item label="提醒时间">
          <el-date-picker
            v-model="reminderForm.reminder_time"
            type="datetime"
            placeholder="选择提醒时间"
            format="yyyy-MM-dd HH:mm"
            value-format="yyyy-MM-dd'T'HH:mm:ss'Z'"
          ></el-date-picker>
        </el-form-item>
        <el-form-item label="地点">
          <el-input v-model="reminderForm.location"></el-input>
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
      <div slot="footer" class="dialog-footer">
        <el-button @click="showFormDialog = false">取消</el-button>
        <el-button type="primary" @click="submitForm">保存</el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed, reactive } from 'vue';
// 修复FullCalendar模块导入
// @ts-ignore - 忽略FullCalendar类型声明问题
import FullCalendar from '@fullcalendar/vue3';
import dayGridPlugin from '@fullcalendar/daygrid';
import timeGridPlugin from '@fullcalendar/timegrid';
import interactionPlugin from '@fullcalendar/interaction';
import type { EventInput } from '@fullcalendar/core';

// 确保TypeScript能够识别FullCalendar模块
declare module '@fullcalendar/core';
declare module '@fullcalendar/daygrid';
declare module '@fullcalendar/timegrid';
declare module '@fullcalendar/interaction';
import { createReminder, getRemindersInRange, updateReminder, deleteReminder } from '../../api/reminder';
import type { Reminder } from '../../types/reminder';
import { ElMessage, ElForm } from 'element-plus';
import 'element-plus/es/components/message/style/css';
import 'element-plus/es/components/notification/style/css';
// 状态变量
const calendarRef = ref<InstanceType<typeof FullCalendar> | null>(null);
const showDetailDialog = ref(false);
const showFormDialog = ref(false);
const selectedReminder = ref<Reminder | null>(null);
const calendarEvents = ref<EventInput[]>([]);
const currentView = ref('dayGridMonth');
// const currentDate = ref(new Date()); // 暂时不使用
const isEditing = ref(false);
const viewMode = ref('month');
const reminders = ref<any[]>([]);
const reminderFormRef = ref<InstanceType<typeof ElForm> | null>(null);
const isLoading = ref(true);
const calendarInitialized = ref(false);

// FullCalendar配置
const calendarPlugins = [dayGridPlugin, timeGridPlugin, interactionPlugin];
const headerToolbar = {
  left: 'prev,next today',
  center: 'title',
  right: 'dayGridMonth,timeGridWeek,timeGridDay'
};

// 表单数据
const reminderForm = reactive<{
  id?: number,
  title: string,
  description: string,
  start_time: string,
  end_time: string,
  all_day: boolean,
  repeat_type: 'none' | 'daily' | 'weekly' | 'monthly' | 'yearly',
  repeat_interval: number,
  repeat_end_date?: string,
  reminder_time?: string,
  location?: string,
  priority: 'low' | 'medium' | 'high' | 'urgent'
}>({
  title: '',
  description: '',
  start_time: '',
  end_time: '',
  all_day: false,
  repeat_type: 'none',
  repeat_interval: 1,
  priority: 'medium'
});

// 格式化日期时间
const formatDateTime = (dateStr: string) => {
  if (!dateStr) return '';
  const date = new Date(dateStr);
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  });
};

// 获取优先级文本
const getPriorityText = (priority: string) => {
  const priorities: Record<string, string> = {
    'low': '低',
    'medium': '中',
    'high': '高',
    'urgent': '紧急'
  };
  return priorities[priority] || priority;
};

// 获取状态文本
const getStatusText = (status: string) => {
  const statuses: Record<string, string> = {
    'active': '进行中',
    'completed': '已完成',
    'cancelled': '已取消'
  };
  return statuses[status] || status;
};

// 获取重复文本
const getRepeatText = (reminder: any) => {
  const repeatTypes: Record<string, string> = {
    'daily': '每日',
    'weekly': '每周',
    'monthly': '每月',
    'yearly': '每年'
  };
  let text = `${repeatTypes[reminder.repeat_type]} 每 ${reminder.repeat_interval} 次`;
  if (reminder.repeat_end_date) {
    text += `，直到 ${new Date(reminder.repeat_end_date).toLocaleDateString('zh-CN')}`;
  }
  return text;
};

// 获取角色文本
const getRoleText = (role: string) => {
  const roles: Record<string, string> = {
    'organizer': '组织者',
    'participant': '参与者'
  };
  return roles[role] || role;
};

// 表单规则
const reminderRules = {
  title: [{ required: true, message: '请输入标题', trigger: 'blur' }],
  start_time: [{ required: true, message: '请选择开始时间', trigger: 'change' }],
  end_time: [
    { required: true, message: '请选择结束时间', trigger: 'change' },
    {
      validator: (_rule: any, value: string, callback: any) => {
        if (reminderForm.start_time && value && new Date(value) < new Date(reminderForm.start_time)) {
          callback(new Error('结束时间不能早于开始时间'));
        } else {
          callback();
        }
      },
      trigger: 'change'
    }
  ]
};

// 创建测试数据
const createTestData = () => {
  const now = new Date();
  const testReminders = [
    {
      id: 1,
      title: '团队会议',
      description: '每周团队例会',
      start_time: new Date(now.getTime() + 24 * 60 * 60 * 1000).toISOString(),
      end_time: new Date(now.getTime() + 24 * 60 * 60 * 1000 + 2 * 60 * 60 * 1000).toISOString(),
      all_day: false,
      repeat_type: 'weekly' as const,
      repeat_interval: 1,
      reminder_time: new Date(now.getTime() + 24 * 60 * 60 * 1000 - 30 * 60 * 1000).toISOString(),
      location: '会议室A',
      color: '#3B82F6',
      priority: 'medium' as const,
      status: 'active' as const,
      created_by: 1,
      created_at: now.toISOString(),
      updated_at: now.toISOString()
    },
    {
      id: 2,
      title: '项目截止日期',
      description: '前端项目开发完成',
      start_time: new Date(now.getTime() + 3 * 24 * 60 * 60 * 1000).toISOString(),
      end_time: new Date(now.getTime() + 3 * 24 * 60 * 60 * 1000 + 8 * 60 * 60 * 1000).toISOString(),
      all_day: true,
      repeat_type: 'none' as const,
      repeat_interval: 1,
      location: '线上',
      color: '#F56C6C',
      priority: 'high' as const,
      status: 'active' as const,
      created_by: 1,
      created_at: now.toISOString(),
      updated_at: now.toISOString()
    }
  ];
  
  console.log('使用测试数据:', testReminders);
  reminders.value = testReminders;
  updateCalendarEvents();
};

// 初始化日历
onMounted(() => {
  console.log('日历组件初始化开始');
  
  // 立即初始化空的日历事件数组，确保日历显示
  calendarEvents.value = [];
  isLoading.value = true;
  calendarInitialized.value = false;
  
  // 异步获取日程数据
  fetchReminders().then(() => {
    console.log('日程数据获取完成');
  }).catch(error => {
    console.error('初始化获取日程失败:', error);
    // API失败时也确保日历显示
    console.log('API失败，但日历仍会显示');
  }).finally(() => {
    // 确保在日历挂载后结束加载状态
    setTimeout(() => {
      if (!calendarInitialized.value) {
        console.log('强制结束加载状态');
        isLoading.value = false;
        calendarInitialized.value = true;
      }
    }, 3000);
  });
  
  // 检查是否需要测试数据
  setTimeout(() => {
    if (reminders.value.length === 0 && calendarInitialized.value) {
      console.log('自动加载测试数据以确保日历有内容');
      createTestData();
    }
  }, 3000);
  
  console.log('日历组件初始化设置完成');
});

// 定义日历API
const calendarApi = computed(() => calendarRef.value?.getApi());

// 清理日历
onUnmounted(() => {
  if (calendarApi.value) {
    calendarApi.value.destroy();
  }
});

// 获取日程列表
const fetchReminders = async () => {
  try {
    // 获取当前日期前后一个月的日程
    const startDate = new Date();
    startDate.setMonth(startDate.getMonth() - 1);
    const endDate = new Date();
    endDate.setMonth(endDate.getMonth() + 1);

    console.log('发起日程请求:', {
      start: startDate.toISOString(),
      end: endDate.toISOString()
    });

    const response = await getRemindersInRange(
      startDate.toISOString(),
      endDate.toISOString()
    );

    console.log('API响应:', response);

    // 根据实际API响应结构处理数据
    if (response && response.data) {
      reminders.value = Array.isArray(response.data) ? response.data : [];
      console.log('解析的日程数据:', reminders.value);
      updateCalendarEvents();
      
      if (reminders.value.length > 0) {
        ElMessage.success(`成功加载 ${reminders.value.length} 条日程`);
      } else {
        console.log('API返回空数据，日历将显示为空白状态');
        ElMessage.info('暂无日程数据');
      }
    } else {
      console.warn('API返回数据格式异常:', response);
      reminders.value = [];
      updateCalendarEvents(); // 确保空状态下也更新日历
      ElMessage.warning('API返回数据格式异常，日历显示空白状态');
    }
  } catch (error) {
    console.error('获取日程失败:', error);
    ElMessage.warning('无法连接到服务器，请检查网络连接');
    reminders.value = [];
    updateCalendarEvents(); // 确保错误状态下也更新日历
    
    // 不要抛出异常，让日历继续显示
    return Promise.resolve();
  }
};

// 更新日历事件
const updateCalendarEvents = () => {
  console.log('开始更新日历事件，日程数量:', reminders.value.length);
  
  calendarEvents.value = reminders.value.map(reminder => {
    // 处理日期格式，移除时区信息或转换为UTC
    const formatDate = (dateStr: string) => {
      // 检查是否包含时区信息
      if (dateStr.includes('+')) {
        // 分割日期和时区
        const parts = dateStr.split('+');
        // 取日期部分并添加Z表示UTC时间
        return parts[0] + 'Z';
      }
      return dateStr;
    };
    
    const event = {
      id: reminder.id.toString(),
      title: reminder.title,
      start: formatDate(reminder.start_time),
      end: formatDate(reminder.end_time),
      allDay: reminder.all_day,
      backgroundColor: reminder.color || '#3B82F6',
      borderColor: reminder.color || '#3B82F6',
      textColor: '#fff'
    };
    console.log('创建日历事件:', event);
    return event;
  });
  
  console.log('日历事件更新完成，事件数量:', calendarEvents.value.length);
};

// 切换视图
const changeView = () => {
  currentView.value = viewMode.value === 'month' ? 'dayGridMonth' :
                      viewMode.value === 'week' ? 'timeGridWeek' : 'timeGridDay';
};

// 处理日期点击
const handleDateClick = (info: any) => {
  // 重置表单
  resetForm();
  // 设置默认时间
  const start = new Date(info.dateStr);
  const end = new Date(start);
  end.setHours(start.getHours() + 1);

  reminderForm.start_time = start.toISOString();
  reminderForm.end_time = end.toISOString();

  isEditing.value = false;
  showFormDialog.value = true;
};

// 处理事件点击
const handleEventClick = (info: any) => {
  const reminderId = parseInt(info.event.id);
  const reminder = reminders.value.find(r => r.id === reminderId);

  if (reminder) {
    selectedReminder.value = { ...reminder };
    showDetailDialog.value = true;
  }
};

// 处理日期选择
const handleDateSelect = (selectInfo: any) => {
  console.log('日期选择:', selectInfo);
  
  // 重置表单
  resetForm();
  // 设置选择的时间范围
  reminderForm.start_time = selectInfo.startStr;
  reminderForm.end_time = selectInfo.endStr;
  
  isEditing.value = false;
  showFormDialog.value = true;
  
  // 清除选择状态
  const calendarApi = selectInfo.view.calendar;
  calendarApi.unselect();
};

// 处理事件鼠标悬停
const handleEventMouseEnter = (info: any) => {
  console.log('事件悬停:', info.event.title);
  // 可以在这里添加tooltip或其他交互效果
};

// 处理事件鼠标离开
const handleEventMouseLeave = (info: any) => {
  console.log('事件离开:', info.event.title);
  // 清除悬停效果
};

// 处理日历挂载完成
const handleCalendarMount = (info: any) => {
  console.log('日历视图挂载完成:', info);
  calendarInitialized.value = true;
  isLoading.value = false;
  
  // 确保日历正确显示
  setTimeout(() => {
    if (calendarApi.value) {
      calendarApi.value.updateSize();
      console.log('日历尺寸已更新');
    }
  }, 100);
};

// 创建日程
const openCreateDialog = () => {
  resetForm();
  isEditing.value = false;
  showFormDialog.value = true;
};

// 编辑日程
const editReminder = () => {
  if (selectedReminder.value) {
    // 填充表单
    reminderForm.id = selectedReminder.value.id;
    reminderForm.title = selectedReminder.value.title;
    reminderForm.description = selectedReminder.value.description || '';
    reminderForm.start_time = selectedReminder.value.start_time;
    reminderForm.end_time = selectedReminder.value.end_time;
    reminderForm.all_day = selectedReminder.value.all_day || false;
    reminderForm.repeat_type = selectedReminder.value.repeat_type || 'none';
    reminderForm.repeat_interval = selectedReminder.value.repeat_interval || 1;
    reminderForm.repeat_end_date = selectedReminder.value.repeat_end_date;
    reminderForm.reminder_time = selectedReminder.value.reminder_time;
    reminderForm.location = selectedReminder.value.location;
    reminderForm.priority = selectedReminder.value.priority || 'medium';

    isEditing.value = true;
    showDetailDialog.value = false;
    showFormDialog.value = true;
  }
};

// 提交表单
const submitForm = async () => {
  if (reminderFormRef.value) {
    reminderFormRef.value.validate(async (valid: boolean) => {
      if (valid) {
        try {
          if (isEditing.value && reminderForm.id) {
            // 更新日程
            await updateReminder(reminderForm.id, reminderForm);
            ElMessage.success('更新日程成功');
          } else {
            // 创建日程
            await createReminder(reminderForm);
            ElMessage.success('创建日程成功');
          }

          showFormDialog.value = false;
          fetchReminders(); // 重新获取日程
        } catch (error) {
          ElMessage.error(isEditing.value ? '更新日程失败' : '创建日程失败');
          console.error('Failed to submit reminder:', error);
        }
      }
    });
  }
};

// 删除日程
const handleDeleteReminder = async () => {
  if (selectedReminder.value && selectedReminder.value.id) {
    try {
      await deleteReminder(selectedReminder.value.id);
      ElMessage.success('删除日程成功');
      showDetailDialog.value = false;
      fetchReminders(); // 重新获取日程
    } catch (error) {
      ElMessage.error('删除日程失败');
      console.error('Failed to delete reminder:', error);
    }
  }
};

// 重置表单
const resetForm = () => {
  reminderForm.id = undefined;
  reminderForm.title = '';
  reminderForm.description = '';
  reminderForm.start_time = '';
  reminderForm.end_time = '';
  reminderForm.all_day = false;
  reminderForm.repeat_type = 'none';
  reminderForm.repeat_interval = 1;
  reminderForm.repeat_end_date = undefined;
  reminderForm.reminder_time = undefined;
  reminderForm.location = undefined;
  reminderForm.priority = 'medium';

  if (reminderFormRef.value) {
    reminderFormRef.value.resetFields();
  }
};

// 处理全天事件切换
const handleAllDayChange = () => {
  if (reminderForm.all_day) {
    // 设置为全天事件时，将时间设置为0点
    if (reminderForm.start_time) {
      const date = new Date(reminderForm.start_time);
      date.setHours(0, 0, 0, 0);
      reminderForm.start_time = date.toISOString();
    }
    if (reminderForm.end_time) {
      const date = new Date(reminderForm.end_time);
      date.setHours(23, 59, 59, 999);
      reminderForm.end_time = date.toISOString();
    }
  }
};

// 已移除重复的formatDateTime函数声明;

// 已移除重复的getPriorityText、getStatusText、getRepeatText和getRoleText函数声明
// 保留第256行、267行、277行和292行的原始实现
</script>

<style scoped>
.reminder-container {
  padding: 20px;
  height: 100%;
  display: flex;
  flex-direction: column;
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
  flex: 1;
  overflow: hidden;
  min-height: 600px; /* 确保有最小高度 */
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  padding: 20px;
}

/* FullCalendar 样式优化 */
.reminder-content :deep(.fc) {
  height: 100% !important;
  min-height: 500px;
}

.reminder-content :deep(.fc-view-harness) {
  min-height: 500px;
}

.reminder-content :deep(.fc-daygrid-body) {
  min-height: 400px;
}

.reminder-content :deep(.fc-scrollgrid) {
  border: 1px solid #e4e7ed;
  border-radius: 6px;
}

.reminder-content :deep(.fc-header-toolbar) {
  margin-bottom: 20px;
  padding: 15px;
  background: #f8f9fa;
  border-radius: 6px 6px 0 0;
}

.reminder-content :deep(.fc-button-primary) {
  background-color: #409eff;
  border-color: #409eff;
}

.reminder-content :deep(.fc-button-primary:hover) {
  background-color: #337ecc;
  border-color: #337ecc;
}

.reminder-content :deep(.fc-today-button) {
  background-color: #67c23a;
  border-color: #67c23a;
}

/* 确保日历事件可见 */
.reminder-content :deep(.fc-event) {
  border-radius: 4px;
  padding: 2px 4px;
  font-size: 12px;
  cursor: pointer;
}

.reminder-content :deep(.fc-event:hover) {
  opacity: 0.8;
  transform: scale(1.02);
  transition: all 0.2s ease;
}

.calendar-container {
  width: 100%;
  height: 100%;
}

.reminder-detail {
  padding: 10px 0;
}

.detail-item {
  margin-bottom: 15px;
}

.label {
  font-weight: bold;
  margin-right: 10px;
  display: inline-block;
  width: 60px;
}

.priority-low {
  color: #67C23A;
}

.priority-medium {
  color: #E6A23C;
}

.priority-high {
  color: #F56C6C;
}

.priority-urgent {
  color: #FF0000;
}

.participants {
  display: flex;
  flex-wrap: wrap;
  gap: 5px;
  margin-top: 5px;
}

.participant-tag {
  background-color: #F0F2F5;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.attachments {
  margin-top: 5px;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.attachment-link {
  color: #4096FF;
  text-decoration: underline;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

/* 加载状态样式 */
.loading-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.8);
  border-radius: 8px;
}

/* 空状态样式 */
.empty-state {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  z-index: 100;
}

.empty-state .el-empty {
  padding: 40px 20px;
}

.empty-state .el-button {
  margin: 0 5px;
}
</style>