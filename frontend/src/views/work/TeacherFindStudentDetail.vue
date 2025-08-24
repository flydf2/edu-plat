<template>
  <WorkLayout>
    <div class="teacher-find-student-detail">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <button class="back-btn" @click="goBack">
          <span class="back-icon">←</span>
          <span>返回使用指南</span>
        </button>
        <h1 class="main-title">教师找学生详细流程</h1>
        <p class="subtitle">从完善资料到上课挣钱的完整流程详解</p>
      </div>
    </div>

    <!-- 流程概览 -->
    <div class="process-overview">
      <div class="overview-card">
        <div class="overview-icon">👨‍🏫</div>
        <h3>找学生流程概览</h3>
        <div class="overview-steps">
          <div class="overview-step active">
            <span class="step-dot"></span>
            <span>完善资料</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>浏览需求</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>申请接单</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>上课挣钱</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 详细步骤 -->
    <div class="detailed-steps">
      <!-- 步骤1: 完善资料 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">1</div>
          <h2>完善教师资料</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📋 基本信息填写</h3>
            <div class="info-fields">
              <div class="info-field">
                <h4>个人资料</h4>
                <ul>
                  <li>真实姓名和联系方式</li>
                  <li>身份证号码验证</li>
                  <li>个人照片上传</li>
                  <li>居住地址确认</li>
                </ul>
              </div>
              <div class="info-field">
                <h4>教育背景</h4>
                <ul>
                  <li>最高学历证明</li>
                  <li>毕业院校信息</li>
                  <li>专业领域说明</li>
                  <li>在校成绩证明</li>
                </ul>
              </div>
              <div class="info-field">
                <h4>教学经验</h4>
                <ul>
                  <li>教学年限统计</li>
                  <li>学生数量统计</li>
                  <li>教学成果展示</li>
                  <li>获奖证书上传</li>
                </ul>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>🎓 教师资格认证</h3>
            <div class="certification-process">
              <div class="cert-step">
                <span class="cert-number">1</span>
                <div class="cert-content">
                  <h4>上传证件</h4>
                  <p>上传教师资格证、学历证书、身份证等证件照片</p>
                </div>
              </div>
              <div class="cert-step">
                <span class="cert-number">2</span>
                <div class="cert-content">
                  <h4>平台审核</h4>
                  <p>平台工作人员在3-5个工作日内完成审核</p>
                </div>
              </div>
              <div class="cert-step">
                <span class="cert-number">3</span>
                <div class="cert-content">
                  <h4>认证通过</h4>
                  <p>审核通过后获得认证标识，提升学生信任度</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💡 资料完善建议</h3>
            <div class="profile-tips">
              <div class="tip-item">
                <span class="tip-icon">📸</span>
                <div class="tip-content">
                  <h4>照片要求</h4>
                  <p>上传清晰、专业的个人照片，体现教师形象</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">📝</span>
                <div class="tip-content">
                  <h4>描述详细</h4>
                  <p>详细描述教学特长、教学方法和成功案例</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">⭐</span>
                <div class="tip-content">
                  <h4>突出优势</h4>
                  <p>重点突出自己的教学优势和特色</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤2: 浏览需求 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">2</div>
          <h2>浏览学生需求</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>🔍 需求筛选功能</h3>
            <div class="filter-options">
              <div class="filter-option">
                <h4>按学科筛选</h4>
                <div class="subject-tags">
                  <span class="subject-tag">数学</span>
                  <span class="subject-tag">英语</span>
                  <span class="subject-tag">物理</span>
                  <span class="subject-tag">化学</span>
                  <span class="subject-tag">语文</span>
                  <span class="subject-tag">历史</span>
                </div>
              </div>
              <div class="filter-option">
                <h4>按年级筛选</h4>
                <div class="grade-tags">
                  <span class="grade-tag">小学</span>
                  <span class="grade-tag">初中</span>
                  <span class="grade-tag">高中</span>
                  <span class="grade-tag">大学</span>
                </div>
              </div>
              <div class="filter-option">
                <h4>按地区筛选</h4>
                <div class="location-tags">
                  <span class="location-tag">同城</span>
                  <span class="location-tag">线上</span>
                  <span class="location-tag">上门</span>
                </div>
              </div>
              <div class="filter-option">
                <h4>按价格筛选</h4>
                <div class="price-tags">
                  <span class="price-tag">50-100元</span>
                  <span class="price-tag">100-150元</span>
                  <span class="price-tag">150-200元</span>
                  <span class="price-tag">200元以上</span>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📊 需求信息展示</h3>
            <div class="requirement-demo">
              <div class="requirement-card">
                <div class="req-header">
                  <h4>初中数学家教需求</h4>
                  <span class="req-status urgent">紧急</span>
                </div>
                <div class="req-details">
                  <p class="req-subject">学科：数学 | 年级：初二</p>
                  <p class="req-goal">学习目标：提高数学成绩，重点突破函数和几何证明</p>
                  <p class="req-time">上课时间：每周六下午2-4点</p>
                  <p class="req-location">上课地点：学生家中（朝阳区）</p>
                  <p class="req-budget">预算：150-200元/课时</p>
                  <p class="req-requirements">特殊要求：希望有中考经验的男教师，耐心细致</p>
                </div>
                <div class="req-footer">
                  <span class="req-date">发布时间：2024-12-30</span>
                  <span class="req-applicants">已有3人申请</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤3: 申请接单 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">3</div>
          <h2>申请接单</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📝 申请材料准备</h3>
            <div class="application-materials">
              <div class="material-item">
                <span class="material-icon">📋</span>
                <div class="material-content">
                  <h4>教学方案</h4>
                  <p>针对学生具体情况制定个性化教学计划</p>
                </div>
              </div>
              <div class="material-item">
                <span class="material-icon">💬</span>
                <div class="material-content">
                  <h4>自我介绍</h4>
                  <p>突出教学经验和成功案例，展示教学能力</p>
                </div>
              </div>
              <div class="material-item">
                <span class="material-icon">💰</span>
                <div class="material-content">
                  <h4>价格报价</h4>
                  <p>根据教学难度和学生预算合理报价</p>
                </div>
              </div>
              <div class="material-item">
                <span class="material-icon">⏰</span>
                <div class="material-content">
                  <h4>时间安排</h4>
                  <p>确认可用的上课时间，与学生时间匹配</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>✅ 申请流程</h3>
            <div class="application-process">
              <div class="app-step">
                <span class="app-number">1</span>
                <div class="app-content">
                  <h4>查看需求详情</h4>
                  <p>仔细阅读学生需求，确认是否适合自己</p>
                </div>
              </div>
              <div class="app-step">
                <span class="app-number">2</span>
                <div class="app-content">
                  <h4>准备申请材料</h4>
                  <p>制定教学方案，准备自我介绍和报价</p>
                </div>
              </div>
              <div class="app-step">
                <span class="app-number">3</span>
                <div class="app-content">
                  <h4>提交申请</h4>
                  <p>填写申请表单，上传相关材料</p>
                </div>
              </div>
              <div class="app-step">
                <span class="app-number">4</span>
                <div class="app-content">
                  <h4>等待回复</h4>
                  <p>等待学生查看申请并做出选择</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💡 申请技巧</h3>
            <div class="application-tips">
              <div class="tip-item">
                <span class="tip-icon">🎯</span>
                <div class="tip-content">
                  <h4>针对性方案</h4>
                  <p>根据学生具体需求制定个性化教学方案</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">📊</span>
                <div class="tip-content">
                  <h4>数据说话</h4>
                  <p>用具体数据展示教学成果，如"帮助20名学生提高成绩30分"</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">🤝</span>
                <div class="tip-content">
                  <h4>沟通技巧</h4>
                  <p>主动与学生沟通，了解具体需求，建立信任关系</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤4: 上课挣钱 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">4</div>
          <h2>上课挣钱</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📚 教学准备</h3>
            <div class="teaching-preparation">
              <div class="prep-item">
                <span class="prep-icon">📖</span>
                <div class="prep-content">
                  <h4>教材准备</h4>
                  <p>准备相关教材、练习册、教学工具等</p>
                </div>
              </div>
              <div class="prep-item">
                <span class="prep-icon">💻</span>
                <div class="prep-content">
                  <h4>设备检查</h4>
                  <p>检查教学设备，确保线上教学顺利进行</p>
                </div>
              </div>
              <div class="prep-item">
                <span class="prep-icon">📝</span>
                <div class="prep-content">
                  <h4>教案设计</h4>
                  <p>根据学生情况设计详细的教学计划</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💰 收益管理</h3>
            <div class="earnings-management">
              <div class="earning-feature">
                <h4>课时费用</h4>
                <p>根据教学时长和难度设置合理的课时费用</p>
              </div>
              <div class="earning-feature">
                <h4>套餐优惠</h4>
                <p>提供长期合作套餐，享受优惠价格</p>
              </div>
              <div class="earning-feature">
                <h4>额外服务</h4>
                <p>提供作业批改、答疑解惑等增值服务</p>
              </div>
              <div class="earning-feature">
                <h4>收益提现</h4>
                <p>定期提现收益，支持多种提现方式</p>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📈 收入提升策略</h3>
            <div class="income-strategies">
              <div class="strategy-item">
                <span class="strategy-icon">🎯</span>
                <div class="strategy-content">
                  <h4>提高教学质量</h4>
                  <p>通过优质教学获得学生好评，提升口碑</p>
                </div>
              </div>
              <div class="strategy-item">
                <span class="strategy-icon">📚</span>
                <div class="strategy-content">
                  <h4>拓展教学领域</h4>
                  <p>学习新学科，扩大教学范围</p>
                </div>
              </div>
              <div class="strategy-item">
                <span class="strategy-icon">🌟</span>
                <div class="strategy-content">
                  <h4>建立品牌形象</h4>
                  <p>打造个人教学品牌，提高知名度</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 平台支持 -->
    <div class="platform-support">
      <h2>平台支持服务</h2>
      <div class="support-items">
        <div class="support-item">
          <div class="support-icon">🛡️</div>
          <h4>安全保障</h4>
          <p>第三方资金托管，确保交易安全</p>
        </div>
        <div class="support-item">
          <div class="support-icon">📊</div>
          <h4>数据分析</h4>
          <p>提供教学数据分析和改进建议</p>
        </div>
        <div class="support-item">
          <div class="support-icon">🎓</div>
          <h4>培训支持</h4>
          <p>定期举办教师培训，提升教学技能</p>
        </div>
        <div class="support-item">
          <div class="support-icon">📞</div>
          <h4>客服支持</h4>
          <p>7×24小时客服支持，解决各类问题</p>
        </div>
      </div>
    </div>

    <!-- 行动按钮 -->
    <div class="action-section">
      <button class="action-btn primary" @click="completeProfile">
        <span>完善资料</span>
        <span class="btn-icon">📝</span>
      </button>
      <button class="action-btn secondary" @click="browseRequirements">
        <span>浏览需求</span>
        <span class="btn-icon">🔍</span>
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

