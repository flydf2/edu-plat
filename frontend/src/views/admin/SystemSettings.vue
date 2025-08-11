<template>
  <div class="admin-system-settings">
    <h2>系统设置</h2>
    
    <el-card class="setting-card">
      <template #header>
        <div class="card-header">
          <span>站点设置</span>
        </div>
      </template>
      <el-form ref="siteForm" :model="siteSettings" label-width="120px">
        <el-form-item label="站点名称">
          <el-input v-model="siteSettings.siteName" placeholder="请输入站点名称" />
        </el-form-item>
        <el-form-item label="站点描述">
          <el-input v-model="siteSettings.siteDescription" type="textarea" placeholder="请输入站点描述" />
        </el-form-item>
        <el-form-item label="站点Logo">
          <el-upload
            class="avatar-uploader"
            action="#"
            :show-file-list="false"
            :on-success="handleLogoUpload"
            :before-upload="beforeLogoUpload"
          >
            <img v-if="siteSettings.siteLogo" :src="siteSettings.siteLogo" class="avatar" />
            <div v-else class="uploader-icon">
              <el-icon><Plus /></el-icon>
              <div class="upload-text">上传Logo</div>
            </div>
          </el-upload>
        </el-form-item>
        <el-form-item label="是否开放注册">
          <el-switch v-model="siteSettings.allowRegistration" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveSiteSettings">保存设置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="setting-card" style="margin-top: 20px;">
      <template #header>
        <div class="card-header">
          <span>安全设置</span>
        </div>
      </template>
      <el-form ref="securityForm" :model="securitySettings" label-width="120px">
        <el-form-item label="会话超时时间(分钟)">
          <el-input v-model="securitySettings.sessionTimeout" type="number" min="5" max="120" placeholder="请输入会话超时时间" />
        </el-form-item>
        <el-form-item label="密码策略">
          <el-select v-model="securitySettings.passwordPolicy">
            <el-option label="低(仅需8位字符)" value="low" />
            <el-option label="中(包含字母和数字)" value="medium" />
            <el-option label="高(包含字母、数字和特殊字符)" value="high" />
          </el-select>
        </el-form-item>
        <el-form-item label="登录失败次数限制">
          <el-input v-model="securitySettings.loginAttempts" type="number" min="3" max="10" placeholder="请输入登录失败次数限制" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveSecuritySettings">保存设置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="setting-card" style="margin-top: 20px;">
      <template #header>
        <div class="card-header">
          <span>邮件通知设置</span>
        </div>
      </template>
      <el-form ref="emailForm" :model="emailSettings" label-width="120px">
        <el-form-item label="SMTP服务器">
          <el-input v-model="emailSettings.smtpServer" placeholder="请输入SMTP服务器地址" />
        </el-form-item>
        <el-form-item label="SMTP端口">
          <el-input v-model="emailSettings.smtpPort" type="number" placeholder="请输入SMTP端口" />
        </el-form-item>
        <el-form-item label="发件人邮箱">
          <el-input v-model="emailSettings.senderEmail" placeholder="请输入发件人邮箱" />
        </el-form-item>
        <el-form-item label="SMTP用户名">
          <el-input v-model="emailSettings.smtpUsername" placeholder="请输入SMTP用户名" />
        </el-form-item>
        <el-form-item label="SMTP密码">
          <el-input v-model="emailSettings.smtpPassword" type="password" placeholder="请输入SMTP密码" />
        </el-form-item>
        <el-form-item label="启用TLS">
          <el-switch v-model="emailSettings.useTLS" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveEmailSettings">保存设置</el-button>
          <el-button style="margin-left: 10px;" @click="testEmailSettings">测试连接</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script>
import { Setting, Plus, Check, AlertCircle } from '@element-plus/icons-vue'
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'

// 模拟API请求
const mockApi = {
  // 获取系统设置
  getSystemSettings: () => {
    return new Promise(resolve => {
      setTimeout(() => {
        resolve({
          siteSettings: {
            siteName: 'EDT平台',
            siteDescription: '教育辅导平台系统',
            siteLogo: 'https://picsum.photos/200/200',
            allowRegistration: true
          },
          securitySettings: {
            sessionTimeout: 30,
            passwordPolicy: 'medium',
            loginAttempts: 5
          },
          emailSettings: {
            smtpServer: 'smtp.example.com',
            smtpPort: 587,
            senderEmail: 'noreply@example.com',
            smtpUsername: 'noreply@example.com',
            smtpPassword: 'password',
            useTLS: true
          }
        })
      }, 500)
    })
  },
  // 保存站点设置
  saveSiteSettings: (settings) => {
    return new Promise(resolve => {
      setTimeout(() => {
        resolve({ success: true })
      }, 500)
    })
  },
  // 保存安全设置
  saveSecuritySettings: (settings) => {
    return new Promise(resolve => {
      setTimeout(() => {
        resolve({ success: true })
      }, 500)
    })
  },
  // 保存邮件设置
  saveEmailSettings: (settings) => {
    return new Promise(resolve => {
      setTimeout(() => {
        resolve({ success: true })
      }, 500)
    })
  },
  // 测试邮件连接
  testEmailConnection: (settings) => {
    return new Promise(resolve => {
      setTimeout(() => {
        resolve({ success: true })
      }, 1000)
    })
  }
}

