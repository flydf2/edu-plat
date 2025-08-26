<template>
  <div class="login-container">
    <div class="login-card">
      <div class="login-header">
        <h2>登录直播平台</h2>
        <p>使用您的教师或学生账号登录</p>
      </div>
      
      <el-form ref="loginFormRef" :model="loginForm" :rules="rules" class="login-form">
        <el-form-item prop="username">
          <el-input
            v-model="loginForm.username"
            placeholder="请输入用户名"
            :prefix-icon="User"
            :disabled="loading"
            size="large"
          />
        </el-form-item>
        
        <el-form-item prop="password">
          <el-input
            v-model="loginForm.password"
            type="password"
            placeholder="请输入密码"
            :prefix-icon="Lock"
            :disabled="loading"
            size="large"
            show-password
          />
        </el-form-item>
        
        <el-form-item prop="captcha">
          <div class="captcha-container">
            <el-input
              v-model="loginForm.captcha"
              placeholder="请输入验证码"
              :prefix-icon="Key"
              :disabled="loading"
              class="captcha-input"
              size="large"
            />
            <div class="captcha-img" @click="refreshCaptcha">
              <img :src="captchaUrl" alt="验证码" v-if="captchaUrl" />
              <span v-else>点击获取验证码</span>
            </div>
          </div>
        </el-form-item>
        
        <el-form-item>
          <el-button
            type="primary"
            @click="handleLogin"
            :loading="loading"
            class="login-btn"
            size="large"
          >
            登录
          </el-button>
        </el-form-item>
        
        <div class="login-links">
          <router-link to="/auth/register" :disabled="loading">注册账号</router-link>
          <a href="#" @click.prevent="forgotPassword">忘记密码</a>
        </div>
      </el-form>
    </div>
    
    <div class="live-features">
      <h3>🎥 直播平台特色</h3>
      <div class="features-grid">
        <div class="feature-item">
          <el-icon><VideoCamera /></el-icon>
          <span>高清直播</span>
        </div>
        <div class="feature-item">
          <el-icon><ChatDotSquare /></el-icon>
          <span>实时互动</span>
        </div>
        <div class="feature-item">
          <el-icon><Monitor /></el-icon>
          <span>多屏观看</span>
        </div>
        <div class="feature-item">
          <el-icon><Share /></el-icon>
          <span>分享回放</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { User, Lock, Key, VideoCamera, ChatDotSquare, Monitor, Share } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { authAPI, type LoginParams } from '@/api/auth'
import { extractApiData } from '@/utils/apiHelper'

const loginFormRef = ref()
const loginForm = reactive({
  username: '',
  password: '',
  captcha: '',
  captcha_id: ''
})
const loading = ref(false)
const captchaUrl = ref('')
const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

// 表单验证规则
const rules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '用户名长度在 3 到 20 个字符之间', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '密码长度在 6 到 20 个字符之间', trigger: 'blur' }
  ],
  captcha: [
    { required: true, message: '请输入验证码', trigger: 'blur' },
    { len: 4, message: '验证码长度为 4 个字符', trigger: 'blur' }
  ]
}

// 刷新验证码
const refreshCaptcha = async () => {
  try {
    const result = await authAPI.getCaptcha()
    // axios响应拦截器已经处理了数据，直接访问返回的数据
    loginForm.captcha_id = (result as any).data.captcha_id
    captchaUrl.value = 'data:image/png;base64,' + (result as any).data.image_base64
  } catch (error) {
    ElMessage.error('获取验证码失败，请重试')
    console.error('Get captcha error:', error)
  }
}

// 处理登录
const handleLogin = async () => {
  // 表单验证
  const valid = await loginFormRef.value.validate()
  if (!valid) return

  loading.value = true
  try {
    // 确保参数格式正确，与后端API期望的格式一致
    const loginParams = {
      username: loginForm.username.trim(),
      password: loginForm.password,
      captcha_code: loginForm.captcha.trim(),
      captcha_id: loginForm.captcha_id
    }
    
    await authStore.login(loginParams)
    ElMessage.success('登录成功，欢迎来到直播平台！')
    
    // 检查是否有重定向路径
    let redirectPath = route.query.redirect as string | undefined
    
    if (redirectPath && typeof redirectPath === 'string' && redirectPath.trim()) {
      router.push(redirectPath)
    } else {
      // 根据用户角色重定向
      const userRole = authStore.user?.role || 'student'
      if (userRole === 'teacher' || userRole === 'admin') {
        router.push('/live/manage') // 教师进入管理页面
      } else {
        router.push('/live/home') // 学生进入首页
      }
    }
  } catch (error: any) {
    ElMessage.error(error.message || '登录失败，请检查用户名和密码')
    // 登录失败后刷新验证码
    refreshCaptcha()
  } finally {
    loading.value = false
  }
}

// 忘记密码
const forgotPassword = () => {
  ElMessage.info('请联系管理员重置密码')
}

// 初始化获取验证码
onMounted(() => {
  refreshCaptcha()
})
</script>

<style lang="scss" scoped>
.login-container {
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  gap: 40px;

  .login-card {
    width: 400px;
    padding: 40px;
    background: white;
    border-radius: 16px;
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);

    .login-header {
      text-align: center;
      margin-bottom: 30px;

      h2 {
        color: #1f2937;
        margin-bottom: 8px;
        font-size: 24px;
        font-weight: 600;
      }

      p {
        color: #6b7280;
        font-size: 14px;
      }
    }

    .login-form {
      width: 100%;
    }

    .captcha-container {
      display: flex;
      gap: 12px;

      .captcha-input {
        flex: 1;
      }

      .captcha-img {
        width: 120px;
        height: 40px;
        display: flex;
        align-items: center;
        justify-content: center;
        border: 1px solid #dcdfe6;
        border-radius: 4px;
        cursor: pointer;
        background: #f5f7fa;
        transition: all 0.3s;

        &:hover {
          border-color: #409eff;
          background: #ecf5ff;
        }

        img {
          width: 100%;
          height: 100%;
          object-fit: contain;
        }

        span {
          font-size: 12px;
          color: #909399;
          text-align: center;
          padding: 4px;
        }
      }
    }

    .login-btn {
      width: 100%;
      margin-top: 10px;
    }

    .login-links {
      display: flex;
      justify-content: space-between;
      margin-top: 20px;
      
      a {
        color: #409eff;
        text-decoration: none;
        font-size: 14px;
        
        &:hover {
          text-decoration: underline;
        }
      }
    }
  }

  .live-features {
    width: 300px;
    color: white;

    h3 {
      font-size: 20px;
      margin-bottom: 20px;
      text-align: center;
    }

    .features-grid {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 16px;

      .feature-item {
        display: flex;
        align-items: center;
        gap: 8px;
        padding: 12px;
        background: rgba(255, 255, 255, 0.1);
        border-radius: 8px;
        backdrop-filter: blur(10px);

        .el-icon {
          font-size: 20px;
        }

        span {
          font-size: 14px;
        }
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .login-container {
    flex-direction: column;
    padding: 20px;

    .login-card {
      width: 100%;
      max-width: 400px;
    }

    .live-features {
      width: 100%;
      max-width: 400px;
    }
  }
}
</style>