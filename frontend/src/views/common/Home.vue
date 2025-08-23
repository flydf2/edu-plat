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

    <!-- 平台使用指南 -->
    <div class="workflow-section">
      <div class="container">
        <div class="page-header">
          <h2 class="main-title">平台使用指南</h2>
          <p class="subtitle">透明、安全、连贯的教育服务平台</p>
        </div>

        <!-- 平台特色介绍 -->
        <div class="platform-features">
          <div class="feature-card">
            <div class="feature-icon">🔍</div>
            <h3>透明度</h3>
            <p>全程透明化操作，价格公开，评价真实，让您放心选择</p>
          </div>
          <div class="feature-card">
            <div class="feature-icon">🔒</div>
            <h3>安全性</h3>
            <p>多重安全保障，资金托管，身份认证，确保交易安全</p>
          </div>
          <div class="feature-card">
            <div class="feature-icon">🔄</div>
            <h3>连贯性</h3>
            <p>线上线下无缝衔接，学习进度同步，教学效果持续跟踪</p>
          </div>
        </div>

        <!-- 学生使用流程 -->
        <div class="section student-section">
          <h3 class="section-title">
            <span class="icon">👨‍🎓</span>
            学生使用指南
          </h3>
          
          <!-- 找家教上课流程 -->
          <div class="process-card">
            <h4 class="process-title">1. 找家教上课</h4>
            <div class="process-steps">
              <div class="step">
                <div class="step-number">1</div>
                <div class="step-content">
                  <h5>发布需求</h5>
                  <p>在平台发布找家教需求，详细描述学习目标、时间安排等</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">2</div>
                <div class="step-content">
                  <h5>筛选教师</h5>
                  <p>查看教师资质、评价、价格，选择最适合的教师</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">3</div>
                <div class="step-content">
                  <h5>预约试听</h5>
                  <p>预约试听课程，体验教学风格，确认是否合适</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">4</div>
                <div class="step-content">
                  <h5>正式上课</h5>
                  <p>确认合作后，按计划上课，平台全程保障</p>
                </div>
              </div>
            </div>
            <div class="action-buttons">
              <el-button type="primary" @click="goToDetail('student-tutor')">
                查看详细流程
              </el-button>
            </div>
          </div>

          <!-- 线上教学流程 -->
          <div class="process-card">
            <h4 class="process-title">2. 线上教学学习</h4>
            <div class="process-steps">
              <div class="step">
                <div class="step-number">1</div>
                <div class="step-content">
                  <h5>选择课程</h5>
                  <p>浏览丰富的线上课程，按学科、难度、价格筛选</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">2</div>
                <div class="step-content">
                  <h5>观看视频</h5>
                  <p>高清视频教学，支持倍速播放，随时随地学习</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">3</div>
                <div class="step-content">
                  <h5>做习题</h5>
                  <p>配套练习题，即时反馈，巩固学习效果</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">4</div>
                <div class="step-content">
                  <h5>学练结合</h5>
                  <p>理论与实践相结合，提升学习效率</p>
                </div>
              </div>
            </div>
            <div class="action-buttons">
              <el-button type="primary" @click="goToDetail('student-online')">
                查看详细流程
              </el-button>
            </div>
          </div>
        </div>

        <!-- 教师使用流程 -->
        <div class="section teacher-section">
          <h3 class="section-title">
            <span class="icon">👨‍🏫</span>
            教师使用指南
          </h3>
          
          <!-- 找学生上课流程 -->
          <div class="process-card">
            <h4 class="process-title">3. 找到学生并上课</h4>
            <div class="process-steps">
              <div class="step">
                <div class="step-number">1</div>
                <div class="step-content">
                  <h5>完善资料</h5>
                  <p>上传教师资格证、教学经验、专业背景等资料</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">2</div>
                <div class="step-content">
                  <h5>浏览需求</h5>
                  <p>查看学生发布的家教需求，找到合适的教学机会</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">3</div>
                <div class="step-content">
                  <h5>申请接单</h5>
                  <p>向学生发送申请，展示教学方案和优势</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">4</div>
                <div class="step-content">
                  <h5>上课挣钱</h5>
                  <p>确认合作后开始教学，按时获得酬劳</p>
                </div>
              </div>
            </div>
            <div class="action-buttons">
              <el-button type="primary" @click="goToDetail('teacher-find-student')">
                查看详细流程
              </el-button>
            </div>
          </div>

          <!-- 发布线上教学流程 -->
          <div class="process-card">
            <h4 class="process-title">4. 发布线上教学</h4>
            <div class="process-steps">
              <div class="step">
                <div class="step-number">1</div>
                <div class="step-content">
                  <h5>设计课程</h5>
                  <p>根据教学经验，设计系统化的线上课程内容</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">2</div>
                <div class="step-content">
                  <h5>录制视频</h5>
                  <p>录制高质量教学视频，制作配套练习题</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">3</div>
                <div class="step-content">
                  <h5>发布上线</h5>
                  <p>设置价格，发布课程，等待学生购买学习</p>
                </div>
              </div>
              <div class="step">
                <div class="step-number">4</div>
                <div class="step-content">
                  <h5>获得收益</h5>
                  <p>学生购买学习后，获得相应收益分成</p>
                </div>
              </div>
            </div>
            <div class="action-buttons">
              <el-button type="primary" @click="goToDetail('teacher-online')">
                查看详细流程
              </el-button>
            </div>
          </div>
        </div>

        <!-- 发布功能指南 -->
        <div class="section publish-section">
          <h3 class="section-title">
            <span class="icon">📝</span>
            发布功能指南
          </h3>
          
          <div class="publish-grid">
            <!-- 学生发布需求 -->
            <div class="publish-card">
              <h4 class="publish-title">5. 学生发布找家教需求</h4>
              <div class="publish-content">
                <div class="publish-step">
                  <span class="step-badge">步骤1</span>
                  <p>登录学生账号，进入"发布需求"页面</p>
                </div>
                <div class="publish-step">
                  <span class="step-badge">步骤2</span>
                  <p>填写学科、年级、学习目标、时间安排等详细信息</p>
                </div>
                <div class="publish-step">
                  <span class="step-badge">步骤3</span>
                  <p>设置预算范围，选择教师要求（性别、经验等）</p>
                </div>
                <div class="publish-step">
                  <span class="step-badge">步骤4</span>
                  <p>发布需求，等待教师申请，选择合适的教师</p>
                </div>
              </div>
              <div class="action-buttons">
                <el-button type="primary" @click="goToDetail('student-publish')">
                  查看详细流程
                </el-button>
              </div>
            </div>

            <!-- 教师发布教学计划 -->
            <div class="publish-card">
              <h4 class="publish-title">6. 教师发布教学任务计划</h4>
              <div class="publish-content">
                <div class="publish-step">
                  <span class="step-badge">步骤1</span>
                  <p>登录教师账号，进入"发布课程"页面</p>
                </div>
                <div class="publish-step">
                  <span class="step-badge">步骤2</span>
                  <p>设计课程大纲，制定教学计划和目标</p>
                </div>
                <div class="publish-step">
                  <span class="step-badge">步骤3</span>
                  <p>制作教学材料，录制视频，设计练习题</p>
                </div>
                <div class="publish-step">
                  <span class="step-badge">步骤4</span>
                  <p>设置价格和发布条件，正式发布课程</p>
                </div>
              </div>
              <div class="action-buttons">
                <el-button type="primary" @click="goToDetail('teacher-publish')">
                  查看详细流程
                </el-button>
              </div>
            </div>
          </div>
        </div>

        <!-- 平台保障说明 -->
        <div class="section guarantee-section">
          <h3 class="section-title">
            <span class="icon">🛡️</span>
            平台保障
          </h3>
          
          <div class="guarantee-grid">
            <div class="guarantee-item">
              <div class="guarantee-icon">💰</div>
              <h4>资金安全</h4>
              <p>第三方资金托管，确保交易安全，支持退款保障</p>
            </div>
            <div class="guarantee-item">
              <div class="guarantee-icon">👤</div>
              <h4>身份认证</h4>
              <p>严格的教师资质审核，学生身份验证，确保真实可靠</p>
            </div>
            <div class="guarantee-item">
              <div class="guarantee-icon">📊</div>
              <h4>评价体系</h4>
              <p>完善的评价反馈机制，帮助用户做出明智选择</p>
            </div>
            <div class="guarantee-item">
              <div class="guarantee-icon">📞</div>
              <h4>客服支持</h4>
              <p>7×24小时客服支持，及时解决使用过程中的问题</p>
            </div>
          </div>
        </div>

        <!-- 开始使用按钮 -->
        <div class="cta-section">
          <el-button type="primary" size="large" @click="startUsing">立即开始使用</el-button>
          <el-button size="large" @click="learnMore">了解更多</el-button>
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