<template>
  <div class="error-page">
    <div class="error-container">
      <div class="error-icon">500</div>
      <h1 class="error-title">服务器错误</h1>
      <p class="error-description">
        抱歉，服务器出现了内部错误。我们正在努力修复这个问题，请稍后再试。
      </p>
      <div class="error-actions">
        <router-link to="/" class="btn btn-primary">
          返回首页
        </router-link>
        <button @click="refreshPage" class="btn btn-secondary">
          刷新页面
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const refreshPage = () => {
  window.location.reload()
}
</script>

<style scoped>
.error-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f7fafc;
  padding: 20px;
}

.error-container {
  text-align: center;
  max-width: 480px;
}

.error-icon {
  font-size: 120px;
  font-weight: 900;
  color: #feb2b2;
  line-height: 1;
  margin-bottom: 24px;
}

.error-title {
  font-size: 32px;
  font-weight: 700;
  color: #1a202c;
  margin: 0 0 16px 0;
}

.error-description {
  font-size: 18px;
  color: #6b7280;
  margin: 0 0 32px 0;
  line-height: 1.5;
}

.error-actions {
  display: flex;
  gap: 16px;
  justify-content: center;
  flex-wrap: wrap;
}

.btn {
  padding: 12px 24px;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 600;
  text-decoration: none;
  border: none;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-primary {
  background: #667eea;
  color: white;
}

.btn-primary:hover {
  background: #5a67d8;
  transform: translateY(-1px);
}

.btn-secondary {
  background: white;
  color: #374151;
  border: 2px solid #e5e7eb;
}

.btn-secondary:hover {
  border-color: #d1d5db;
  background: #f9fafb;
  transform: translateY(-1px);
}
</style>
