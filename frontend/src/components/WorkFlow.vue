<template>
  <div class="workflow-flag">
    <!-- 页面头部 -->
    <div class="page-header">
      <h1 class="main-title">平台使用指南</h1>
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
      <h2 class="section-title">
        <span class="icon">👨‍🎓</span>
        学生使用指南
      </h2>
      
      <!-- 找家教上课流程 -->
      <div class="process-card">
        <h3 class="process-title">1. 找家教上课</h3>
        <div class="process-steps">
          <div class="step">
            <div class="step-number">1</div>
            <div class="step-content">
              <h4>发布需求</h4>
              <p>在平台发布找家教需求，详细描述学习目标、时间安排等</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">2</div>
            <div class="step-content">
              <h4>筛选教师</h4>
              <p>查看教师资质、评价、价格，选择最适合的教师</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">3</div>
            <div class="step-content">
              <h4>预约试听</h4>
              <p>预约试听课程，体验教学风格，确认是否合适</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">4</div>
            <div class="step-content">
              <h4>正式上课</h4>
              <p>确认合作后，按计划上课，平台全程保障</p>
            </div>
          </div>
        </div>
        <div class="action-buttons">
          <button class="detail-btn" @click="goToDetail('student-tutor')">
            <span>查看详细流程</span>
            <span class="arrow">→</span>
          </button>
        </div>
      </div>

      <!-- 线上教学流程 -->
      <div class="process-card">
        <h3 class="process-title">2. 线上教学学习</h3>
        <div class="process-steps">
          <div class="step">
            <div class="step-number">1</div>
            <div class="step-content">
              <h4>选择课程</h4>
              <p>浏览丰富的线上课程，按学科、难度、价格筛选</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">2</div>
            <div class="step-content">
              <h4>观看视频</h4>
              <p>高清视频教学，支持倍速播放，随时随地学习</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">3</div>
            <div class="step-content">
              <h4>做习题</h4>
              <p>配套练习题，即时反馈，巩固学习效果</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">4</div>
            <div class="step-content">
              <h4>学练结合</h4>
              <p>理论与实践相结合，提升学习效率</p>
            </div>
          </div>
        </div>
        <div class="action-buttons">
          <button class="detail-btn" @click="goToDetail('student-online')">
            <span>查看详细流程</span>
            <span class="arrow">→</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 教师使用流程 -->
    <div class="section teacher-section">
      <h2 class="section-title">
        <span class="icon">👨‍🏫</span>
        教师使用指南
      </h2>
      
      <!-- 找学生上课流程 -->
      <div class="process-card">
        <h3 class="process-title">3. 找到学生并上课</h3>
        <div class="process-steps">
          <div class="step">
            <div class="step-number">1</div>
            <div class="step-content">
              <h4>完善资料</h4>
              <p>上传教师资格证、教学经验、专业背景等资料</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">2</div>
            <div class="step-content">
              <h4>浏览需求</h4>
              <p>查看学生发布的家教需求，找到合适的教学机会</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">3</div>
            <div class="step-content">
              <h4>申请接单</h4>
              <p>向学生发送申请，展示教学方案和优势</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">4</div>
            <div class="step-content">
              <h4>上课挣钱</h4>
              <p>确认合作后开始教学，按时获得酬劳</p>
            </div>
          </div>
        </div>
        <div class="action-buttons">
          <button class="detail-btn" @click="goToDetail('teacher-find-student')">
            <span>查看详细流程</span>
            <span class="arrow">→</span>
          </button>
        </div>
      </div>

      <!-- 发布线上教学流程 -->
      <div class="process-card">
        <h3 class="process-title">4. 发布线上教学</h3>
        <div class="process-steps">
          <div class="step">
            <div class="step-number">1</div>
            <div class="step-content">
              <h4>设计课程</h4>
              <p>根据教学经验，设计系统化的线上课程内容</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">2</div>
            <div class="step-content">
              <h4>录制视频</h4>
              <p>录制高质量教学视频，制作配套练习题</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">3</div>
            <div class="step-content">
              <h4>发布上线</h4>
              <p>设置价格，发布课程，等待学生购买学习</p>
            </div>
          </div>
          <div class="step">
            <div class="step-number">4</div>
            <div class="step-content">
              <h4>获得收益</h4>
              <p>学生购买学习后，获得相应收益分成</p>
            </div>
          </div>
        </div>
        <div class="action-buttons">
          <button class="detail-btn" @click="goToDetail('teacher-online')">
            <span>查看详细流程</span>
            <span class="arrow">→</span>
          </button>
        </div>
      </div>
    </div>

    <!-- 发布功能指南 -->
    <div class="section publish-section">
      <h2 class="section-title">
        <span class="icon">📝</span>
        发布功能指南
      </h2>
      
      <div class="publish-grid">
        <!-- 学生发布需求 -->
        <div class="publish-card">
          <h3 class="publish-title">5. 学生发布找家教需求</h3>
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
            <button class="detail-btn" @click="goToDetail('student-publish')">
              <span>查看详细流程</span>
              <span class="arrow">→</span>
            </button>
          </div>
        </div>

        <!-- 教师发布教学计划 -->
        <div class="publish-card">
          <h3 class="publish-title">6. 教师发布教学任务计划</h3>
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
            <button class="detail-btn" @click="goToDetail('teacher-publish')">
              <span>查看详细流程</span>
              <span class="arrow">→</span>
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 平台保障说明 -->
    <div class="section guarantee-section">
      <h2 class="section-title">
        <span class="icon">🛡️</span>
        平台保障
      </h2>
      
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
      <button class="cta-button primary" @click="startUsing">立即开始使用</button>
      <button class="cta-button secondary" @click="learnMore">了解更多</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

