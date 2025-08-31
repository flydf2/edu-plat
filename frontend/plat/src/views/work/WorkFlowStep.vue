<template>
  <WorkLayout>
    <div class="workflow-step-container">
      <!-- 步骤头部 -->
      <div class="step-header">
        <div class="step-info">
          <h2 class="step-title">{{ currentStepInfo.title }}</h2>
          <p class="step-description">{{ currentStepInfo.description }}</p>
        </div>
        <div class="step-navigation">
          <el-button 
            :disabled="currentStep <= 1" 
            @click="goToPreviousStep"
            icon="ArrowLeft"
            size="small"
          >
            上一步
          </el-button>
          <el-button 
            type="primary" 
            :disabled="currentStep >= 8" 
            @click="goToNextStep"
            icon="ArrowRight"
            size="small"
          >
            下一步
          </el-button>
        </div>
      </div>

      <!-- 步骤内容 -->
      <div class="step-content">
        <!-- 浏览任务步骤 -->
        <div v-if="currentStep === 1" class="step-browse">
          <div class="task-categories">
            <h3>任务分类</h3>
            <div class="category-grid">
              <div class="category-card" @click="selectCategory('tutoring')">
                <div class="category-icon">👨‍🏫</div>
                <div class="category-title">家教需求</div>
                <div class="category-desc">学生发布的学习需求</div>
              </div>
              <div class="category-card" @click="selectCategory('teaching')">
                <div class="category-icon">🎓</div>
                <div class="category-title">教学提供</div>
                <div class="category-desc">教师提供的教学服务</div>
              </div>
              <div class="category-card" @click="selectCategory('special')">
                <div class="category-icon">⭐</div>
                <div class="category-title">特色项目</div>
                <div class="category-desc">青苗计划、破茧计划等</div>
              </div>
            </div>
          </div>

          <div class="task-list">
            <h3>推荐任务</h3>
            <div class="task-items">
              <div v-for="task in recommendedTasks" :key="task.id" class="task-item" @click="selectTask(task)">
                <div class="task-header">
                  <h4>{{ task.title }}</h4>
                  <el-tag :type="task.task_type === 'tutoring_request' ? 'primary' : 'success'">
                    {{ task.task_type === 'tutoring_request' ? '家教需求' : '教学提供' }}
                  </el-tag>
                </div>
                <p class="task-desc">{{ task.description }}</p>
                <div class="task-meta">
                  <span class="subject">{{ task.subject }}</span>
                  <span class="grade">{{ task.grade }}</span>
                  <span class="price">¥{{ task.price?.amount }}/{{ task.price?.unit === 'per_hour' ? '小时' : '次' }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 筛选匹配步骤 -->
        <div v-if="currentStep === 2" class="step-filter">
          <div class="filter-form">
            <h3>智能筛选</h3>
            <el-form :model="filterForm" label-width="100px">
              <el-row :gutter="20">
                <el-col :span="12">
                  <el-form-item label="关键词">
                    <el-input v-model="filterForm.keyword" placeholder="搜索任务标题或描述" />
                  </el-form-item>
                </el-col>
                <el-col :span="12">
                  <el-form-item label="任务类型">
                    <el-select v-model="filterForm.task_type" placeholder="选择任务类型">
                      <el-option label="全部" value="" />
                      <el-option label="家教需求" value="tutoring_request" />
                      <el-option label="教学提供" value="teaching_offer" />
                    </el-select>
                  </el-form-item>
                </el-col>
              </el-row>
              
              <el-row :gutter="20">
                <el-col :span="12">
                  <el-form-item label="学科">
                    <el-select v-model="filterForm.subject" placeholder="选择学科">
                      <el-option label="全部" value="" />
                      <el-option label="数学" value="数学" />
                      <el-option label="语文" value="语文" />
                      <el-option label="英语" value="英语" />
                      <el-option label="物理" value="物理" />
                      <el-option label="化学" value="化学" />
                    </el-select>
                  </el-form-item>
                </el-col>
                <el-col :span="12">
                  <el-form-item label="年级">
                    <el-select v-model="filterForm.grade" placeholder="选择年级">
                      <el-option label="全部" value="" />
                      <el-option label="小学" value="小学" />
                      <el-option label="初中" value="初中" />
                      <el-option label="高中" value="高中" />
                      <el-option label="大学" value="大学" />
                    </el-select>
                  </el-form-item>
                </el-col>
              </el-row>
              
              <el-form-item>
                <el-button type="primary" @click="applyFilter">应用筛选</el-button>
                <el-button @click="resetFilter">重置</el-button>
              </el-form-item>
            </el-form>
          </div>

          <div v-if="filteredTasks.length > 0" class="filter-results">
            <h3>筛选结果 ({{ filteredTasks.length }})</h3>
            <div class="task-items">
              <div v-for="task in filteredTasks" :key="task.id" class="task-item" @click="selectTask(task)">
                <div class="task-header">
                  <h4>{{ task.title }}</h4>
                  <el-tag :type="task.task_type === 'tutoring_request' ? 'primary' : 'success'">
                    {{ task.task_type === 'tutoring_request' ? '家教需求' : '教学提供' }}
                  </el-tag>
                </div>
                <p class="task-desc">{{ task.description }}</p>
                <div class="task-meta">
                  <span class="subject">{{ task.subject }}</span>
                  <span class="grade">{{ task.grade }}</span>
                  <span class="price">¥{{ task.price?.amount }}/{{ task.price?.unit === 'per_hour' ? '小时' : '次' }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 查看详情步骤 -->
        <div v-if="currentStep === 3" class="step-detail">
          <div v-if="selectedTask.id" class="task-detail">
            <h3>任务详情</h3>
            <div class="task-card">
              <div class="task-header">
                <h4>{{ selectedTask.title }}</h4>
                <div class="task-meta">
                  <el-tag :type="selectedTask.task_type === 'tutoring_request' ? 'primary' : 'success'">
                    {{ selectedTask.task_type === 'tutoring_request' ? '家教需求' : '教学提供' }}
                  </el-tag>
                  <el-tag size="small">{{ selectedTask.subject }}</el-tag>
                  <el-tag size="small" type="info">{{ selectedTask.grade }}</el-tag>
                </div>
              </div>
              
              <div class="task-body">
                <p class="task-description">{{ selectedTask.description }}</p>
                
                <div class="task-info-grid">
                  <div class="info-item">
                    <span class="label">价格：</span>
                    <span class="value">¥{{ selectedTask.price?.amount }}/{{ selectedTask.price?.unit === 'per_hour' ? '小时' : '次' }}</span>
                  </div>
                  <div class="info-item">
                    <span class="label">地点：</span>
                    <span class="value">{{ selectedTask.location?.address }}</span>
                  </div>
                  <div class="info-item">
                    <span class="label">时间：</span>
                    <span class="value">{{ formatSchedule(selectedTask.schedule) }}</span>
                  </div>
                  <div class="info-item">
                    <span class="label">要求：</span>
                    <span class="value">{{ selectedTask.requirements }}</span>
                  </div>
                </div>
              </div>
            </div>
            
            <div class="action-buttons">
              <el-button type="primary" @click="proceedToApply">继续申请</el-button>
              <el-button @click="goBackToBrowse">返回浏览</el-button>
            </div>
          </div>

          <div v-else class="no-task-selected">
            <el-empty description="请先选择一个任务查看详情">
              <el-button type="primary" @click="goToStep(1)">去浏览任务</el-button>
            </el-empty>
          </div>
        </div>

        <!-- 提交申请步骤 -->
        <div v-if="currentStep === 4" class="step-apply">
          <div v-if="selectedTask.id" class="application-form">
            <h3>申请提交</h3>
            <el-form :model="applicationForm" :rules="applicationRules" ref="applicationFormRef" label-width="120px">
              <el-form-item label="申请理由" prop="message">
                <el-input
                  v-model="applicationForm.message"
                  type="textarea"
                  :rows="4"
                  placeholder="请详细说明您为什么适合这个任务，您的优势是什么..."
                />
              </el-form-item>
              
              <el-form-item label="相关经验" prop="experience">
                <el-input
                  v-model="applicationForm.experience"
                  type="textarea"
                  :rows="3"
                  placeholder="请描述您的相关教学经验..."
                />
              </el-form-item>
              
              <el-form-item label="期望价格" prop="price_offer">
                <el-input v-model="applicationForm.price_offer" placeholder="请输入您的期望价格">
                  <template #append>元/{{ selectedTask.price?.unit === 'per_hour' ? '小时' : '次' }}</template>
                </el-input>
              </el-form-item>
              
              <el-form-item label="联系方式" prop="contact">
                <el-input v-model="applicationForm.contact" placeholder="请输入您的联系电话或微信" />
              </el-form-item>
              
              <el-form-item>
                <el-button type="primary" @click="submitApplication">提交申请</el-button>
                <el-button @click="saveDraft">保存草稿</el-button>
              </el-form-item>
            </el-form>
          </div>

          <div v-else class="no-task-selected">
            <el-empty description="请先选择一个任务进行申请">
              <el-button type="primary" @click="goToStep(3)">选择任务</el-button>
            </el-empty>
          </div>
        </div>

        <!-- 等待回复步骤 -->
        <div v-if="currentStep === 5" class="step-waiting">
          <div class="waiting-status">
            <h3>等待回复</h3>
            <div class="status-timeline">
              <div class="timeline-item active">
                <div class="timeline-dot"></div>
                <div class="timeline-content">
                  <div class="timeline-title">申请提交成功</div>
                  <div class="timeline-desc">您的申请已成功提交，等待审核中</div>
                  <div class="timeline-time">{{ formatDate(new Date()) }}</div>
                </div>
              </div>
              
              <div class="timeline-item">
                <div class="timeline-dot"></div>
                <div class="timeline-content">
                  <div class="timeline-title">任务发布者查看</div>
                  <div class="timeline-desc">任务发布者正在查看您的申请</div>
                  <div class="timeline-time">预计1-3天</div>
                </div>
              </div>
              
              <div class="timeline-item">
                <div class="timeline-dot"></div>
                <div class="timeline-content">
                  <div class="timeline-title">收到回复</div>
                  <div class="timeline-desc">任务发布者将回复您的申请</div>
                  <div class="timeline-time">等待中...</div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 确认合作步骤 -->
        <div v-if="currentStep === 6" class="step-confirm">
          <div class="cooperation-form">
            <h3>合作确认</h3>
            <el-form :model="cooperationForm" label-width="120px">
              <el-form-item label="合作时间">
                <el-date-picker
                  v-model="cooperationForm.startDate"
                  type="daterange"
                  range-separator="至"
                  start-placeholder="开始日期"
                  end-placeholder="结束日期"
                />
              </el-form-item>
              
              <el-form-item label="上课时间">
                <el-time-picker
                  v-model="cooperationForm.classTime"
                  placeholder="选择上课时间"
                  format="HH:mm"
                />
              </el-form-item>
              
              <el-form-item label="课程频率">
                <el-select v-model="cooperationForm.frequency" placeholder="选择课程频率">
                  <el-option label="每周一次" value="weekly" />
                  <el-option label="每周两次" value="twice_weekly" />
                  <el-option label="每周三次" value="thrice_weekly" />
                  <el-option label="灵活安排" value="flexible" />
                </el-select>
              </el-form-item>
              
              <el-form-item label="最终价格">
                <el-input v-model="cooperationForm.finalPrice" placeholder="确认最终价格">
                  <template #append>元/次</template>
                </el-input>
              </el-form-item>
              
              <el-form-item>
                <el-button type="primary" @click="confirmCooperation">确认合作</el-button>
                <el-button @click="negotiateTerms">协商条款</el-button>
              </el-form-item>
            </el-form>
          </div>
        </div>

        <!-- 开始工作步骤 -->
        <div v-if="currentStep === 7" class="step-working">
          <div class="work-schedule">
            <h3>工作安排</h3>
            <div class="schedule-calendar">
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
          </div>
          
          <div class="work-tools">
            <h3>工作工具</h3>
            <div class="tools-grid">
              <div class="tool-item">
                <div class="tool-icon">📝</div>
                <div class="tool-title">课程记录</div>
                <el-button size="small" @click="openCourseRecord">记录课程</el-button>
              </div>
              <div class="tool-item">
                <div class="tool-icon">📊</div>
                <div class="tool-title">进度跟踪</div>
                <el-button size="small" @click="trackProgress">查看进度</el-button>
              </div>
              <div class="tool-item">
                <div class="tool-icon">💬</div>
                <div class="tool-title">沟通交流</div>
                <el-button size="small" @click="openChat">开始聊天</el-button>
              </div>
            </div>
          </div>
        </div>

        <!-- 完成评价步骤 -->
        <div v-if="currentStep === 8" class="step-evaluation">
          <div class="evaluation-form">
            <h3>完成评价</h3>
            <el-form :model="evaluationForm" label-width="100px">
              <el-form-item label="整体评分">
                <el-rate v-model="evaluationForm.overallRating" />
              </el-form-item>
              
              <el-form-item label="教学质量">
                <el-rate v-model="evaluationForm.teachingQuality" />
              </el-form-item>
              
              <el-form-item label="沟通效果">
                <el-rate v-model="evaluationForm.communication" />
              </el-form-item>
              
              <el-form-item label="评价内容">
                <el-input
                  v-model="evaluationForm.comment"
                  type="textarea"
                  :rows="4"
                  placeholder="请分享您的工作体验和感受..."
                />
              </el-form-item>
              
              <el-form-item>
                <el-button type="primary" @click="submitEvaluation">提交评价</el-button>
                <el-button @click="saveEvaluationDraft">保存草稿</el-button>
              </el-form-item>
            </el-form>
          </div>
        </div>
      </div>

      <!-- 步骤进度 -->
      <div class="step-progress">
        <el-progress 
          :percentage="(currentStep / 8) * 100" 
          :stroke-width="8"
          color="#409eff"
        />
        <div class="progress-text">
          第 {{ currentStep }} 步 / 共 8 步
        </div>
      </div>
    </div>
  </WorkLayout>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import WorkLayout from '@/components/WorkLayout.vue';

// 路由相关
const route = useRoute();
const router = useRouter();

// 当前步骤
const currentStep = ref(1);

// 工作流步骤配置
const workflowSteps = [
  { name: 'browse', title: '浏览任务', description: '发现机会' },
  { name: 'filter', title: '筛选匹配', description: '找到合适' },
  { name: 'detail', title: '查看详情', description: '了解要求' },
  { name: 'apply', title: '提交申请', description: '表达意向' },
  { name: 'waiting', title: '等待回复', description: '耐心等待' },
  { name: 'confirm', title: '确认合作', description: '达成协议' },
  { name: 'working', title: '开始工作', description: '提供服务' },
  { name: 'evaluation', title: '完成评价', description: '收获反馈' }
];

// 计算属性：当前步骤信息
const currentStepInfo = computed(() => {
  return workflowSteps[currentStep.value - 1];
});

// 表单数据
const filterForm = ref({
  keyword: '',
  task_type: '',
  subject: '',
  grade: '',
  price_min: '',
  price_max: '',
  sort_by: 'created_at_desc'
});

const applicationForm = ref({
  message: '',
  experience: '',
  price_offer: '',
  contact: ''
});

const cooperationForm = ref({
  startDate: '',
  classTime: '',
  frequency: '',
  finalPrice: ''
});

const evaluationForm = ref({
  overallRating: 5,
  teachingQuality: 5,
  communication: 5,
  comment: '',
  suggestions: ''
});

// 其他数据
const selectedTask = ref({});
const recommendedTasks = ref([]);
const filteredTasks = ref([]);
const currentDate = ref(new Date());

// 表单验证规则
const applicationRules = {
  message: [{ required: true, message: '请填写申请理由', trigger: 'blur' }],
  experience: [{ required: true, message: '请填写相关经验', trigger: 'blur' }],
  price_offer: [{ required: true, message: '请填写期望价格', trigger: 'blur' }],
  contact: [{ required: true, message: '请填写联系方式', trigger: 'blur' }]
};

// 表单引用
const applicationFormRef = ref();

// 方法
const selectCategory = (category) => {
  ElMessage.success(`选择${category}分类`);
};

const selectTask = (task) => {
  selectedTask.value = task;
  ElMessage.success('已选择任务');
};

const applyFilter = () => {
  ElMessage.success('筛选条件已应用');
};

const resetFilter = () => {
  Object.keys(filterForm.value).forEach(key => {
    filterForm.value[key] = '';
  });
  filterForm.value.sort_by = 'created_at_desc';
  filteredTasks.value = [];
  ElMessage.success('筛选条件已重置');
};

const proceedToApply = () => {
  if (selectedTask.value.id) {
    currentStep.value = 4;
    ElMessage.success('进入申请步骤');
  } else {
    ElMessage.warning('请先选择一个任务');
  }
};

const goBackToBrowse = () => {
  currentStep.value = 1;
  selectedTask.value = {};
  ElMessage.info('返回浏览步骤');
};

const submitApplication = () => {
  if (!applicationFormRef.value) return;
  
  applicationFormRef.value.validate((valid) => {
    if (valid) {
      ElMessage.success('申请提交成功！');
      currentStep.value = 5;
    } else {
      ElMessage.error('请完善申请信息');
    }
  });
};

const saveDraft = () => {
  ElMessage.success('草稿已保存');
};

const confirmCooperation = () => {
  ElMessage.success('合作确认成功！');
  currentStep.value = 7;
};

const negotiateTerms = () => {
  ElMessage.info('请与对方协商具体条款');
};

const openCourseRecord = () => {
  ElMessage.info('打开课程记录功能');
};

const trackProgress = () => {
  ElMessage.info('打开进度跟踪功能');
};

const openChat = () => {
  ElMessage.info('打开聊天功能');
};

const submitEvaluation = () => {
  ElMessage.success('评价提交成功！');
};

const saveEvaluationDraft = () => {
  ElMessage.success('评价草稿已保存');
};

const hasClass = (date) => {
  return Math.random() > 0.7;
};

const formatDate = (date) => {
  if (!date) return '';
  const d = new Date(date);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};

const formatSchedule = (schedule) => {
  if (!schedule) return '灵活安排';
  return `${schedule.start_date} 至 ${schedule.end_date}，${schedule.duration}分钟/次，${schedule.frequency}`;
};

const goToStep = (stepNumber) => {
  if (stepNumber >= 1 && stepNumber <= 8) {
    currentStep.value = stepNumber;
  }
};

const goToPreviousStep = () => {
  if (currentStep.value > 1) {
    currentStep.value--;
  }
};

const goToNextStep = () => {
  if (currentStep.value < 8) {
    currentStep.value++;
  }
};

// 监听路由参数变化
onMounted(() => {
  const stepParam = route.params.step;
  if (stepParam) {
    const stepIndex = workflowSteps.findIndex(step => step.name === stepParam);
    if (stepIndex !== -1) {
      currentStep.value = stepIndex + 1;
    }
  }
  
  // 加载模拟数据
  loadMockData();
});

// 加载模拟数据
const loadMockData = () => {
  recommendedTasks.value = [
    {
      id: 1,
      title: '高中数学辅导',
      description: '需要高中数学辅导，重点是函数和导数',
      task_type: 'tutoring_request',
      subject: '数学',
      grade: '高二',
      price: { amount: 200, unit: 'per_hour' }
    },
    {
      id: 2,
      title: '英语口语训练',
      description: '提高英语口语表达能力，适合初中生',
      task_type: 'teaching_offer',
      subject: '英语',
      grade: '初中',
      price: { amount: 150, unit: 'per_hour' }
    }
  ];
  
  filteredTasks.value = [...recommendedTasks.value];
};
</script>

<style scoped>
.workflow-step-container {
  padding: 20px;
  max-width: 1000px;
  margin: 0 auto;
}

.step-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.step-info h2 {
  margin: 0 0 10px 0;
  color: #333;
}

.step-description {
  margin: 0;
  color: #666;
}

.step-navigation {
  display: flex;
  gap: 10px;
}

.step-content {
  margin-bottom: 30px;
}

/* 任务分类样式 */
.category-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.category-card {
  background: linear-gradient(135deg, #f0f9ff 0%, #e6f7ff 100%);
  border: 1px solid #d9ecff;
  border-radius: 12px;
  padding: 25px;
  text-align: center;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}

.category-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 8px 25px rgba(56, 161, 243, 0.15);
}

.category-icon {
  font-size: 48px;
  margin-bottom: 15px;
}

.category-title {
  font-size: 18px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 10px;
}

.category-desc {
  font-size: 14px;
  color: #666;
}

/* 任务列表样式 */
.task-items {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.task-item {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 15px;
  border: 1px solid #e9ecef;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}

.task-item:hover {
  transform: translateY(-3px);
  box-shadow: 0 4px 15px rgba(0,0,0,0.08);
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.task-header h4 {
  margin: 0;
  color: #333;
}

.task-desc {
  color: #666;
  margin-bottom: 10px;
  line-height: 1.5;
}

.task-meta {
  display: flex;
  gap: 15px;
  font-size: 14px;
  color: #999;
}

.task-meta .subject,
.task-meta .grade {
  color: #666;
}

.task-meta .price {
  color: #409eff;
  font-weight: bold;
}

/* 任务详情样式 */
.task-detail {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
  border: 1px solid #e9ecef;
}

.task-card {
  margin-bottom: 20px;
}

.task-info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 15px;
  margin-top: 20px;
}

.info-item {
  display: flex;
  justify-content: space-between;
  padding: 10px;
  background-color: white;
  border-radius: 6px;
  border: 1px solid #e9ecef;
}

.info-item .label {
  font-weight: 500;
  color: #333;
}

.info-item .value {
  color: #666;
}

/* 时间线样式 */
.status-timeline {
  position: relative;
  padding-left: 30px;
}

.timeline-item {
  position: relative;
  margin-bottom: 30px;
}

.timeline-item::before {
  content: '';
  position: absolute;
  left: -30px;
  top: 0;
  width: 2px;
  height: 100%;
  background-color: #e9ecef;
}

.timeline-item:last-child::before {
  display: none;
}

.timeline-dot {
  position: absolute;
  left: -36px;
  top: 5px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background-color: #e9ecef;
  border: 3px solid white;
}

.timeline-item.active .timeline-dot {
  background-color: #409eff;
}

.timeline-content {
  margin-left: 20px;
}

.timeline-title {
  font-size: 16px;
  font-weight: bold;
  color: #333;
  margin-bottom: 5px;
}

.timeline-desc {
  font-size: 14px;
  color: #666;
  margin-bottom: 5px;
}

.timeline-time {
  font-size: 12px;
  color: #999;
}

/* 工作工具样式 */
.tools-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.tool-item {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
  border: 1px solid #e9ecef;
}

.tool-icon {
  font-size: 32px;
  margin-bottom: 10px;
}

.tool-title {
  font-weight: bold;
  color: #333;
  margin-bottom: 15px;
}

/* 步骤进度样式 */
.step-progress {
  text-align: center;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.progress-text {
  margin-top: 10px;
  color: #666;
  font-size: 14px;
}

/* 操作按钮样式 */
.action-buttons {
  display: flex;
  gap: 15px;
  justify-content: center;
  margin-top: 20px;
}

/* 无任务选择状态样式 */
.no-task-selected {
  text-align: center;
  padding: 60px 20px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .step-header {
    flex-direction: column;
    gap: 20px;
    text-align: center;
  }
  
  .category-grid {
    grid-template-columns: 1fr;
  }
  
  .task-info-grid {
    grid-template-columns: 1fr;
  }
  
  .tools-grid {
    grid-template-columns: 1fr;
  }
  
  .action-buttons {
    flex-direction: column;
    align-items: center;
  }
}
</style>