export default {
  name: 'AdminSystemSettings',
  components: { Setting, Plus, Check, AlertCircle },
  setup() {
    const siteForm = ref(null)
    const securityForm = ref(null)
    const emailForm = ref(null)

    const siteSettings = reactive({
      siteName: '',
      siteDescription: '',
      siteLogo: '',
      allowRegistration: false
    })

    const securitySettings = reactive({
      sessionTimeout: 30,
      passwordPolicy: 'medium',
      loginAttempts: 5
    })

    const emailSettings = reactive({
      smtpServer: '',
      smtpPort: 587,
      senderEmail: '',
      smtpUsername: '',
      smtpPassword: '',
      useTLS: true
    })

    // 页面加载时获取系统设置
    onMounted(async () => {
      try {
        // 注意：实际开发中应替换为真实API调用
        const response = await mockApi.getSystemSettings()
        Object.assign(siteSettings, response.siteSettings)
        Object.assign(securitySettings, response.securitySettings)
        Object.assign(emailSettings, response.emailSettings)
      } catch (error) {
        ElMessage.error('获取系统设置失败: ' + error.message)
      }
    })

    // 保存站点设置
    const saveSiteSettings = async () => {
      try {
        // 注意：实际开发中应替换为真实API调用
        await mockApi.saveSiteSettings(siteSettings)
        ElMessage.success('站点设置保存成功')
      } catch (error) {
        ElMessage.error('保存站点设置失败: ' + error.message)
      }
    }

    // 保存安全设置
    const saveSecuritySettings = async () => {
      try {
        // 注意：实际开发中应替换为真实API调用
        await mockApi.saveSecuritySettings(securitySettings)
        ElMessage.success('安全设置保存成功')
      } catch (error) {
        ElMessage.error('保存安全设置失败: ' + error.message)
      }
    }

    // 保存邮件设置
    const saveEmailSettings = async () => {
      try {
        // 注意：实际开发中应替换为真实API调用
        await mockApi.saveEmailSettings(emailSettings)
        ElMessage.success('邮件设置保存成功')
      } catch (error) {
        ElMessage.error('保存邮件设置失败: ' + error.message)
      }
    }

    // 测试邮件连接
    const testEmailSettings = async () => {
      try {
        ElMessage({ message: '正在测试邮件连接...', type: 'info' })
        // 注意：实际开发中应替换为真实API调用
        const response = await mockApi.testEmailConnection(emailSettings)
        if (response.success) {
          ElMessage.success('邮件连接测试成功')
        } else {
          ElMessage.error('邮件连接测试失败')
        }
      } catch (error) {
        ElMessage.error('测试邮件连接失败: ' + error.message)
      }
    }

    // 处理Logo上传
    const handleLogoUpload = (response, file, fileList) => {
      // 模拟上传成功
      siteSettings.siteLogo = URL.createObjectURL(file.raw)
      ElMessage.success('Logo上传成功')
    }

    // 上传前检查
    const beforeLogoUpload = (file) => {
      const isJPG = file.type === 'image/jpeg' || file.type === 'image/png'
      const isLt2M = file.size / 1024 / 1024 < 2

      if (!isJPG) {
        ElMessage.error('上传Logo只能是JPG或PNG格式!')
      }
      if (!isLt2M) {
        ElMessage.error('上传Logo大小不能超过2MB!')
      }
      return isJPG && isLt2M
    }

    return {
      siteForm,
      securityForm,
      emailForm,
      siteSettings,
      securitySettings,
      emailSettings,
      saveSiteSettings,
      saveSecuritySettings,
      saveEmailSettings,
      testEmailSettings,
      handleLogoUpload,
      beforeLogoUpload
    }
  }
}
</script>

<style scoped>
.admin-system-settings {
  padding: 20px;
}

.setting-card {
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.avatar-uploader {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.avatar {
  width: 120px;
  height: 120px;
  border-radius: 6px;
  object-fit: cover;
}

.uploader-icon {
  width: 120px;
  height: 120px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  background-color: #f7f7f7;
}

.upload-text {
  margin-top: 8px;
  color: #909399;
  font-size: 14px;
}
</style>