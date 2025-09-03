<template>
  <WorkLayout>
    <div class="teacher-workflow-container">
      <!-- 面包屑导航 -->
      <div class="breadcrumb-section">
        <el-breadcrumb separator="/">
          <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
          <el-breadcrumb-item :to="{ path: '/teacher' }">教师中心</el-breadcrumb-item>
          <el-breadcrumb-item>教学全流程</el-breadcrumb-item>
        </el-breadcrumb>
      </div>

      <!-- 页面标题 -->
      <div class="hero-section">
        <div class="header-content">
          <h1 class="page-title">教学全流程</h1>
          <p class="page-subtitle">从接单到完成，专业教学服务全流程管理</p>
          <div class="header-brief">掌握每个环节，提供优质教学服务</div>
        </div>
      </div>

      <!-- 流程步骤指示器 -->
      <div class="process-overview">
        <el-steps :active="activeStep" finish-status="success" align-center size="large">
          <el-step title="接单管理" description="接收任务" />
          <el-step title="任务评估" description="分析需求" />
          <el-step title="制定方案" description="教学计划" />
          <el-step title="开始教学" description="提供服务" />
          <el-step title="进度跟踪" description="监控效果" />
          <el-step title="调整优化" description="改进方案" />
          <el-step title="完成总结" description="教学总结" />
          <el-step title="获得评价" description="收获反馈" />
        </el-steps>
      </div>

      <!-- 标签页内容 -->
      <div class="tabs-container">
        <el-tabs v-model="activeTab" type="border-card" class="workflow-tabs">
          <!-- 接单管理标签页 -->
          <el-tab-pane label="接单管理" name="order">
            <div class="tab-content">
              <div class="content-header">
                <h3>📋 接单管理</h3>
                <p>管理接收到的教学任务，筛选合适的项目</p>
              </div>
              
              <div class="order-section">
                <div class="order-stats">
                  <h4>接单统计</h4>
                  <div class="stats-grid">
                    <div class="stat-item">
                      <div class="stat-number">{{ totalOrders }}</div>
                      <div class="stat-label">总接单数</div>
                    </div>
                    <div class="stat-item">
                      <div class="stat-number">{{ activeOrders }}</div>
                      <div class="stat-label">进行中</div>
                    </div>
                    <div class="stat-item">
                      <div class="stat-number">{{ completedOrders }}</div>
                      <div class="stat-label">已完成</div>
                    </div>
                    <div class="stat-item">
                      <div class="stat-number">{{ totalEarnings }}</div>
                      <div class="stat-label">总收入(元)</div>
                    </div>
                  </div>
                </div>

                <div class="order-list">
                  <h4>最新接单</h4>
                  <div class="order-cards">
                    <div v-for="order in recentOrders" :key="order.id" class="order-card">
                      <div class="order-header">
                        <h5>{{ order.title }}</h5>
                        <el-tag :type="getOrderStatusType(order.status)">
                          {{ getOrderStatusText(order.status) }}
                        </el-tag>
                      </div>
                      <div class="order-info">
                        <p><strong>学生：</strong>{{ order.studentName }}</p>
                        <p><strong>学科：</strong>{{ order.subject }}</p>
                        <p><strong>年级：</strong>{{ order.grade }}</p>
                        <p><strong>价格：</strong>¥{{ order.price }}/小时</p>
                        <p><strong>接单时间：</strong>{{ formatDate(order.acceptTime) }}</p>
                      </div>
                      <div class="order-actions">
                        <el-button type="primary" size="small" @click="viewOrderDetail(order.id)">
                          查看详情
                        </el-button>
                        <el-button size="small" @click="startTeaching(order.id)">
                          开始教学
                        </el-button>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <!-- 任务评估标签页 -->
          <el-tab-pane label="任务评估" name="assessment">
            <div class="tab-content">
              <div class="content-header">
                <h3>🔍 任务评估</h3>
                <p>深入分析学生需求，制定个性化教学方案</p>
              </div>
              
              <div class="assessment-section">
                <div class="assessment-form">
                  <h4>需求评估表</h4>
                  <el-form :model="assessmentForm" label-width="120px">
                    <el-form-item label="学生基础水平">
                      <el-rate v-model="assessmentForm.basicLevel" />
                      <span class="form-tip">1-5分，评估学生当前基础</span>
                    </el-form-item>
                    
                    <el-form-item label="学习目标">
                      <el-input
                        v-model="assessmentForm.learningGoals"
                        type="textarea"
                        :rows="3"
                        placeholder="请描述学生的学习目标..."
                      />
                    </el-form-item>
                    
                    <el-form-item label="重点难点">
                      <el-input
                        v-model="assessmentForm.keyPoints"
                        type="textarea"
                        :rows="3"
                        placeholder="请列出教学重点和难点..."
                      />
                    </el-form-item>
                    
                    <el-form-item label="教学方法">
                      <el-checkbox-group v-model="assessmentForm.teachingMethods">
                        <el-checkbox label="讲解法">讲解法</el-checkbox>
                        <el-checkbox label="练习法">练习法</el-checkbox>
                        <el-checkbox label="讨论法">讨论法</el-checkbox>
                        <el-checkbox label="演示法">演示法</el-checkbox>
                        <el-checkbox label="实验法">实验法</el-checkbox>
                      </el-checkbox-group>
                    </el-form-item>
                    
                    <el-form-item label="预期课时">
                      <el-input-number v-model="assessmentForm.expectedHours" :min="1" :max="100" />
                      <span class="form-tip">小时</span>
                    </el-form-item>
                    
                    <el-form-item>
                      <el-button type="primary" @click="saveAssessment">保存评估</el-button>
                      <el-button @click="generatePlan">生成教学方案</el-button>
                    </el-form-item>
                  </el-form>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <!-- 制定方案标签页 -->
          <el-tab-pane label="制定方案" name="planning">
            <div class="tab-content">
              <div class="content-header">
                <h3>📝 制定方案</h3>
                <p>基于评估结果，制定详细的教学计划和方案</p>
              </div>
              
              <div class="planning-section">
                <div class="teaching-plan">
                  <h4>教学计划</h4>
                  <el-form :model="teachingPlan" label-width="100px">
                    <el-form-item label="课程名称">
                      <el-input v-model="teachingPlan.courseName" placeholder="请输入课程名称" />
                    </el-form-item>
                    
                    <el-form-item label="教学目标">
                      <el-input
                        v-model="teachingPlan.objectives"
                        type="textarea"
                        :rows="3"
                        placeholder="请描述具体的教学目标..."
                      />
                    </el-form-item>
                    
                    <el-form-item label="课程大纲">
                      <div class="outline-items">
                        <div v-for="(item, index) in teachingPlan.outline" :key="index" class="outline-item">
                          <el-input v-model="item.title" placeholder="章节标题" />
                          <el-input v-model="item.content" placeholder="内容描述" />
                          <el-input-number v-model="item.hours" :min="0.5" :max="10" :step="0.5" />
                          <el-button type="danger" size="small" @click="removeOutlineItem(index)">
                            删除
                          </el-button>
                        </div>
                      </div>
                      <el-button type="primary" @click="addOutlineItem">添加章节</el-button>
                    </el-form-item>
                    
                    <el-form-item label="教学资源">
                      <el-upload
                        action="#"
                        :auto-upload="false"
                        :on-change="handleResourceChange"
                        :file-list="resourceFiles"
                      >
                        <el-button type="primary">上传教学资源</el-button>
                        <template #tip>
                          <div class="el-upload__tip">
                            支持PPT、PDF、视频等教学资源
                          </div>
                        </template>
                      </el-upload>
                    </el-form-item>
                    
                    <el-form-item>
                      <el-button type="primary" @click="saveTeachingPlan">保存方案</el-button>
                      <el-button @click="previewPlan">预览方案</el-button>
                    </el-form-item>
                  </el-form>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <!-- 开始教学标签页 -->
          <el-tab-pane label="开始教学" name="teaching">
            <div class="tab-content">
              <div class="content-header">
                <h3>🚀 开始教学</h3>
                <p>按计划开始教学，记录教学过程和效果</p>
              </div>
              
              <div class="teaching-section">
                <div class="class-schedule">
                  <h4>课程安排</h4>
                  <el-calendar v-model="currentDate">
                    <template #dateCell="{ data }">
                      <div class="calendar-cell">
                        <span>{{ data.day.split('-').slice(2).join('') }}</span>
                        <div v-if="hasClass(data.day)" class="class-indicator">
                          📚
                        </div>
                      </div>
                    </template>
                  </el-calendar>
                </div>
                
                <div class="class-records">
                  <h4>课程记录</h4>
                  <div class="record-form">
                    <el-form :model="classRecord" label-width="100px">
                      <el-form-item label="课程主题">
                        <el-input v-model="classRecord.topic" placeholder="本次课程主题" />
                      </el-form-item>
                      
                      <el-form-item label="教学内容">
                        <el-input
                          v-model="classRecord.content"
                          type="textarea"
                          :rows="4"
                          placeholder="详细记录教学内容..."
                        />
                      </el-form-item>
                      
                      <el-form-item label="学生表现">
                        <el-rate v-model="classRecord.studentPerformance" />
                        <span class="form-tip">1-5分，评估学生表现</span>
                      </el-form-item>
                      
                      <el-form-item label="教学反思">
                        <el-input
                          v-model="classRecord.reflection"
                          type="textarea"
                          :rows="3"
                          placeholder="教学反思和改进建议..."
                        />
                      </el-form-item>
                      
                      <el-form-item>
                        <el-button type="primary" @click="saveClassRecord">保存记录</el-button>
                        <el-button @click="resetClassRecord">重置</el-button>
                      </el-form-item>
                    </el-form>
                  </div>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <!-- 进度跟踪标签页 -->
          <el-tab-pane label="进度跟踪" name="progress">
            <div class="tab-content">
              <div class="content-header">
                <h3>📊 进度跟踪</h3>
                <p>监控学生学习进度，及时调整教学策略</p>
              </div>
              
              <div class="progress-section">
                <div class="progress-overview">
                  <h4>整体进度</h4>
                  <div class="progress-cards">
                    <div class="progress-card">
                      <div class="progress-title">课程完成度</div>
                      <el-progress 
                        :percentage="courseProgress.completion" 
                        :color="getProgressColor(courseProgress.completion)"
                      />
                      <div class="progress-detail">
                        {{ courseProgress.completedLessons }}/{{ courseProgress.totalLessons }} 课时
                      </div>
                    </div>
                    
                    <div class="progress-card">
                      <div class="progress-title">学生掌握度</div>
                      <el-progress 
                        :percentage="courseProgress.mastery" 
                        :color="getProgressColor(courseProgress.mastery)"
                      />
                      <div class="progress-detail">
                        基于测试和作业评估
                      </div>
                    </div>
                    
                    <div class="progress-card">
                      <div class="progress-title">时间进度</div>
                      <el-progress 
                        :percentage="courseProgress.timeProgress" 
                        :color="getProgressColor(courseProgress.timeProgress)"
                      />
                      <div class="progress-detail">
                        {{ courseProgress.usedTime }}/{{ courseProgress.totalTime }} 小时
                      </div>
                    </div>
                  </div>
                </div>
                
                <div class="progress-chart">
                  <h4>学习曲线</h4>
                  <div class="chart-container">
                    <!-- 这里可以集成图表组件 -->
                    <div class="chart-placeholder">
                      <p>学习进度图表</p>
                      <p>显示学生能力提升趋势</p>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <!-- 调整优化标签页 -->
          <el-tab-pane label="调整优化" name="optimization">
            <div class="tab-content">
              <div class="content-header">
                <h3>⚡ 调整优化</h3>
                <p>根据进度反馈，优化教学方案和策略</p>
              </div>
              
              <div class="optimization-section">
                <div class="feedback-analysis">
                  <h4>反馈分析</h4>
                  <div class="feedback-items">
                    <div v-for="feedback in feedbackList" :key="feedback.id" class="feedback-item">
                      <div class="feedback-header">
                        <span class="feedback-type">{{ feedback.type }}</span>
                        <span class="feedback-date">{{ formatDate(feedback.date) }}</span>
                      </div>
                      <div class="feedback-content">{{ feedback.content }}</div>
                      <div class="feedback-actions">
                        <el-button size="small" @click="respondToFeedback(feedback.id)">
                          回复反馈
                        </el-button>
                      </div>
                    </div>
                  </div>
                </div>
                
                <div class="plan-adjustment">
                  <h4>方案调整</h4>
                  <el-form :model="adjustmentForm" label-width="100px">
                    <el-form-item label="调整原因">
                      <el-input
                        v-model="adjustmentForm.reason"
                        type="textarea"
                        :rows="3"
                        placeholder="请说明调整教学方案的原因..."
                      />
                    </el-form-item>
                    
                    <el-form-item label="调整内容">
                      <el-input
                        v-model="adjustmentForm.content"
                        type="textarea"
                        :rows="4"
                        placeholder="详细描述调整内容..."
                      />
                    </el-form-item>
                    
                    <el-form-item label="预期效果">
                      <el-input
                        v-model="adjustmentForm.expectedEffect"
                        type="textarea"
                        :rows="3"
                        placeholder="预期达到的效果..."
                      />
                    </el-form-item>
                    
                    <el-form-item>
                      <el-button type="primary" @click="saveAdjustment">保存调整</el-button>
                      <el-button @click="notifyStudent">通知学生</el-button>
                    </el-form-item>
                  </el-form>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <!-- 完成总结标签页 -->
          <el-tab-pane label="完成总结" name="summary">
            <div class="tab-content">
              <div class="content-header">
                <h3>📋 完成总结</h3>
                <p>总结教学成果，记录经验和收获</p>
              </div>
              
              <div class="summary-section">
                <div class="achievement-summary">
                  <h4>教学成果</h4>
                  <div class="achievement-grid">
                    <div class="achievement-item">
                      <div class="achievement-icon">🎯</div>
                      <div class="achievement-title">教学目标达成</div>
                      <div class="achievement-desc">{{ achievementSummary.goalsAchieved }}/{{ achievementSummary.totalGoals }} 个目标</div>
                    </div>
                    <div class="achievement-item">
                      <div class="achievement-icon">📈</div>
                      <div class="achievement-title">学生能力提升</div>
                      <div class="achievement-desc">平均提升 {{ achievementSummary.averageImprovement }}%</div>
                    </div>
                    <div class="achievement-item">
                      <div class="achievement-icon">⭐</div>
                      <div class="achievement-title">学生满意度</div>
                      <div class="achievement-desc">{{ achievementSummary.satisfaction }}/5 分</div>
                    </div>
                  </div>
                </div>
                
                <div class="teaching-summary">
                  <h4>教学总结</h4>
                  <el-form :model="summaryForm" label-width="100px">
                    <el-form-item label="教学亮点">
                      <el-input
                        v-model="summaryForm.highlights"
                        type="textarea"
                        :rows="3"
                        placeholder="记录教学过程中的亮点..."
                      />
                    </el-form-item>
                    
                    <el-form-item label="教学难点">
                      <el-input
                        v-model="summaryForm.challenges"
                        type="textarea"
                        :rows="3"
                        placeholder="记录遇到的教学难点..."
                      />
                    </el-form-item>
                    
                    <el-form-item label="改进建议">
                      <el-input
                        v-model="summaryForm.improvements"
                        type="textarea"
                        :rows="3"
                        placeholder="对今后教学的改进建议..."
                      />
                    </el-form-item>
                    
                    <el-form-item label="经验收获">
                      <el-input
                        v-model="summaryForm.experience"
                        type="textarea"
                        :rows="4"
                        placeholder="总结教学经验和收获..."
                      />
                    </el-form-item>
                    
                    <el-form-item>
                      <el-button type="primary" @click="saveSummary">保存总结</el-button>
                      <el-button @click="exportSummary">导出总结</el-button>
                    </el-form-item>
                  </el-form>
                </div>
              </div>
            </div>
          </el-tab-pane>

          <!-- 获得评价标签页 -->
          <el-tab-pane label="获得评价" name="evaluation">
            <div class="tab-content">
              <div class="content-header">
                <h3>⭐ 获得评价</h3>
                <p>查看学生和家长的评价反馈，持续提升教学质量</p>
              </div>
              
              <div class="evaluation-section">
                <div class="evaluation-overview">
                  <h4>评价概览</h4>
                  <div class="evaluation-stats">
                    <div class="eval-stat-item">
                      <div class="eval-stat-number">{{ evaluationStats.averageRating }}</div>
                      <div class="eval-stat-label">平均评分</div>
                      <el-rate v-model="evaluationStats.averageRating" disabled />
                    </div>
                    <div class="eval-stat-item">
                      <div class="eval-stat-number">{{ evaluationStats.totalEvaluations }}</div>
                      <div class="eval-stat-label">总评价数</div>
                    </div>
                    <div class="eval-stat-item">
                      <div class="eval-stat-number">{{ evaluationStats.positiveRate }}%</div>
                      <div class="eval-stat-label">好评率</div>
                    </div>
                  </div>
                </div>
                
                <div class="evaluation-list">
                  <h4>评价列表</h4>
                  <div class="evaluation-items">
                    <div v-for="evaluation in evaluationList" :key="evaluation.id" class="evaluation-item">
                      <div class="evaluation-header">
                        <div class="evaluation-rating">
                          <el-rate v-model="evaluation.rating" disabled />
                          <span class="evaluation-date">{{ formatDate(evaluation.date) }}</span>
                        </div>
                        <div class="evaluation-author">{{ evaluation.author }}</div>
                      </div>
                      <div class="evaluation-content">{{ evaluation.content }}</div>
                      <div class="evaluation-tags">
                        <el-tag v-for="tag in evaluation.tags" :key="tag" size="small">
                          {{ tag }}
                        </el-tag>
                      </div>
                    </div>
                  </div>
                </div>
                
                <div class="improvement-suggestions">
                  <h4>改进建议</h4>
                  <div class="suggestions-list">
                    <div v-for="suggestion in improvementSuggestions" :key="suggestion.id" class="suggestion-item">
                      <div class="suggestion-content">{{ suggestion.content }}</div>
                      <div class="suggestion-status">
                        <el-tag :type="suggestion.status === 'implemented' ? 'success' : 'warning'">
                          {{ suggestion.status === 'implemented' ? '已实施' : '待实施' }}
                        </el-tag>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </div>
  </WorkLayout>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue';
