<template>
  <div class="login-container">
    <div class="login-card">
      <h2>登录</h2>
      <el-form ref="loginFormRef" :model="loginForm" :rules="rules" class="login-form">
        <el-form-item prop="username">
          <el-input
            v-model="loginForm.username"
            placeholder="请输入用户名"
            :prefix-icon="User"
            :disabled="loading"
          />
        </el-form-item>
        <el-form-item prop="password">
          <el-input
            v-model="loginForm.password"
            type="password"
            placeholder="请输入密码"
            :prefix-icon="Lock"
            :disabled="loading"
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
          >
            登录
          </el-button>
        </el-form-item>
        <div class="login-links">
          <router-link to="/register" :disabled="loading">注册账号</router-link>
          <router-link to="/forgot-password" :disabled="loading">忘记密码</router-link>
        </div>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { User, Lock, Key } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { authAPI, type LoginParams } from '@/api/auth'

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
    // 正确访问Axios响应中的data属性
    loginForm.captcha_id = result.data.captcha_id
    captchaUrl.value = 'data:image/png;base64,' + result.data.image_base64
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
    const loginParams: LoginParams = {
      username: loginForm.username,
      password: loginForm.password,
      captcha_code: loginForm.captcha,
      captcha_id: loginForm.captcha_id
    }
    await authStore.login(loginParams)
    ElMessage.success('登录成功')
    // 检查是否有重定向路径
    const route = router.currentRoute.value
    let redirectPath = route.query.redirect as string | undefined
    
    // 确保redirectPath是字符串且不为空
    if (redirectPath && typeof redirectPath === 'string' && redirectPath.trim()) {
      // 尝试解析可能的嵌套redirect参数
      try {
        // 检查是否是JSON对象格式
        if (redirectPath.startsWith('{') && redirectPath.endsWith('}')) {
          const parsed = JSON.parse(redirectPath)
          if (typeof parsed === 'object' && parsed.query && parsed.query.redirect) {
            // 如果是对象且包含query.redirect，则使用它
            redirectPath = parsed.query.redirect as string
          }
        }
      } catch (e) {
        // 如果解析失败，保持原样
      }
      
      router.push(redirectPath)
    } else {
      // 根据用户角色重定向到对应仪表板
      const userRole = authStore.user?.role || 'student'
      router.push(`/${userRole}/dashboard`)
    }
  } catch (error: any) {
    ElMessage.error(error.message || '登录失败，请检查用户名和密码')
    // 登录失败后刷新验证码
    refreshCaptcha()
  } finally {
    loading.value = false
  }
}

// 初始化获取验证码
refreshCaptcha()
</script>

<style lang="scss" scoped>
.login-container {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  background-color: #f5f7fa;

  .login-card {
    width: 400px;
    padding: 30px;
    background-color: white;
    border-radius: 10px;
    box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);

    h2 {
      text-align: center;
      margin-bottom: 20px;
      color: #1f2937;
    }

    .login-form {
      width: 100%;
    }

    .captcha-container {
      display: flex;
      gap: 10px;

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
        background-color: #f5f7fa;
        overflow: hidden;

        img {
          width: 100%;
          height: 100%;
          object-fit: cover;
        }

        span {
          color: #6b7280;
          font-size: 12px;
        }
      }
    }

    .login-btn {
      width: 100%;
    }

    .login-links {
      display: flex;
      justify-content: space-between;
      margin-top: 15px;

      a {
        color: #4096ff;
        text-decoration: none;
        font-size: 14px;

        &:hover {
          text-decoration: underline;
        }
      }
    }
  }
}
</style>