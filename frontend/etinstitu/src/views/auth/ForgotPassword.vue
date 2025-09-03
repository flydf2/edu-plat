<template>
  <div class="forgot-password-form">
    <h2 class="form-title">重置密码</h2>
    <p class="form-description">
      请输入您的邮箱地址，我们将向您发送重置密码的链接。
    </p>
    
    <form @submit.prevent="handleResetPassword" class="form">
      <div class="form-group">
        <label for="email" class="form-label">邮箱地址</label>
        <input
          id="email"
          v-model="form.email"
          type="email"
          class="form-input"
          placeholder="请输入您的邮箱地址"
          required
        />
      </div>
      
      <button type="submit" class="submit-btn" :disabled="loading">
        {{ loading ? '发送中...' : '发送重置链接' }}
      </button>
      
      <div class="form-footer">
        <p>记起密码了？ 
          <router-link to="/auth/login" class="link">
            返回登录
          </router-link>
        </p>
      </div>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'

const loading = ref(false)

const form = reactive({
  email: ''
})

const handleResetPassword = async () => {
  loading.value = true
  try {
    // TODO: 实现重置密码逻辑
    console.log('重置密码邮箱:', form.email)
    // 模拟发送延迟
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    // 显示成功消息
    alert('重置链接已发送到您的邮箱，请查收')
  } catch (error) {
    console.error('发送重置链接失败:', error)
    alert('发送失败，请稍后重试')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.forgot-password-form {
  width: 100%;
}

.form-title {
  font-size: 24px;
  font-weight: 600;
  color: #1a202c;
  margin: 0 0 16px 0;
  text-align: center;
}

.form-description {
  text-align: center;
  color: #6b7280;
  margin: 0 0 24px 0;
  line-height: 1.5;
}

.form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.form-label {
  font-size: 14px;
  font-weight: 500;
  color: #374151;
}

.form-input {
  padding: 12px 16px;
  border: 2px solid #e5e7eb;
  border-radius: 8px;
  font-size: 16px;
  transition: border-color 0.2s;
}

.form-input:focus {
  outline: none;
  border-color: #667eea;
}

.submit-btn {
  background: #667eea;
  color: white;
  border: none;
  padding: 14px;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.2s;
}

.submit-btn:hover:not(:disabled) {
  background: #5a67d8;
}

.submit-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.form-footer {
  text-align: center;
  color: #6b7280;
  font-size: 14px;
}

.link {
  color: #667eea;
  text-decoration: none;
  font-weight: 500;
}

.link:hover {
  text-decoration: underline;
}
</style>