import { ElMessage } from 'element-plus';
import WorkLayout from '@/components/WorkLayout.vue';

// 当前激活的标签页和步骤
const activeTab = ref('order');
const activeStep = ref(1);

// 接单管理数据
const totalOrders = ref(25);
const activeOrders = ref(8);
const completedOrders = ref(17);
const totalEarnings = ref(12500);

const recentOrders = ref([
  {
    id: 1,
    title: '高中数学函数专题辅导',
    studentName: '张同学',
    subject: '数学',
    grade: '高二',
    price: 200,
    status: 'active',
    acceptTime: new Date('2024-01-15')
  },
  {
    id: 2,
    title: '初中物理力学基础',
    studentName: '李同学',
    subject: '物理',
    grade: '初三',
    price: 180,
    status: 'pending',
    acceptTime: new Date('2024-01-14')
  }
]);

// 评估表单数据
const assessmentForm = reactive({
  basicLevel: 3,
  learningGoals: '',
  keyPoints: '',
  teachingMethods: [],
  expectedHours: 20
});

// 教学方案数据
const teachingPlan = reactive({
  courseName: '',
  objectives: '',
  outline: [
    { title: '第一章', content: '基础概念', hours: 2 },
    { title: '第二章', content: '核心理论', hours: 3 }
  ]
});

