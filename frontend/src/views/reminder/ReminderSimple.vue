<template>
  <div class="reminder-container">
    <div class="reminder-header">
      <h2>日程提醒 (简化版)</h2>
      <div class="header-actions">
        <el-button type="primary" @click="addTestEvent">添加测试事件</el-button>
      </div>
    </div>

    <div class="reminder-content">
      <!-- 简化的日历组件 -->
      <FullCalendar
        :plugins="calendarPlugins"
        initialView="dayGridMonth"
        :events="events"
        :height="600"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
// FullCalendar v5 正确的导入顺序
import { Calendar } from '@fullcalendar/core';
import dayGridPlugin from '@fullcalendar/daygrid';
import FullCalendar from '@fullcalendar/vue3';

// 简化的配置
const calendarPlugins = [dayGridPlugin];

// 简化的事件数据
const events = ref([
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
]);

// 添加测试事件
const addTestEvent = () => {
  const newEvent = {
    id: Date.now().toString(),
    title: `新事件 ${events.value.length + 1}`,
    start: new Date().toISOString().split('T')[0],
    backgroundColor: '#F59E0B'
  };
  events.value.push(newEvent);
};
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

/* 调试边框 */
.reminder-content :deep(.fc) {
  border: 2px solid red !important;
  min-height: 600px !important;
}
</style>
