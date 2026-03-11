<template>
  <div class="workflow-container">
    <h1>教学全流程管理</h1>
    
    <el-card class="workflow-card">
      <template #header>
        <h3>教学工作流程</h3>
      </template>
      
      <!-- 流程步骤 -->
      <div class="workflow-steps">
        <div v-for="(step, index) in workflowSteps" :key="index" class="workflow-step" :class="{ active: currentStep === index }">
          <div class="step-number">{{ index + 1 }}</div>
          <div class="step-content">
            <h4>{{ step.title }}</h4>
            <p>{{ step.description }}</p>
            <el-button 
              v-if="currentStep === index" 
              type="primary" 
              @click="nextStep"
            >
              下一步
            </el-button>
          </div>
        </div>
      </div>
    </el-card>
    
    <!-- 快速操作 -->
    <el-card class="quick-actions-card">
      <template #header>
        <h3>快速操作</h3>
      </template>
      <el-row :gutter="20">
        <el-col :span="8">
          <el-card class="action-card" @click="navigateTo('/teacher/tasks/create')">
            <div class="action-icon">
              <el-icon><Plus /></el-icon>
            </div>
            <h4>发布新任务</h4>
            <p>创建新的教学任务</p>
          </el-card>
        </el-col>
        <el-col :span="8">
          <el-card class="action-card" @click="navigateTo('/teacher/courses')">
            <div class="action-icon">
              <el-icon><Document /></el-icon>
            </div>
            <h4>管理课程</h4>
            <p>查看和管理课程</p>
          </el-card>
        </el-col>
        <el-col :span="8">
          <el-card class="action-card" @click="navigateTo('/teacher/students')">
            <div class="action-icon">
              <el-icon><User /></el-icon>
            </div>
            <h4>学生管理</h4>
            <p>查看和管理学生</p>
          </el-card>
        </el-col>
      </el-row>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { Plus, Document, User } from '@element-plus/icons-vue'

const router = useRouter()
const currentStep = ref(0)

// 工作流程步骤
const workflowSteps = reactive([
  {
    title: '任务发布',
    description: '创建和发布新的教学任务，设置任务要求、截止日期和奖励'
  },
  {
    title: '申请处理',
    description: '接收和审核学生的任务申请，选择合适的学生'
  },
  {
    title: '任务执行',
    description: '指导学生完成任务，提供必要的支持和反馈'
  },
  {
    title: '任务评估',
    description: '评估学生的任务完成情况，给出评分和反馈'
  },
  {
    title: '交易确认',
    description: '确认任务完成，处理交易和支付'
  }
])

// 下一步
const nextStep = () => {
  if (currentStep.value < workflowSteps.length - 1) {
    currentStep.value++
  }
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}
</script>

<style scoped>
.workflow-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.workflow-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.workflow-card,
.quick-actions-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.workflow-card h3,
.quick-actions-card h3 {
  margin: 0;
  color: #303133;
}

.workflow-steps {
  margin-top: 20px;
}

.workflow-step {
  display: flex;
  margin-bottom: 30px;
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 8px;
  transition: all 0.3s ease;
}

.workflow-step.active {
  background-color: #ecf5ff;
  border-left: 4px solid #409eff;
}

.step-number {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background-color: #c0c4cc;
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: bold;
  margin-right: 20px;
  flex-shrink: 0;
}

.workflow-step.active .step-number {
  background-color: #409eff;
}

.step-content {
  flex: 1;
}

.step-content h4 {
  margin: 0 0 10px 0;
  color: #303133;
}

.step-content p {
  margin: 0 0 15px 0;
  color: #606266;
  font-size: 14px;
}

.quick-actions-card {
  margin-top: 30px;
}

.action-card {
  height: 150px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  cursor: pointer;
  transition: all 0.3s ease;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.action-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 5px 15px rgba(0, 0, 0, 0.1);
}

.action-icon {
  font-size: 36px;
  color: #409eff;
  margin-bottom: 10px;
}

.action-card h4 {
  margin: 0 0 5px 0;
  color: #303133;
}

.action-card p {
  margin: 0;
  color: #606266;
  font-size: 14px;
  text-align: center;
}
/* 响应式设计 */
@media (max-width: 768px) {
  .workflow-container {
    padding: 10px;
  }
  
  .workflow-container h1 {
    font-size: 20px;
    margin-bottom: 20px;
  }
  
  .workflow-card,
  .quick-actions-card {
    margin-bottom: 20px;
  }
  
  .workflow-step {
    margin-bottom: 20px;
    padding: 15px;
    flex-direction: column;
    align-items: flex-start;
  }
  
  .step-number {
    margin-right: 0;
    margin-bottom: 15px;
  }
  
  .step-content h4 {
    font-size: 16px;
  }
  
  .step-content p {
    font-size: 13px;
    margin-bottom: 10px;
  }
  
  .action-card {
    height: 120px;
  }
  
  .action-icon {
    font-size: 28px;
  }
  
  .action-card h4 {
    font-size: 14px;
  }
  
  .action-card p {
    font-size: 12px;
  }
}
</style>