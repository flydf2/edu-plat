<template>
  <div class="home-page">
    <div class="hero-section">
      <div class="container">
        <div class="hero-content">
          <h1 class="hero-title">欢迎来到家教平台</h1>
          <p class="hero-subtitle">
            连接优秀教师和学生，提供高质量的在线教学服务
          </p>
          <div class="hero-actions">
            <el-button type="primary" size="large" @click="goToRegister">
              立即开始
            </el-button>
            <el-button size="large" @click="learnMore">
              了解更多
            </el-button>
          </div>
          
          <!-- 快速链接区域 -->
          <div class="quick-links">
            <p class="quick-links-title">快速导航：</p>
            <el-link type="primary" href="/teachers" target="_self">教师列表</el-link>
            <el-link type="primary" href="/tasks" target="_self">任务广场</el-link>
            <el-link type="primary" href="/about" target="_self">关于我们</el-link>
            <el-link type="primary" href="/contact" target="_self">联系我们</el-link>
            <el-link type="primary" href="/login" target="_self">用户登录</el-link>
          </div>
        </div>
        <div class="hero-image">
          <img src="" alt="在线教育" />
        </div>
      </div>
    </div>

    <!-- 入口通栏 -->
    <div class="entrance-section">
      <div class="container">
        <div class="entrance-grid">
          <!-- 学生入口 -->
          <a href="http://student.edu.eluup.com" target="_blank" class="entrance-card student-card">
            <div class="entrance-image">
              <img src="https://neeko-copilot.bytedance.net/api/text2image?prompt=student%20learning%20online%20education%20modern%20style&size=1024x768" alt="学生入口" />
            </div>
            <div class="entrance-content">
              <h3>学生入口</h3>
              <p>专为学生打造的学习平台，提供丰富的课程资源和个性化学习体验，助你轻松掌握知识，实现学业目标。</p>
              <el-button type="primary" class="entrance-button">立即进入</el-button>
            </div>
          </a>
          
          <!-- 辅导员入口 -->
          <a href="http://teacher.edu.eluup.com" target="_blank" class="entrance-card teacher-card">
            <div class="entrance-image">
              <img src="https://neeko-copilot.bytedance.net/api/text2image?prompt=teacher%20counselor%20education%20guidance%20professional%20modern%20style&size=1024x768" alt="辅导员入口" />
            </div>
            <div class="entrance-content">
              <h3>辅导员入口</h3>
              <p>为辅导员提供专业的教学管理工具，支持课程管理、学生指导和教学评估，提升教学效率和质量。</p>
              <el-button type="primary" class="entrance-button">立即进入</el-button>
            </div>
          </a>
        </div>
      </div>
    </div>

    <div class="features-section">
      <div class="container">
        <h2 class="section-title">平台特色</h2>
        <div class="features-grid">
          <div class="feature-item">
            <div class="feature-icon">
              <el-icon size="48"><User /></el-icon>
            </div>
            <h3>优质教师</h3>
            <p>严格筛选的专业教师团队，为您提供高质量的教学服务</p>
          </div>
          <div class="feature-item">
            <div class="feature-icon">
              <el-icon size="48"><Monitor /></el-icon>
            </div>
            <h3>在线教学</h3>
            <p>支持多种在线教学模式，随时随地开始学习</p>
          </div>
          <div class="feature-item">
            <div class="feature-icon">
              <el-icon size="48"><Star /></el-icon>
            </div>
            <h3>个性化</h3>
            <p>根据学生需求定制学习计划，提供一对一指导</p>
          </div>
          <div class="feature-item">
            <div class="feature-icon">
              <el-icon size="48"><TrendCharts /></el-icon>
            </div>
            <h3>学习跟踪</h3>
            <p>实时跟踪学习进度，提供详细的学习报告</p>
          </div>
        </div>
      </div>
    </div>

    <div class="stats-section">
      <div class="container">
        <div class="stats-grid">
          <div class="stat-item">
            <div class="stat-number">1000+</div>
            <div class="stat-label">注册用户</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">500+</div>
            <div class="stat-label">认证教师</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">2000+</div>
            <div class="stat-label">完成课程</div>
          </div>
          <div class="stat-item">
            <div class="stat-number">98%</div>
            <div class="stat-label">满意度</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 工作流程部分 -->
    <div class="workflow-section">
      <div class="container">
        <WorkFlow 
          @start-using="handleStartUsing"
          @learn-more="handleLearnMore"
        />
      </div>
    </div>

  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { User, Monitor, Star, TrendCharts } from '@element-plus/icons-vue'