const resourceFiles = ref([]);

// 课程记录数据
const classRecord = reactive({
  topic: '',
  content: '',
  studentPerformance: 4,
  reflection: ''
});

const currentDate = ref(new Date());

// 进度跟踪数据
const courseProgress = reactive({
  completion: 65,
  completedLessons: 13,
  totalLessons: 20,
  mastery: 78,
  timeProgress: 60,
  usedTime: 24,
  totalTime: 40
});

// 反馈列表
const feedbackList = ref([
  {
    id: 1,
    type: '学生反馈',
    content: '希望增加一些实际应用案例',
    date: new Date('2024-01-10')
  },
  {
    id: 2,
    type: '家长反馈',
    content: '孩子学习积极性明显提高',
    date: new Date('2024-01-08')
  }
]);

// 调整表单
const adjustmentForm = reactive({
  reason: '',
  content: '',
  expectedEffect: ''
});

// 成果总结数据
const achievementSummary = reactive({
  goalsAchieved: 8,
  totalGoals: 10,
  averageImprovement: 25,
  satisfaction: 4.8
});

// 总结表单
const summaryForm = reactive({
  highlights: '',
  challenges: '',
  improvements: '',
  experience: ''
});

// 评价统计数据
const evaluationStats = reactive({
  averageRating: 4.8,
  totalEvaluations: 45,
  positiveRate: 96
});

