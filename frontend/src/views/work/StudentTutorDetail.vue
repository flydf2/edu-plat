<template>
  <WorkLayout>
    <div class="student-tutor-detail">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <button class="back-btn" @click="goBack">
          <span class="back-icon">←</span>
          <span>返回使用指南</span>
        </button>
        <h1 class="main-title">学生找家教详细流程</h1>
        <p class="subtitle">从发布需求到正式上课的完整流程详解</p>
      </div>
    </div>

    <!-- 流程概览 -->
    <div class="process-overview">
      <div class="overview-card">
        <div class="overview-icon">🎯</div>
        <h3>流程概览</h3>
        <div class="overview-steps">
          <div class="overview-step active">
            <span class="step-dot"></span>
            <span>发布需求</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>筛选教师</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>预约试听</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>正式上课</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 详细步骤 -->
    <div class="detailed-steps">
      <!-- 步骤1: 发布需求 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">1</div>
          <h2>发布找家教需求</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📝 操作步骤</h3>
            <div class="operation-steps">
              <div class="operation-step">
                <span class="step-badge">步骤1</span>
                <p>登录学生账号，进入"发布需求"页面</p>
              </div>
              <div class="operation-step">
                <span class="step-badge">步骤2</span>
                <p>选择学科和年级，填写学习目标</p>
              </div>
              <div class="operation-step">
                <span class="step-badge">步骤3</span>
                <p>设置上课时间和频率，选择上课地点</p>
              </div>
              <div class="operation-step">
                <span class="step-badge">步骤4</span>
                <p>设置预算范围，填写特殊要求</p>
              </div>
              <div class="operation-step">
                <span class="step-badge">步骤5</span>
                <p>发布需求，等待教师申请</p>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>🔧 平台功能</h3>
            <div class="platform-features">
              <div class="feature-item">
                <div class="feature-icon">📚</div>
                <div class="feature-content">
                  <h4>智能学科分类</h4>
                  <p>支持数学、英语、物理、化学等主要学科，自动匹配相关教师</p>
                </div>
              </div>
              <div class="feature-item">
                <div class="feature-icon">⏰</div>
                <div class="feature-content">
                  <h4>灵活时间设置</h4>
                  <p>支持工作日、周末、寒暑假等不同时间段，满足个性化需求</p>
                </div>
              </div>
              <div class="feature-item">
                <div class="feature-icon">💰</div>
                <div class="feature-content">
                  <h4>预算管理</h4>
                  <p>设置价格范围，平台自动筛选符合预算的教师</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💡 填写建议</h3>
            <div class="tips">
              <div class="tip-item">
                <span class="tip-icon">💡</span>
                <p>详细描述学习目标，如"提高数学成绩20分"、"通过英语四级考试"</p>
              </div>
              <div class="tip-item">
                <span class="tip-icon">💡</span>
                <p>明确上课地点偏好，如"上门教学"、"线上教学"、"指定地点"</p>
              </div>
              <div class="tip-item">
                <span class="tip-icon">💡</span>
                <p>说明特殊要求，如"希望女教师"、"有中考经验"、"耐心细致"</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤2: 筛选教师 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">2</div>
          <h2>筛选合适教师</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>🔍 筛选方式</h3>
            <div class="filter-methods">
              <div class="filter-method">
                <h4>按资质筛选</h4>
                <ul>
                  <li>教师资格证认证</li>
                  <li>学历背景（本科、硕士、博士）</li>
                  <li>教学经验年限</li>
                  <li>专业相关度</li>
                </ul>
              </div>
              <div class="filter-method">
                <h4>按评价筛选</h4>
                <ul>
                  <li>学生评分（1-5星）</li>
                  <li>教学效果评价</li>
                  <li>服务态度评价</li>
                  <li>学生推荐率</li>
                </ul>
              </div>
              <div class="filter-method">
                <h4>按价格筛选</h4>
                <ul>
                  <li>课时费用范围</li>
                  <li>套餐优惠方案</li>
                  <li>试听价格</li>
                  <li>长期合作折扣</li>
                </ul>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📊 教师信息展示</h3>
            <div class="teacher-info-demo">
              <div class="teacher-card">
                <div class="teacher-avatar">👨‍🏫</div>
                <div class="teacher-details">
                  <h4>张老师</h4>
                  <p class="teacher-title">数学教师 | 5年经验</p>
                  <div class="teacher-stats">
                    <span class="rating">⭐ 4.8</span>
                    <span class="students">👥 120名学生</span>
                    <span class="price">💰 150元/课时</span>
                  </div>
                  <p class="teacher-desc">专注初中数学教学，擅长因式分解、函数等难点，学生成绩提升明显</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤3: 预约试听 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">3</div>
          <h2>预约试听课程</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📅 试听流程</h3>
            <div class="trial-process">
              <div class="trial-step">
                <span class="step-badge">1</span>
                <div class="trial-content">
                  <h4>选择试听时间</h4>
                  <p>查看教师可用时间，选择最适合的试听时段</p>
                </div>
              </div>
              <div class="trial-step">
                <span class="step-badge">2</span>
                <div class="trial-content">
                  <h4>确认试听内容</h4>
                  <p>与教师沟通试听内容，如"讲解一元二次方程"</p>
                </div>
              </div>
              <div class="trial-step">
                <span class="step-badge">3</span>
                <div class="trial-content">
                  <h4>支付试听费用</h4>
                  <p>支付试听费用（通常为正常课时的50%）</p>
                </div>
              </div>
              <div class="trial-step">
                <span class="step-badge">4</span>
                <div class="trial-content">
                  <h4>开始试听</h4>
                  <p>按约定时间开始试听，体验教学风格</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>✅ 试听评估要点</h3>
            <div class="evaluation-points">
              <div class="evaluation-item">
                <span class="eval-icon">🎯</span>
                <div class="eval-content">
                  <h4>教学能力</h4>
                  <p>知识点讲解是否清晰，能否抓住重点难点</p>
                </div>
              </div>
              <div class="evaluation-item">
                <span class="eval-icon">💬</span>
                <div class="eval-content">
                  <h4>沟通方式</h4>
                  <p>语言表达是否清晰，是否耐心解答问题</p>
                </div>
              </div>
              <div class="evaluation-item">
                <span class="eval-icon">📚</span>
                <div class="eval-content">
                  <h4>教学方法</h4>
                  <p>是否因材施教，能否激发学习兴趣</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤4: 正式上课 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">4</div>
          <h2>正式上课学习</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📋 上课准备</h3>
            <div class="class-preparation">
              <div class="prep-item">
                <span class="prep-icon">📖</span>
                <div class="prep-content">
                  <h4>教材准备</h4>
                  <p>准备相关教材、练习册、笔记本等学习用品</p>
                </div>
              </div>
              <div class="prep-item">
                <span class="prep-icon">💻</span>
                <div class="prep-content">
                  <h4>设备检查</h4>
                  <p>检查网络、摄像头、麦克风等设备是否正常</p>
                </div>
              </div>
              <div class="prep-item">
                <span class="prep-icon">📝</span>
                <div class="prep-content">
                  <h4>问题整理</h4>
                  <p>整理学习中遇到的问题，准备向教师请教</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>🔄 学习跟踪</h3>
            <div class="learning-tracking">
              <div class="tracking-feature">
                <h4>学习进度记录</h4>
                <p>平台自动记录每次上课内容、学习时长、完成作业情况</p>
              </div>
              <div class="tracking-feature">
                <h4>成绩变化分析</h4>
                <p>定期生成学习报告，分析成绩变化趋势和改进建议</p>
              </div>
              <div class="tracking-feature">
                <h4>教师反馈</h4>
                <p>教师定期提供学习建议，调整教学计划</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 平台保障 -->
    <div class="platform-guarantee">
      <h2>平台保障服务</h2>
      <div class="guarantee-items">
        <div class="guarantee-item">
          <div class="guarantee-icon">🛡️</div>
          <h4>资金安全</h4>
          <p>第三方资金托管，上课完成后才释放资金给教师</p>
        </div>
        <div class="guarantee-item">
          <div class="guarantee-icon">📞</div>
          <h4>客服支持</h4>
          <p>7×24小时客服支持，及时解决上课过程中的问题</p>
        </div>
        <div class="guarantee-item">
          <div class="guarantee-icon">🔄</div>
          <h4>退款保障</h4>
          <p>试听不满意可申请退款，正式上课有质量保障</p>
        </div>
      </div>
    </div>

    <!-- 行动按钮 -->
    <div class="action-section">
      <button class="action-btn primary" @click="startUsing">
        <span>立即发布需求</span>
        <span class="btn-icon">🚀</span>
      </button>
      <button class="action-btn secondary" @click="viewTeachers">
        <span>浏览优秀教师</span>
        <span class="btn-icon">👨‍🏫</span>
      </button>
    </div>
    </div>
  </WorkLayout>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import WorkLayout from '@/components/WorkLayout.vue'

