<template>
  <WorkLayout>
    <div class="student-publish-detail">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <button class="back-btn" @click="goBack">
          <span class="back-icon">←</span>
          <span>返回使用指南</span>
        </button>
        <h1 class="main-title">学生发布找家教需求详细流程</h1>
        <p class="subtitle">从填写信息到选择教师的完整流程详解</p>
      </div>
    </div>

    <!-- 流程概览 -->
    <div class="process-overview">
      <div class="overview-card">
        <div class="overview-icon">📝</div>
        <h3>发布需求流程概览</h3>
        <div class="overview-steps">
          <div class="overview-step active">
            <span class="step-dot"></span>
            <span>登录账号</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>填写信息</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>设置要求</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>发布需求</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 详细步骤 -->
    <div class="detailed-steps">
      <!-- 步骤1: 登录账号 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">1</div>
          <h2>登录学生账号</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>🔐 账号登录方式</h3>
            <div class="login-methods">
              <div class="login-method">
                <div class="method-icon">📱</div>
                <div class="method-content">
                  <h4>手机号登录</h4>
                  <p>使用手机号+验证码快速登录</p>
                </div>
              </div>
              <div class="login-method">
                <div class="method-icon">📧</div>
                <div class="method-content">
                  <h4>邮箱登录</h4>
                  <p>使用邮箱+密码登录账号</p>
                </div>
              </div>
              <div class="login-method">
                <div class="method-icon">🔑</div>
                <div class="method-content">
                  <h4>密码登录</h4>
                  <p>使用用户名/手机号+密码登录</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📋 账号信息完善</h3>
            <div class="account-setup">
              <div class="setup-item">
                <h4>基本信息</h4>
                <ul>
                  <li>真实姓名和联系方式</li>
                  <li>所在学校和年级</li>
                  <li>学习目标和现状</li>
                  <li>个人照片上传</li>
                </ul>
              </div>
              <div class="setup-item">
                <h4>学习偏好</h4>
                <ul>
                  <li>偏好的教学方式</li>
                  <li>可接受的价格范围</li>
                  <li>上课时间安排</li>
                  <li>特殊学习需求</li>
                </ul>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💡 账号安全建议</h3>
            <div class="security-tips">
              <div class="tip-item">
                <span class="tip-icon">🔒</span>
                <div class="tip-content">
                  <h4>密码设置</h4>
                  <p>设置强密码，包含字母、数字和特殊字符</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">📱</span>
                <div class="tip-content">
                  <h4>手机绑定</h4>
                  <p>绑定手机号，便于找回密码和接收通知</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">📧</span>
                <div class="tip-content">
                  <h4>邮箱验证</h4>
                  <p>验证邮箱地址，确保账号安全</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤2: 填写信息 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">2</div>
          <h2>填写需求信息</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📚 学科信息</h3>
            <div class="subject-info">
              <div class="info-group">
                <h4>主要学科</h4>
                <div class="subject-tags">
                  <span class="subject-tag">数学</span>
                  <span class="subject-tag">英语</span>
                  <span class="subject-tag">物理</span>
                  <span class="subject-tag">化学</span>
                  <span class="subject-tag">语文</span>
                  <span class="subject-tag">历史</span>
                  <span class="subject-tag">地理</span>
                  <span class="subject-tag">生物</span>
                </div>
              </div>
              <div class="info-group">
                <h4>年级信息</h4>
                <div class="grade-tags">
                  <span class="grade-tag">小学</span>
                  <span class="grade-tag">初中</span>
                  <span class="grade-tag">高中</span>
                  <span class="grade-tag">大学</span>
                </div>
              </div>
              <div class="info-group">
                <h4>学习目标</h4>
                <div class="goal-examples">
                  <p>例如：提高数学成绩20分、通过英语四级、掌握物理力学概念等</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>⏰ 时间安排</h3>
            <div class="time-arrangement">
              <div class="time-item">
                <h4>上课频率</h4>
                <div class="frequency-options">
                  <span class="frequency-option">每周1次</span>
                  <span class="frequency-option">每周2次</span>
                  <span class="frequency-option">每周3次</span>
                  <span class="frequency-option">临时补课</span>
                </div>
              </div>
              <div class="time-item">
                <h4>上课时段</h4>
                <div class="time-slots">
                  <span class="time-slot">工作日晚上</span>
                  <span class="time-slot">周末全天</span>
                  <span class="time-slot">寒暑假</span>
                  <span class="time-slot">灵活安排</span>
                </div>
              </div>
              <div class="time-item">
                <h4>课程时长</h4>
                <div class="duration-options">
                  <span class="duration-option">1小时</span>
                  <span class="duration-option">1.5小时</span>
                  <span class="duration-option">2小时</span>
                  <span class="duration-option">按需调整</span>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📍 上课地点</h3>
            <div class="location-options">
              <div class="location-option">
                <div class="option-icon">🏠</div>
                <div class="option-content">
                  <h4>上门教学</h4>
                  <p>教师到学生家中进行教学，适合低年级学生</p>
                  <div class="option-details">
                    <span>地址：学生家庭住址</span>
                    <span>交通：教师自行安排</span>
                  </div>
                </div>
              </div>
              <div class="location-option">
                <div class="option-icon">💻</div>
                <div class="option-content">
                  <h4>线上教学</h4>
                  <p>通过网络平台进行远程教学，灵活便捷</p>
                  <div class="option-details">
                    <span>平台：腾讯会议、钉钉等</span>
                    <span>设备：电脑、平板、手机</span>
                  </div>
                </div>
              </div>
              <div class="location-option">
                <div class="option-icon">🏫</div>
                <div class="option-content">
                  <h4>指定地点</h4>
                  <p>在图书馆、咖啡厅等公共场所进行教学</p>
                  <div class="option-details">
                    <span>地点：双方协商确定</span>
                    <span>环境：安静、适合学习</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤3: 设置要求 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">3</div>
          <h2>设置教师要求</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>👨‍🏫 教师资质要求</h3>
            <div class="teacher-requirements">
              <div class="requirement-group">
                <h4>基本要求</h4>
                <div class="requirement-items">
                  <div class="requirement-item">
                    <span class="req-icon">🎓</span>
                    <div class="req-content">
                      <h5>学历要求</h5>
                      <p>本科及以上学历，相关专业背景</p>
                    </div>
                  </div>
                  <div class="requirement-item">
                    <span class="req-icon">📜</span>
                    <div class="req-content">
                      <h5>教师资格</h5>
                      <p>持有教师资格证，有教学经验</p>
                    </div>
                  </div>
                  <div class="requirement-item">
                    <span class="req-icon">⭐</span>
                    <div class="req-content">
                      <h5>评分要求</h5>
                      <p>平台评分4.5分以上，口碑良好</p>
                    </div>
                  </div>
                </div>
              </div>
              <div class="requirement-group">
                <h4>特殊要求</h4>
                <div class="special-requirements">
                  <div class="special-req">
                    <span class="req-label">性别偏好</span>
                    <div class="req-options">
                      <span class="req-option">不限</span>
                      <span class="req-option">男教师</span>
                      <span class="req-option">女教师</span>
                    </div>
                  </div>
                  <div class="special-req">
                    <span class="req-label">年龄范围</span>
                    <div class="req-options">
                      <span class="req-option">20-30岁</span>
                      <span class="req-option">30-40岁</span>
                      <span class="req-option">40岁以上</span>
                    </div>
                  </div>
                  <div class="special-req">
                    <span class="req-label">教学经验</span>
                    <div class="req-options">
                      <span class="req-option">1-3年</span>
                      <span class="req-option">3-5年</span>
                      <span class="req-option">5年以上</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💰 预算设置</h3>
            <div class="budget-setting">
              <div class="budget-item">
                <h4>课时费用</h4>
                <div class="price-range">
                  <span class="price-label">最低价格</span>
                  <input type="number" class="price-input" placeholder="50" />
                  <span class="price-unit">元/课时</span>
                </div>
                <div class="price-range">
                  <span class="price-label">最高价格</span>
                  <input type="number" class="price-input" placeholder="200" />
                  <span class="price-unit">元/课时</span>
                </div>
              </div>
              <div class="budget-item">
                <h4>优惠方案</h4>
                <div class="discount-options">
                  <label class="discount-option">
                    <input type="checkbox" />
                    <span>长期合作优惠</span>
                  </label>
                  <label class="discount-option">
                    <input type="checkbox" />
                    <span>试听优惠</span>
                  </label>
                  <label class="discount-option">
                    <input type="checkbox" />
                    <span>推荐优惠</span>
                  </label>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📝 补充说明</h3>
            <div class="additional-info">
              <div class="info-field">
                <label>特殊要求说明</label>
                <textarea 
                  placeholder="请详细描述您的特殊要求，如教学方法、性格特点、时间安排等..."
                  rows="4"
                  class="info-textarea"
                ></textarea>
              </div>
              <div class="info-field">
                <label>紧急程度</label>
                <div class="urgency-levels">
                  <label class="urgency-option">
                    <input type="radio" name="urgency" value="normal" />
                    <span>普通</span>
                  </label>
                  <label class="urgency-option">
                    <input type="radio" name="urgency" value="urgent" />
                    <span>紧急</span>
                  </label>
                  <label class="urgency-option">
                    <input type="radio" name="urgency" value="very-urgent" />
                    <span>非常紧急</span>
                  </label>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤4: 发布需求 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">4</div>
          <h2>发布需求</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>✅ 信息确认</h3>
            <div class="info-confirmation">
              <div class="confirmation-item">
                <h4>需求概览</h4>
                <div class="requirement-summary">
                  <div class="summary-row">
                    <span class="summary-label">学科：</span>
                    <span class="summary-value">数学、英语</span>
                  </div>
                  <div class="summary-row">
                    <span class="summary-label">年级：</span>
                    <span class="summary-value">初二</span>
                  </div>
                  <div class="summary-row">
                    <span class="summary-label">时间：</span>
                    <span class="summary-value">每周六下午2-4点</span>
                  </div>
                  <div class="summary-row">
                    <span class="summary-label">地点：</span>
                    <span class="summary-value">上门教学</span>
                  </div>
                  <div class="summary-row">
                    <span class="summary-label">预算：</span>
                    <span class="summary-value">150-200元/课时</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📤 发布设置</h3>
            <div class="publish-settings">
              <div class="setting-item">
                <h4>可见性设置</h4>
                <div class="visibility-options">
                  <label class="visibility-option">
                    <input type="radio" name="visibility" value="public" checked />
                    <span>公开可见</span>
                    <small>所有教师都可以看到并申请</small>
                  </label>
                  <label class="visibility-option">
                    <input type="radio" name="visibility" value="invite" />
                    <span>邀请制</span>
                    <small>只对特定教师可见</small>
                  </label>
                </div>
              </div>
              <div class="setting-item">
                <h4>申请截止时间</h4>
                <div class="deadline-setting">
                  <input type="datetime-local" class="deadline-input" />
                  <small>设置申请截止时间，过期后不再接受新申请</small>
                </div>
              </div>
              <div class="setting-item">
                <h4>自动匹配</h4>
                <div class="auto-match-options">
                  <label class="auto-match-option">
                    <input type="checkbox" checked />
                    <span>启用智能匹配</span>
                    <small>平台自动推荐合适的教师</small>
                  </label>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>🚀 发布后流程</h3>
            <div class="post-publish-flow">
              <div class="flow-step">
                <span class="flow-number">1</span>
                <div class="flow-content">
                  <h4>需求发布</h4>
                  <p>需求成功发布，开始接受教师申请</p>
                </div>
              </div>
              <div class="flow-step">
                <span class="flow-number">2</span>
                <div class="flow-content">
                  <h4>教师申请</h4>
                  <p>教师查看需求并提交申请，包含教学方案和报价</p>
                </div>
              </div>
              <div class="flow-step">
                <span class="flow-number">3</span>
                <div class="flow-content">
                  <h4>筛选教师</h4>
                  <p>查看教师申请，对比教学方案和价格</p>
                </div>
              </div>
              <div class="flow-step">
                <span class="flow-number">4</span>
                <div class="flow-content">
                  <h4>确认合作</h4>
                  <p>选择最合适的教师，确认合作细节</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 平台功能支持 -->
    <div class="platform-features">
      <h2>平台功能支持</h2>
      <div class="features-grid">
        <div class="feature-item">
          <div class="feature-icon">🔍</div>
          <h4>智能匹配</h4>
          <p>根据需求自动推荐合适的教师</p>
        </div>
        <div class="feature-item">
          <div class="feature-icon">📊</div>
          <h4>数据统计</h4>
          <p>查看需求浏览量和申请数量</p>
        </div>
        <div class="feature-item">
          <div class="feature-icon">💬</div>
          <h4>在线沟通</h4>
          <p>与教师在线沟通，了解教学方案</p>
        </div>
        <div class="feature-item">
          <div class="feature-icon">🔄</div>
          <h4>需求管理</h4>
          <p>随时修改和更新需求信息</p>
        </div>
      </div>
    </div>

    <!-- 行动按钮 -->
    <div class="action-section">
      <button class="action-btn primary" @click="publishRequirement">
        <span>立即发布需求</span>
        <span class="btn-icon">🚀</span>
      </button>
      <button class="action-btn secondary" @click="viewRequirements">
        <span>查看我的需求</span>
        <span class="btn-icon">📋</span>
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