// 完善资料
const completeProfile = () => {
  // 跳转到教师资料完善页面
  router.push('/teacher/profile-setup')
}

// 浏览需求
const browseRequirements = () => {
  // 跳转到需求浏览页面
  router.push('/student/tasks/apply')
}
</script>

<style scoped>
.teacher-find-student-detail {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

/* 页面头部 */
.page-header {
  background: linear-gradient(135deg, #FF9800 0%, #F57C00 100%);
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
  color: #FF9800;
}

.step-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #e0e0e0;
}

.overview-step.active .step-dot {
  background: #FF9800;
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
  background: linear-gradient(135deg, #FF9800 0%, #F57C00 100%);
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

/* 信息字段 */
.info-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.info-field {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.info-field h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.info-field ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.info-field li {
  color: #666;
  line-height: 1.6;
  margin-bottom: 8px;
  padding-left: 20px;
  position: relative;
}

.info-field li::before {
  content: "•";
  color: #FF9800;
  font-weight: bold;
  position: absolute;
  left: 0;
}

/* 认证流程 */
.certification-process {
  display: grid;
  gap: 20px;
}

.cert-step {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.cert-number {
  background: #FF9800;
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

.cert-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.cert-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 资料完善建议 */
.profile-tips {
  display: grid;
  gap: 20px;
}

.tip-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #fff3e0;
  border-radius: 12px;
  border-left: 4px solid #FF9800;
}

.tip-icon {
  font-size: 1.5rem;
  flex-shrink: 0;
}

.tip-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #E65100;
}

.tip-content p {
  color: #F57C00;
  line-height: 1.6;
  margin: 0;
}

/* 筛选选项 */
.filter-options {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.filter-option {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.filter-option h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.subject-tags, .grade-tags, .location-tags, .price-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.subject-tag, .grade-tag, .location-tag, .price-tag {
  padding: 6px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  background: white;
  color: #666;
  border: 1px solid #e0e0e0;
  cursor: pointer;
  transition: all 0.3s ease;
}

.subject-tag:hover, .grade-tag:hover, .location-tag:hover, .price-tag:hover {
  background: #FF9800;
  color: white;
  border-color: #FF9800;
}

/* 需求演示 */
.requirement-demo {
  margin-top: 20px;
}

.requirement-card {
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
  border: 2px solid #e0e0e0;
}

.req-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.req-header h4 {
  font-size: 1.3rem;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.req-status.urgent {
  background: #F44336;
  color: white;
  padding: 4px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  font-weight: 500;
}

.req-details p {
  color: #666;
  line-height: 1.6;
  margin-bottom: 8px;
}

.req-footer {
  display: flex;
  justify-content: space-between;
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid #e0e0e0;
}

.req-date, .req-applicants {
  color: #999;
  font-size: 0.9rem;
}

/* 申请材料 */
.application-materials {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.material-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.material-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.material-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.material-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 申请流程 */
.application-process {
  display: grid;
  gap: 20px;
}

.app-step {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.app-number {
  background: #FF9800;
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

.app-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.app-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 申请技巧 */
.application-tips {
  display: grid;
  gap: 20px;
}

/* 教学准备 */
.teaching-preparation {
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

/* 收益管理 */
.earnings-management {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.earning-feature {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.earning-feature h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.earning-feature p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 收入提升策略 */
.income-strategies {
  display: grid;
  gap: 20px;
}

.strategy-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.strategy-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.strategy-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.strategy-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 平台支持 */
.platform-support {
  background: white;
  border-radius: 16px;
  padding: 30px;
  margin-bottom: 40px;
  box-shadow: 0 4px 20px rgba(0,0,0,0.1);
}

.platform-support h2 {
  text-align: center;
  font-size: 2rem;
  font-weight: 600;
  margin-bottom: 30px;
  color: #333;
}

.support-items {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 24px;
}

.support-item {
  text-align: center;
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
}

.support-icon {
  font-size: 2.5rem;
  margin-bottom: 16px;
}

.support-item h4 {
  font-size: 1.2rem;
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.support-item p {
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
  background: linear-gradient(135deg, #FF9800 0%, #F57C00 100%);
  color: white;
}

.action-btn.primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(255, 152, 0, 0.4);
}

.action-btn.secondary {
  background: transparent;
  color: #FF9800;
  border: 2px solid #FF9800;
}

.action-btn.secondary:hover {
  background: #FF9800;
  color: white;
}

.btn-icon {
  font-size: 1.2rem;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .teacher-find-student-detail {
    padding: 16px;
  }
  
  .main-title {
    font-size: 2rem;
  }
  
  .overview-steps {
    flex-direction: column;
    gap: 16px;
  }
  
  .info-fields, .filter-options, .application-materials, .earnings-management {
    grid-template-columns: 1fr;
  }
  
  .action-btn {
    display: block;
    width: 100%;
    margin: 12px 0;
  }
}
</style>
