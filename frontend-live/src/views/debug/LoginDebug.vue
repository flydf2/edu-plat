<template>
  <div class="login-debug">
    <el-card>
      <template #header>
        <div class="debug-header">
          <h3>登录API调试页面</h3>
          <el-tag :type="useRealAPI ? 'success' : 'warning'">
            {{ useRealAPI ? '真实API模式' : '开发模式' }}
          </el-tag>
        </div>
      </template>

      <!-- 登录表单 -->
      <div class="input-section">
        <el-form :model="loginForm" label-width="120px">
          <el-form-item label="用户名">
            <el-input 
              v-model="loginForm.username" 
              placeholder="请输入用户名"
              style="width: 300px"
            />
          </el-form-item>
          <el-form-item label="密码">
            <el-input 
              v-model="loginForm.password" 
              type="password"
              placeholder="请输入密码"
              style="width: 300px"
            />
          </el-form-item>
          <el-form-item label="验证码">
            <div class="captcha-container">
              <el-input 
                v-model="loginForm.captcha" 
                placeholder="请输入验证码"
                style="width: 150px"
              />
              <div class="captcha-img" @click="refreshCaptcha">
                <img :src="captchaUrl" alt="验证码" v-if="captchaUrl" />
                <span v-else>点击获取验证码</span>
              </div>
            </div>
          </el-form-item>
        </el-form>
      </div>

      <!-- 操作按钮 -->
      <div class="action-section">
        <el-button 
          type="primary" 
          @click="testLogin"
          :loading="loading.login"
        >
          测试登录
        </el-button>
        
        <el-button 
          type="info" 
          @click="refreshCaptcha"
          :loading="loading.captcha"
        >
          刷新验证码
        </el-button>
        
        <el-button @click="clearLogs">清空日志</el-button>
      </div>

      <!-- 响应信息显示 -->
      <el-card v-if="responseData" style="margin-top: 20px;">
        <template #header>
          <span>最新响应信息</span>
        </template>
        <el-descriptions :column="2" border>
          <el-descriptions-item label="API路径">{{ responseData.apiPath }}</el-descriptions-item>
          <el-descriptions-item label="HTTP状态">{{ responseData.status }}</el-descriptions-item>
          <el-descriptions-item label="响应时间">{{ responseData.timestamp }}</el-descriptions-item>
          <el-descriptions-item label="是否成功">
            <el-tag :type="responseData.success ? 'success' : 'danger'">
              {{ responseData.success ? '成功' : '失败' }}
            </el-tag>
          </el-descriptions-item>
        </el-descriptions>
        
        <el-divider content-position="left">响应数据</el-divider>
        <pre class="json-display">{{ JSON.stringify(responseData.data, null, 2) }}</pre>
      </el-card>

      <!-- 控制台日志 -->
      <el-card style="margin-top: 20px;">
        <template #header>
          <div class="log-header">
            <span>控制台日志</span>
            <el-badge :value="logs.length" type="primary" />
          </div>
        </template>
        
        <div class="log-container">
          <div 
            v-for="(log, index) in logs" 
            :key="index"
            :class="['log-item', `log-${log.level}`]"
          >
            <span class="log-time">{{ formatTime(log.timestamp) }}</span>
            <span class="log-level">[{{ log.level.toUpperCase() }}]</span>
            <span class="log-message">{{ log.message }}</span>
            <pre v-if="log.data" class="log-data">{{ JSON.stringify(log.data, null, 2) }}</pre>
          </div>
        </div>
      </el-card>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { authAPI, type LoginParams } from '@/api/auth'
import { isDevelopmentMode } from '@/config/app'

// 登录表单
const loginForm = reactive({
  username: 'testuser',
  password: 'password123',
  captcha: ''
})

// 验证码
const captchaUrl = ref('')
const captchaId = ref('')

// 加载状态
const loading = reactive({
  login: false,
  captcha: false
})

// 环境检测
const useRealAPI = ref(import.meta.env.VITE_USE_REAL_API === 'true' || !isDevelopmentMode())

// 响应数据
const responseData = ref<{
  apiPath: string
  status: number
  success: boolean
  timestamp: string
  data: any
} | null>(null)

// 日志系统
interface LogEntry {
  timestamp: Date
  level: 'info' | 'warn' | 'error' | 'success'
  message: string
  data?: any
}

const logs = ref<LogEntry[]>([])

const addLog = (level: LogEntry['level'], message: string, data?: any) => {
  logs.value.unshift({
    timestamp: new Date(),
    level,
    message,
    data
  })
  
  // 限制日志数量
  if (logs.value.length > 100) {
    logs.value = logs.value.slice(0, 100)
  }
}

