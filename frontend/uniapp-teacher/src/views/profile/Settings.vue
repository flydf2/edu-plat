<template>
  <div class="settings-container">
    <h1>个人设置</h1>
    
    <el-card class="settings-card">
      <el-form :model="profileForm" :rules="rules" ref="profileFormRef" label-width="120px">
        <el-form-item label="姓名" prop="name">
          <el-input v-model="profileForm.name" placeholder="请输入姓名" />
        </el-form-item>
        
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="profileForm.email" type="email" placeholder="请输入邮箱" />
        </el-form-item>
        
        <el-form-item label="电话" prop="phone">
          <el-input v-model="profileForm.phone" placeholder="请输入电话" />
        </el-form-item>
        
        <el-form-item label="专业" prop="specialty">
          <el-input v-model="profileForm.specialty" placeholder="请输入专业领域" />
        </el-form-item>
        
        <el-form-item label="教学经验" prop="experience">
          <el-input v-model="profileForm.experience" placeholder="请输入教学经验，如：5年" />
        </el-form-item>
        
        <el-form-item label="个人简介" prop="bio">
          <el-input
            v-model="profileForm.bio"
            type="textarea"
            :rows="4"
            placeholder="请输入个人简介"
          />
        </el-form-item>
        
        <el-form-item label="头像">
          <el-upload
            class="avatar-uploader"
            action="#"
            :show-file-list="false"
            :on-change="handleAvatarChange"
            :auto-upload="false"
          >
            <el-image :src="profileForm.avatar" fit="cover" class="avatar" />
            <template #trigger>
              <div class="avatar-upload-overlay">
                <el-icon><Camera /></el-icon>
                <span>更换头像</span>
              </div>
            </template>
          </el-upload>
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handleSubmit">保存</el-button>
          <el-button @click="navigateTo('/teacher/profile')">取消</el-button>
        </el-form-item>
      </el-form>
    </el-card>
    
    <el-card class="password-card">
      <template #header>
        <h3>修改密码</h3>
      </template>
      <el-form :model="passwordForm" :rules="passwordRules" ref="passwordFormRef" label-width="120px">
        <el-form-item label="当前密码" prop="currentPassword">
          <el-input v-model="passwordForm.currentPassword" type="password" placeholder="请输入当前密码" />
        </el-form-item>
        
        <el-form-item label="新密码" prop="newPassword">
          <el-input v-model="passwordForm.newPassword" type="password" placeholder="请输入新密码" />
        </el-form-item>
        
        <el-form-item label="确认新密码" prop="confirmPassword">
          <el-input v-model="passwordForm.confirmPassword" type="password" placeholder="请确认新密码" />
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handlePasswordSubmit">修改密码</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Camera } from '@element-plus/icons-vue'
import { userAPI } from '../../api/user'
import { ElMessage } from 'element-plus'

const router = useRouter()
const profileFormRef = ref()
const passwordFormRef = ref()

// 个人资料表单数据
const profileForm = reactive({
  name: '',
  email: '',
  phone: '',
  specialty: '',
  experience: '',
  bio: '',
  avatar: ''
})

// 加载状态
const loading = reactive({
  profile: false,
  update: false,
  password: false
})

// 密码表单数据
const passwordForm = reactive({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})

// 表单验证规则
const rules = {
  name: [
    { required: true, message: '请输入姓名', trigger: 'blur' },
    { min: 2, max: 20, message: '姓名长度应在2-20个字符之间', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  phone: [
    { required: true, message: '请输入电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的电话号码', trigger: 'blur' }
  ],
  specialty: [
    { required: true, message: '请输入专业领域', trigger: 'blur' }
  ],
  experience: [
    { required: true, message: '请输入教学经验', trigger: 'blur' }
  ],
  bio: [
    { required: true, message: '请输入个人简介', trigger: 'blur' },
    { min: 10, message: '个人简介至少10个字符', trigger: 'blur' }
  ]
}

// 密码验证规则
const passwordRules = {
  currentPassword: [
    { required: true, message: '请输入当前密码', trigger: 'blur' }
  ],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '新密码至少6个字符', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请确认新密码', trigger: 'blur' },
    {
      validator: (_rule: any, value: string, callback: (error?: Error) => void) => {
        if (value !== passwordForm.newPassword) {
          callback(new Error('两次输入的密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

// 处理头像上传
const handleAvatarChange = (file: any) => {
  // 实际项目中这里会处理头像上传
  console.log('Avatar changed:', file)
  // 模拟上传成功
  profileForm.avatar = URL.createObjectURL(file.raw)
}

// 提交个人资料表单
const handleSubmit = () => {
  profileFormRef.value.validate((valid: boolean) => {
    if (valid) {
      // 实际项目中这里会调用 API 更新个人资料
      console.log('Profile form submitted:', profileForm)
      router.push('/teacher/profile')
    } else {
      console.log('Form validation failed')
      return false
    }
  })
}

// 提交密码表单
const handlePasswordSubmit = () => {
  passwordFormRef.value.validate((valid: boolean) => {
    if (valid) {
      // 实际项目中这里会调用 API 更新密码
      console.log('Password form submitted:', passwordForm)
      // 清空表单
      Object.assign(passwordForm, {
        currentPassword: '',
        newPassword: '',
        confirmPassword: ''
      })
      // 显示成功消息
      alert('密码修改成功')
    } else {
      console.log('Password form validation failed')
      return false
    }
  })
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}
</script>

<style scoped>
.settings-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.settings-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.settings-card,
.password-card {
  margin-bottom: 30px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.password-card h3 {
  margin: 0;
  color: #303133;
}

.avatar-uploader {
  position: relative;
  display: inline-block;
}

.avatar {
  width: 150px;
  height: 150px;
  border-radius: 50%;
  cursor: pointer;
}

.avatar-upload-overlay {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background-color: rgba(0, 0, 0, 0.5);
  border-radius: 50%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: opacity 0.3s ease;
  color: white;
  cursor: pointer;
}

.avatar-uploader:hover .avatar-upload-overlay {
  opacity: 1;
}

.avatar-upload-overlay .el-icon {
  font-size: 24px;
  margin-bottom: 8px;
}
</style>