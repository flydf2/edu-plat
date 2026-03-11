<template>
  <div class="login-container">
    <el-card class="login-card">
      <template #header>
        <div class="login-header">
          <h2>教师登录</h2>
          <p>欢迎回到教育平台</p>
        </div>
      </template>
      <el-form :model="loginForm" :rules="loginRules" ref="loginFormRef" label-width="80px">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="loginForm.username" placeholder="请输入用户名" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input v-model="loginForm.password" placeholder="请输入密码" type="password" show-password />
        </el-form-item>
        <el-form-item label="验证码" prop="captcha_code">
          <el-row :gutter="10">
            <el-col :span="16">
              <el-input v-model="loginForm.captcha_code" placeholder="请输入验证码" />
            </el-col>
            <el-col :span="8">
              <div class="captcha-image" @click="fetchCaptcha">
                <img :src="captchaImage" alt="验证码" style="width: 100%; height: 40px; cursor: pointer;" />
              </div>
            </el-col>
          </el-row>
        </el-form-item>
        <el-form-item>
          <el-checkbox v-model="loginForm.remember">记住我</el-checkbox>
          <el-link type="primary" :href="'/register'" style="float: right;">注册账号</el-link>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" class="login-button" @click="handleLogin" :loading="loading">登录</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '../../store/modules/auth'
import { useUserStore } from '../../store/modules/user'
import { authApi } from '../../api/auth'
import type { LoginParams } from '../../api/auth'

const router = useRouter()
const authStore = useAuthStore()
const userStore = useUserStore()
const loginFormRef = ref()
const loading = ref(false)
const captchaImage = ref('')

const loginForm = reactive<LoginParams & { remember: boolean }>({
  username: '',
  password: '',
  captcha_id: '',
  captcha_code: '',
  remember: false
})

const loginRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度至少为6位', trigger: 'blur' }
  ],
  captcha_code: [
    { required: true, message: '请输入验证码', trigger: 'blur' }
  ]
}

// 获取验证码
const fetchCaptcha = async () => {
  try {
    console.log('开始获取验证码...')
    const captchaData = await authApi.getCaptcha()
    console.log('验证码数据:', captchaData)
    // 类型断言，因为响应拦截器已经提取了data字段
    const captchaResult = captchaData as any
    if (captchaResult && captchaResult.captcha_id && captchaResult.image_base64) {
      loginForm.captcha_id = captchaResult.captcha_id
      captchaImage.value = `data:image/png;base64,${captchaResult.image_base64}`
      console.log('验证码图片设置成功')
    } else {
      console.error('验证码数据格式错误:', captchaData)
      ElMessage.error('验证码数据格式错误')
      // 设置默认验证码图片
      captchaImage.value = 'https://via.placeholder.com/120x40?text=验证码'
    }
  } catch (err: any) {
    console.error('获取验证码失败:', err)
    if (err.response) {
      console.error('响应错误:', err.response)
      ElMessage.error(`获取验证码失败: ${err.response.status}`)
    } else if (err.request) {
      console.error('请求错误:', err.request)
      ElMessage.error('网络错误，请检查网络连接')
    } else {
      console.error('其他错误:', err.message)
      ElMessage.error(`获取验证码失败: ${err.message}`)
    }
    // 设置默认验证码图片
    captchaImage.value = 'https://via.placeholder.com/120x40?text=验证码'
  }
}

const handleLogin = async () => {
  if (!loginFormRef.value) return
  await loginFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      loading.value = true
      try {
          const loginData = await authApi.login({
            username: loginForm.username,
            password: loginForm.password,
            captcha_id: loginForm.captcha_id,
            captcha_code: loginForm.captcha_code
          })
          
          if (loginData && loginData.data.access_token) {
            authStore.setToken(loginData.data.access_token)
            // 临时用户信息
            userStore.setUser({
              id: '1',
              name: loginForm.username,
              email: '',
              avatar: '',
              role: 'teacher'
            })
            ElMessage.success('登录成功')
            router.push('/teacher/dashboard')
          } else {
            ElMessage.error('登录响应格式错误')
          }
        } catch (error: any) {
        // 详细的错误处理
        if (error.response) {
          // 服务器返回错误
          ElMessage.error(error.response.data?.message || '登录失败，请检查用户名和密码')
        } else if (error.request) {
          // 请求发送成功但没有收到响应
          ElMessage.error('网络错误，请检查网络连接')
        } else {
          // 其他错误
          ElMessage.error(error.message || '登录失败，请稍后重试')
        }
        // 重新获取验证码
        fetchCaptcha()
      } finally {
        loading.value = false
      }
    }
  })
}

// 页面加载时获取验证码
onMounted(() => {
  fetchCaptcha()
})
</script>

<style scoped>
.login-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.login-card {
  width: 90%;
  max-width: 400px;
  border-radius: 10px;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.1);
}

.login-header {
  text-align: center;
  margin-bottom: 20px;
}

.login-header h2 {
  margin: 0 0 5px 0;
  color: #333;
}

.login-header p {
  margin: 0;
  color: #666;
  font-size: 14px;
}

.login-button {
  width: 100%;
  padding: 12px;
  font-size: 16px;
}

.captcha-image {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  overflow: hidden;
  height: 40px;
}

.captcha-image img {
  object-fit: cover;
}
</style>