<template>
  <div class="register-container">
    <div class="register-card">
      <div class="register-header">
        <h2>注册直播平台</h2>
        <p>创建您的账号，开始直播教学之旅</p>
      </div>
      
      <el-form ref="registerFormRef" :model="registerForm" :rules="rules" class="register-form">
        <el-form-item prop="username">
          <el-input
            v-model="registerForm.username"
            placeholder="请输入用户名"
            :prefix-icon="User"
            :disabled="loading"
            size="large"
          />
        </el-form-item>
        
        <el-form-item prop="email">
          <el-input
            v-model="registerForm.email"
            placeholder="请输入邮箱"
            :prefix-icon="Message"
            :disabled="loading"
            size="large"
          />
        </el-form-item>
        
        <el-form-item prop="phone">
          <el-input
            v-model="registerForm.phone"
            placeholder="请输入手机号（可选）"
            :prefix-icon="Phone"
            :disabled="loading"
            size="large"
          />
        </el-form-item>
        
        <el-form-item prop="role">
          <el-select
            v-model="registerForm.role"
            placeholder="请选择角色"
            :disabled="loading"
            size="large"
            style="width: 100%"
          >
            <el-option label="学生" value="student" />
            <el-option label="教师" value="teacher" />
          </el-select>
        </el-form-item>
        
        <el-form-item prop="password">
          <el-input
            v-model="registerForm.password"
            type="password"
            placeholder="请输入密码"
            :prefix-icon="Lock"
            :disabled="loading"
            size="large"
            show-password
          />
        </el-form-item>
        
        <el-form-item prop="confirm_password">
          <el-input
            v-model="registerForm.confirm_password"
            type="password"
            placeholder="请确认密码"
            :prefix-icon="Lock"
            :disabled="loading"
            size="large"
            show-password
          />
        </el-form-item>
        
        <el-form-item>
          <el-button
            type="primary"
            @click="handleRegister"
            :loading="loading"
            class="register-btn"
            size="large"
          >
            注册
          </el-button>
        </el-form-item>
        
        <div class="register-links">
          <router-link to="/auth/login">已有账号？立即登录</router-link>
        </div>
      </el-form>
    </div>
    
    <div class="register-tips">
      <h3>📚 注册说明</h3>
      <div class="tips-list">
        <div class="tip-item">
          <el-icon><UserFilled /></el-icon>
          <div>
            <strong>学生账号</strong>
            <p>观看直播、参与互动、回看录播</p>
          </div>
        </div>
        <div class="tip-item">
          <el-icon><Avatar /></el-icon>
          <div>
            <strong>教师账号</strong>
            <p>创建直播、管理课程、数据统计</p>
          </div>
        </div>
        <div class="tip-item">
          <el-icon><Shield /></el-icon>
          <div>
            <strong>安全保障</strong>
            <p>信息加密保护，账号安全可靠</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { User, Message, Phone, Lock, UserFilled, Avatar, Shield } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { authAPI, type RegisterParams } from '@/api/auth'

const registerFormRef = ref()
const registerForm = reactive({
  username: '',
  email: '',
  phone: '',
  role: '',
  password: '',
  confirm_password: ''
})
const loading = ref(false)
const router = useRouter()

// 表单验证规则
const rules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '用户名长度在 3 到 20 个字符之间', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_]+$/, message: '用户名只能包含字母、数字和下划线', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号格式', trigger: 'blur' }
  ],
  role: [
    { required: true, message: '请选择角色', trigger: 'change' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '密码长度在 6 到 20 个字符之间', trigger: 'blur' },
    { pattern: /^(?=.*[a-zA-Z])(?=.*\d)/, message: '密码必须包含字母和数字', trigger: 'blur' }
  ],
  confirm_password: [
    { required: true, message: '请确认密码', trigger: 'blur' },
    {
      validator: (rule: any, value: string, callback: Function) => {
        if (value !== registerForm.password) {
          callback(new Error('两次输入的密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

// 处理注册
const handleRegister = async () => {
  // 表单验证
  const valid = await registerFormRef.value.validate()
  if (!valid) return

  loading.value = true
  try {
    const registerParams: RegisterParams = {
      username: registerForm.username,
      email: registerForm.email,
      password: registerForm.password,
      confirm_password: registerForm.confirm_password,
      phone: registerForm.phone || undefined,
      role: registerForm.role
    }
    
    await authAPI.register(registerParams)
    ElMessage.success('注册成功！请使用新账号登录')
    
    // 注册成功后跳转到登录页
    router.push('/auth/login')
  } catch (error: any) {
    ElMessage.error(error.message || '注册失败，请检查输入信息')
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.register-container {
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  gap: 40px;

  .register-card {
    width: 420px;
    padding: 40px;
    background: white;
    border-radius: 16px;
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);

    .register-header {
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

    .register-form {
      width: 100%;
    }

    .register-btn {
      width: 100%;
      margin-top: 10px;
    }

    .register-links {
      text-align: center;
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

  .register-tips {
    width: 320px;
    color: white;

    h3 {
      font-size: 20px;
      margin-bottom: 20px;
      text-align: center;
    }

    .tips-list {
      display: flex;
      flex-direction: column;
      gap: 16px;

      .tip-item {
        display: flex;
        align-items: flex-start;
        gap: 12px;
        padding: 16px;
        background: rgba(255, 255, 255, 0.1);
        border-radius: 8px;
        backdrop-filter: blur(10px);

        .el-icon {
          font-size: 24px;
          margin-top: 4px;
          flex-shrink: 0;
        }

        div {
          strong {
            font-size: 16px;
            display: block;
            margin-bottom: 4px;
          }

          p {
            font-size: 14px;
            opacity: 0.9;
            margin: 0;
            line-height: 1.4;
          }
        }
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .register-container {
    flex-direction: column;
    padding: 20px;

    .register-card {
      width: 100%;
      max-width: 420px;
    }

    .register-tips {
      width: 100%;
      max-width: 420px;
    }
  }
}
</style>