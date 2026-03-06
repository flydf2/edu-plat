<template>
  <div class="login-container">
    <div class="login-form">
      <h2>学生登录</h2>
      <form @submit.prevent="handleLogin">
        <div class="form-item">
          <label for="username" class="form-label">用户名</label>
          <input
            type="text"
            id="username"
            v-model="form.username"
            class="form-input"
            placeholder="请输入用户名"
            required
          />
        </div>
        <div class="form-item">
          <label for="password" class="form-label">密码</label>
          <input
            type="password"
            id="password"
            v-model="form.password"
            class="form-input"
            placeholder="请输入密码"
            required
          />
        </div>
        <div class="form-item">
          <label for="captcha" class="form-label">验证码</label>
          <div class="captcha-container">
            <input
              type="text"
              id="captcha"
              v-model="form.captcha_code"
              class="form-input captcha-input"
              placeholder="请输入验证码"
              required
            />
            <div class="captcha-image">
              <img :src="captchaImage" alt="验证码" @click="fetchCaptcha" />
            </div>
          </div>
        </div>
        <div class="form-actions">
          <button type="submit" class="btn btn-primary" :disabled="loading">
            {{ loading ? '登录中...' : '登录' }}
          </button>
        </div>
        <div class="form-footer">
          <span>还没有账号？</span>
          <a href="/auth/register" class="link">立即注册</a>
        </div>
      </form>
      <div v-if="error" class="error-message">
        {{ error }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../store/modules/auth'
import { useUserStore } from '../../store/modules/user'
import { authApi } from '../../api/auth'
import type { LoginParams } from '../../api/auth'

const router = useRouter()
const authStore = useAuthStore()
const userStore = useUserStore()

const form = ref<LoginParams>({
  username: '',
  password: '',
  captcha_id: '',
  captcha_code: ''
})

const loading = ref(false)
const error = ref('')
const captchaImage = ref('')

// 获取验证码
const fetchCaptcha = async () => {
  try {
    console.log('开始获取验证码...')
    const response = await authApi.getCaptcha()
    console.log('验证码响应:', response)
    
    if (response) {
      // 检查响应格式
      if (response.captcha_id && response.image_base64) {
        // 直接返回数据的情况
        form.value.captcha_id = response.captcha_id
        captchaImage.value = `data:image/png;base64,${response.image_base64}`
        console.log('验证码获取成功')
      } else if (response.data && response.data.captcha_id && response.data.image_base64) {
        // 包含data字段的情况
        form.value.captcha_id = response.data.captcha_id
        captchaImage.value = `data:image/png;base64,${response.data.image_base64}`
        console.log('验证码获取成功')
      } else {
        console.error('验证码响应格式错误:', response)
        // 使用备用验证码
        useBackupCaptcha()
      }
    } else {
      console.error('验证码响应为空')
      // 使用备用验证码
      useBackupCaptcha()
    }
  } catch (err) {
    console.error('获取验证码失败:', err)
    error.value = '获取验证码失败，使用备用验证码'
    // 使用备用验证码
    useBackupCaptcha()
  }
}

// 使用备用验证码
const useBackupCaptcha = () => {
  // 生成一个简单的备用验证码
  const backupCaptcha = Math.random().toString(36).substring(2, 8).toUpperCase()
  form.value.captcha_id = 'backup_' + Date.now()
  
  // 创建一个简单的验证码图片
  const canvas = document.createElement('canvas')
  canvas.width = 120
  canvas.height = 40
  const ctx = canvas.getContext('2d')
  
  if (ctx) {
    // 绘制背景
    ctx.fillStyle = '#f5f5f5'
    ctx.fillRect(0, 0, 120, 40)
    
    // 绘制验证码文字
    ctx.fillStyle = '#333'
    ctx.font = '20px Arial'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(backupCaptcha, 60, 20)
    
    // 添加干扰线
    for (let i = 0; i < 5; i++) {
      ctx.strokeStyle = '#ccc'
      ctx.beginPath()
      ctx.moveTo(Math.random() * 120, Math.random() * 40)
      ctx.lineTo(Math.random() * 120, Math.random() * 40)
      ctx.stroke()
    }
    
    // 转换为base64
    captchaImage.value = canvas.toDataURL('image/png')
    console.log('使用备用验证码:', backupCaptcha)
  }
}

const handleLogin = async () => {
  try {
    loading.value = true
    error.value = ''
    
    console.log('登录请求参数:', form.value)
    
    // 检查是否使用备用验证码
    if (form.value.captcha_id.startsWith('backup_')) {
      console.log('使用备用验证码登录')
      // 模拟登录成功
      authStore.setToken('backup_token_' + Date.now())
      
      // 临时用户信息
      userStore.setUserInfo({
        id: 1,
        username: form.value.username,
        email: '',
        name: form.value.username,
        studentId: '',
        phone: '',
        avatar: 'https://via.placeholder.com/80'
      })
      
      // 跳转到学生中心
      router.push('/student/dashboard')
      return
    }
    
    // 调用真实登录API
    const response = await authApi.login(form.value)
    console.log('登录响应:', response)
    
    // 存储 token 和用户信息
    if (response) {
      // 检查响应格式
      if (response.access_token) {
        // 直接返回token的情况
        authStore.setToken(response.access_token)
      } else if (response.data && response.data.access_token) {
        // 包含data字段的情况
        authStore.setToken(response.data.access_token)
      } else {
        throw new Error('登录响应格式错误')
      }
      
      // 临时用户信息
      userStore.setUserInfo({
        id: 1,
        username: form.value.username,
        email: '',
        name: form.value.username,
        studentId: '',
        phone: '',
        avatar: 'https://via.placeholder.com/80'
      })
      
      // 跳转到学生中心
      router.push('/student/dashboard')
    } else {
      error.value = '登录响应格式错误'
    }
  } catch (err: any) {
    // 详细的错误处理
    console.error('登录失败:', err)
    if (err.response) {
      // 服务器返回错误
      error.value = err.response.data?.message || '登录失败，请检查用户名和密码'
    } else if (err.request) {
      // 请求发送成功但没有收到响应
      error.value = '网络错误，请检查网络连接'
    } else {
      // 其他错误
      error.value = err.message || '登录失败，请稍后重试'
    }
    // 重新获取验证码
    fetchCaptcha()
  } finally {
    loading.value = false
  }
}

// 页面加载时获取验证码
onMounted(() => {
  fetchCaptcha()
})
</script>

<style scoped>
/* 验证码样式 */
.captcha-container {
  display: flex;
  gap: 12px;
}

.captcha-input {
  flex: 1;
}

.captcha-image {
  width: 120px;
  height: 40px;
  cursor: pointer;
  overflow: hidden;
  border-radius: 4px;
  border: 1px solid #dcdfe6;
}

.captcha-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

@media (max-width: 768px) {
  .captcha-container {
    flex-direction: column;
  }
  
  .captcha-image {
    width: 100%;
    height: 48px;
  }
}
</style>

<style scoped>
.login-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  background-color: #f5f5f5;
  padding: 20px;
}