const router = useRouter()

// 返回上一页
const goBack = () => {
  router.go(-1)
}

// 立即发布需求
const startUsing = () => {
  // 跳转到发布需求页面
  router.push('/student/tasks/create')
}

// 浏览优秀教师
const viewTeachers = () => {
  // 跳转到教师列表页面
  router.push('/teachers')
}
</script>

<style scoped>
.student-tutor-detail {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

/* 页面头部 */
.page-header {
  background: linear-gradient(135deg, #4CAF50 0%, #45a049 100%);
  color: white;
  border-radius: 16px;
  padding: 40px;
  margin-bottom: 30px;
  position: relative;
}

.header-content {
  text-align: center;
}

.back-btn {
  position: absolute;
  top: 20px;
  left: 20px;
  background: rgba(255, 255, 255, 0.2);
  border: none;
  color: white;
  padding: 10px 16px;
  border-radius: 20px;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
  transition: all 0.3s ease;
}

.back-btn:hover {
  background: rgba(255, 255, 255, 0.3);
}

.back-icon {
  font-size: 1.2rem;
}

.main-title {
  font-size: 2.5rem;
  font-weight: 700;
  margin: 20px 0 16px 0;
  text-shadow: 0 2px 4px rgba(0,0,0,0.3);
}

.subtitle {
  font-size: 1.2rem;
  opacity: 0.9;
  margin: 0;
}

/* 流程概览 */
.process-overview {
  margin-bottom: 40px;
}

.overview-card {
  background: white;
  border-radius: 16px;
  padding: 30px;
  box-shadow: 0 4px 20px rgba(0,0,0,0.1);
  text-align: center;
}

.overview-icon {
  font-size: 3rem;
  margin-bottom: 20px;
}

.overview-card h3 {
  font-size: 1.5rem;
  font-weight: 600;
  margin-bottom: 24px;
  color: #333;
}

.overview-steps {
  display: flex;
  justify-content: center;
  gap: 20px;
  flex-wrap: wrap;
}

.overview-step {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: #666;
}

.overview-step.active {
  color: #4CAF50;
}

.step-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #e0e0e0;
}

.overview-step.active .step-dot {
  background: #4CAF50;
}

/* 详细步骤 */
.detailed-steps {
  margin-bottom: 40px;
}

.step-detail {
  background: white;
  border-radius: 16px;
  padding: 30px;
  margin-bottom: 24px;
  box-shadow: 0 4px 20px rgba(0,0,0,0.1);
}

.step-header {
  display: flex;
  align-items: center;
  gap: 20px;
  margin-bottom: 24px;
  padding-bottom: 16px;
  border-bottom: 2px solid #e0e0e0;
}

.step-number {
  background: linear-gradient(135deg, #4CAF50 0%, #45a049 100%);
  color: white;
  width: 50px;
  height: 50px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.5rem;
  font-weight: 600;
}

.step-header h2 {
  font-size: 1.8rem;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.step-content {
  display: grid;
  gap: 30px;
}

.content-section h3 {
  font-size: 1.3rem;
  font-weight: 600;
  margin-bottom: 20px;
  color: #333;
  display: flex;
  align-items: center;
  gap: 8px;
}

/* 操作步骤 */
.operation-steps {
  display: grid;
  gap: 16px;
}

.operation-step {
  display: flex;
  align-items: center;
  gap: 16px;
}

.step-badge {
  background: #4CAF50;
  color: white;
  padding: 6px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  font-weight: 500;
  flex-shrink: 0;
}

.operation-step p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 平台功能 */
.platform-features {
  display: grid;
  gap: 20px;
}

.feature-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.feature-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.feature-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.feature-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 筛选方式 */
.filter-methods {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.filter-method {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.filter-method h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.filter-method ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.filter-method li {
  color: #666;
  line-height: 1.6;
  margin-bottom: 8px;
  padding-left: 20px;
  position: relative;
}

.filter-method li::before {
  content: "•";
  color: #4CAF50;
  font-weight: bold;
  position: absolute;
  left: 0;
}

/* 教师信息演示 */
.teacher-info-demo {
  margin-top: 20px;
}

.teacher-card {
  display: flex;
  gap: 20px;
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
  border: 2px solid #e0e0e0;
}

.teacher-avatar {
  font-size: 3rem;
  flex-shrink: 0;
}

.teacher-details h4 {
  font-size: 1.3rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.teacher-title {
  color: #666;
  margin-bottom: 12px;
}

.teacher-stats {
  display: flex;
  gap: 16px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.teacher-stats span {
  background: white;
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 0.9rem;
  color: #666;
}

.teacher-desc {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 试听流程 */
.trial-process {
  display: grid;
  gap: 20px;
}

.trial-step {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.trial-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.trial-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 评估要点 */
.evaluation-points {
  display: grid;
  gap: 20px;
}

.evaluation-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.eval-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.eval-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.eval-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 上课准备 */
.class-preparation {
  display: grid;
  gap: 20px;
}

.prep-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.prep-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.prep-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.prep-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 学习跟踪 */
.learning-tracking {
  display: grid;
  gap: 20px;
}

.tracking-feature {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.tracking-feature h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.tracking-feature p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 平台保障 */
.platform-guarantee {
  background: white;
  border-radius: 16px;
  padding: 30px;
  margin-bottom: 40px;
  box-shadow: 0 4px 20px rgba(0,0,0,0.1);
}

.platform-guarantee h2 {
  text-align: center;
  font-size: 2rem;
  font-weight: 600;
  margin-bottom: 30px;
  color: #333;
}

.guarantee-items {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 24px;
}

.guarantee-item {
  text-align: center;
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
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

/* 行动按钮 */
.action-section {
  text-align: center;
  margin-bottom: 40px;
}

.action-btn {
  padding: 16px 32px;
  border: none;
  border-radius: 50px;
  font-size: 1.1rem;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  margin: 0 12px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.action-btn.primary {
  background: linear-gradient(135deg, #4CAF50 0%, #45a049 100%);
  color: white;
}

.action-btn.primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(76, 175, 80, 0.4);
}

.action-btn.secondary {
  background: transparent;
  color: #4CAF50;
  border: 2px solid #4CAF50;
}

.action-btn.secondary:hover {
  background: #4CAF50;
  color: white;
}

.btn-icon {
  font-size: 1.2rem;
}

/* 提示和建议 */
.tips {
  display: grid;
  gap: 16px;
}

.tip-item {
  display: flex;
  gap: 12px;
  padding: 16px;
  background: #fff3cd;
  border-radius: 8px;
  border-left: 4px solid #ffc107;
}

.tip-icon {
  font-size: 1.2rem;
  flex-shrink: 0;
}

.tip-item p {
  color: #856404;
  line-height: 1.6;
  margin: 0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .student-tutor-detail {
    padding: 16px;
  }
  
  .main-title {
    font-size: 2rem;
  }
  
  .overview-steps {
    flex-direction: column;
    gap: 16px;
  }
  
  .filter-methods {
    grid-template-columns: 1fr;
  }
  
  .teacher-card {
    flex-direction: column;
    text-align: center;
  }
  
  .action-btn {
    display: block;
    width: 100%;
    margin: 12px 0;
  }
}
</style>
