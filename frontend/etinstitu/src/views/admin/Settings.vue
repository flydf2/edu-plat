<template>
  <div class="system-settings">
    <div class="page-header">
      <h1 class="page-title">系统设置</h1>
    </div>
    
    <div class="settings-content">
      <div class="settings-section">
        <h2 class="section-title">基本设置</h2>
        <div class="setting-item">
          <label class="setting-label">系统名称</label>
          <input v-model="settings.systemName" type="text" class="setting-input" />
        </div>
        <div class="setting-item">
          <label class="setting-label">系统描述</label>
          <textarea v-model="settings.description" class="setting-textarea"></textarea>
        </div>
      </div>
      
      <div class="settings-section">
        <h2 class="section-title">功能开关</h2>
        <div class="setting-item">
          <label class="setting-label">用户注册</label>
          <input v-model="settings.allowRegistration" type="checkbox" class="setting-checkbox" />
        </div>
        <div class="setting-item">
          <label class="setting-label">机构申请</label>
          <input v-model="settings.allowInstitutionApplication" type="checkbox" class="setting-checkbox" />
        </div>
      </div>
      
      <div class="settings-section">
        <h2 class="section-title">安全设置</h2>
        <div class="setting-item">
          <label class="setting-label">密码最小长度</label>
          <input v-model="settings.minPasswordLength" type="number" class="setting-input" min="6" max="20" />
        </div>
        <div class="setting-item">
          <label class="setting-label">登录失败锁定</label>
          <input v-model="settings.maxLoginAttempts" type="number" class="setting-input" min="3" max="10" />
        </div>
      </div>
      
      <div class="settings-actions">
        <button @click="saveSettings" class="save-btn">保存设置</button>
        <button @click="resetSettings" class="reset-btn">重置</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const settings = ref({
  systemName: '教育机构平台',
  description: '连接优质教育资源，助力教育发展',
  allowRegistration: true,
  allowInstitutionApplication: true,
  minPasswordLength: 8,
  maxLoginAttempts: 5
})

const saveSettings = () => {
  // TODO: 实现保存设置逻辑
  console.log('保存设置:', settings.value)
  alert('设置已保存')
}

const resetSettings = () => {
  // TODO: 实现重置设置逻辑
  alert('设置已重置')
}
</script>

<style scoped>
.system-settings {
  padding: 24px;
}

.page-header {
  margin-bottom: 32px;
}

.page-title {
  font-size: 24px;
  font-weight: 600;
  color: #1a202c;
  margin: 0;
}

.settings-content {
  max-width: 800px;
}

.settings-section {
  background: white;
  border-radius: 8px;
  padding: 24px;
  margin-bottom: 24px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.section-title {
  font-size: 18px;
  font-weight: 600;
  color: #1a202c;
  margin: 0 0 20px 0;
}

.setting-item {
  margin-bottom: 20px;
}

.setting-label {
  display: block;
  font-weight: 500;
  color: #374151;
  margin-bottom: 8px;
}

.setting-input {
  width: 100%;
  padding: 10px 12px;
  border: 2px solid #e5e7eb;
  border-radius: 6px;
  font-size: 14px;
}

.setting-textarea {
  width: 100%;
  padding: 10px 12px;
  border: 2px solid #e5e7eb;
  border-radius: 6px;
  font-size: 14px;
  min-height: 80px;
  resize: vertical;
}

.setting-checkbox {
  margin-right: 8px;
}

.settings-actions {
  display: flex;
  gap: 16px;
  margin-top: 32px;
}

.save-btn, .reset-btn {
  padding: 12px 24px;
  border: none;
  border-radius: 6px;
  font-size: 16px;
  font-weight: 500;
  cursor: pointer;
}

.save-btn {
  background: #667eea;
  color: white;
}

.reset-btn {
  background: #e5e7eb;
  color: #374151;
}
</style>
