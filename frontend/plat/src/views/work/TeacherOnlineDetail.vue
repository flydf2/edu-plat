<template>
  <WorkLayout>
    <div class="teacher-online-detail">
      <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <button class="back-btn" @click="goBack">
          <span class="back-icon">←</span>
          <span>返回使用指南</span>
        </button>
        <h1 class="main-title">教师发布线上教学详细流程</h1>
        <p class="subtitle">从设计课程到获得收益的完整流程详解</p>
      </div>
    </div>

    <!-- 流程概览 -->
    <div class="process-overview">
      <div class="overview-card">
        <div class="overview-icon">🎬</div>
        <h3>发布线上教学流程概览</h3>
        <div class="overview-steps">
          <div class="overview-step active">
            <span class="step-dot"></span>
            <span>设计课程</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>录制视频</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>发布上线</span>
          </div>
          <div class="overview-step">
            <span class="step-dot"></span>
            <span>获得收益</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 详细步骤 -->
    <div class="detailed-steps">
      <!-- 步骤1: 设计课程 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">1</div>
          <h2>设计线上课程</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📋 课程规划</h3>
            <div class="course-planning">
              <div class="planning-item">
                <h4>课程定位</h4>
                <ul>
                  <li>确定目标学生群体（年级、学科、难度）</li>
                  <li>分析市场需求和竞争情况</li>
                  <li>制定课程特色和卖点</li>
                  <li>设定合理的价格策略</li>
                </ul>
              </div>
              <div class="planning-item">
                <h4>内容结构</h4>
                <ul>
                  <li>设计课程大纲和章节结构</li>
                  <li>确定每章节的教学目标</li>
                  <li>规划知识点递进关系</li>
                  <li>设计配套练习和测试</li>
                </ul>
              </div>
              <div class="planning-item">
                <h4>教学策略</h4>
                <ul>
                  <li>选择合适的教学方法</li>
                  <li>设计互动环节和讨论</li>
                  <li>制定学习进度安排</li>
                  <li>准备教学辅助材料</li>
                </ul>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💡 课程设计建议</h3>
            <div class="design-tips">
              <div class="tip-item">
                <span class="tip-icon">🎯</span>
                <div class="tip-content">
                  <h4>明确目标</h4>
                  <p>每个章节都要有明确的学习目标，让学生知道学完能掌握什么</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">📚</span>
                <div class="tip-content">
                  <h4>循序渐进</h4>
                  <p>知识点要由浅入深，符合学习规律，避免跳跃性太大</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">🔄</span>
                <div class="tip-content">
                  <h4>循环复习</h4>
                  <p>重要知识点要多次出现，通过不同形式帮助学生巩固</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📊 课程大纲示例</h3>
            <div class="course-outline-demo">
              <div class="outline-card">
                <h4>初中数学重点难点突破</h4>
                <div class="outline-chapters">
                  <div class="chapter">
                    <span class="chapter-number">第1章</span>
                    <div class="chapter-content">
                      <h5>因式分解基础</h5>
                      <p>课时：3节 | 重点：提公因式法、公式法</p>
                    </div>
                  </div>
                  <div class="chapter">
                    <span class="chapter-number">第2章</span>
                    <div class="chapter-content">
                      <h5>函数概念与图像</h5>
                      <p>课时：4节 | 重点：函数定义、一次函数图像</p>
                    </div>
                  </div>
                  <div class="chapter">
                    <span class="chapter-number">第3章</span>
                    <div class="chapter-content">
                      <h5>几何证明技巧</h5>
                      <p>课时：5节 | 重点：全等三角形、相似三角形</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤2: 录制视频 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">2</div>
          <h2>录制教学视频</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>🎥 录制设备准备</h3>
            <div class="recording-equipment">
              <div class="equipment-item">
                <div class="equipment-icon">💻</div>
                <div class="equipment-content">
                  <h4>电脑设备</h4>
                  <p>配置足够的电脑，确保录制软件流畅运行</p>
                </div>
              </div>
              <div class="equipment-item">
                <div class="equipment-icon">🎤</div>
                <div class="equipment-content">
                  <h4>音频设备</h4>
                  <p>高质量麦克风，确保声音清晰无杂音</p>
                </div>
              </div>
              <div class="equipment-item">
                <div class="equipment-icon">📹</div>
                <div class="equipment-content">
                  <h4>视频设备</h4>
                  <p>高清摄像头，展示教师形象和表情</p>
                </div>
              </div>
              <div class="equipment-item">
                <div class="equipment-icon">💡</div>
                <div class="equipment-content">
                  <h4>照明设备</h4>
                  <p>充足的光线，确保画面清晰明亮</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>🎬 录制软件选择</h3>
            <div class="recording-software">
              <div class="software-item">
                <h4>屏幕录制软件</h4>
                <ul>
                  <li>OBS Studio - 免费开源，功能强大</li>
                  <li>Camtasia - 专业录制，编辑功能丰富</li>
                  <li>Bandicam - 轻量级，占用资源少</li>
                  <li>Loom - 在线录制，分享便捷</li>
                </ul>
              </div>
              <div class="software-item">
                <h4>视频编辑软件</h4>
                <ul>
                  <li>Adobe Premiere Pro - 专业级编辑</li>
                  <li>DaVinci Resolve - 免费专业软件</li>
                  <li>剪映 - 简单易用，适合新手</li>
                  <li>快剪辑 - 在线编辑，无需下载</li>
                </ul>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📝 录制技巧</h3>
            <div class="recording-tips">
              <div class="tip-item">
                <span class="tip-icon">🎯</span>
                <div class="tip-content">
                  <h4>内容准备</h4>
                  <p>提前准备教案和讲稿，避免录制时卡壳</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">⏰</span>
                <div class="tip-content">
                  <h4>时长控制</h4>
                  <p>每节视频控制在10-20分钟，保持学生注意力</p>
                </div>
              </div>
              <div class="tip-item">
                <span class="tip-icon">🎭</span>
                <div class="tip-content">
                  <h4>表达技巧</h4>
                  <p>语速适中，语调生动，增加视频趣味性</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤3: 发布上线 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">3</div>
          <h2>发布课程上线</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>📤 发布流程</h3>
            <div class="publish-process">
              <div class="publish-step">
                <span class="publish-number">1</span>
                <div class="publish-content">
                  <h4>上传视频</h4>
                  <p>将录制好的视频上传到平台，支持批量上传</p>
                </div>
              </div>
              <div class="publish-step">
                <span class="publish-number">2</span>
                <div class="publish-content">
                  <h4>填写信息</h4>
                  <p>填写课程标题、简介、标签、价格等基本信息</p>
                </div>
              </div>
              <div class="publish-step">
                <span class="publish-number">3</span>
                <div class="publish-content">
                  <h4>设置权限</h4>
                  <p>设置课程访问权限、学习进度要求等</p>
                </div>
              </div>
              <div class="publish-step">
                <span class="publish-number">4</span>
                <div class="publish-content">
                  <h4>审核发布</h4>
                  <p>平台审核通过后正式上线，学生可以购买学习</p>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>💰 定价策略</h3>
            <div class="pricing-strategy">
              <div class="strategy-item">
                <h4>成本定价法</h4>
                <p>根据制作成本、时间投入等确定基础价格</p>
              </div>
              <div class="strategy-item">
                <h4>市场定价法</h4>
                <p>参考同类课程价格，制定有竞争力的价格</p>
              </div>
              <div class="strategy-item">
                <h4>价值定价法</h4>
                <p>根据课程能给学生带来的价值确定价格</p>
              </div>
              <div class="strategy-item">
                <h4>差异化定价</h4>
                <p>提供不同套餐，满足不同学生需求</p>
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
                </div>
              </div>
              <div class="packaging-item">
                <span class="packaging-icon">📝</span>
                <div class="packaging-content">
                  <h4>课程简介</h4>
                  <p>写清楚课程内容、适合人群、学习收获</p>
                </div>
              </div>
              <div class="packaging-item">
                <span class="packaging-icon">⭐</span>
                <div class="packaging-content">
                  <h4>亮点展示</h4>
                  <p>突出课程优势，如"名师授课"、"实战案例"等</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 步骤4: 获得收益 -->
      <div class="step-detail">
        <div class="step-header">
          <div class="step-number">4</div>
          <h2>获得收益回报</h2>
        </div>
        
        <div class="step-content">
          <div class="content-section">
            <h3>💵 收益模式</h3>
            <div class="revenue-models">
              <div class="revenue-model">
                <h4>一次性购买</h4>
                <p>学生一次性购买整个课程，教师获得全部收益</p>
              </div>
              <div class="revenue-model">
                <h4>分章节购买</h4>
                <p>学生按需购买单个章节，教师获得相应收益</p>
              </div>
              <div class="revenue-model">
                <h4>订阅模式</h4>
                <p>学生按月订阅，教师获得持续收益</p>
              </div>
              <div class="revenue-model">
                <h4>会员制</h4>
                <p>学生购买会员，可学习所有课程</p>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>📊 收益分析</h3>
            <div class="revenue-analysis">
              <div class="analysis-item">
                <h4>销售数据</h4>
                <div class="data-display">
                  <div class="data-row">
                    <span>总销售额</span>
                    <span class="data-value">¥12,580</span>
                  </div>
                  <div class="data-row">
                    <span>购买人数</span>
                    <span class="data-value">156人</span>
                  </div>
                  <div class="data-row">
                    <span>平均评分</span>
                    <span class="data-value">4.8⭐</span>
                  </div>
                </div>
              </div>
              <div class="analysis-item">
                <h4>收益趋势</h4>
                <div class="trend-chart">
                  <div class="trend-bar" style="height: 60%">
                    <span class="trend-label">第1周</span>
                  </div>
                  <div class="trend-bar" style="height: 80%">
                    <span class="trend-label">第2周</span>
                  </div>
                  <div class="trend-bar" style="height: 100%">
                    <span class="trend-label">第3周</span>
                  </div>
                  <div class="trend-bar" style="height: 90%">
                    <span class="trend-label">第4周</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div class="content-section">
            <h3>🚀 收益提升策略</h3>
            <div class="revenue-strategies">
              <div class="strategy-item">
                <span class="strategy-icon">📈</span>
                <div class="strategy-content">
                  <h4>持续更新</h4>
                  <p>定期更新课程内容，保持课程新鲜度</p>
                </div>
              </div>
              <div class="strategy-item">
                <span class="strategy-icon">🎯</span>
                <div class="strategy-content">
                  <h4>精准营销</h4>
                  <p>针对目标学生群体进行精准推广</p>
                </div>
              </div>
              <div class="strategy-item">
                <span class="strategy-icon">🤝</span>
                <div class="strategy-content">
                  <h4>学生互动</h4>
                  <p>积极回复学生问题，建立良好口碑</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 平台工具支持 -->
    <div class="platform-tools">
      <h2>平台工具支持</h2>
      <div class="tools-grid">
        <div class="tool-item">
          <div class="tool-icon">📹</div>
          <h4>视频上传</h4>
          <p>支持多种格式，自动转码，确保播放流畅</p>
        </div>
        <div class="tool-item">
          <div class="tool-icon">📊</div>
          <h4>数据分析</h4>
          <p>提供详细的课程数据分析和学生行为分析</p>
        </div>
        <div class="tool-item">
          <div class="tool-icon">💰</div>
          <h4>收益管理</h4>
          <p>实时收益统计，支持多种提现方式</p>
        </div>
        <div class="tool-item">
          <div class="tool-icon">🎨</div>
          <h4>课程编辑</h4>
          <p>在线编辑课程信息，随时更新内容</p>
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
.teacher-online-detail {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

/* 页面头部 */
.page-header {
  background: linear-gradient(135deg, #9C27B0 0%, #7B1FA2 100%);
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
  color: #9C27B0;
}

.step-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: #e0e0e0;
}

.overview-step.active .step-dot {
  background: #9C27B0;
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
  background: linear-gradient(135deg, #9C27B0 0%, #7B1FA2 100%);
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

/* 课程规划 */
.course-planning {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.planning-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.planning-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.planning-item ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.planning-item li {
  color: #666;
  line-height: 1.6;
  margin-bottom: 8px;
  padding-left: 20px;
  position: relative;
}

.planning-item li::before {
  content: "•";
  color: #9C27B0;
  font-weight: bold;
  position: absolute;
  left: 0;
}

/* 设计建议 */
.design-tips {
  display: grid;
  gap: 20px;
}

.tip-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f3e5f5;
  border-radius: 12px;
  border-left: 4px solid #9C27B0;
}

.tip-icon {
  font-size: 1.5rem;
  flex-shrink: 0;
}

.tip-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #7B1FA2;
}

.tip-content p {
  color: #9C27B0;
  line-height: 1.6;
  margin: 0;
}

/* 课程大纲演示 */
.course-outline-demo {
  margin-top: 20px;
}

.outline-card {
  padding: 24px;
  background: #f8f9fa;
  border-radius: 12px;
  border: 2px solid #e0e0e0;
}

.outline-card h4 {
  font-size: 1.3rem;
  font-weight: 600;
  margin-bottom: 20px;
  color: #333;
  text-align: center;
}

.outline-chapters {
  display: grid;
  gap: 16px;
}

.chapter {
  display: flex;
  gap: 16px;
  padding: 16px;
  background: white;
  border-radius: 8px;
  border: 1px solid #e0e0e0;
}

.chapter-number {
  background: #9C27B0;
  color: white;
  padding: 8px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  font-weight: 600;
  flex-shrink: 0;
}

.chapter-content h5 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.chapter-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 录制设备 */
.recording-equipment {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.equipment-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.equipment-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.equipment-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.equipment-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 录制软件 */
.recording-software {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.software-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.software-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 12px;
  color: #333;
}

.software-item ul {
  list-style: none;
  padding: 0;
  margin: 0;
}

.software-item li {
  color: #666;
  line-height: 1.6;
  margin-bottom: 8px;
  padding-left: 20px;
  position: relative;
}

.software-item li::before {
  content: "•";
  color: #9C27B0;
  font-weight: bold;
  position: absolute;
  left: 0;
}

/* 录制技巧 */
.recording-tips {
  display: grid;
  gap: 20px;
}

/* 发布流程 */
.publish-process {
  display: grid;
  gap: 20px;
}

.publish-step {
  display: flex;
  align-items: flex-start;
  gap: 16px;
}

.publish-number {
  background: #9C27B0;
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

.publish-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.publish-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 定价策略 */
.pricing-strategy {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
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
  margin-bottom: 8px;
  color: #333;
}

.strategy-item p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 课程包装 */
.course-packaging {
  display: grid;
  gap: 20px;
}

.packaging-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
}

.packaging-icon {
  font-size: 2rem;
  flex-shrink: 0;
}

.packaging-content h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.packaging-content p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 收益模式 */
.revenue-models {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.revenue-model {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.revenue-model h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 8px;
  color: #333;
}

.revenue-model p {
  color: #666;
  line-height: 1.6;
  margin: 0;
}

/* 收益分析 */
.revenue-analysis {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.analysis-item {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 12px;
}

.analysis-item h4 {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 16px;
  color: #333;
}

.data-display {
  display: grid;
  gap: 12px;
}

.data-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 0;
  border-bottom: 1px solid #e0e0e0;
}

.data-value {
  font-weight: 600;
  color: #9C27B0;
}

.trend-chart {
  display: flex;
  align-items: end;
  gap: 16px;
  height: 120px;
  padding: 20px 0;
}

.trend-bar {
  background: linear-gradient(to top, #9C27B0, #E1BEE7);
  border-radius: 4px 4px 0 0;
  min-width: 40px;
  position: relative;
  transition: all 0.3s ease;
}

.trend-bar:hover {
  transform: scaleY(1.1);
}

.trend-label {
  position: absolute;
  bottom: -25px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 0.8rem;
  color: #666;
}

/* 收益提升策略 */
.revenue-strategies {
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

/* 平台工具支持 */
.platform-tools {
  background: white;
  border-radius: 16px;
  padding: 30px;
  margin-bottom: 40px;
  box-shadow: 0 4px 20px rgba(0,0,0,0.1);
}

.platform-tools h2 {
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
  background: linear-gradient(135deg, #9C27B0 0%, #7B1FA2 100%);
  color: white;
}

.action-btn.primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(156, 39, 176, 0.4);
}

.action-btn.secondary {
  background: transparent;
  color: #9C27B0;
  border: 2px solid #9C27B0;
}

.action-btn.secondary:hover {
  background: #9C27B0;
  color: white;
}

.btn-icon {
  font-size: 1.2rem;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .teacher-online-detail {
    padding: 16px;
  }
  
  .main-title {
    font-size: 2rem;
  }
  
  .overview-steps {
    flex-direction: column;
    gap: 16px;
  }
  
  .course-planning, .recording-equipment, .recording-software, .pricing-strategy, .revenue-analysis {
    grid-template-columns: 1fr;
  }
  
  .trend-chart {
    flex-direction: column;
    height: auto;
    align-items: center;
  }
  
  .action-btn {
    display: block;
    width: 100%;
    margin: 12px 0;
  }
}
</style>
