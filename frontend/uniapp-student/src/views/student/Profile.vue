<template>
  <div class="profile">
    <h1>个人资料</h1>
    <div class="profile-card card">
      <div class="profile-header">
        <div class="avatar">
          <img :src="userAvatar" alt="用户头像">
        </div>
        <div class="user-info">
          <h2>{{ userName }}</h2>
          <p>{{ userEmail }}</p>
        </div>
      </div>
      <div class="profile-content">
        <div class="info-item">
          <span class="label">学号：</span>
          <span class="value">{{ userStudentId }}</span>
        </div>
        <div class="info-item">
          <span class="label">手机号：</span>
          <span class="value">{{ userPhone }}</span>
        </div>
        <div class="info-item">
          <span class="label">注册时间：</span>
          <span class="value">{{ registerTime }}</span>
        </div>
      </div>
      <div class="profile-actions">
        <button class="btn btn-primary">编辑资料</button>
        <button class="btn btn-default">修改密码</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useUserStore } from '../../store/modules/user'

const userStore = useUserStore()

const userAvatar = computed(() => {
  return userStore.getUserInfo?.avatar || 'https://via.placeholder.com/80'
})

const userName = computed(() => {
  return userStore.getUserInfo?.name || '未设置'
})

const userEmail = computed(() => {
  return userStore.getUserInfo?.email || '未设置'
})

const userStudentId = computed(() => {
  return userStore.getUserInfo?.studentId || '未设置'
})

const userPhone = computed(() => {
  return userStore.getUserInfo?.phone || '未设置'
})

const registerTime = computed(() => {
  return '2024-01-01'
})
</script>

<style scoped>
.profile {
  padding: 20px 0;
}

.profile-card {
  margin-top: 20px;
}

.profile-header {
  display: flex;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid #ebeef5;
}

.avatar {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  overflow: hidden;
  margin-right: 20px;
}

.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.user-info h2 {
  margin: 0 0 8px 0;
  font-size: 18px;
  color: #303133;
}

.user-info p {
  margin: 0;
  color: #606266;
  font-size: 14px;
}

.profile-content {
  margin-bottom: 20px;
}

.info-item {
  display: flex;
  margin-bottom: 12px;
  font-size: 14px;
}

.label {
  width: 80px;
  color: #909399;
  flex-shrink: 0;
}

.value {
  color: #303133;
  flex: 1;
}

.profile-actions {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}

.btn {
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.btn-primary {
  background-color: #409eff;
  color: #fff;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

@media (max-width: 768px) {
  .profile-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 16px;
  }
  
  .avatar {
    margin-right: 0;
  }
  
  .profile-actions {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
}
</style>