import WorkFlow from '@/components/WorkFlow.vue'

const router = useRouter()

const goToRegister = () => {
  router.push('/register')
}

const learnMore = () => {
  // 滚动到特色部分
  const featuresSection = document.querySelector('.features-section')
  if (featuresSection) {
    featuresSection.scrollIntoView({ behavior: 'smooth' })
  }
}

// 处理 WorkFlow 组件的事件
const handleStartUsing = () => {
  console.log('开始使用平台')
  router.push('/register')
}

const handleLearnMore = () => {
  console.log('了解更多信息')
  // 可以滚动到其他部分或显示更多信息
}

// 跳转到详细页面
const goToDetail = (type: string) => {
  switch (type) {
    case 'student-tutor':
      // 跳转到学生找家教详细页面
      console.log('跳转到学生找家教详细页面')
      break
    case 'student-online':
      // 跳转到学生线上学习详细页面
      console.log('跳转到学生线上学习详细页面')
      break
    case 'teacher-find-student':
      // 跳转到教师找学生详细页面
      console.log('跳转到教师找学生详细页面')
      break
    case 'teacher-online':
      // 跳转到教师发布线上教学详细页面
      console.log('跳转到教师发布线上教学详细页面')
      break
    case 'student-publish':
      // 跳转到学生发布需求详细页面
      console.log('跳转到学生发布需求详细页面')
      break
    case 'teacher-publish':
      // 跳转到教师发布教学计划详细页面
      console.log('跳转到教师发布教学计划详细页面')
      break
    default:
      console.log('未知的页面类型')
  }
}

// 开始使用
const startUsing = () => {
  // 跳转到注册或登录页面
  console.log('开始使用平台')
  router.push('/register')
}
</script>

<style lang="scss" scoped>
@use "@/assets/styles/variables" as vars;

.home-page {
  min-height: 100vh;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.quick-links {
  margin-top: 40px;
  display: flex;
  align-items: center;
  gap: 15px;
  flex-wrap: wrap;
}

.quick-links-title {
  margin: 0;
  color: white;
  opacity: 0.9;
}

.quick-links .el-link {
  color: white;
  border-bottom: 1px dashed white;
}

.quick-links .el-link:hover {
  color: rgba(255, 255, 255, 0.8);
  border-bottom-color: rgba(255, 255, 255, 0.8);
}

.hero-section {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 80px 0;
  
  .container {
    display: flex;
    align-items: center;
    gap: 60px;
  }
  
  .hero-content {
    flex: 1;
  }
  
  .hero-title {
    font-size: 3rem;
    font-weight: 700;
    margin-bottom: 20px;
    line-height: 1.2;
  }
  
  .hero-subtitle {
    font-size: 1.25rem;
    margin-bottom: 40px;
    opacity: 0.9;
    line-height: 1.6;
  }
  
  .hero-actions {
    display: flex;
    gap: 20px;
  }
  
  .hero-image {
    flex: 1;
    text-align: center;
    
    img {
      max-width: 100%;
      height: auto;
    }
  }
}

.features-section {
  padding: 80px 0;
  background: white;
  
  .section-title {
    text-align: center;
    font-size: 2.5rem;
    font-weight: 600;
    margin-bottom: 60px;
    color: vars.$text-primary;
  }
  
  .features-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 40px;
  }
  
  .feature-item {
    text-align: center;
    padding: 30px;
    border-radius: 12px;
    transition: transform 0.3s ease, box-shadow 0.3s ease;
    
    &:hover {
      transform: translateY(-5px);
      box-shadow: 0 10px 30px rgba(0, 0, 0, 0.1);
    }
    
    .feature-icon {
      color: vars.$primary-color;
      margin-bottom: 20px;
    }
    
    h3 {
      font-size: 1.5rem;
      font-weight: 600;
      margin-bottom: 15px;
      color: vars.$text-primary;
    }
    
    p {
      color: vars.$text-regular;
      line-height: 1.6;
    }
  }
}

.stats-section {
  background: #f8f9ff;
  padding: 60px 0;
  
  .stats-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 40px;
  }
  
  .stat-item {
    text-align: center;
    
    .stat-number {
      font-size: 3rem;
      font-weight: 700;
      color: vars.$primary-color;
      margin-bottom: 10px;
    }
    
    .stat-label {
      font-size: 1.1rem;
      color: vars.$text-regular;
    }
  }
}