// 评价列表
const evaluationList = ref([
  {
    id: 1,
    rating: 5,
    content: '老师教学非常认真，讲解清晰易懂，孩子进步很大！',
    author: '张同学家长',
    date: new Date('2024-01-12'),
    tags: ['教学认真', '讲解清晰', '效果显著']
  },
  {
    id: 2,
    rating: 5,
    content: '老师很有耐心，教学方法很适合我，学到了很多。',
    author: '李同学',
    date: new Date('2024-01-10'),
    tags: ['有耐心', '方法适合', '收获丰富']
  }
]);

// 改进建议
const improvementSuggestions = ref([
  {
    id: 1,
    content: '可以增加更多互动环节',
    status: 'implemented'
  },
  {
    id: 2,
    content: '建议提供更多练习题',
    status: 'pending'
  }
]);

// 方法
const getOrderStatusType = (status) => {
  const statusMap = {
    'active': 'success',
    'pending': 'warning',
    'completed': 'info'
  };
  return statusMap[status] || 'info';
};

const getOrderStatusText = (status) => {
  const statusMap = {
    'active': '进行中',
    'pending': '待开始',
    'completed': '已完成'
  };
  return statusMap[status] || status;
};

const formatDate = (date) => {
  if (!date) return '';
  const d = new Date(date);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};

