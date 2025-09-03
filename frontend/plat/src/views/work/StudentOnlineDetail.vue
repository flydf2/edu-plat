<template>
  <WorkLayout>
    <div class="student-online-detail">
      <!-- 页面头部 -->
      <div class="page-header">
        <div class="header-content">
          <button class="back-btn" @click="goBack">
            <span class="back-icon">←</span>
            <span>返回使用指南</span>
          </button>
          <h1 class="main-title">学生线上学习详细流程</h1>
          <p class="subtitle">从选择课程到学练结合的完整学习体验</p>
        </div>
      </div>

      <!-- 学习流程概览 -->
      <div class="learning-overview">
        <div class="overview-card">
          <div class="overview-icon">🎓</div>
          <h3>线上学习流程</h3>
          <div class="overview-steps">
            <div class="overview-step active">
              <span class="step-dot"></span>
              <span>选择课程</span>
            </div>
            <div class="overview-step">
              <span class="step-dot"></span>
              <span>观看视频</span>
            </div>
            <div class="overview-step">
              <span class="step-dot"></span>
              <span>做习题</span>
            </div>
            <div class="overview-step">
              <span class="step-dot"></span>
              <span>学练结合</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 详细学习步骤 -->
      <div class="detailed-learning-steps">
        <!-- 步骤1: 选择课程 -->
        <div class="step-detail">
          <div class="step-header">
            <div class="step-number">1</div>
            <h2>选择合适课程</h2>
          </div>
          
          <div class="step-content">
            <div class="content-section">
              <h3>🔍 课程筛选方式</h3>
              <div class="filter-options">
                <div class="filter-option">
                  <h4>按学科分类</h4>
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
                  <h4>按年级分类</h4>
                  <div class="grade-tags">
                    <span class="grade-tag">小学</span>
                    <span class="grade-tag">初中</span>
                    <span class="grade-tag">高中</span>
                    <span class="grade-tag">大学</span>
                  </div>
                </div>
                <div class="filter-option">
                  <h4>按难度分类</h4>
                  <div class="difficulty-tags">
                    <span class="difficulty-tag beginner">基础</span>
                    <span class="difficulty-tag intermediate">进阶</span>
                    <span class="difficulty-tag advanced">高级</span>
                  </div>
                </div>
                <div class="filter-option">
                  <h4>按价格分类</h4>
                  <div class="price-tags">
                    <span class="price-tag">免费</span>
                    <span class="price-tag">0-50元</span>
                    <span class="price-tag">50-100元</span>
                    <span class="price-tag">100元以上</span>
                  </div>
                </div>
              </div>
            </div>

            <div class="content-section">
              <h3>📊 课程信息展示</h3>
              <div class="course-demo">
                <div class="course-card">
                  <div class="course-image">📚</div>
                  <div class="course-info">
                    <h4>初中数学重点难点突破</h4>
                    <p class="course-teacher">主讲：李老师 | 数学特级教师</p>
                    <div class="course-stats">
                      <span class="rating">⭐ 4.9</span>
                      <span class="students">👥 2,456人学习</span>
                      <span class="duration">⏱️ 总时长：12小时</span>
                    </div>
                    <p class="course-desc">系统讲解初中数学重点难点，包含因式分解、函数、几何证明等核心内容</p>
                    <div class="course-price">
                      <span class="current-price">¥99</span>
                      <span class="original-price">¥199</span>
                      <span class="discount">5折优惠</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div class="content-section">
              <h3>💡 选课建议</h3>
              <div class="course-tips">
                <div class="tip-item">
                  <span class="tip-icon">🎯</span>
                  <div class="tip-content">
                    <h4>明确学习目标</h4>
                    <p>根据当前学习进度和薄弱环节，选择针对性强的课程</p>
                  </div>
                </div>
                <div class="tip-item">
                  <span class="tip-icon">📈</span>
                  <div class="tip-content">
                    <h4>循序渐进</h4>
                    <p>从基础课程开始，逐步提升到进阶和高级课程</p>
                  </div>
                </div>
                <div class="tip-item">
                  <span class="tip-icon">👨‍🏫</span>
                  <div class="tip-content">
                    <h4>关注教师资质</h4>
                    <p>选择有丰富教学经验和良好口碑的教师课程</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 步骤2: 观看视频 -->
        <div class="step-detail">
          <div class="step-header">
            <div class="step-number">2</div>
            <h2>观看教学视频</h2>
          </div>
          
          <div class="step-content">
            <div class="content-section">
              <h3>🎬 视频播放功能</h3>
              <div class="video-features">
                <div class="feature-item">
                  <div class="feature-icon">🎥</div>
                  <div class="feature-content">
                    <h4>高清视频质量</h4>
                    <p>支持720P、1080P高清画质，确保教学内容清晰可见</p>
                  </div>
                </div>
                <div class="feature-item">
                  <div class="feature-icon">⏯️</div>
                  <div class="feature-content">
                    <h4>播放控制</h4>
                    <p>支持播放/暂停、快进/快退、音量调节等基本控制</p>
                  </div>
                </div>
                <div class="feature-item">
                  <div class="feature-icon">⚡</div>
                  <div class="feature-content">
                    <h4>倍速播放</h4>
                    <p>支持0.5x、1x、1.25x、1.5x、2x等不同播放速度</p>
                  </div>
                </div>
                <div class="feature-item">
                  <div class="feature-icon">📱</div>
                  <div class="feature-content">
                    <h4>多设备支持</h4>
                    <p>支持电脑、平板、手机等设备，随时随地学习</p>
                  </div>
                </div>
              </div>
            </div>

            <div class="content-section">
              <h3>📋 学习进度管理</h3>
              <div class="progress-management">
                <div class="progress-feature">
                  <h4>自动记录进度</h4>
                  <p>系统自动记录视频观看进度，下次学习时从上次停止的地方继续</p>
                </div>
                <div class="progress-feature">
                  <h4>学习时长统计</h4>
                  <p>统计每日、每周、每月的学习时长，帮助制定学习计划</p>
                </div>
                <div class="progress-feature">
                  <h4>完成度跟踪</h4>
                  <p>显示课程完成百分比，激励学生坚持学习</p>
                </div>
              </div>
            </div>

            <div class="content-section">
              <h3>📝 学习笔记功能</h3>
              <div class="note-features">
                <div class="note-feature">
                  <h4>实时笔记</h4>
                  <p>在观看视频的同时，可以记录重要知识点和疑问</p>
                </div>
                <div class="note-feature">
                  <h4>时间戳标记</h4>
                  <p>笔记自动关联视频时间点，方便后续复习</p>
                </div>
                <div class="note-feature">
                  <h4>笔记导出</h4>
                  <p>支持将笔记导出为PDF或Word文档，便于打印和分享</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 步骤3: 做习题 -->
        <div class="step-detail">
          <div class="step-header">
            <div class="step-number">3</div>
            <h2>完成配套习题</h2>
          </div>
          
          <div class="step-content">
            <div class="content-section">
              <h3>✏️ 习题类型</h3>
              <div class="exercise-types">
                <div class="exercise-type">
                  <div class="type-icon">🔢</div>
                  <div class="type-content">
                    <h4>选择题</h4>
                    <p>包含单选题、多选题，考察基础知识点掌握情况</p>
                  </div>
                </div>
                <div class="exercise-type">
                  <div class="type-icon">📝</div>
                  <div class="type-content">
                    <h4>填空题</h4>
                    <p>考察关键概念和公式的记忆与理解</p>
                  </div>
                </div>
                <div class="exercise-type">
                  <div class="type-icon">🧮</div>
                  <div class="type-content">
                    <h4>计算题</h4>
                    <p>考察计算能力和解题思路，包含详细解题步骤</p>
                  </div>
                </div>
                <div class="exercise-type">
                  <div class="type-icon">💭</div>
                  <div class="type-content">
                    <h4>应用题</h4>
                    <p>结合实际场景，考察知识点的综合运用能力</p>
                  </div>
                </div>
              </div>
            </div>

            <div class="content-section">
              <h3>✅ 即时反馈系统</h3>
              <div class="feedback-system">
                <div class="feedback-feature">
                  <h4>答题结果</h4>
                  <p>提交答案后立即显示正确与否，并给出正确答案</p>
                </div>
                <div class="feedback-feature">
                  <h4>详细解析</h4>
                  <p>每道题都配有详细解析，帮助学生理解解题思路</p>
                </div>
                <div class="feedback-feature">
                  <h4>错题收集</h4>
                  <p>自动收集错题，形成个人错题本，便于重点复习</p>
                </div>
                <div class="feedback-feature">
                  <h4>成绩统计</h4>
                  <p>统计答题正确率，分析薄弱环节，提供改进建议</p>
                </div>
              </div>
            </div>

            <div class="content-section">
              <h3>📊 练习模式</h3>
              <div class="practice-modes">
                <div class="practice-mode">
                  <h4>章节练习</h4>
                  <p>每个章节结束后进行针对性练习，巩固所学内容</p>
                </div>
                <div class="practice-mode">
                  <h4>综合测试</h4>
                  <p>课程结束后进行综合测试，检验整体学习效果</p>
                </div>
                <div class="practice-mode">
                  <h4>模拟考试</h4>
                  <p>提供模拟考试环境，帮助学生适应考试节奏</p>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 步骤4: 学练结合 -->
        <div class="step-detail">
          <div class="step-header">
            <div class="step-number">4</div>
            <h2>学练结合提升</h2>
          </div>
          
          <div class="step-content">
            <div class="content-section">
              <h3>🔄 学习循环</h3>
              <div class="learning-cycle">
                <div class="cycle-step">
                  <span class="cycle-number">1</span>
                  <div class="cycle-content">
                    <h4>理论学习</h4>
                    <p>通过视频学习掌握基础知识和核心概念</p>
                  </div>
                </div>
                <div class="cycle-step">
                  <span class="cycle-number">2</span>
                  <div class="cycle-content">
                    <h4>实践练习</h4>
                    <p>通过习题练习巩固和运用所学知识</p>
                  </div>
                </div>
                <div class="cycle-step">
                  <span class="cycle-number">3</span>
                  <div class="cycle-content">
                    <h4>反思总结</h4>
                    <p>分析错题，总结解题方法和学习心得</p>
                  </div>
                </div>
                <div class="cycle-step">
                  <span class="cycle-number">4</span>
                  <div class="cycle-content">
                    <h4>知识内化</h4>
                    <p>将知识转化为自己的能力，形成知识体系</p>
                  </div>
                </div>
              </div>
            </div>

            <div class="content-section">
              <h3>📈 学习效果评估</h3>
              <div class="learning-assessment">
                <div class="assessment-item">
                  <h4>知识点掌握度</h4>
                  <div class="progress-bar">
                    <div class="progress-fill" style="width: 85%"></div>
                  </div>
                  <p>85% - 良好</p>
                </div>
                <div class="assessment-item">
                  <h4>解题正确率</h4>
                  <div class="progress-bar">
                    <div class="progress-fill" style="width: 78%"></div>
                  </div>
                  <p>78% - 需加强</p>
                </div>
                <div class="assessment-item">
                  <h4>学习时长</h4>
                  <div class="progress-bar">
                    <div class="progress-fill" style="width: 92%"></div>
                  </div>
                  <p>92% - 优秀</p>
                </div>
              </div>
            </div>

            <div class="content-section">
              <h3>🎯 个性化学习建议</h3>
              <div class="learning-suggestions">
                <div class="suggestion-item">
                  <span class="suggestion-icon">💡</span>
                  <div class="suggestion-content">
                    <h4>重点复习</h4>
                    <p>建议重点复习函数和几何证明部分，这些知识点掌握不够牢固</p>
                  </div>
                </div>
                <div class="suggestion-item">
                  <span class="suggestion-icon">📚</span>
                  <div class="suggestion-content">
                    <h4>推荐课程</h4>
                    <p>推荐学习"数学思维训练"课程，提升解题思维能力</p>
                  </div>
                </div>
                <div class="suggestion-item">
                  <span class="suggestion-icon">⏰</span>
                  <div class="suggestion-content">
                    <h4>学习计划</h4>
                    <p>建议每天保持1-2小时的学习时间，保持学习连续性</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 学习工具 -->
      <div class="learning-tools">
        <h2>学习辅助工具</h2>
        <div class="tools-grid">
          <div class="tool-item">
            <div class="tool-icon">📱</div>
            <h4>移动学习</h4>
            <p>支持手机、平板等移动设备，随时随地学习</p>
          </div>
          <div class="tool-item">
            <div class="tool-icon">💾</div>
            <h4>离线下载</h4>
            <p>支持课程内容离线下载，无网络也能学习</p>
          </div>
          <div class="tool-item">
            <div class="tool-icon">🔍</div>
            <h4>内容搜索</h4>
            <p>快速搜索课程内容，定位到具体知识点</p>
          </div>
          <div class="tool-item">
            <div class="tool-icon">📊</div>
            <h4>学习报告</h4>
            <p>生成详细的学习报告，分析学习效果</p>
          </div>
        </div>
      </div>

      <!-- 行动按钮 -->
      <div class="action-section">
        <button class="action-btn primary" @click="browseCourses">
          <span>浏览课程</span>
          <span class="btn-icon">📚</span>
        </button>
        <button class="action-btn secondary" @click="viewProgress">
          <span>查看学习进度</span>
          <span class="btn-icon">📈</span>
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

