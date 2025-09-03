<template>
  <WorkLayout>
    <div class="teacher-publish-detail">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <button class="back-btn" @click="goBack">
          <span class="back-icon">←</span>
          <span>返回使用指南</span>
        </button>
        <h1 class="main-title">教师发布教学任务计划详细流程</h1>
        <p class="subtitle">从设计课程到发布上线的完整流程详解</p>
      </div>
    </div>

    <!-- 流程概览 -->
    <div class="process-overview">
      <div class="overview-card">
        <div class="overview-icon">📋</div>
        <h3>发布教学计划流程概览</h3>
        <div class="overview-steps">
          <div class="overview-step active">
            <span class="step-dot"></span>
            <span>登录账号</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>设计课程</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>制作材料</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>发布上线</span>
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
          <h2>登录教师账号</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>🔐 账号登录验证</h3>
            <div class="login-verification">
              <div class="verification-item">
                <div class="verification-icon">✅</div>
                <div class="verification-content">
                  <h4>身份验证</h4>
                  <p>确保已通过平台身份认证，获得教师资质</p>
                </div>
              </div>
              <div class="verification-item">
                <div class="verification-icon">📱</div>
                <div class="verification-content">
                  <h4>账号状态</h4>
                  <p>确认账号状态正常，无违规记录</p>
                </div>
              </div>
              <div class="verification-item">
                <div class="verification-icon">🔒</div>
                <div class="verification-content">
                  <h4>安全设置</h4>
                  <p>完成手机绑定、邮箱验证等安全设置</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📋 教师资料完善</h3>
            <div class="teacher-profile">
              <div class="profile-section">
                <h4>基本信息</h4>
                <ul>
                  <li>真实姓名和联系方式</li>
                  <li>教师资格证信息</li>
                  <li>教育背景和学历</li>
                  <li>教学经验和专长</li>
                </ul>
              </div>
              <div class="profile-section">
                <h4>教学特色</h4>
                <ul>
                  <li>教学方法论</li>
                  <li>成功案例展示</li>
                  <li>学生评价反馈</li>
                  <li>获奖证书荣誉</li>
                </ul>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💡 账号优化建议</h3>
            <div class="profile-tips">
              <div class="tip-item">
                <span class="tip-icon">⭐</span>
                <div class="tip-content">
                  <h4>完善资料</h4>
                  <p>详细填写教学经验、成功案例，提升学生信任度</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">📸</span>
                <div class="tip-content">
                  <h4>上传照片</h4>
                  <p>上传专业、清晰的个人照片，体现教师形象</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">📝</span>
                <div class="tip-content">
                  <h4>详细描述</h4>
                  <p>用具体数据描述教学成果，如"帮助50名学生提高成绩"</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤2: 设计课程 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">2</div>
          <h2>设计教学课程</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>🎯 课程定位分析</h3>
            <div class="course-positioning">
              <div class="positioning-item">
                <h4>目标学生群体</h4>
                <div class="target-students">
                  <span class="student-tag">小学</span>
                  <span class="student-tag">初中</span>
                  <span class="student-tag">高中</span>
                  <span class="student-tag">大学</span>
                  <span class="student-tag">成人</span>
                </div>
              </div>
              <div class="positioning-item">
                <h4>学科领域</h4>
                <div class="subject-areas">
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
              <div class="positioning-item">
                <h4>难度等级</h4>
                <div class="difficulty-levels">
                  <span class="difficulty-tag beginner">基础</span>
                  <span class="difficulty-tag intermediate">进阶</span>
                  <span class="difficulty-tag advanced">高级</span>
                  <span class="difficulty-tag expert">专家</span>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📚 课程内容设计</h3>
            <div class="course-design">
              <div class="design-item">
                <h4>课程大纲</h4>
                <div class="outline-structure">
                  <div class="outline-level">
                    <span class="level-number">第1章</span>
                    <div class="level-content">
                      <h5>基础概念</h5>
                      <p>课时：2节 | 重点：核心概念理解</p>
                    </div>
                  </div>
                  <div class="outline-level">
                    <span class="level-number">第2章</span>
                    <div class="level-content">
                      <h5>方法技巧</h5>
                      <p>课时：3节 | 重点：解题方法掌握</p>
                    </div>
                  </div>
                  <div class="outline-level">
                    <span class="level-number">第3章</span>
                    <div class="level-content">
                      <h5>综合应用</h5>
                      <p>课时：4节 | 重点：知识综合运用</p>
                    </div>
                  </div>
                </div>
              </div>
              <div class="design-item">
                <h4>教学目标</h4>
                <div class="learning-objectives">
                  <div class="objective-item">
                    <span class="objective-icon">🎯</span>
                    <div class="objective-content">
                      <h5>知识目标</h5>
                      <p>掌握核心知识点，理解基本概念</p>
                    </div>
                  </div>
                  <div class="objective-item">
                    <span class="objective-icon">🧠</span>
                    <div class="objective-content">
                      <h5>能力目标</h5>
                      <p>培养解题思维，提升分析能力</p>
                    </div>
                  </div>
                  <div class="objective-item">
                    <span class="objective-icon">💡</span>
                    <div class="objective-content">
                      <h5>应用目标</h5>
                      <p>能够灵活运用知识解决实际问题</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💡 课程设计建议</h3>
            <div class="design-tips">
              <div class="tip-item">
                <span class="tip-icon">📈</span>
                <div class="tip-content">
                  <h4>循序渐进</h4>
                  <p>知识点由浅入深，符合学习规律</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">🔄</span>
                <div class="tip-content">
                  <h4>循环复习</h4>
                  <p>重要知识点多次出现，帮助学生巩固</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">🎭</span>
                <div class="tip-content">
                  <h4>生动有趣</h4>
                  <p>增加互动环节，提高学习兴趣</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤3: 制作材料 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">3</div>
          <h2>制作教学材料</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📖 教材准备</h3>
            <div class="teaching-materials">
              <div class="material-item">
                <div class="material-icon">📚</div>
                <div class="material-content">
                  <h4>教材选择</h4>
                  <p>选择权威、适合的教材作为主要参考资料</p>
                  <div class="material-details">
                    <span>推荐：人教版、北师大版等权威教材</span>
                    <span>注意：确保教材版本与目标学生匹配</span>
                  </div>
                </div>
              </div>
              <div class="material-item">
                <div class="material-icon">📝</div>
                <div class="material-content">
                  <h4>教案编写</h4>
                  <p>编写详细的教学计划，包含教学目标、重难点</p>
                  <div class="material-details">
                    <span>格式：教学目标、教学过程、课后作业</span>
                    <span>重点：突出重难点，设计互动环节</span>
                  </div>
                </div>
              </div>
              <div class="material-item">
                <div class="material-icon">✏️</div>
                <div class="material-content">
                  <h4>练习题设计</h4>
                  <p>设计配套练习题，巩固学习效果</p>
                  <div class="material-details">
                    <span>类型：基础题、提高题、综合题</span>
                    <span>数量：每节2-3道，难度递进</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>🎬 视频制作</h3>
            <div class="video-production">
              <div class="production-step">
                <span class="step-number">1</span>
                <div class="step-content">
                  <h4>录制准备</h4>
                  <p>准备录制设备，检查音视频质量</p>
                </div>
              </div>
              <div class="production-step">
                <span class="step-number">2</span>
                <div class="step-content">
                  <h4>内容录制</h4>
                  <p>按照教案进行录制，注意语速和表达</p>
                </div>
              </div>
              <div class="production-step">
                <span class="step-number">3</span>
                <div class="step-content">
                  <h4>后期编辑</h4>
                  <p>剪辑视频，添加字幕和特效</p>
                </div>
              </div>
              <div class="production-step">
                <span class="step-number">4</span>
                <div class="step-content">
                  <h4>质量检查</h4>
                  <p>检查视频质量，确保内容准确</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>🛠️ 制作工具推荐</h3>
            <div class="production-tools">
              <div class="tool-category">
                <h4>录制软件</h4>
                <div class="tool-list">
                  <span class="tool-item">OBS Studio</span>
                  <span class="tool-item">Camtasia</span>
                  <span class="tool-item">Bandicam</span>
                  <span class="tool-item">Loom</span>
                </div>
              </div>
              <div class="tool-category">
                <h4>编辑软件</h4>
                <div class="tool-list">
                  <span class="tool-item">Adobe Premiere</span>
                  <span class="tool-item">DaVinci Resolve</span>
                  <span class="tool-item">剪映</span>
                  <span class="tool-item">快剪辑</span>
                </div>
              </div>
              <div class="tool-category">
                <h4>设计软件</h4>
                <div class="tool-list">
                  <span class="tool-item">PowerPoint</span>
                  <span class="tool-item">Canva</span>
                  <span class="tool-item">Photoshop</span>
                  <span class="tool-item">Figma</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤4: 发布上线 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">4</div>
          <h2>发布课程上线</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📤 发布流程</h3>
            <div class="publish-process">
              <div class="process-step">
                <span class="process-number">1</span>
                <div class="process-content">
                  <h4>上传材料</h4>
                  <p>上传视频、教案、练习题等教学材料</p>
                </div>
              </div>
              <div class="process-step">
                <span class="process-number">2</span>
                <div class="process-content">
                  <h4>填写信息</h4>
                  <p>填写课程标题、简介、标签、价格等信息</p>
                </div>
              </div>
              <div class="process-step">
                <span class="process-number">3</span>
                <div class="process-content">
                  <h4>设置权限</h4>
                  <p>设置课程访问权限、学习进度要求等</p>
                </div>
              </div>
              <div class="process-step">
                <span class="process-number">4</span>
                <div class="process-content">
                  <h4>审核发布</h4>
                  <p>平台审核通过后正式上线</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💰 定价策略</h3>
            <div class="pricing-strategy">
              <div class="strategy-item">
                <h4>成本分析</h4>
                <div class="cost-analysis">
                  <div class="cost-item">
                    <span class="cost-label">时间成本</span>
                    <span class="cost-value">设计：10小时</span>
                  </div>
                  <div class="cost-item">
                    <span class="cost-label">制作成本</span>
                    <span class="cost-value">录制：8小时</span>
                  </div>
                  <div class="cost-item">
                    <span class="cost-label">编辑成本</span>
                    <span class="cost-value">后期：6小时</span>
                  </div>
                </div>
              </div>
              <div class="strategy-item">
                <h4>市场定价</h4>
                <div class="market-pricing">
                  <div class="price-option">
                    <span class="price-label">基础版</span>
                    <span class="price-value">¥99</span>
                    <span class="price-desc">包含基础课程内容</span>
                  </div>
                  <div class="price-option">
                    <span class="price-label">标准版</span>
                    <span class="price-value">¥199</span>
                    <span class="price-desc">包含完整课程+练习</span>
                  </div>
                  <div class="price-option">
                    <span class="price-label">高级版</span>
                    <span class="price-value">¥299</span>
                    <span class="price-desc">包含课程+练习+答疑</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>🏷️ 课程包装</h3>
            <div class="course-packaging">
              <div class="packaging-item">
                <span class="packaging-icon">🖼️</span>
                <div class="packaging-content">
                  <h4>封面设计</h4>
                  <p>设计吸引人的课程封面，突出课程特色</p>
                  <div class="design-tips">
                    <span>• 使用高质量图片</span>
                    <span>• 突出课程名称</span>
                    <span>• 体现课程价值</span>
                  </div>
                </div>
              </div>
              <div class="packaging-item">
                <span class="packaging-icon">📝</span>
                <div class="packaging-content">
                  <h4>课程简介</h4>
                  <p>写清楚课程内容、适合人群、学习收获</p>
                  <div class="writing-tips">
                    <span>• 突出核心价值</span>
                    <span>• 明确目标群体</span>
                    <span>• 强调学习效果</span>
                  </div>
                </div>
              </div>
              <div class="packaging-item">
                <span class="packaging-icon">⭐</span>
                <div class="packaging-content">
                  <h4>亮点展示</h4>
                  <p>突出课程优势，如"名师授课"、"实战案例"等</p>
                  <div class="highlight-examples">
                    <span>• 名师授课，经验丰富</span>
                    <span>• 实战案例，贴近考试</span>
                    <span>• 互动教学，效果显著</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 平台支持服务 -->
    <div class="platform-support">
      <h2>平台支持服务</h2>
      <div class="support-grid">
        <div class="support-item">
          <div class="support-icon">📹</div>
          <h4>视频上传</h4>
          <p>支持多种格式，自动转码，确保播放流畅</p>
        </div>
        <div class="support-item">
          <div class="support-icon">📊</div>
          <h4>数据分析</h4>
          <p>提供详细的课程数据分析和学生行为分析</p>
        </div>
        <div class="support-item">
          <div class="support-icon">💰</div>
          <h4>收益管理</h4>
          <p>实时收益统计，支持多种提现方式</p>
        </div>
        <div class="support-item">
          <div class="support-icon">🎨</div>
          <h4>课程编辑</h4>
          <p>在线编辑课程信息，随时更新内容</p>
        </div>
        <div class="support-item">
          <div class="support-icon">🔍</div>
          <h4>推广支持</h4>
          <p>提供课程推广工具，增加曝光机会</p>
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
      <button class="action-btn primary" @click="createCourse">
        <span>创建课程</span>
        <span class="btn-icon">🚀</span>
      </button>
      <button class="action-btn secondary" @click="viewCourses">
        <span>查看我的课程</span>
        <span class="btn-icon">📚</span>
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