const viewOrderDetail = (orderId) => {
  ElMessage.info(`查看订单详情: ${orderId}`);
};

const startTeaching = (orderId) => {
  ElMessage.success(`开始教学: ${orderId}`);
  activeTab.value = 'teaching';
  activeStep.value = 4;
};

const saveAssessment = () => {
  ElMessage.success('评估信息已保存');
};

const generatePlan = () => {
  ElMessage.success('教学方案已生成');
  activeTab.value = 'planning';
  activeStep.value = 3;
};

const addOutlineItem = () => {
  teachingPlan.outline.push({ title: '', content: '', hours: 1 });
};

const removeOutlineItem = (index) => {
  teachingPlan.outline.splice(index, 1);
};

const handleResourceChange = (file) => {
  resourceFiles.value.push(file);
};

const saveTeachingPlan = () => {
  ElMessage.success('教学方案已保存');
};

const previewPlan = () => {
  ElMessage.info('预览教学方案');
};

const hasClass = (date) => {
  return Math.random() > 0.7;
};

const saveClassRecord = () => {
  ElMessage.success('课程记录已保存');
};

const resetClassRecord = () => {
  Object.keys(classRecord).forEach(key => {
    if (key === 'studentPerformance') {
      classRecord[key] = 4;
    } else {
      classRecord[key] = '';
    }
  });
};