/* 工作流程部分样式 */
.workflow-section {
  background: #f8f9ff;
  padding: 80px 0;
  
  .page-header {
    text-align: center;
    margin-bottom: 40px;
    padding: 40px 0;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    border-radius: 16px;
  }
  
  .main-title {
    font-size: 2.5rem;
    font-weight: 700;
    margin-bottom: 16px;
    text-shadow: 0 2px 4px rgba(0,0,0,0.3);
  }
  
  .subtitle {
    font-size: 1.2rem;
    opacity: 0.9;
    margin: 0;
  }
  
  /* 平台特色 */
  .platform-features {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
    gap: 24px;
    margin-bottom: 50px;
  }
  
  .feature-card {
    background: white;
    padding: 30px;
    border-radius: 16px;
    box-shadow: 0 4px 20px rgba(0,0,0,0.1);
    text-align: center;
    transition: transform 0.3s ease, box-shadow 0.3s ease;
    
    &:hover {
      transform: translateY(-5px);
      box-shadow: 0 8px 30px rgba(0,0,0,0.15);
    }
    
    .feature-icon {
      font-size: 3rem;
      margin-bottom: 20px;
    }
    
    h3 {
      font-size: 1.5rem;
      font-weight: 600;
      margin-bottom: 16px;
      color: #333;
    }
    
    p {
      color: #666;
      line-height: 1.6;
      margin: 0;
    }
  }
  
  /* 章节样式 */
  .section {
    margin-bottom: 50px;
  }
  
  .section-title {
    display: flex;
    align-items: center;
    font-size: 2rem;
    font-weight: 600;
    margin-bottom: 30px;
    color: #333;
    padding-bottom: 16px;
    border-bottom: 3px solid #667eea;
  }
  
  .icon {
    font-size: 2.5rem;
    margin-right: 16px;
  }
  
  /* 流程卡片 */
  .process-card {
    background: white;
    border-radius: 16px;
    padding: 30px;
    margin-bottom: 30px;
    box-shadow: 0 4px 20px rgba(0,0,0,0.1);
  }
  
  .process-title {
    font-size: 1.5rem;
    font-weight: 600;
    margin-bottom: 24px;
    color: #333;
    padding-left: 16px;
    border-left: 4px solid #667eea;
  }
  
  .process-steps {
    display: grid;
    gap: 24px;
  }
  
  .step {
    display: flex;
    align-items: flex-start;
    gap: 20px;
  }
  
  .step-number {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 600;
    flex-shrink: 0;
  }
  
  .step-content h5 {
    font-size: 1.2rem;
    font-weight: 600;
    margin-bottom: 8px;
    color: #333;
  }
  
  .step-content p {
    color: #666;
    line-height: 1.6;
    margin: 0;
  }
  
  /* 发布功能 */
  .publish-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(500px, 1fr));
    gap: 30px;
  }
  
  .publish-card {
    background: white;
    border-radius: 16px;
    padding: 30px;
    box-shadow: 0 4px 20px rgba(0,0,0,0.1);
  }
  
  .publish-title {
    font-size: 1.3rem;
    font-weight: 600;
    margin-bottom: 24px;
    color: #333;
    padding-bottom: 12px;
    border-bottom: 2px solid #e0e0e0;
  }
  
  .publish-step {
    display: flex;
    align-items: center;
    gap: 16px;
    margin-bottom: 16px;
  }
  
  .step-badge {
    background: #667eea;
    color: white;
    padding: 6px 12px;
    border-radius: 20px;
    font-size: 0.9rem;
    font-weight: 500;
    flex-shrink: 0;
  }
  
  .publish-step p {
    color: #666;
    line-height: 1.6;
    margin: 0;
  }
  
  /* 操作按钮 */
  .action-buttons {
    margin-top: 24px;
    text-align: center;
  }
  
  /* 平台保障 */
  .guarantee-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 24px;
  }
  
  .guarantee-item {
    background: white;
    padding: 24px;
    border-radius: 12px;
    text-align: center;
    box-shadow: 0 4px 20px rgba(0,0,0,0.1);
  }
  
  .guarantee-icon {
    font-size: 2.5rem;
    margin-bottom: 16px;
  }
  
  .guarantee-item h4 {
    font-size: 1.2rem;
    font-weight: 600;
    margin-bottom: 12px;
    color: #333;
  }
  
  .guarantee-item p {
    color: #666;
    line-height: 1.6;
    margin: 0;
  }
  
  /* CTA 按钮 */
  .cta-section {
    text-align: center;
    margin-top: 50px;
    padding: 40px;
    background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
    border-radius: 16px;
    color: white;
    
    .el-button {
      margin: 0 12px;
      
      &.el-button--primary {
        background: white;
        color: #f5576c;
        border-color: white;
        
        &:hover {
          background: #f8f9fa;
          border-color: #f8f9fa;
        }
      }
      
      &:not(.el-button--primary) {
        background: transparent;
        color: white;
        border-color: white;
        
        &:hover {
          background: white;
          color: #f5576c;
        }
      }
    }
  }
  
  /* 学生和教师章节的特殊样式 */
  .student-section .section-title {
    border-bottom-color: #4CAF50;
  }
  
  .teacher-section .section-title {
    border-bottom-color: #FF9800;
  }
  
  .publish-section .section-title {
    border-bottom-color: #9C27B0;
  }
  
  .guarantee-section .section-title {
    border-bottom-color: #2196F3;
  }
}