// 定义组件的事件
const emit = defineEmits<{
  startUsing: []
  learnMore: []
}>()

// 页面数据
const pageData = ref({
  title: '平台使用指南',
  features: [
    { icon: '🔍', title: '透明度', desc: '全程透明化操作，价格公开，评价真实' },
    { icon: '🔒', title: '安全性', desc: '多重安全保障，资金托管，身份认证' },
    { icon: '🔄', title: '连贯性', desc: '线上线下无缝衔接，学习进度同步' }
  ]
})

// 跳转到详细页面
const goToDetail = (type: string) => {
  switch (type) {
    case 'student-tutor':
      // 跳转到学生找家教详细页面
      router.push('/work/student-tutor-detail')
      break
    case 'student-online':
      // 跳转到学生线上学习详细页面
      router.push('/work/student-online-detail')
      break
    case 'teacher-find-student':
      // 跳转到教师找学生详细页面
      router.push('/work/teacher-find-student-detail')
      break
    case 'teacher-online':
      // 跳转到教师发布线上教学详细页面
      router.push('/work/teacher-online-detail')
      break
    case 'student-publish':
      // 跳转到学生发布需求详细页面
      router.push('/work/student-publish-detail')
      break
    case 'teacher-publish':
      // 跳转到教师发布教学计划详细页面
      router.push('/work/teacher-online-detail')
      break
    default:
      console.log('未知的页面类型')
  }
}

// 开始使用
const startUsing = () => {
  emit('startUsing')
}

// 了解更多
const learnMore = () => {
  emit('learnMore')
}
</script>

<style scoped>
.workflow-flag {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

/* 页面头部 */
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
}

.feature-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 8px 30px rgba(0,0,0,0.15);
}

.feature-icon {
  font-size: 3rem;
  margin-bottom: 20px;
}

.feature-card h3 {
  font-size: 1.5rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.feature-card p {
  color: #666;
  line-height: 1.6;
  margin: 0;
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

.step-content h4 {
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

.detail-btn {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  padding: 12px 24px;
  border-radius: 25px;
  font-size: 1rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s ease;
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.detail-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(102, 126, 234, 0.4);
}

.detail-btn .arrow {
  font-size: 1.2rem;
  transition: transform 0.3s ease;
}

.detail-btn:hover .arrow {
  transform: translateX(4px);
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
}

.cta-button {
  padding: 16px 32px;
  border: none;
  border-radius: 50px;
  font-size: 1.1rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  margin: 0 12px;
}

.cta-button.primary {
  background: white;
  color: #f5576c;
}

.cta-button.primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(255,255,255,0.3);
}

.cta-button.secondary {
  background: transparent;
  color: white;
  border: 2px solid white;
}

.cta-button.secondary:hover {
  background: white;
  color: #f5576c;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .workflow-flag {
    padding: 16px;
  }
  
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
  
  .cta-button {
    display: block;
    width: 100%;
    margin: 12px 0;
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
</style>
