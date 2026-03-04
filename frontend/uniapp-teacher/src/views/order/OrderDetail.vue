<template>
  <div class="order-detail-container">
    <h1>接单详情</h1>
    
    <!-- 订单基本信息 -->
    <el-card class="order-info-card">
      <template #header>
        <div class="order-header">
          <h3>订单信息</h3>
          <el-tag :type="getStatusType(order.status)">
            {{ order.status }}
          </el-tag>
        </div>
      </template>
      
      <el-row :gutter="20">
        <el-col :span="12">
          <el-descriptions :column="1">
            <el-descriptions-item label="订单号">{{ order.id }}</el-descriptions-item>
            <el-descriptions-item label="学生姓名">{{ order.studentName }}</el-descriptions-item>
            <el-descriptions-item label="学生邮箱">{{ order.studentEmail }}</el-descriptions-item>
            <el-descriptions-item label="任务名称">{{ order.taskTitle }}</el-descriptions-item>
            <el-descriptions-item label="金额">¥{{ order.amount }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
        <el-col :span="12">
          <el-descriptions :column="1">
            <el-descriptions-item label="创建时间">{{ order.createTime }}</el-descriptions-item>
            <el-descriptions-item label="接受时间">{{ order.acceptTime || '-' }}</el-descriptions-item>
            <el-descriptions-item label="完成时间">{{ order.completeTime || '-' }}</el-descriptions-item>
            <el-descriptions-item label="备注">{{ order.remark || '-' }}</el-descriptions-item>
          </el-descriptions>
        </el-col>
      </el-row>
      
      <div class="order-actions" v-if="order.status === 'pending'">
        <el-button type="success" @click="handleAccept">接受订单</el-button>
        <el-button type="danger" @click="handleReject">拒绝订单</el-button>
      </div>
      
      <div class="order-actions" v-else-if="order.status === 'accepted'">
        <el-button type="primary" @click="handleComplete">确认完成</el-button>
      </div>
    </el-card>
    
    <!-- 任务详情 -->
    <el-card class="task-info-card">
      <template #header>
        <h3>任务详情</h3>
      </template>
      <el-descriptions :column="1">
        <el-descriptions-item label="任务描述">{{ task.description }}</el-descriptions-item>
        <el-descriptions-item label="任务要求">{{ task.requirements }}</el-descriptions-item>
        <el-descriptions-item label="任务难度">
          <el-tag :type="task.difficulty === 'high' ? 'danger' : task.difficulty === 'medium' ? 'warning' : 'info'">
            {{ task.difficulty }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="截止日期">{{ task.deadline }}</el-descriptions-item>
      </el-descriptions>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'

const route = useRoute()

// 订单数据
const order = reactive({
  id: route.params.id as string,
  studentName: '张三',
  studentEmail: 'zhangsan@example.com',
  taskTitle: 'Vue 3 组件开发',
  amount: 500,
  createTime: '2026-02-28 10:00:00',
  acceptTime: '',
  completeTime: '',
  status: 'pending',
  remark: ''
})

// 任务数据
const task = reactive({
  id: '1',
  title: 'Vue 3 组件开发',
  description: '开发一个基于 Vue 3 的组件库，包含常用的 UI 组件',
  requirements: '1. 使用 Vue 3 Composition API\n2. 支持 TypeScript\n3. 包含至少 10 个组件',
  difficulty: 'medium',
  deadline: '2026-03-15'
})

// 获取状态对应的标签类型
const getStatusType = (status: string) => {
  switch (status) {
    case 'pending': return 'info'
    case 'accepted': return 'success'
    case 'completed': return 'warning'
    case 'rejected': return 'danger'
    default: return 'info'
  }
}

// 接受订单
const handleAccept = async () => {
  try {
    // 实际项目中这里会调用 API 接受订单
    console.log('Accepting order:', order.id)
    ElMessage.success('订单接受成功')
  } catch (error: any) {
    ElMessage.error(error.message || '接受订单失败')
  }
}

// 拒绝订单
const handleReject = async () => {
  try {
    // 实际项目中这里会调用 API 拒绝订单
    console.log('Rejecting order:', order.id)
    ElMessage.success('订单拒绝成功')
  } catch (error: any) {
    ElMessage.error(error.message || '拒绝订单失败')
  }
}

// 确认完成
const handleComplete = async () => {
  try {
    // 实际项目中这里会调用 API 确认完成
    console.log('Completing order:', order.id)
    ElMessage.success('订单完成成功')
  } catch (error: any) {
    ElMessage.error(error.message || '确认完成失败')
  }
}
</script>

<style scoped>
.order-detail-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.order-detail-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.order-info-card,
.task-info-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.order-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.order-header h3 {
  margin: 0;
  color: #303133;
}

.task-info-card h3 {
  margin: 0;
  color: #303133;
}

.order-actions {
  margin-top: 20px;
  display: flex;
  gap: 10px;
  justify-content: flex-end;
}
</style>