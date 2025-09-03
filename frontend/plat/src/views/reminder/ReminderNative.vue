<template>
  <div class="reminder-container">
    <div class="reminder-header">
      <h2>日程提醒 (原生实现)</h2>
      <div class="header-actions">
        <el-button type="primary" @click="addTestEvent">添加测试事件</el-button>
      </div>
    </div>

    <div class="reminder-content">
      <!-- 使用原生DOM元素 -->
      <div ref="calendarEl" class="calendar-wrapper"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue';

// 使用原生方式导入
let Calendar: any;
let dayGridPlugin: any;

// 动态导入FullCalendar
onMounted(async () => {
  try {
    const coreModule = await import('@fullcalendar/core');
    const dayGridModule = await import('@fullcalendar/daygrid');
    
    Calendar = coreModule.Calendar;
    dayGridPlugin = dayGridModule.default;
    
    console.log('FullCalendar modules loaded:', { Calendar, dayGridPlugin });
    
    // 创建日历实例
    initCalendar();
  } catch (error) {
    console.error('Failed to load FullCalendar:', error);
  }
});

const calendarEl = ref<HTMLElement | null>(null);
let calendarInstance: any = null;

// 初始化日历
const initCalendar = () => {
  if (!calendarEl.value || !Calendar || !dayGridPlugin) {
    console.error('Calendar elements not ready');
    return;
  }

  try {
    calendarInstance = new Calendar(calendarEl.value, {
      plugins: [dayGridPlugin],
      initialView: 'dayGridMonth',
      height: 600,
      events: [
        {
          id: '1',
          title: '测试事件1',
          start: new Date().toISOString().split('T')[0],
          backgroundColor: '#3B82F6'
        },
        {
          id: '2',
          title: '测试事件2',
          start: new Date(Date.now() + 86400000).toISOString().split('T')[0],
          backgroundColor: '#10B981'
        }
      ]
    });

    calendarInstance.render();
    console.log('Calendar rendered successfully');
  } catch (error) {
    console.error('Failed to create calendar:', error);
  }
};

// 添加测试事件
const addTestEvent = () => {
  if (!calendarInstance) {
    console.error('Calendar not initialized');
    return;
  }

  const newEvent = {
    id: Date.now().toString(),
    title: `新事件 ${Date.now()}`,
    start: new Date().toISOString().split('T')[0],
    backgroundColor: '#F59E0B'
  };

  calendarInstance.addEvent(newEvent);
  console.log('Event added:', newEvent);
};

// 清理
onUnmounted(() => {
  if (calendarInstance) {
    calendarInstance.destroy();
  }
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

.reminder-content {
  background: #fff;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.calendar-wrapper {
  min-height: 600px;
  border: 2px solid red; /* 调试边框 */
}
</style>