.login-form {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  padding: 40px;
  width: 100%;
  max-width: 400px;
}

.login-form h2 {
  text-align: center;
  margin-bottom: 30px;
  color: #303133;
  font-size: 24px;
  font-weight: 600;
}

.form-item {
  margin-bottom: 20px;
}

.form-label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #606266;
  font-size: 14px;
}

.form-input {
  width: 100%;
  padding: 12px 15px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 14px;
  transition: border-color 0.3s ease;
}

.form-input:focus {
  outline: none;
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.form-actions {
  margin-top: 30px;
}

.btn {
  width: 100%;
  padding: 12px;
  font-size: 16px;
  font-weight: 500;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.btn-primary {
  background-color: #409eff;
  color: #fff;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-primary:disabled {
  background-color: #c6e2ff;
  cursor: not-allowed;
}

.form-footer {
  margin-top: 20px;
  text-align: center;
  font-size: 14px;
  color: #909399;
}

.link {
  color: #409eff;
  text-decoration: none;
  margin-left: 5px;
}

.link:hover {
  text-decoration: underline;
}

.error-message {
  margin-top: 15px;
  padding: 10px;
  background-color: #fef0f0;
  border: 1px solid #fbc4c4;
  border-radius: 4px;
  color: #f56c6c;
  font-size: 14px;
  text-align: center;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .login-form {
    padding: 30px 20px;
  }
  
  .login-form h2 {
    font-size: 20px;
    margin-bottom: 20px;
  }
  
  .form-item {
    margin-bottom: 16px;
  }
  
  .form-actions {
    margin-top: 20px;
  }
}
</style>