.entrance-section {
  padding: 60px 0;
  background: #f8f9ff;
  
  .entrance-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(500px, 1fr));
    gap: 40px;
  }
  
  .entrance-card {
    display: flex;
    background: white;
    border-radius: 16px;
    overflow: hidden;
    box-shadow: 0 4px 20px rgba(0,0,0,0.1);
    transition: transform 0.3s ease, box-shadow 0.3s ease;
    text-decoration: none;
    color: inherit;
    
    &:hover {
      transform: translateY(-5px);
      box-shadow: 0 8px 30px rgba(0,0,0,0.15);
    }
    
    .entrance-image {
      flex: 1;
      min-width: 200px;
      
      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }
    }
    
    .entrance-content {
      flex: 1;
      padding: 30px;
      display: flex;
      flex-direction: column;
      justify-content: center;
      
      h3 {
        font-size: 1.5rem;
        font-weight: 600;
        margin-bottom: 15px;
        color: vars.$text-primary;
      }
      
      p {
        color: vars.$text-regular;
        line-height: 1.6;
        margin-bottom: 20px;
        flex-grow: 1;
      }
      
      .entrance-button {
        align-self: flex-start;
      }
    }
    
    &.student-card {
      border-left: 4px solid #4CAF50;
    }
    
    &.teacher-card {
      border-left: 4px solid #FF9800;
    }
  }
}

@media (max-width: 768px) {
  .hero-section {
    .container {
      flex-direction: column;
      text-align: center;
    }
    
    .hero-title {
      font-size: 2rem;
    }
    
    .hero-subtitle {
      font-size: 1.1rem;
    }
  }
  
  .features-section {
    .section-title {
      font-size: 2rem;
    }
  }
  
  .stats-section {
    .stat-number {
      font-size: 2.5rem;
    }
  }
  
  .entrance-section {
    .entrance-grid {
      grid-template-columns: 1fr;
    }
    
    .entrance-card {
      flex-direction: column;
      
      .entrance-image {
        min-height: 200px;
      }
    }
  }
  
  .workflow-section {
    .main-title {
      font-size: 2rem;
    }
    
    .platform-features {
      grid-template-columns: 1fr;
    }
    
    .publish-grid {
      grid-template-columns: 1fr;
    }
    
    .guarantee-grid {
      grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    }
    
    .cta-section .el-button {
      display: block;
      width: 100%;
      margin: 12px 0;
    }
  }
}

.test-section {
  background: #fff;
  padding: 60px 0;
  border-top: 1px solid #e4e7ed;
  
  .test-content {
    max-width: 800px;
    margin: 0 auto;
    text-align: center;
    
    p {
      font-size: 1.2rem;
      color: vars.$text-regular;
      margin-bottom: 20px;
    }
    
    ul {
      text-align: left;
      max-width: 600px;
      margin: 0 auto 30px;
      
      li {
        margin-bottom: 10px;
        color: vars.$text-regular;
        font-size: 1.1rem;
      }
    }
    
    .test-tips {
      background: #f0f9ff;
      border: 1px solid #bae6fd;
      border-radius: 8px;
      padding: 20px;
      color: #0369a1;
      
      strong {
        color: #075985;
      }
    }
  }
}
</style>