// 发布需求
const publishRequirement = () => {
  // 跳转到发布需求页面
  router.push('/student/tasks/create')
}

// 查看我的需求
const viewRequirements = () => {
  // 跳转到我的需求页面
  router.push('/student/tasks/apply')
}
</script>

<style scoped>
.student-publish-detail {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

/* 页面头部 */
.page-header {
  background: linear-gradient(135deg, #4CAF50 0%, #388E3C 100%);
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
  background: linear-gradient(135deg, #4CAF50 0%, #388E3C 100%);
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

/* 登录方式 */
.login-methods {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.login-method {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.method-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.method-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.method-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 账号设置 */
.account-setup {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.setup-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.setup-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.setup-item ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.setup-item li {
  color: #666;
  line-height: 1.6;
  margin-bottom: 8px;
  padding-left: 20px;
  position: relative;
}

.setup-item li::before {
  content: "•";
  color: #4CAF50;
  font-weight: bold;
  position: absolute;
  left: 0;
}

/* 安全建议 */
.security-tips {
  display: grid;
  gap: 20px;
}

.tip-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #e8f5e8;
  border-radius: 12px;
  border-left: 4px solid #4CAF50;
}

.tip-icon {
  font-size: 1.5rem;
  flex-shrink: 0;
}

.tip-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #2E7D32;
}

.tip-content p {
  color: #388E3C;
  line-height: 1.6;
  margin: 0;
}

/* 学科信息 */
.subject-info {
  display: grid;
  gap: 20px;
}

.info-group {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.info-group h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.subject-tags, .grade-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.subject-tag, .grade-tag {
  padding: 6px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  background: white;
  color: #666;
  border: 1px solid #e0e0e0;
  cursor: pointer;
  transition: all 0.3s ease;
}

.subject-tag:hover, .grade-tag:hover {
  background: #4CAF50;
  color: white;
  border-color: #4CAF50;
}

.goal-examples {
  background: white;
  padding: 16px;
  border-radius: 8px;
  border: 1px solid #e0e0e0;
}

.goal-examples p {
  color: #666;
  line-height: 1.6;
  margin: 0;
  font-style: italic;
}

/* 时间安排 */
.time-arrangement {
  display: grid;
  gap: 20px;
}

.time-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.time-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.frequency-options, .time-slots, .duration-options {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.frequency-option, .time-slot, .duration-option {
  padding: 6px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  background: white;
  color: #666;
  border: 1px solid #e0e0e0;
  cursor: pointer;
  transition: all 0.3s ease;
}

.frequency-option:hover, .time-slot:hover, .duration-option:hover {
  background: #4CAF50;
  color: white;
  border-color: #4CAF50;
}

/* 上课地点 */
.location-options {
  display: grid;
  gap: 20px;
}

.location-option {
  display: flex;
  gap: 20px;
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
  border: 2px solid #e0e0e0;
}

.option-icon {
  font-size: 3rem;
  flex-shrink: 0;
}

.option-content h4 {
  font-size: 1.2rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.option-content p {
  color: #666;
  line-height: 1.6;
  margin-bottom: 12px;
}

.option-details {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.option-details span {
  color: #888;
  font-size: 0.9rem;
}

/* 教师要求 */
.teacher-requirements {
  display: grid;
  gap: 20px;
}

.requirement-group {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.requirement-group h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.requirement-items {
  display: grid;
  gap: 16px;
}

.requirement-item {
  display: flex;
  gap: 16px;
  padding: 16px;
  background: white;
  border-radius: 8px;
}

.req-icon {
  font-size: 1.5rem;
  flex-shrink: 0;
}

.req-content h5 {
  font-size: 1rem;
  font-weight: 600;
  margin-bottom: 4px;
  color: #333;
}

.req-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

.special-requirements {
  display: grid;
  gap: 16px;
}

.special-req {
  display: flex;
  align-items: center;
  gap: 16px;
}

.req-label {
  font-weight: 600;
  color: #333;
  min-width: 80px;
}

.req-options {
  display: flex;
  gap: 8px;
}

.req-option {
  padding: 4px 12px;
  border-radius: 16px;
  font-size: 0.9rem;
  background: white;
  color: #666;
  border: 1px solid #e0e0e0;
  cursor: pointer;
  transition: all 0.3s ease;
}

.req-option:hover {
  background: #4CAF50;
  color: white;
  border-color: #4CAF50;
}

/* 预算设置 */
.budget-setting {
  display: grid;
  gap: 20px;
}

.budget-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.budget-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.price-range {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.price-label {
  font-weight: 600;
  color: #333;
  min-width: 80px;
}

.price-input {
  padding: 8px 12px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  width: 100px;
  text-align: center;
}

.price-unit {
  color: #666;
  font-size: 0.9rem;
}

.discount-options {
  display: grid;
  gap: 8px;
}

.discount-option {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}

.discount-option input[type="checkbox"] {
  width: 16px;
  height: 16px;
}

/* 补充说明 */
.additional-info {
  display: grid;
  gap: 20px;
}

.info-field {
  display: grid;
  gap: 8px;
}

.info-field label {
  font-weight: 600;
  color: #333;
}

.info-textarea {
  padding: 12px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  resize: vertical;
  font-family: inherit;
}

.urgency-levels {
  display: flex;
  gap: 16px;
}

.urgency-option {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}

.urgency-option input[type="radio"] {
  width: 16px;
  height: 16px;
}

/* 信息确认 */
.info-confirmation {
  display: grid;
  gap: 20px;
}

.confirmation-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.confirmation-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.requirement-summary {
  background: white;
  padding: 16px;
  border-radius: 8px;
  border: 1px solid #e0e0e0;
}

.summary-row {
  display: flex;
  justify-content: space-between;
  padding: 8px 0;
  border-bottom: 1px solid #f0f0f0;
}

.summary-row:last-child {
  border-bottom: none;
}

.summary-label {
  font-weight: 600;
  color: #333;
}

.summary-value {
  color: #4CAF50;
}

/* 发布设置 */
.publish-settings {
  display: grid;
  gap: 20px;
}

.setting-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.setting-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.visibility-options, .auto-match-options {
  display: grid;
  gap: 12px;
}

.visibility-option, .auto-match-option {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  cursor: pointer;
}

.visibility-option input[type="radio"], .auto-match-option input[type="checkbox"] {
  width: 16px;
  height: 16px;
  margin-top: 2px;
}

.visibility-option span, .auto-match-option span {
  font-weight: 500;
  color: #333;
}

.visibility-option small, .auto-match-option small {
  color: #666;
  font-size: 0.9rem;
  display: block;
  margin-top: 4px;
}

.deadline-setting {
  display: grid;
  gap: 8px;
}

.deadline-input {
  padding: 8px 12px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  width: 200px;
}

.deadline-setting small {
  color: #666;
  font-size: 0.9rem;
}

/* 发布后流程 */
.post-publish-flow {
  display: grid;
  gap: 20px;
}

.flow-step {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.flow-number {
  background: #4CAF50;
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

.flow-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.flow-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 平台功能支持 */
.platform-features {
  background: white;
  border-radius: 16px;
  padding: 30px;
  margin-bottom: 40px;
  box-shadow: 0 4px 20px rgba(0,0,0,0.1);
}

.platform-features h2 {
  text-align: center;
  font-size: 2rem;
  font-weight: 600;
  margin-bottom: 30px;
  color: #333;
}

.features-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 24px;
}

.feature-item {
  text-align: center;
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
}

.feature-icon {
  font-size: 2.5rem;
  margin-bottom: 16px;
}

.feature-item h4 {
  font-size: 1.2rem;
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.feature-item p {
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
  background: linear-gradient(135deg, #4CAF50 0%, #388E3C 100%);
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

/* 响应式设计 */
@media (max-width: 768px) {
  .student-publish-detail {
    padding: 16px;
  }
  
  .main-title {
    font-size: 2rem;
  }
  
  .overview-steps {
    flex-direction: column;
    gap: 16px;
  }
  
  .login-methods, .account-setup, .location-options {
    grid-template-columns: 1fr;
  }
  
  .location-option {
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
