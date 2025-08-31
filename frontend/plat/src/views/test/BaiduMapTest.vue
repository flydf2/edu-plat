<template>
  <div class="baidu-map-test-page">
    <div class="container">
      <h1>百度地图组件测试</h1>
      
      <div class="test-section">
        <h2>地图组件测试</h2>
        <p>这是一个测试页面，用于验证百度地图组件的功能是否正常。</p>
        
        <div class="map-container">
          <BaiduMapComponent 
            :task="testTask" 
            height="500px"
            :showInfoWindow="true"
          />
        </div>
      </div>
      
      <div class="test-section">
        <h2>测试数据</h2>
        <pre>{{ JSON.stringify(testTask, null, 2) }}</pre>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import BaiduMapComponent from '@/components/Common/BaiduMap.vue';
import type { Task } from '@/api/task';

// 测试任务数据
const testTask = ref<Task>({
  id: 1,
  user_id: 1,
  task_type: 'tutoring_request',
  teach_type: 'one_on_one',
  course_type: 'subject_coaching',
  title: '高中数学一对一辅导',
  description: '高中数学一对一辅导，重点突破难点，提高解题能力。',
  subject: 'math',
  grade: 'grade11',
  level: 'intermediate',
  objectives: '掌握高中数学核心知识点，提高解题技巧',
  teaching_methods: '一对一辅导，针对性教学',
  commitments: '保证教学质量，定期反馈学习进度',
  location: {
    address: '北京市朝阳区建国门外大街1号',
    latitude: 39.9042,
    longitude: 116.4074,
    radius: 5
  },
  schedule: {
    start_date: '2024-01-01',
    end_date: '2024-06-30',
    duration: 120,
    frequency: 'weekly',
    preferred_times: ['周六下午', '周日下午']
  },
  price: {
    amount: 200,
    unit: 'per_hour'
  },
  student_count: 1,
  requirements: '有耐心，有教学经验',
  status: 'active',
  applications_count: 0,
  created_at: '2024-01-01T00:00:00Z',
  updated_at: '2024-01-01T00:00:00Z',
  user: {
    id: 1,
    username: 'teacher001',
    nickname: '张老师',
    avatar_url: '',
    role: 'teacher'
  }
});
</script>

<style scoped>
.baidu-map-test-page {
  padding: 20px;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
}

h1 {
  color: #333;
  margin-bottom: 30px;
}

.test-section {
  margin-bottom: 40px;
}

h2 {
  color: #666;
  margin-bottom: 15px;
}

.map-container {
  border: 1px solid #e6e6e6;
  border-radius: 8px;
  overflow: hidden;
  margin-bottom: 20px;
}

pre {
  background-color: #f5f5f5;
  padding: 15px;
  border-radius: 4px;
  overflow-x: auto;
  font-size: 12px;
  line-height: 1.4;
}
</style>
