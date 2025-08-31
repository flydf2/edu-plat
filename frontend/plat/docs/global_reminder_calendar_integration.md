# FullCalendar集成与CSS导入问题修复记录

## 问题描述
在集成FullCalendar到Reminder.vue组件时，遇到了以下问题：
1. 初始使用JavaScript动态创建Calendar实例的方式不符合Vue组件化开发模式
2. 导入FullCalendar CSS时路径错误，导致Vite无法找到相应文件：
   ```
   Missing "./main.css" specifier in "@fullcalendar/core" package
   ```

## 解决方案
### 1. 组件化集成FullCalendar
将JavaScript动态创建方式改为Vue组件方式：
```vue
<!-- 修改前 -->
<div ref="calendarRef" class="calendar-container"></div>

<!-- 修改后 -->
<FullCalendar
  ref="calendarRef"
  :plugins="calendarPlugins"
  :initialView="currentView"
  :headerToolbar="headerToolbar"
  :events="calendarEvents"
  @dateClick="handleDateClick"
  @eventClick="handleEventClick"
/>
```

### 2. 更新导入和配置逻辑
```typescript
// 修改前
import { Calendar } from '@fullcalendar/vue3';
const calendarRef = ref<HTMLDivElement | null>(null);
const calendarApi = ref<any>(null);

// 初始化日历
onMounted(() => {
  if (calendarRef.value) {
    import('@fullcalendar/core').then((core) => {
      const { Calendar } = core;
      calendarApi.value = new Calendar(calendarRef.value, {
        // 配置项
      });
      calendarApi.value.render();
      fetchReminders();
    });
  }
});

// 修改后
import FullCalendar from '@fullcalendar/vue3';
const calendarRef = ref<InstanceType<typeof FullCalendar> | null>(null);
const calendarEvents = ref<EventInput[]>([]);
const currentView = ref('dayGridMonth');
const calendarPlugins = [dayGridPlugin, timeGridPlugin, interactionPlugin];
const headerToolbar = {
  left: 'prev,next today',
  center: 'title',
  right: 'dayGridMonth,timeGridWeek,timeGridDay'
};

// 初始化日历
onMounted(() => {
  fetchReminders();
});
```

### 3. 修复CSS导入路径
```typescript
// 修改前
import '@fullcalendar/core/main.css';
import '@fullcalendar/daygrid/main.css';
import '@fullcalendar/timegrid/main.css';

// 修改后
import '@fullcalendar/core/dist/main.css';
import '@fullcalendar/daygrid/dist/main.css';
import '@fullcalendar/timegrid/dist/main.css';
```

### 4. 更新日历事件处理逻辑
```typescript
// 修改前
const updateCalendarEvents = () => {
  if (calendarApi.value) {
    calendarApi.value.removeAllEvents();
    reminders.value.forEach(reminder => {
      calendarApi.value.addEvent({
        // 事件数据
      });
    });
  }
};

// 修改后
const updateCalendarEvents = () => {
  calendarEvents.value = reminders.value.map(reminder => ({
    // 事件数据
  }));
};
```

## 结论
1. 通过组件化方式集成FullCalendar，使代码更符合Vue 3的开发模式
2. 修复CSS导入路径问题，将路径从`@fullcalendar/core/main.css`改为`@fullcalendar/core/dist/main.css`
3. 优化了日历初始化和事件处理逻辑
4. 开发服务器已成功启动，没有报错

## 相关文件
- `/src/views/reminder/Reminder.vue`