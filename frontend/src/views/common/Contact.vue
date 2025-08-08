<template>
  <div class="contact-page">
    <div class="container">
      <div class="contact-header">
        <h1>联系我们</h1>
        <p>如有任何问题或建议，请随时与我们联系</p>
      </div>

      <div class="contact-content">
        <div class="contact-form-section">
          <h2>发送消息</h2>
          <el-form ref="contactFormRef" :model="contactForm" :rules="rules" class="contact-form">
            <el-form-item prop="name">
              <el-input
                v-model="contactForm.name"
                placeholder="您的姓名"
                :prefix-icon="User"
              />
            </el-form-item>
            <el-form-item prop="email">
              <el-input
                v-model="contactForm.email"
                placeholder="您的邮箱"
                :prefix-icon="Message"
              />
            </el-form-item>
            <el-form-item prop="subject">
              <el-input
                v-model="contactForm.subject"
                placeholder="主题"
                :prefix-icon="Document"
              />
            </el-form-item>
            <el-form-item prop="message">
              <el-input
                v-model="contactForm.message"
                type="textarea"
                placeholder="请输入您的留言"
                :prefix-icon="Edit"
                rows="5"
              />
            </el-form-item>
            <el-form-item>
              <el-button
                type="primary"
                @click="handleSubmit"
                :loading="loading"
                class="submit-btn"
              >
                发送消息
              </el-button>
            </el-form-item>
          </el-form>
        </div>

        <div class="contact-info-section">
          <h2>联系方式</h2>
          <div class="contact-info-list">
            <div class="contact-info-item">
              <div class="info-icon">
                <el-icon size="24"><Phone /></el-icon>
              </div>
              <div class="info-content">
                <h3>电话</h3>
                <p>400-123-4567</p>
              </div>
            </div>
            <div class="contact-info-item">
              <div class="info-icon">
                <el-icon size="24"><Message /></el-icon>
              </div>
              <div class="info-content">
                <h3>邮箱</h3>
                <p>contact@example.com</p>
              </div>
            </div>
            <div class="contact-info-item">
              <div class="info-icon">
                <el-icon size="24"><Location /></el-icon>
              </div>
              <div class="info-content">
                <h3>地址</h3>
                <p>北京市朝阳区科技园区88号</p>
              </div>
            </div>
            <div class="contact-info-item">
              <div class="info-icon">
                <el-icon size="24"><Clock /></el-icon>
              </div>
              <div class="info-content">
                <h3>工作时间</h3>
                <p>周一至周日 9:00-21:00</p>
              </div>
            </div>
          </div>

          <div class="social-links">
            <h3>关注我们</h3>
            <div class="social-icons">
              <a href="#" class="social-icon"><el-icon size="24"><Weibo /></el-icon></a>
              <a href="#" class="social-icon"><el-icon size="24"><Wechat /></el-icon></a>
              <a href="#" class="social-icon"><el-icon size="24"><Github /></el-icon></a>
              <a href="#" class="social-icon"><el-icon size="24"><Linkedin /></el-icon></a>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { User, Message, Document, Edit, Phone, Location, Clock, Share } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

declare interface ContactFormData {
  name: string
  email: string
  subject: string
  message: string
}

const contactFormRef = ref()
const contactForm = reactive<ContactFormData>({
  name: '',
  email: '',
  subject: '',
  message: ''
})
const loading = ref(false)

// 表单验证规则
const rules = {
  name: [
    { required: true, message: '请输入您的姓名', trigger: 'blur' },
    { min: 2, max: 20, message: '姓名长度在 2 到 20 个字符之间', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入您的邮箱', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$/, message: '请输入有效的邮箱地址', trigger: 'blur' }
  ],
  subject: [
    { required: true, message: '请输入主题', trigger: 'blur' },
    { min: 2, max: 50, message: '主题长度在 2 到 50 个字符之间', trigger: 'blur' }
  ],
  message: [
    { required: true, message: '请输入留言内容', trigger: 'blur' },
    { min: 10, max: 500, message: '留言内容长度在 10 到 500 个字符之间', trigger: 'blur' }
  ]
}

// 提交表单
const handleSubmit = async () => {
  // 表单验证
  const valid = await contactFormRef.value.validate()
  if (!valid) return

  loading.value = true
  try {
    // 模拟API请求
    setTimeout(() => {
      ElMessage.success('留言发送成功，我们会尽快回复您')
      contactFormRef.value.resetFields()
      loading.value = false
    }, 1000)
  } catch (error: any) {
    ElMessage.error(error.message || '留言发送失败，请稍后重试')
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.contact-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 60px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.contact-header {
  text-align: center;
  margin-bottom: 60px;

  h1 {
    font-size: 2.5rem;
    color: #303133;
    margin-bottom: 15px;
  }

  p {
    font-size: 1.2rem;
    color: #606266;
  }
}

.contact-content {
  display: flex;
  gap: 40px;
  background-color: white;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.05);
  padding: 40px;
}

.contact-form-section,
.contact-info-section {
  flex: 1;
}

.contact-form-section h2,
.contact-info-section h2 {
  font-size: 1.8rem;
  color: #303133;
  margin-bottom: 30px;
  padding-bottom: 10px;
  border-bottom: 2px solid #409eff;
  display: inline-block;
}

.contact-form {
  width: 100%;
}

.submit-btn {
  width: 100%;
}

.contact-info-list {
  margin-bottom: 40px;
}

.contact-info-item {
  display: flex;
  gap: 20px;
  margin-bottom: 30px;
  align-items: flex-start;

  .info-icon {
    color: #409eff;
    margin-top: 5px;
  }

  .info-content h3 {
    font-size: 1.1rem;
    color: #303133;
    margin-bottom: 10px;
  }

  .info-content p {
    font-size: 1rem;
    color: #606266;
    margin: 0;
  }
}

.social-links h3 {
  font-size: 1.1rem;
  color: #303133;
  margin-bottom: 20px;
}

.social-icons {
  display: flex;
  gap: 20px;
}

.social-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background-color: #f0f0f0;
  color: #606266;
  transition: background-color 0.3s ease, color 0.3s ease;

  &:hover {
    background-color: #409eff;
    color: white;
  }
}

@media (max-width: 768px) {
  .contact-content {
    flex-direction: column;
  }
}
</style>