const getProgressColor = (percentage) => {
  if (percentage >= 80) return '#67c23a';
  if (percentage >= 60) return '#e6a23c';
  return '#f56c6c';
};

const respondToFeedback = (feedbackId) => {
  ElMessage.info(`回复反馈: ${feedbackId}`);
};

const saveAdjustment = () => {
  ElMessage.success('方案调整已保存');
};

const notifyStudent = () => {
  ElMessage.success('已通知学生');
};

const saveSummary = () => {
  ElMessage.success('教学总结已保存');
};

const exportSummary = () => {
  ElMessage.info('导出教学总结');
};

// 监听标签页变化，更新步骤
const updateStep = (tabName) => {
  const stepMap = {
    'order': 1,
    'assessment': 2,
    'planning': 3,
    'teaching': 4,
    'progress': 5,
    'optimization': 6,
    'summary': 7,
    'evaluation': 8
  };
  activeStep.value = stepMap[tabName] || 1;
};

// 监听标签页变化
watch(activeTab, (newTab) => {
  updateStep(newTab);
});

onMounted(() => {
  updateStep(activeTab.value);
});
</script>

<style scoped>
.teacher-workflow-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.breadcrumb-section {
  margin-bottom: 20px;
  padding: 15px 0;
  border-bottom: 1px solid #f0f0f0;
}