const clearLogs = () => {
  logs.value = []
  responseData.value = null
  addLog('info', '日志已清空')
}

const formatTime = (timestamp: Date) => {
  return timestamp.toLocaleTimeString()
}

// API调用包装器
const apiWrapper = async (
  apiCall: () => Promise<any>,
  apiPath: string,
  loadingKey: keyof typeof loading
) => {
  loading[loadingKey] = true
  const startTime = Date.now()
  
  addLog('info', `开始调用 ${apiPath}`, { 
    username: loginForm.username,
    captcha: loginForm.captcha
  })
  
  try {
    const response = await apiCall()
    const endTime = Date.now()
    const duration = endTime - startTime
    
    responseData.value = {
      apiPath,
      status: 200,
      success: true,
      timestamp: new Date().toLocaleString(),
      data: response.data || response
    }
    
    addLog('success', `${apiPath} 调用成功 (${duration}ms)`, response)
    ElMessage.success(`${apiPath} 调用成功`)
    
    return response
  } catch (error: any) {
    const endTime = Date.now()
    const duration = endTime - startTime
    
    responseData.value = {
      apiPath,
      status: error.response?.status || 500,
      success: false,
      timestamp: new Date().toLocaleString(),
      data: error.response?.data || { message: error.message }
    }
    
    addLog('error', `${apiPath} 调用失败 (${duration}ms)`, {
      error: error.message,
      status: error.response?.status,
      data: error.response?.data
    })
    
    ElMessage.error(`${apiPath} 调用失败: ${error.message}`)
    throw error
  } finally {
    loading[loadingKey] = false
  }
}

// 刷新验证码
const refreshCaptcha = async () => {
  await apiWrapper(
    () => authAPI.getCaptcha(),
    '/api/v1/auth/captcha',
    'captcha'
  ).then((response) => {
    captchaId.value = response.data.captcha_id
    captchaUrl.value = 'data:image/png;base64,' + response.data.image_base64
    loginForm.captcha = '' // 清空之前的验证码
  }).catch((error) => {
    console.error('获取验证码失败:', error)
  })
}

// 测试登录
const testLogin = async () => {
  if (!loginForm.username || !loginForm.password || !loginForm.captcha) {
    addLog('warn', '请填写完整的登录信息')
    ElMessage.warning('请填写完整的登录信息')
    return
  }
  
  if (!captchaId.value) {
    addLog('warn', '请先获取验证码')
    ElMessage.warning('请先获取验证码')
    return
  }
  
  await apiWrapper(
    () => {
      const loginParams: LoginParams = {
        username: loginForm.username,
        password: loginForm.password,
        captcha_code: loginForm.captcha,
        captcha_id: captchaId.value
      }
      return authAPI.login(loginParams)
    },
    '/api/v1/auth/login',
    'login'
  )
}

onMounted(() => {
  addLog('info', '登录API调试页面已加载', {
    useRealAPI: useRealAPI.value,
    environment: isDevelopmentMode() ? 'development' : 'production'
  })
  
  // 自动获取验证码
  refreshCaptcha()
})
</script>

<style scoped>
.login-debug {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
}

.debug-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.debug-header h3 {
  margin: 0;
}

.input-section,
.action-section {
  margin-bottom: 20px;
}

.action-section .el-button {
  margin-right: 10px;
  margin-bottom: 10px;
}

.captcha-container {
  display: flex;
  gap: 12px;
  align-items: center;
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

.json-display {
  background: #f5f5f5;
  padding: 15px;
  border-radius: 4px;
  overflow-x: auto;
  max-height: 400px;
  border: 1px solid #e0e0e0;
}

.log-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.log-container {
  max-height: 500px;
  overflow-y: auto;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
}

.log-item {
  padding: 8px 12px;
  border-bottom: 1px solid #f0f0f0;
  font-family: 'Courier New', monospace;
  font-size: 13px;
}

.log-item:last-child {
  border-bottom: none;
}

.log-info {
  background-color: #f8f9fa;
}

.log-success {
  background-color: #f0f9ff;
  color: #059669;
}

.log-warn {
  background-color: #fffbeb;
  color: #d97706;
}

.log-error {
  background-color: #fef2f2;
  color: #dc2626;
}

.log-time {
  color: #6b7280;
  margin-right: 8px;
}

.log-level {
  font-weight: bold;
  margin-right: 8px;
}

.log-message {
  margin-right: 8px;
}

.log-data {
  margin-top: 8px;
  background: rgba(0, 0, 0, 0.05);
  padding: 8px;
  border-radius: 4px;
  overflow-x: auto;
  font-size: 12px;
}
</style>