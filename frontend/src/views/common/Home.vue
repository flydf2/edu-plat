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

    <!-- 活动侧边栏测试说明 -->
    <div class="test-section">
      <div class="container">
        <h2 class="section-title">🎯 活动侧边栏测试</h2>
        <div class="test-content">
          <p>请查看页面右侧的活动侧边栏：</p>
          <ul>
            <li>✅ 右侧应该有一个可收缩的活动侧边栏</li>
            <li>✅ 点击左侧的收缩按钮可以展开/收起侧边栏</li>
            <li>✅ 收起后显示白色"点摊开"按钮</li>
            <li>✅ 侧边栏中显示"找家教/学生"活动</li>
            <li>✅ 点击"找一找"按钮可以跳转到任务广场页面</li>
          </ul>
          <div class="test-tips">
            <strong>提示：</strong>如果看不到侧边栏，请检查浏览器控制台是否有错误信息。
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { User, Monitor, Star, TrendCharts } from '@element-plus/icons-vue'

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