.hero-section {
  background: linear-gradient(135deg, #52c41a 0%, #389e0d 100%);
  padding: 60px 20px;
  border-radius: 12px;
  margin-bottom: 30px;
  color: white;
  text-align: center;
  position: relative;
  overflow: hidden;
}

.hero-section::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: radial-gradient(circle at 25% 25%, rgba(255,255,255,0.15) 0%, transparent 50%);
  z-index: 1;
}

.header-content {
  position: relative;
  z-index: 2;
}

.page-title {
  font-size: 42px;
  font-weight: bold;
  margin-bottom: 15px;
  text-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.page-subtitle {
  font-size: 20px;
  color: rgba(255, 255, 255, 0.9);
  margin-bottom: 10px;
}

.header-brief {
  font-size: 16px;
  color: rgba(255, 255, 255, 0.8);
  margin-top: 5px;
  font-weight: 500;
}

.process-overview {
  background-color: #f8f9fa;
  padding: 30px;
  border-radius: 12px;
  margin-bottom: 30px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
}

.tabs-container {
  background-color: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.05);
  overflow: hidden;
}

.workflow-tabs {
  border: none;
}

.tab-content {
  padding: 30px;
}

.content-header {
  text-align: center;
  margin-bottom: 30px;
}

.content-header h3 {
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin-bottom: 10px;
}

.content-header p {
  font-size: 16px;
  color: #666;
}

