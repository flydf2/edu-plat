<template>
  <div class="completion-status">
    <h4>任务完成状态</h4>
    <div class="status-summary">
      <div class="status-item">
        <div class="status-label">任务状态</div>
        <div class="status-value">
          <el-tag type="success">{{ status.status }}</el-tag>
        </div>
      </div>
      <div class="status-item">
        <div class="status-label">完成时间</div>
        <div class="status-value">{{ formatDate(status.completed_at) }}</div>
      </div>
      <div class="status-item">
        <div class="status-label">总课时</div>
        <div class="status-value">{{ total_classes }} 课时</div>
      </div>
      <div class="status-item">
        <div class="status-label">总收益</div>
        <div class="status-value">¥{{ total_earnings }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
interface CompletionStatusData {
  status: string;
  completed_at: Date;
  total_classes: number;
  total_earnings: number;
}

interface Props {
  status: CompletionStatusData;
  total_classes: number;
  total_earnings: number;
}

defineProps<Props>();

const formatDate = (date: Date) => {
  if (!date) return '';
  const d = new Date(date);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};
</script>

<style scoped>
.completion-status {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.completion-status h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.status-summary {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.status-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px;
  background-color: white;
  border-radius: 8px;
  border: 1px solid #e9ecef;
}

.status-label {
  font-weight: 500;
  color: #333;
}

.status-value {
  color: #666;
}

@media (max-width: 768px) {
  .completion-status {
    padding: 20px;
  }
  
  .status-summary {
    grid-template-columns: 1fr;
    gap: 15px;
  }
  
  .status-item {
    padding: 12px;
  }
}
</style>