// 创建课程
const createCourse = () => {
  // 跳转到创建课程页面
  router.push('/teacher/courses/create')
}

// 查看我的课程
const viewCourses = () => {
  // 跳转到我的课程页面
  router.push('/teacher/courses')
}
</script>

<style scoped>
.teacher-publish-detail {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

/* 页面头部 */
.page-header {
  background: linear-gradient(135deg, #E91E63 0%, #C2185B 100%);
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
  color: #E91E63;
}

.step-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #e0e0e0;
}

.overview-step.active .step-dot {
  background: #E91E63;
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
  background: linear-gradient(135deg, #E91E63 0%, #C2185B 100%);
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

/* 登录验证 */
.login-verification {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.verification-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.verification-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.verification-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.verification-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 教师资料 */
.teacher-profile {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.profile-section {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.profile-section h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.profile-section ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.profile-section li {
  color: #666;
  line-height: 1.6;
  margin-bottom: 8px;
  padding-left: 20px;
  position: relative;
}

.profile-section li::before {
  content: "•";
  color: #E91E63;
  font-weight: bold;
  position: absolute;
  left: 0;
}

/* 资料优化建议 */
.profile-tips {
  display: grid;
  gap: 20px;
}

.tip-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #fce4ec;
  border-radius: 12px;
  border-left: 4px solid #E91E63;
}

.tip-icon {
  font-size: 1.5rem;
  flex-shrink: 0;
}

.tip-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #C2185B;
}

.tip-content p {
  color: #E91E63;
  line-height: 1.6;
  margin: 0;
}

/* 课程定位 */
.course-positioning {
  display: grid;
  gap: 20px;
}

.positioning-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.positioning-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.target-students, .subject-areas, .difficulty-levels {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.student-tag, .subject-tag {
  padding: 6px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  background: white;
  color: #666;
  border: 1px solid #e0e0e0;
  cursor: pointer;
  transition: all 0.3s ease;
}

.student-tag:hover, .subject-tag:hover {
  background: #E91E63;
  color: white;
  border-color: #E91E63;
}

.difficulty-tag {
  padding: 6px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  color: white;
  border: none;
  cursor: pointer;
}

.difficulty-tag.beginner {
  background: #4CAF50;
}

.difficulty-tag.intermediate {
  background: #FF9800;
}

.difficulty-tag.advanced {
  background: #F44336;
}

.difficulty-tag.expert {
  background: #9C27B0;
}

/* 课程设计 */
.course-design {
  display: grid;
  gap: 20px;
}

.design-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.design-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.outline-structure {
  display: grid;
  gap: 16px;
}

.outline-level {
  display: flex;
  gap: 16px;
  padding: 16px;
  background: white;
  border-radius: 8px;
  border: 1px solid #e0e0e0;
}

.level-number {
  background: #E91E63;
  color: white;
  padding: 8px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  font-weight: 600;
  flex-shrink: 0;
}

.level-content h5 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.level-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

.learning-objectives {
  display: grid;
  gap: 16px;
}

.objective-item {
  display: flex;
  gap: 16px;
  padding: 16px;
  background: white;
  border-radius: 8px;
}

.objective-icon {
  font-size: 1.5rem;
  flex-shrink: 0;
}

.objective-content h5 {
  font-size: 1rem;
  font-weight: 600;
  margin-bottom: 4px;
  color: #333;
}

.objective-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 设计建议 */
.design-tips {
  display: grid;
  gap: 20px;
}

/* 教学材料 */
.teaching-materials {
  display: grid;
  gap: 20px;
}

.material-item {
  display: flex;
  gap: 20px;
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
  border: 2px solid #e0e0e0;
}

.material-icon {
  font-size: 3rem;
  flex-shrink: 0;
}

.material-content h4 {
  font-size: 1.2rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.material-content p {
  color: #666;
  line-height: 1.6;
  margin-bottom: 12px;
}

.material-details {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.material-details span {
  color: #888;
  font-size: 0.9rem;
}

/* 视频制作 */
.video-production {
  display: grid;
  gap: 20px;
}

.production-step {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.production-step .step-number {
  background: #E91E63;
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

.production-step .step-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.production-step .step-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 制作工具 */
.production-tools {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.tool-category {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.tool-category h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.tool-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.tool-item {
  padding: 6px 12px;
  border-radius: 16px;
  font-size: 0.9rem;
  background: white;
  color: #666;
  border: 1px solid #e0e0e0;
}

/* 发布流程 */
.publish-process {
  display: grid;
  gap: 20px;
}

.process-step {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.process-number {
  background: #E91E63;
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

.process-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.process-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 定价策略 */
.pricing-strategy {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.strategy-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.strategy-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.cost-analysis {
  display: grid;
  gap: 12px;
}

.cost-item {
  display: flex;
  justify-content: space-between;
  padding: 8px 0;
  border-bottom: 1px solid #e0e0e0;
}

.cost-item:last-child {
  border-bottom: none;
}

.cost-label {
  font-weight: 600;
  color: #333;
}

.cost-value {
  color: #E91E63;
}

.market-pricing {
  display: grid;
  gap: 16px;
}

.price-option {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 16px;
  background: white;
  border-radius: 8px;
  border: 1px solid #e0e0e0;
}

.price-label {
  font-weight: 600;
  color: #333;
}

.price-value {
  font-size: 1.5rem;
  font-weight: 600;
  color: #E91E63;
}

.price-desc {
  color: #666;
  font-size: 0.9rem;
}

/* 课程包装 */
.course-packaging {
  display: grid;
  gap: 20px;
}

.packaging-item {
  display: flex;
  gap: 20px;
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
}

.packaging-icon {
  font-size: 3rem;
  flex-shrink: 0;
}

.packaging-content h4 {
  font-size: 1.2rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.packaging-content p {
  color: #666;
  line-height: 1.6;
  margin-bottom: 12px;
}

.design-tips, .writing-tips, .highlight-examples {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.design-tips span, .writing-tips span, .highlight-examples span {
  color: #888;
  font-size: 0.9rem;
}

/* 平台支持服务 */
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

.support-grid {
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
  background: linear-gradient(135deg, #E91E63 0%, #C2185B 100%);
  color: white;
}

.action-btn.primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(233, 30, 99, 0.4);
}

.action-btn.secondary {
  background: transparent;
  color: #E91E63;
  border: 2px solid #E91E63;
}

.action-btn.secondary:hover {
  background: #E91E63;
  color: white;
}

.btn-icon {
  font-size: 1.2rem;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .teacher-publish-detail {
    padding: 16px;
  }
  
  .main-title {
    font-size: 2rem;
  }
  
  .overview-steps {
    flex-direction: column;
    gap: 16px;
  }
  
  .login-verification, .teacher-profile, .course-positioning, .pricing-strategy {
    grid-template-columns: 1fr;
  }
  
  .material-item, .packaging-item {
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