// 浏览课程
const browseCourses = () => {
  // 跳转到课程列表页面
  router.push('/student/courses')
}

// 查看学习进度
const viewProgress = () => {
  // 跳转到学习进度页面
  router.push('/student/progress')
}
</script>

<style scoped>
.student-online-detail {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

/* 页面头部 */
.page-header {
  background: linear-gradient(135deg, #2196F3 0%, #1976D2 100%);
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

/* 学习流程概览 */
.learning-overview {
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
  color: #2196F3;
}

.step-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #e0e0e0;
}

.overview-step.active .step-dot {
  background: #2196F3;
}

/* 详细学习步骤 */
.detailed-learning-steps {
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
  background: linear-gradient(135deg, #2196F3 0%, #1976D2 100%);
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

.subject-tags, .grade-tags, .difficulty-tags, .price-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.subject-tag, .grade-tag, .difficulty-tag, .price-tag {
  padding: 6px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  background: white;
  color: #666;
  border: 1px solid #e0e0e0;
  cursor: pointer;
  transition: all 0.3s ease;
}

.subject-tag:hover, .grade-tag:hover, .difficulty-tag:hover, .price-tag:hover {
  background: #2196F3;
  color: white;
  border-color: #2196F3;
}

.difficulty-tag.beginner {
  background: #4CAF50;
  color: white;
  border-color: #4CAF50;
}

.difficulty-tag.intermediate {
  background: #FF9800;
  color: white;
  border-color: #FF9800;
}

.difficulty-tag.advanced {
  background: #F44336;
  color: white;
  border-color: #F44336;
}

/* 课程演示 */
.course-demo {
  margin-top: 20px;
}

.course-card {
  display: flex;
  gap: 24px;
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
  border: 2px solid #e0e0e0;
}

.course-image {
  font-size: 4rem;
  flex-shrink: 0;
}

.course-info h4 {
  font-size: 1.4rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.course-teacher {
  color: #666;
  margin-bottom: 12px;
}

.course-stats {
  display: flex;
  gap: 16px;
  margin-bottom: 12px;
  flex-wrap: wrap;
}

.course-stats span {
  background: white;
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 0.9rem;
  color: #666;
}

.course-desc {
  color: #666;
  line-height: 1.6;
  margin-bottom: 16px;
}

.course-price {
  display: flex;
  align-items: center;
  gap: 12px;
}

.current-price {
  font-size: 1.5rem;
  font-weight: 600;
  color: #F44336;
}

.original-price {
  color: #999;
  text-decoration: line-through;
}

.discount {
  background: #F44336;
  color: white;
  padding: 4px 8px;
  border-radius: 12px;
  font-size: 0.9rem;
}

/* 视频功能 */
.video-features {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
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

/* 进度管理 */
.progress-management, .note-features {
  display: grid;
  gap: 20px;
}

.progress-feature, .note-feature {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.progress-feature h4, .note-feature h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.progress-feature p, .note-feature p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 习题类型 */
.exercise-types {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.exercise-type {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.type-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.type-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.type-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 反馈系统 */
.feedback-system {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.feedback-feature {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.feedback-feature h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.feedback-feature p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 练习模式 */
.practice-modes {
  display: grid;
  gap: 20px;
}

.practice-mode {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.practice-mode h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.practice-mode p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 学习循环 */
.learning-cycle {
  display: grid;
  gap: 20px;
}

.cycle-step {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.cycle-number {
  background: #2196F3;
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

.cycle-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.cycle-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 学习评估 */
.learning-assessment {
  display: grid;
  gap: 20px;
}

.assessment-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.assessment-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.progress-bar {
  width: 100%;
  height: 8px;
  background: #e0e0e0;
  border-radius: 4px;
  margin-bottom: 8px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #2196F3, #1976D2);
  border-radius: 4px;
  transition: width 0.3s ease;
}

.assessment-item p {
  color: #666;
  margin: 0;
  text-align: center;
}

/* 学习建议 */
.learning-suggestions {
  display: grid;
  gap: 20px;
}

.suggestion-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.suggestion-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.suggestion-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #1565C0;
}

.suggestion-content p {
  color: #1976D2;
  line-height: 1.6;
  margin: 0;
}

/* 学习工具 */
.learning-tools {
  background: white;
  border-radius: 16px;
  padding: 30px;
  margin-bottom: 40px;
  box-shadow: 0 4px 20px rgba(0,0,0,0.1);
}

.learning-tools h2 {
  text-align: center;
  font-size: 2rem;
  font-weight: 600;
  margin-bottom: 30px;
  color: #333;
}

.tools-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 24px;
}

.tool-item {
  text-align: center;
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
}

.tool-icon {
  font-size: 2.5rem;
  margin-bottom: 16px;
}

.tool-item h4 {
  font-size: 1.2rem;
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.tool-item p {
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
  background: linear-gradient(135deg, #2196F3 0%, #1976D2 100%);
  color: white;
}

.action-btn.primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(33, 150, 243, 0.4);
}

.action-btn.secondary {
  background: transparent;
  color: #2196F3;
  border: 2px solid #2196F3;
}

.action-btn.secondary:hover {
  background: #2196F3;
  color: white;
}

.btn-icon {
  font-size: 1.2rem;
}

/* 选课建议 */
.course-tips {
  display: grid;
  gap: 20px;
}

.tip-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #e3f2fd;
  border-radius: 12px;
  border-left: 4px solid #2196F3;
}

.tip-icon {
  font-size: 1.5rem;
  flex-shrink: 0;
}

.tip-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #1565C0;
}

.tip-content p {
  color: #1976D2;
  line-height: 1.6;
  margin: 0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .student-online-detail {
    padding: 16px;
  }
  
  .main-title {
    font-size: 2rem;
  }
  
  .overview-steps {
    flex-direction: column;
    gap: 16px;
  }
  
  .filter-options {
    grid-template-columns: 1fr;
  }
  
  .course-card {
    flex-direction: column;
    text-align: center;
  }
  
  .video-features, .exercise-types, .feedback-system {
    grid-template-columns: 1fr;
  }
  
  .action-btn {
    display: block;
    width: 100%;
    margin: 12px 0;
  }
}
</style>