/* 接单管理样式 */
.order-section {
  display: grid;
  gap: 30px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.stat-item {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
}

.stat-number {
  font-size: 28px;
  font-weight: bold;
  color: #52c41a;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.order-cards {
  display: grid;
  gap: 20px;
}

.order-card {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 20px;
  border: 1px solid #e9ecef;
}

.order-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.order-header h5 {
  margin: 0;
  color: #333;
}

.order-info p {
  margin: 8px 0;
  color: #666;
}

.order-actions {
  display: flex;
  gap: 10px;
  margin-top: 15px;
}

/* 评估表单样式 */
.assessment-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.form-tip {
  margin-left: 10px;
  color: #999;
  font-size: 12px;
}

/* 教学方案样式 */
.planning-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.outline-items {
  margin-bottom: 15px;
}

.outline-item {
  display: grid;
  grid-template-columns: 1fr 2fr 100px 80px;
  gap: 10px;
  align-items: center;
  margin-bottom: 10px;
  padding: 10px;
  background-color: white;
  border-radius: 4px;
}

/* 教学记录样式 */
.teaching-section {
  display: grid;
  gap: 30px;
}

.class-schedule {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.calendar-cell {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  position: relative;
}

.class-indicator {
  position: absolute;
  bottom: 2px;
  font-size: 12px;
}

.class-records {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

/* 进度跟踪样式 */
.progress-section {
  display: grid;
  gap: 30px;
}

.progress-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.progress-card {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  border: 1px solid #e9ecef;
}

.progress-title {
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

.progress-detail {
  margin-top: 10px;
  color: #666;
  font-size: 14px;
}

.chart-container {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 40px;
  text-align: center;
}

.chart-placeholder {
  color: #999;
}

/* 调整优化样式 */
.optimization-section {
  display: grid;
  gap: 30px;
}

.feedback-items {
  margin-top: 20px;
}

.feedback-item {
  background-color: white;
  border-radius: 8px;
  padding: 15px;
  margin-bottom: 15px;
  border: 1px solid #e9ecef;
}

.feedback-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 10px;
}

.feedback-type {
  background-color: #e6f7ff;
  color: #1890ff;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.feedback-date {
  color: #999;
  font-size: 12px;
}

.feedback-content {
  color: #333;
  margin-bottom: 10px;
}

.plan-adjustment {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

/* 完成总结样式 */
.summary-section {
  display: grid;
  gap: 30px;
}

.achievement-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.achievement-item {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
  border: 1px solid #e9ecef;
}

.achievement-icon {
  font-size: 32px;
  margin-bottom: 10px;
}

.achievement-title {
  font-weight: bold;
  color: #333;
  margin-bottom: 8px;
}

.achievement-desc {
  font-size: 14px;
  color: #666;
}

.teaching-summary {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

/* 评价样式 */
.evaluation-section {
  display: grid;
  gap: 30px;
}

.evaluation-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.eval-stat-item {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
  border: 1px solid #e9ecef;
}

.eval-stat-number {
  font-size: 28px;
  font-weight: bold;
  color: #52c41a;
  margin-bottom: 8px;
}

.eval-stat-label {
  font-size: 14px;
  color: #666;
  margin-bottom: 10px;
}

.evaluation-items {
  margin-top: 20px;
}

.evaluation-item {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 15px;
  border: 1px solid #e9ecef;
}

.evaluation-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.evaluation-rating {
  display: flex;
  align-items: center;
  gap: 10px;
}

.evaluation-date {
  color: #999;
  font-size: 12px;
}

.evaluation-author {
  font-weight: bold;
  color: #333;
}

.evaluation-content {
  color: #333;
  margin-bottom: 15px;
  line-height: 1.6;
}

.evaluation-tags {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.suggestions-list {
  margin-top: 20px;
}

.suggestion-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: white;
  border-radius: 8px;
  padding: 15px;
  margin-bottom: 10px;
  border: 1px solid #e9ecef;
}

.suggestion-content {
  color: #333;
  flex: 1;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .hero-section {
    padding: 40px 20px;
  }
  
  .page-title {
    font-size: 32px;
  }
  
  .process-overview {
    padding: 20px;
  }
  
  .tab-content {
    padding: 20px;
  }
  
  .stats-grid {
    grid-template-columns: 1fr;
  }
  
  .progress-cards {
    grid-template-columns: 1fr;
  }
  
  .achievement-grid {
    grid-template-columns: 1fr;
  }
  
  .evaluation-stats {
    grid-template-columns: 1fr;
  }
  
  .outline-item {
    grid-template-columns: 1fr;
    gap: 5px;
  }
}
</style>
