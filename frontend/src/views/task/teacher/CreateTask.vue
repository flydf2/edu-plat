<template>
  <div class="create-task-page">
    <div class="container">
      <div class="page-header">
        <h1>{{ isEditMode ? '编辑教学任务' : '发布教学任务' }}</h1>
        <p>分步骤填写教学任务信息</p>
        
        <!-- 完整流程步骤指示器 -->
        <div class="complete-process-steps">
          <el-steps :active="getCompleteProcessStep()" finish-status="success" align-center size="small">
            <el-step title="填写信息" description="填写任务基本信息" />
            <el-step title="发布任务" description="提交任务等待审核" />
            <el-step title="等待申请" description="学生查看并提交申请" />
            <el-step title="审核申请" description="审核学生申请资质" />
            <el-step title="确认合作" description="双方确认合作细节" />
            <el-step title="开始教学" description="按约定时间上课" />
            <el-step title="完成结算" description="课程完成资金结算" />
          </el-steps>
          <div class="process-description">
            <p>当前阶段：<strong>{{ getCurrentProcessDescription() }}</strong></p>
          </div>
        </div>
        
        <div class="header-actions">
          <el-dropdown @command="handleAutoFill" trigger="click">
            <el-button 
              type="info" 
              size="small" 
              :disabled="loading"
            >
              <el-icon><MagicStick /></el-icon>
              自动填写表单
              <el-icon class="el-icon--right"><ArrowDown /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="basic">基础测试数据</el-dropdown-item>
                <el-dropdown-item command="advanced">高级测试数据</el-dropdown-item>
                <el-dropdown-item command="online">线上教学数据</el-dropdown-item>
                <el-dropdown-item command="offline">线下教学数据</el-dropdown-item>
                <el-dropdown-item command="group">小班教学数据</el-dropdown-item>
                <el-dropdown-item command="custom">自定义数据</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
          <el-button 
            type="warning" 
            size="small" 
            @click="clearForm"
            :disabled="loading"
          >
            <el-icon><Delete /></el-icon>
            清空表单
          </el-button>
        </div>
      </div>

      <div class="task-form-container">
        <!-- 加载状态 -->
        <div v-if="loading" class="loading-container">
          <el-loading :fullscreen="false" />
          <p>加载中...</p>
        </div>

        <!-- 错误提示 -->
        <div v-if="errorMessage" class="error-message">
          <el-alert :message="errorMessage" type="error" show-icon closable @close="errorMessage = ''" />
        </div>

        <el-card class="task-card">
          <template #header>
            <div class="card-header">
              <span>{{ isEditMode ? '编辑教学任务' : '教学任务发布' }}</span>
            </div>
          </template>

          <!-- 步骤导航 -->
          <el-steps :active="activeStep" class="mb-6">
            <el-step title="学科与内容" />
            <el-step title="时间安排" />
            <el-step title="服务范围" />
            <el-step title="收费标准" />
            <el-step title="教学承诺" />
          </el-steps>

          <!-- 步骤内容 -->
          <div v-if="activeStep === 0" class="step-content">
            <el-form
              :model="taskForm"
              ref="taskFormRef"
              :rules="step1Rules"
              label-width="120px"
              class="task-form"
              :disabled="loading"
            >
              <el-form-item label="任务标题" prop="title">
                <el-input v-model="taskForm.title" placeholder="请输入任务标题" />
              </el-form-item>

              <el-form-item label="任务类型" prop="task_type">
                <el-select v-model="taskForm.task_type" placeholder="请选择任务类型">
                  <el-option v-for="type in taskTypes" :key="type.value" :label="type.label" :value="type.value"></el-option>
                </el-select>
              </el-form-item>
              
              <el-form-item label="授课类型" prop="teach_type">
                <el-select v-model="taskForm.teach_type" placeholder="请选择授课类型">
                  <el-option v-for="type in teachTypes" :key="type.value" :label="type.label" :value="type.value"></el-option>
                </el-select>
              </el-form-item>
              
              <el-form-item label="课程类型" prop="course_type">
                <el-select v-model="taskForm.course_type" placeholder="请选择课程类型">
                  <el-option v-for="type in courseTypes" :key="type.value" :label="type.label" :value="type.value"></el-option>
                </el-select>
              </el-form-item>
              <el-form-item label="学生数量" prop="student_count">
                <el-input-number 
                  v-model="taskForm.student_count" 
                  :min="1" 
                  :max="10" 
                  placeholder="请输入学生数量"
                  :disabled="taskForm.teach_type === 'one_on_one'"
                  :title="taskForm.teach_type === 'one_on_one' ? '一对一课程学生数量固定为1' : ''"
                />
                <span class="unit">人</span>
                <div v-if="taskForm.teach_type === 'one_on_one'" class="field-tip">
                  <el-text size="small" type="info">一对一课程学生数量固定为1人</el-text>
                </div>
              </el-form-item>

              <el-form-item label="教学科目" prop="subject">
                <el-select v-model="taskForm.subject" placeholder="请选择教学科目">
                  <el-option v-for="subject in subjects" :key="subject.value" :label="subject.label" :value="subject.value"></el-option>
                </el-select>
              </el-form-item>

              <el-form-item label="教学难度" prop="level">
                <el-select v-model="taskForm.level" placeholder="请选择教学难度">
                  <el-option label="初级" value="beginner"></el-option>
                  <el-option label="中级" value="intermediate"></el-option>
                  <el-option label="高级" value="advanced"></el-option>
                </el-select>
              </el-form-item>

              <el-form-item label="学生年级" prop="grade">
                <el-select v-model="taskForm.grade" placeholder="请选择学生年级">
                  <el-option label="小学一年级" value="grade1"></el-option>
                  <el-option label="小学二年级" value="grade2"></el-option>
                  <el-option label="小学三年级" value="grade3"></el-option>
                  <el-option label="小学四年级" value="grade4"></el-option>
                  <el-option label="小学五年级" value="grade5"></el-option>
                  <el-option label="小学六年级" value="grade6"></el-option>
                  <el-option label="初中一年级" value="grade7"></el-option>
                  <el-option label="初中二年级" value="grade8"></el-option>
                  <el-option label="初中三年级" value="grade9"></el-option>
                  <el-option label="高中一年级" value="grade10"></el-option>
                  <el-option label="高中二年级" value="grade11"></el-option>
                  <el-option label="高中三年级" value="grade12"></el-option>
                  <el-option label="大学及以上" value="university"></el-option>
                  <el-option label="成人教育" value="adult"></el-option>
                </el-select>
              </el-form-item>

              <el-form-item label="任务描述" prop="description">
                <el-input
                  v-model="taskForm.description"
                  type="textarea"
                  placeholder="请详细描述教学内容、目标、学生要求等信息"
                  rows="5"
                />
              </el-form-item>
            </el-form>
          </div>

          <div v-else-if="activeStep === 1" class="step-content">
            <el-form
              :model="taskForm"
              ref="taskFormRef"
              :rules="step2Rules"
              label-width="120px"
              class="task-form"
              :disabled="loading"
            >
              <el-form-item label="可授课时间" prop="available_time">
                <el-date-picker
                  v-model="taskForm.available_time"
                  type="daterange"
                  range-separator="至"
                  start-placeholder="开始日期"
                  end-placeholder="结束日期"
                  :picker-options="pickerOptions"
                />
              </el-form-item>

              <el-form-item label="课时安排" prop="schedule_type">
                <el-select v-model="taskForm.schedule_type" placeholder="请选择课时安排">
                  <el-option label="集中授课" value="intensive"></el-option>
                  <el-option label="每周固定时间" value="weekly"></el-option>
                  <el-option label="灵活安排" value="flexible"></el-option>
                </el-select>
              </el-form-item>

              <el-form-item label="授课频率" prop="frequency">
                <el-select v-model="taskForm.frequency" placeholder="请选择授课频率">
                  <el-option label="每周一次" value="weekly"></el-option>
                  <el-option label="每周两次" value="twice_weekly"></el-option>
                  <el-option label="每周三次" value="thrice_weekly"></el-option>
                  <el-option label="每天" value="daily"></el-option>
                  <el-option label="每月一次" value="monthly"></el-option>
                  <el-option label="一次性" value="once"></el-option>
                </el-select>
              </el-form-item>

              <el-form-item v-if="taskForm.schedule_type === 'weekly'" label="每周授课日" prop="preferred_times">
                <div class="preferred-times-list">
                  <div v-for="(timeSlot, index) in taskForm.preferred_times" :key="index" class="time-slot-item">
                    <el-select v-model="timeSlot.day" placeholder="选择日期" style="width: 120px; margin-right: 10px;">
                      <el-option label="周一" value="周一" />
                      <el-option label="周二" value="周二" />
                      <el-option label="周三" value="周三" />
                      <el-option label="周四" value="周四" />
                      <el-option label="周五" value="周五" />
                      <el-option label="周六" value="周六" />
                      <el-option label="周日" value="周日" />
                    </el-select>
                    <el-time-picker
                      v-model="timeSlot.time"
                      is-range
                      range-separator="至"
                      start-placeholder="开始时间"
                      end-placeholder="结束时间"
                      format="HH:mm"
                      value-format="HH:mm"
                      style="width: 200px; margin-right: 10px;"
                    />
                    <el-button 
                      type="danger" 
                      size="small" 
                      @click="removeTimeSlot(index)"
                      :disabled="taskForm.preferred_times.length <= 1"
                    >
                      <el-icon><Delete /></el-icon>
                    </el-button>
                  </div>
                </div>
                <div class="add-time-slot">
                  <el-button type="primary" size="small" @click="addTimeSlot">
                    <el-icon><Plus /></el-icon>
                    添加时间安排
                  </el-button>
                </div>
              </el-form-item>

              <el-form-item label="单次课时" prop="duration">
                <el-input-number v-model="taskForm.duration" :min="30" :max="240" :step="15" placeholder="请输入单次课时长度" />
                <span class="unit">分钟</span>
              </el-form-item>

              <el-form-item label="预计总课时" prop="total_hours">
                <el-input-number v-model="taskForm.total_hours" :min="1" :max="200" placeholder="请输入预计总课时" />
                <span class="unit">小时</span>
              </el-form-item>

             
            </el-form>
          </div>

          <div v-else-if="activeStep === 2" class="step-content">
            <el-form
              :model="taskForm"
              ref="taskFormRef"
              :rules="step3Rules"
              label-width="120px"
              class="task-form"
              :disabled="loading"
            >
              <el-form-item label="教学地点" prop="location_type">
                <el-radio-group v-model="taskForm.location_type">
                  <el-radio label="offline">线下教学</el-radio>
                  <el-radio label="online">线上教学</el-radio>
                  <el-radio label="both">均可</el-radio>
                </el-radio-group>
              </el-form-item>

              <el-form-item v-if="taskForm.location_type !== 'online'" label="具体地址" prop="address">
                <el-input v-model="taskForm.address" placeholder="请输入详细地址" />
              </el-form-item>

              <el-form-item v-if="taskForm.location_type !== 'online'" label="地理位置" prop="location_coordinates">
                <div class="location-coordinates">
                  <el-input-number 
                    v-model="taskForm.latitude" 
                    :precision="6" 
                    :step="0.000001" 
                    placeholder="纬度" 
                    class="coordinate-input"
                  />
                  <span class="coordinate-separator">,</span>
                  <el-input-number 
                    v-model="taskForm.longitude" 
                    :precision="6" 
                    :step="0.000001" 
                    placeholder="经度" 
                    class="coordinate-input"
                  />
                  <el-button 
                    type="primary" 
                    size="small" 
                    @click="getCurrentLocation"
                    :loading="locationLoading"
                  >
                    <el-icon><Location /></el-icon>
                    获取当前位置
                  </el-button>
                </div>
                <div class="coordinate-tip">
                  <el-text size="small" type="info">
                    提示：可以手动输入坐标或点击"获取当前位置"自动获取
                  </el-text>
                </div>
              </el-form-item>

              <el-form-item v-if="taskForm.location_type !== 'online'" label="区域范围" prop="service_radius">
                <el-input-number v-model="taskForm.service_radius" :min="1" :max="20" placeholder="请输入服务半径" />
                <span class="unit">公里</span>
              </el-form-item>
            </el-form>
          </div>

          <div v-else-if="activeStep === 3" class="step-content">
            <el-form
              :model="taskForm"
              ref="taskFormRef"
              :rules="step4Rules"
              label-width="120px"
              class="task-form"
              :disabled="loading"
            >
              <el-form-item label="收费方式" prop="price_type">
                <el-select v-model="taskForm.price_type" placeholder="请选择收费方式">
                  <el-option label="按小时收费" value="per_hour"></el-option>
                  <el-option label="按次收费" value="per_session"></el-option>
                  <el-option label="按课程收费" value="per_course"></el-option>
                </el-select>
              </el-form-item>

              <el-form-item label="价格" prop="price">
                <el-input-number v-model="taskForm.price" :min="50" :max="5000" placeholder="请输入价格" />
                <span class="unit">元/{{ taskForm.price_type === 'per_hour' ? '小时' : taskForm.price_type === 'per_session' ? '次' : '课程' }}</span>
              </el-form-item>

              <el-form-item label="支付方式" prop="payment_methods">
                <el-checkbox-group v-model="taskForm.payment_methods">
                  <el-checkbox label="微信支付" />
                  <el-checkbox label="支付宝" />
                  <el-checkbox label="银行卡" />
                </el-checkbox-group>
              </el-form-item>
            </el-form>
          </div>

          <div v-else-if="activeStep === 4" class="step-content">
            <el-form
              :model="taskForm"
              ref="taskFormRef"
              :rules="step5Rules"
              label-width="120px"
              class="task-form"
              :disabled="loading"
            >
              <el-form-item label="教学目标" prop="objectives">
                <el-input
                  v-model="taskForm.objectives"
                  type="textarea"
                  placeholder="请描述您希望达成的教学目标"
                  rows="3"
                />
              </el-form-item>

              <el-form-item label="教学方法" prop="teaching_methods">
                <el-input
                  v-model="taskForm.teaching_methods"
                  type="textarea"
                  placeholder="请描述您将采用的教学方法"
                  rows="3"
                />
              </el-form-item>

              <el-form-item label="教学承诺" prop="commitments">
                <el-input
                  v-model="taskForm.commitments"
                  type="textarea"
                  placeholder="请描述您的教学承诺"
                  rows="3"
                />
              </el-form-item>

              <el-form-item label="上传资料" prop="materials">
                <el-upload
                  class="upload-demo"
                  action="#"
                  :on-change="handleFileChange"
                  :auto-upload="false"
                  multiple
                >
                  <el-button type="primary">点击上传</el-button>
                  <template #tip>
                    <div class="el-upload__tip">
                      支持jpg/png/pdf/docx格式，单个文件不超过10MB
                    </div>
                  </template>
                </el-upload>
              </el-form-item>
            </el-form>
          </div>

          <!-- 步骤操作按钮 -->
          <div class="step-actions">
            <el-button v-if="activeStep > 0" @click="prevStep">上一步</el-button>
            <el-button v-else @click="goBack">取消</el-button>
            <el-button v-if="activeStep < 4" type="primary" @click="nextStep">下一步</el-button>
            <el-button v-else type="primary" @click="submitForm">提交</el-button>
            <el-button v-if="activeStep === 4" type="info" @click="previewForm">预览数据</el-button>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onBeforeMount, watch } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { taskAPI } from '@/api/task';
import { MagicStick, Delete, ArrowDown, Location, Plus } from '@element-plus/icons-vue';
import { ElMessage, ElMessageBox } from 'element-plus'; // Added ElMessage and ElMessageBox

const router = useRouter();
const route = useRoute();
const taskId = route.params.id;
const isEditMode = computed(() => !!taskId);

// 表单引用
const taskFormRef = ref();

// 状态
const loading = ref(false);
const errorMessage = ref('');
const activeStep = ref(0);
const locationLoading = ref(false); // 新增地理位置加载状态

// 表单数据
const taskForm = reactive({
  title: '',
  task_type: '',
  teach_type: '',
  course_type: '',
  subject: '',
  level: '',
  grade: '', // 新增学生年级字段
  description: '',
  available_time: [],
  schedule_type: '',
  frequency: '', // 新增授课频率字段
  preferred_times: [{ day: '周六', time: ['14:00', '17:00'] }], // 改为新的数据结构
  duration: 60, // 默认60分钟，与后端存储单位保持一致
  total_hours: 10,
  student_count: 1, // 新增学生数量字段
  location_type: '',
  address: '',
  latitude: 39.9042, // 默认纬度（北京坐标）
  longitude: 116.4074, // 默认经度（北京坐标）
  service_radius: 5,
  price_type: '',
  price: 0,
  payment_methods: [],
  objectives: '',
  teaching_methods: '',
  commitments: '',
  materials: []
});

// 任务发布类型
const taskTypes = [
  { label: '学生需求', value: 'tutoring_request' },
  { label: '教师供给', value: 'teaching_offer' }
];

// 授课类型
const teachTypes = [
  { label: '一对一辅导', value: 'one_on_one' },
  { label: '小班教学', value: 'small_group' },
  { label: '大班讲座', value: 'large_lecture' }
];

// 课程类型
const courseTypes = [
  { label: '学科辅导', value: 'subject_coaching' },
  { label: '考试备考', value: 'exam_preparation' },
  { label: '兴趣培养', value: 'interest_development' },
  { label: '语言学习', value: 'language_learning' },
  { label: '技能培训', value: 'skill_training' },
  { label: '其他', value: 'other' }
];

// 学科列表
const subjects = [
  { label: '语文', value: 'chinese' },
  { label: '数学', value: 'math' },
  { label: '英语', value: 'english' },
  { label: '物理', value: 'physics' },
  { label: '化学', value: 'chemistry' },
  { label: '生物', value: 'biology' },
  { label: '历史', value: 'history' },
  { label: '地理', value: 'geography' },
  { label: '政治', value: 'politics' }
];

// 日期选择器选项
const pickerOptions = {
  disabledDate(time) {
    return time.getTime() < Date.now() - 8.64e7; // 不允许选择昨天及以前的日期
  }
};



// 表单验证规则
const step1Rules = {
  title: [{ required: true, message: '请输入任务标题', trigger: 'blur' }],
  task_type: [{ required: true, message: '请选择任务类型', trigger: 'change' }],
  teach_type: [{ required: true, message: '请选择授课类型', trigger: 'change' }],
  course_type: [{ required: true, message: '请选择课程类型', trigger: 'change' }],
  subject: [{ required: true, message: '请选择教学科目', trigger: 'change' }],
  level: [{ required: true, message: '请选择教学难度', trigger: 'change' }],
  grade: [{ required: true, message: '请选择学生年级', trigger: 'change' }],
  description: [{ required: true, message: '请输入任务描述', trigger: 'blur' }]
};

const step2Rules = {
  available_time: [{ required: true, message: '请选择可授课时间', trigger: 'change' }],
  schedule_type: [{ required: true, message: '请选择课时安排', trigger: 'change' }],
  frequency: [{ required: true, message: '请选择授课频率', trigger: 'change' }],
  duration: [
    { required: true, message: '请输入单次课时', trigger: 'blur' },
    { type: 'number', min: 30, max: 240, message: '单次课时在30-240分钟之间', trigger: 'blur' }
  ],
  total_hours: [{ required: true, message: '请输入预计总课时', trigger: 'blur' }],
  student_count: [
    { 
      required: true, 
      message: '请输入学生数量', 
      trigger: 'blur',
      validator: (rule, value, callback) => {
        if (taskForm.teach_type === 'one_on_one') {
          // 一对一课程学生数量固定为1，跳过验证
          callback();
        } else if (!value) {
          callback(new Error('请输入学生数量'));
        } else if (value < 1 || value > 10) {
          callback(new Error('学生数量在1-10人之间'));
        } else {
          callback();
        }
      }
    }
  ]
};

const step3Rules = {
  location_type: [{ required: true, message: '请选择教学地点', trigger: 'change' }],
  address: [
    { 
      required: () => taskForm.location_type !== 'online', 
      message: '请输入具体地址', 
      trigger: 'blur' 
    }
  ],
  latitude: [
    { required: true, message: '请输入纬度', trigger: 'blur' },
    { type: 'number', min: -90, max: 90, message: '纬度范围在-90到90之间', trigger: 'blur' }
  ],
  longitude: [
    { required: true, message: '请输入经度', trigger: 'blur' },
    { type: 'number', min: -180, max: 180, message: '经度范围在-180到180之间', trigger: 'blur' }
  ]
};

const step4Rules = {
  price_type: [{ required: true, message: '请选择收费方式', trigger: 'change' }],
  price: [{ required: true, message: '请输入价格', trigger: 'blur' }]
};

const step5Rules = {
  objectives: [{ required: true, message: '请描述教学目标', trigger: 'blur' }],
  teaching_methods: [{ required: true, message: '请描述教学方法', trigger: 'blur' }],
  commitments: [{ required: true, message: '请描述教学承诺', trigger: 'blur' }]
};

// 加载任务数据（编辑模式）
const loadTaskData = async () => {
  if (!isEditMode.value) return;
  
  loading.value = true;
  try {
    const response = await taskAPI.getTaskDetail(Number(taskId));
    const taskData = response.data;
    
    // 填充表单数据
    taskForm.title = taskData.title;
    taskForm.task_type = taskData.task_type;
    taskForm.teach_type = taskData.teach_type;
    taskForm.course_type = taskData.course_type;
    taskForm.subject = taskData.subject;
    taskForm.level = taskData.level;
    taskForm.grade = taskData.grade; // 填充年级字段
    taskForm.description = taskData.description;
    
    taskForm.schedule_type = taskData.schedule_type;
    if (taskData.schedule) {
      taskForm.available_time = [taskData.schedule.start_date, taskData.schedule.end_date];
      // taskForm.schedule_type = taskData.schedule.type;
      taskForm.frequency = taskData.schedule.frequency; // 填充频率
      // 转换 preferred_times 数据结构
      if (taskData.schedule.preferred_times && Array.isArray(taskData.schedule.preferred_times)) {
        if (typeof taskData.schedule.preferred_times[0] === 'string') {
          // 如果是旧格式的字符串数组，转换为新格式
          taskForm.preferred_times = taskData.schedule.preferred_times.map(time => ({
            day: time.split(' ')[0] || '周六',
            time: time.includes('-') ? time.split(' ')[1]?.split('-') || ['14:00', '17:00'] : ['14:00', '17:00']
          }));
        } else {
          // 如果已经是新格式，直接使用
          taskForm.preferred_times = taskData.schedule.preferred_times;
        }
      } else {
        taskForm.preferred_times = [{ day: '周六', time: ['14:00', '17:00'] }];
      }
      taskForm.duration = taskData.schedule.duration;
      taskForm.total_hours = taskData.schedule.total_hours;
    }
    
    // 设置学生数量
    taskForm.student_count = taskData.student_count || 1;
    
    if (taskData.location) {
      taskForm.address = taskData.location.address;
      taskForm.latitude = taskData.location.latitude;
      taskForm.longitude = taskData.location.longitude;
      taskForm.service_radius = taskData.location.radius;
      // taskForm.location_type = taskData.location.type;
      taskForm.location_type = taskData.location.location_type;
    }
    
    
    if (taskData.price) {
      taskForm.price_type = taskData.price.unit;
      taskForm.price = taskData.price.amount;
    }
    // 字符串转数组
    taskForm.payment_methods = taskData.payment_methods || [];
    taskForm.objectives = taskData.objectives;
    taskForm.teaching_methods = taskData.teaching_methods;
    taskForm.commitments = taskData.commitments;
    
  } catch (err) {
    errorMessage.value = '加载任务数据失败，请重试';
    console.error('Failed to load task data:', err);
  } finally {
    loading.value = false;
  }
};

// 上一步
const prevStep = () => {
  activeStep.value--;
};

// 下一步
const nextStep = async () => {
  // 验证当前步骤表单
  const valid = await taskFormRef.value.validate();
  if (valid) {
    activeStep.value++;
  }
};

// 文件上传处理
const handleFileChange = (file, fileList) => {
  taskForm.materials = fileList;
};

// 添加时间槽
const addTimeSlot = () => {
  taskForm.preferred_times.push({ day: '周六', time: ['14:00', '17:00'] });
};

// 删除时间槽
const removeTimeSlot = (index) => {
  if (taskForm.preferred_times.length > 1) {
    taskForm.preferred_times.splice(index, 1);
  }
};

// 获取当前地理位置
const getCurrentLocation = async () => {
  locationLoading.value = true;
  try {
    const position = await new Promise((resolve, reject) => {
      navigator.geolocation.getCurrentPosition(resolve, reject, {
        timeout: 5000,
        maximumAge: 0
      });
    });
    taskForm.latitude = position.coords.latitude;
    taskForm.longitude = position.coords.longitude;
    ElMessage.success('已获取当前位置坐标');
  } catch (error) {
    ElMessage.error('获取当前位置失败，请手动输入或检查浏览器权限');
    console.error('Error getting current location:', error);
  } finally {
    locationLoading.value = false;
  }
};

// 提交表单
const submitForm = async () => {
  // 验证当前步骤表单
  const valid = await taskFormRef.value.validate();
  if (!valid) return;
  
  loading.value = true;
  
  try {
    // 构建提交数据 - 确保所有表单字段都被提交
    const formData = {
      // 基本信息
      title: taskForm.title,
      task_type: taskForm.task_type,
      teach_type: taskForm.teach_type,
      course_type: taskForm.course_type,
      subject: taskForm.subject,
      level: taskForm.level,
      grade: taskForm.grade,
      description: taskForm.description,
      student_count: taskForm.student_count,
      
      // 时间安排
      schedule_type: taskForm.schedule_type,
      frequency: taskForm.frequency,
      preferred_times: taskForm.preferred_times || [],
      duration: taskForm.duration,
      total_hours: taskForm.total_hours,
      
      // 时间范围
      available_time: {
        start_date: taskForm.available_time[0],
        end_date: taskForm.available_time[1]
      },
      
      // 位置信息
      location_type: taskForm.location_type,
      location: {
        address: taskForm.address || '',
        latitude: taskForm.latitude,
        longitude: taskForm.longitude,
        radius: taskForm.service_radius || 5
      },
      
      // 价格信息
      price_type: taskForm.price_type,
      price: {
        amount: taskForm.price,
        unit: taskForm.price_type === 'per_hour' ? 'per_hour' : 
              taskForm.price_type === 'per_session' ? 'per_session' : 'total'
      },
      payment_methods: Array.from(new Set(taskForm.payment_methods)).filter(Boolean), // 去重并过滤空值
      
      // 教学信息
      objectives: taskForm.objectives,
      teaching_methods: taskForm.teaching_methods,
      commitments: taskForm.commitments,
      
      // 其他信息
      materials: taskForm.materials || [],
      
      // 兼容性字段（保持向后兼容）
      requirements: taskForm.objectives || '',
      schedule: {
        start_date: taskForm.available_time[0],
        end_date: taskForm.available_time[1],
        duration: taskForm.duration,
        frequency: taskForm.frequency,
        preferred_times: taskForm.preferred_times || []
      }
    };
    
    if (isEditMode.value) {
      await taskAPI.updateTask(taskId, formData);
    } else {
      await taskAPI.createTask(formData);
    }
    
    // 提交成功后跳转
    router.push('/teacher/tasks');
  } catch (err) {
    errorMessage.value = isEditMode.value ? '更新任务失败，请重试' : '发布任务失败，请重试';
    console.error(isEditMode.value ? 'Failed to update task:' : 'Failed to create task:', err);
  } finally {
    loading.value = false;
  }
};

// 返回上一页
const goBack = () => {
  router.back();
};

// 自动填写表单
const autoFillForm = () => {
  // 基础测试数据
  taskForm.title = '测试任务标题';
  taskForm.task_type = 'tutoring_request';
  taskForm.teach_type = 'one_on_one';
  taskForm.course_type = 'subject_coaching';
  taskForm.subject = '语文';
  taskForm.level = 'beginner';
  taskForm.grade = 'grade5'; // 新增学生年级
  taskForm.description = '这是一条测试任务描述，用于快速填充表单。';
  taskForm.available_time = [new Date(), new Date(Date.now() + 7 * 24 * 60 * 60 * 1000)]; // 未来7天
  taskForm.schedule_type = 'intensive';
  taskForm.frequency = 'weekly'; // 新增授课频率
  taskForm.preferred_times = [
    { day: '周一', time: ['14:00', '17:00'] },
    { day: '周三', time: ['14:00', '17:00'] },
    { day: '周五', time: ['14:00', '17:00'] }
  ];
  taskForm.duration = 90;
  taskForm.total_hours = 30;
  taskForm.student_count = 1; // 新增学生数量
  taskForm.location_type = 'offline';
  taskForm.address = '测试地址';
  taskForm.latitude = 39.9042; // 默认纬度（北京坐标）
  taskForm.longitude = 116.4074; // 默认经度（北京坐标）
  taskForm.service_radius = 5;
  taskForm.price_type = 'per_hour';
  taskForm.price = 100;
  taskForm.payment_methods = ['微信支付', '支付宝'];
  taskForm.objectives = '测试教学目标：提高学生语文成绩。';
  taskForm.teaching_methods = '测试教学方法：采用互动式教学，注重学生参与。';
  taskForm.commitments = '测试教学承诺：保证教学质量，按时完成课程。';
  taskForm.materials = []; // 清空上传文件
  
  // 显示快速跳转提示
  ElMessage({
    message: '表单已自动填充，可以快速浏览各步骤或直接提交',
    type: 'success',
    duration: 3000,
    showClose: true
  });
};

// 处理自动填写命令
const handleAutoFill = (command) => {
  switch (command) {
    case 'basic':
      fillBasicData();
      break;
    case 'advanced':
      fillAdvancedData();
      break;
    case 'online':
      fillOnlineData();
      break;
    case 'offline':
      fillOfflineData();
      break;
    case 'group':
      fillGroupData();
      break;
    case 'custom':
      showCustomDataDialog();
      break;
  }
};

// 基础测试数据
const fillBasicData = () => {
  taskForm.title = '高中数学一对一辅导';
  taskForm.task_type = 'tutoring_request';
  taskForm.teach_type = 'one_on_one';
  taskForm.course_type = 'subject_coaching';
  taskForm.subject = 'math';
  taskForm.level = 'intermediate';
  taskForm.grade = 'grade10'; // 新增学生年级
  taskForm.description = '针对高二学生的数学辅导，重点解决函数、导数等难点问题。';
  taskForm.available_time = [new Date(), new Date(Date.now() + 30 * 24 * 60 * 60 * 1000)];
  taskForm.schedule_type = 'weekly';
  taskForm.frequency = 'weekly'; // 新增授课频率
  taskForm.preferred_times = [
    { day: '周六', time: ['14:00', '17:00'] },
    { day: '周日', time: ['09:00', '12:00'] }
  ];
  taskForm.duration = 90;
  taskForm.total_hours = 20;
  taskForm.student_count = 1; // 一对一辅导，固定为1
  taskForm.location_type = 'offline';
  taskForm.address = '北京市朝阳区望京SOHO';
  taskForm.latitude = 39.9042; // 默认纬度（北京坐标）
  taskForm.longitude = 116.4074; // 默认经度（北京坐标）
  taskForm.service_radius = 3;
  taskForm.price_type = 'per_hour';
  taskForm.price = 150;
  taskForm.payment_methods = ['微信支付', '支付宝'];
  taskForm.objectives = '帮助学生掌握高中数学核心概念，提高解题能力。';
  taskForm.teaching_methods = '采用例题讲解+练习巩固的方式，注重基础知识的掌握。';
  taskForm.commitments = '保证教学质量，提供课后答疑服务。';
  taskForm.materials = [];
  
  ElMessage.success('已填充基础测试数据');
};

// 高级测试数据
const fillAdvancedData = () => {
  taskForm.title = '英语口语高级培训';
  taskForm.task_type = 'teaching_offer';
  taskForm.teach_type = 'one_on_one';
  taskForm.course_type = 'subject_coaching';
  taskForm.subject = 'english';
  taskForm.level = 'advanced';
  taskForm.grade = 'university'; // 新增学生年级
  taskForm.description = '针对有英语基础的学习者，提升口语表达能力和商务英语应用。';
  taskForm.available_time = [new Date(), new Date(Date.now() + 60 * 24 * 60 * 60 * 1000)];
  taskForm.schedule_type = 'flexible';
  taskForm.frequency = 'once'; // 一次性
  taskForm.preferred_times = [
    { day: '周一', time: ['09:00', '12:00'] },
    { day: '周三', time: ['14:00', '17:00'] }
  ];
  taskForm.duration = 120;
  taskForm.total_hours = 40;
  taskForm.student_count = 1; // 一对一课程，固定为1
  taskForm.location_type = 'both';
  taskForm.address = '上海市浦东新区陆家嘴';
  taskForm.latitude = 31.2304; // 上海纬度
  taskForm.longitude = 121.5010; // 上海经度
  taskForm.service_radius = 5;
  taskForm.price_type = 'per_session';
  taskForm.price = 300;
  taskForm.payment_methods = ['微信支付', '支付宝', '银行卡'];
  taskForm.objectives = '提升英语口语流利度，掌握商务英语表达技巧。';
  taskForm.teaching_methods = '情景对话练习，角色扮演，商务场景模拟。';
  taskForm.commitments = '提供个性化学习计划，定期评估学习进度。';
  taskForm.materials = [];
  
  ElMessage.success('已填充高级测试数据');
};

// 线上教学数据
const fillOnlineData = () => {
  taskForm.title = '物理实验在线指导';
  taskForm.task_type = 'teaching_offer';
  taskForm.course_type = 'subject_coaching';
  taskForm.teach_type = 'small_group';
  taskForm.subject = 'physics';
  taskForm.level = 'intermediate';
  taskForm.grade = 'grade9'; // 新增学生年级
  taskForm.description = '通过在线平台指导学生进行物理实验，讲解实验原理和数据分析。';
  taskForm.available_time = [new Date(), new Date(Date.now() + 45 * 24 * 60 * 60 * 1000)];
  taskForm.schedule_type = 'weekly';
  taskForm.frequency = 'weekly'; // 每周固定时间
  taskForm.preferred_times = [
    { day: '周二', time: ['14:00', '16:00'] },
    { day: '周四', time: ['14:00', '16:00'] }
  ];
  taskForm.duration = 60;
  taskForm.total_hours = 15;
  taskForm.student_count = 1; // 新增学生数量
  taskForm.location_type = 'online';
  taskForm.address = '';
  taskForm.latitude = 39.9042; // 默认纬度（北京坐标）
  taskForm.longitude = 116.4074; // 默认经度（北京坐标）
  taskForm.service_radius = 0;
  taskForm.price_type = 'per_hour';
  taskForm.price = 80;
  taskForm.payment_methods = ['微信支付', '支付宝'];
  taskForm.objectives = '帮助学生理解物理实验原理，掌握实验技能。';
  taskForm.teaching_methods = '在线演示实验，互动讨论，数据分析指导。';
  taskForm.commitments = '提供实验材料清单，课后答疑服务。';
  taskForm.materials = [];
  
  ElMessage.success('已填充线上教学数据');
};

// 线下教学数据
const fillOfflineData = () => {
  taskForm.title = '化学实验实操培训';
  taskForm.task_type = 'teaching_offer';
  taskForm.course_type = 'subject_coaching';
  taskForm.teach_type = 'one_on_one';
  taskForm.subject = 'chemistry';
  taskForm.level = 'advanced';
  taskForm.grade = 'grade11'; // 新增学生年级
  taskForm.description = '一对一化学实验指导，包括实验设计、操作技巧和安全注意事项。';
  taskForm.available_time = [new Date(), new Date(Date.now() + 90 * 24 * 60 * 60 * 1000)];
  taskForm.schedule_type = 'intensive';
  taskForm.frequency = 'once'; // 一次性
  taskForm.preferred_times = [
    { day: '周六', time: ['14:00', '17:00'] }
  ];
  taskForm.duration = 180;
  taskForm.total_hours = 25;
  taskForm.student_count = 1; // 新增学生数量
  taskForm.location_type = 'offline';
  taskForm.address = '广州市天河区珠江新城';
  taskForm.latitude = 23.1291; // 广州纬度
  taskForm.longitude = 113.3245; // 广州经度
  taskForm.service_radius = 2;
  taskForm.price_type = 'per_session';
  taskForm.price = 400;
  taskForm.payment_methods = ['微信支付', '支付宝'];
  taskForm.objectives = '掌握化学实验技能，提高实验设计能力。';
  taskForm.teaching_methods = '手把手实验指导，理论结合实践，安全培训。';
  taskForm.commitments = '提供实验材料，确保实验安全。';
  taskForm.materials = [];
  
  ElMessage.success('已填充线下教学数据');
};

// 小班教学数据
const fillGroupData = () => {
  taskForm.title = '历史文学赏析小班';
  taskForm.task_type = 'teaching_offer';
  taskForm.course_type = 'subject_coaching';
  taskForm.teach_type = 'small_group';
  taskForm.subject = 'history';
  taskForm.level = 'beginner';
  taskForm.grade = 'grade6'; // 新增学生年级
  taskForm.description = '小班制历史文学课程，通过讨论和分享提升文学素养。';
  taskForm.available_time = [new Date(), new Date(Date.now() + 120 * 24 * 60 * 60 * 1000)];
  taskForm.schedule_type = 'weekly';
  taskForm.frequency = 'weekly'; // 每周固定时间
  taskForm.preferred_times = [
    { day: '周五', time: ['19:00', '21:00'] }
  ];
  taskForm.duration = 90;
  taskForm.total_hours = 12;
  taskForm.student_count = 5; // 小班教学，5人
  taskForm.location_type = 'offline';
  taskForm.address = '深圳市南山区科技园';
  taskForm.latitude = 22.5431; // 深圳纬度
  taskForm.longitude = 114.0579; // 深圳经度
  taskForm.service_radius = 4;
  taskForm.price_type = 'per_course';
  taskForm.price = 1200;
  taskForm.payment_methods = ['微信支付', '支付宝', '银行卡'];
  taskForm.objectives = '提升文学鉴赏能力，培养历史文化素养。';
  taskForm.teaching_methods = '小组讨论，案例分析，文学创作指导。';
  taskForm.commitments = '提供学习资料，组织文化活动。';
  taskForm.materials = [];
  
  ElMessage.success('已填充小班教学数据');
};

// 显示自定义数据对话框
const showCustomDataDialog = () => {
  ElMessageBox.prompt('请输入任务标题作为自定义数据的标识', '自定义数据', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    inputPattern: /^.+$/,
    inputErrorMessage: '标题不能为空'
  }).then(({ value }) => {
    fillCustomData(value);
  }).catch(() => {
    // 用户取消
  });
};

// 自定义数据
const fillCustomData = (title) => {
  taskForm.title = title || '自定义任务';
  taskForm.task_type = 'teaching_offer';
  taskForm.course_type = 'subject_coaching';
  taskForm.teach_type = 'one_on_one';
  taskForm.subject = 'chinese';
  taskForm.level = 'beginner';
  taskForm.grade = 'grade1'; // 新增学生年级
  taskForm.description = `这是用户自定义的任务：${title}`;
  taskForm.available_time = [new Date(), new Date(Date.now() + 14 * 24 * 60 * 60 * 1000)];
  taskForm.schedule_type = 'weekly';
  taskForm.frequency = 'weekly'; // 新增授课频率
  taskForm.preferred_times = [
    { day: '周六', time: ['14:00', '17:00'] }
  ];
  taskForm.duration = 60;
  taskForm.total_hours = 10;
  taskForm.student_count = 1; // 新增学生数量
  taskForm.location_type = 'both';
  taskForm.address = '自定义地址';
  taskForm.latitude = 39.9042; // 默认纬度（北京坐标）
  taskForm.longitude = 116.4074; // 默认经度（北京坐标）
  taskForm.service_radius = 5;
  taskForm.price_type = 'per_hour';
  taskForm.price = 100;
  taskForm.payment_methods = ['微信支付'];
  taskForm.objectives = '自定义教学目标';
  taskForm.teaching_methods = '自定义教学方法';
  taskForm.commitments = '自定义教学承诺';
  taskForm.materials = [];
  
  ElMessage.success('已填充自定义数据');
};

// 清空表单
const clearForm = () => {
  taskFormRef.value.resetFields();
  taskForm.frequency = 'weekly'; // 重置频率字段
  taskForm.grade = ''; // 重置年级字段
  taskForm.latitude = 39.9042; // 默认纬度（北京坐标）
  taskForm.longitude = 116.4074; // 默认经度（北京坐标）
  taskForm.student_count = 1; // 重置学生数量
  taskForm.preferred_times = [{ day: '周六', time: ['14:00', '17:00'] }]; // 重置为默认时间安排
  taskForm.materials = []; // 清空上传文件
};

// 预览表单数据
const previewForm = () => {
  ElMessageBox.alert(
    `任务标题: ${taskForm.title}\n<br/>` +
    `任务类型: ${taskTypes.find(type => type.value === taskForm.task_type)?.label || '未知'}\n<br/>` +
    `授课类型: ${taskTypes.find(type => type.value === taskForm.teach_type)?.label || '未知'}\n<br/>` +
    `课程类型: ${taskTypes.find(type => type.value === taskForm.course_type)?.label || '未知'}\n<br/>` +
    `教学科目: ${subjects.find(subject => subject.value === taskForm.subject)?.label || '未知'}\n<br/>` +
    `教学难度: ${taskForm.level === 'beginner' ? '初级' : taskForm.level === 'intermediate' ? '中级' : '高级'}\n<br/>` +
    `学生年级: ${taskForm.grade === 'grade1' ? '小学一年级' : taskForm.grade === 'grade2' ? '小学二年级' : taskForm.grade === 'grade3' ? '小学三年级' : taskForm.grade === 'grade4' ? '小学四年级' : taskForm.grade === 'grade5' ? '小学五年级' : taskForm.grade === 'grade6' ? '小学六年级' : taskForm.grade === 'grade7' ? '初中一年级' : taskForm.grade === 'grade8' ? '初中二年级' : taskForm.grade === 'grade9' ? '初中三年级' : taskForm.grade === 'grade10' ? '高中一年级' : taskForm.grade === 'grade11' ? '高中二年级' : taskForm.grade === 'grade12' ? '高中三年级' : taskForm.grade === 'university' ? '大学及以上' : taskForm.grade === 'adult' ? '成人教育' : '未知'}\n<br/>` +
    `任务描述: ${taskForm.description}\n<br/>` +
    `可授课时间: ${taskForm.available_time.map(date => new Date(date).toLocaleDateString()).join(' 至 ')}\n<br/>` +
    `课时安排: ${taskForm.schedule_type === 'intensive' ? '集中授课' : taskForm.schedule_type === 'weekly' ? '每周固定时间' : '灵活安排'}\n<br/>` +
    `授课频率: ${taskForm.frequency === 'weekly' ? '每周' : taskForm.frequency === 'twice_weekly' ? '每周两次' : taskForm.frequency === 'thrice_weekly' ? '每周三次' : taskForm.frequency === 'daily' ? '每天' : taskForm.frequency === 'monthly' ? '每月一次' : '一次性'}\n<br/>` +
    `每周授课日: ${taskForm.preferred_times.map(slot => `${slot.day} ${slot.time.join('-')}`).join(', ')}\n<br/>` +
    `单次课时: ${taskForm.duration}分钟\n<br/>` +
    `预计总课时: ${taskForm.total_hours}小时\n<br/>` +
    `学生数量: ${taskForm.student_count}人${taskForm.task_type === 'one_on_one' ? ' (一对一课程固定)' : ''}\n<br/>` +
    `教学地点: ${taskForm.location_type === 'online' ? '线上教学' : taskForm.location_type === 'offline' ? '线下教学' : '均可'}\n<br/>` +
    `具体地址: ${taskForm.location_type !== 'online' ? taskForm.address : '无'}\n<br/>` +
    `地理位置: ${taskForm.latitude !== 39.9042 || taskForm.longitude !== 116.4074 ? `${taskForm.latitude}, ${taskForm.longitude}` : '无'}\n<br/>` +
    `区域范围: ${taskForm.location_type !== 'online' ? taskForm.service_radius + '公里' : '无'}\n<br/>` +
    `收费方式: ${taskForm.price_type === 'per_hour' ? '按小时收费' : taskForm.price_type === 'per_session' ? '按次收费' : '按课程收费'}\n<br/>` +
    `价格: ${taskForm.price}元/${taskForm.price_type === 'per_hour' ? '小时' : taskForm.price_type === 'per_session' ? '次' : '课程'}\n<br/>` +
    `支付方式: ${taskForm.payment_methods.map(method => method).join(', ')}\n<br/>` +
    `教学目标: ${taskForm.objectives}\n<br/>` +
    `教学方法: ${taskForm.teaching_methods}\n<br/>` +
    `教学承诺: ${taskForm.commitments}\n<br/>` +
    `上传资料: ${taskForm.materials.length > 0 ? taskForm.materials.map(file => file.name).join(', ') : '无'}\n<br/>`,
    '预览数据',
    {
      confirmButtonText: '确定',
      customClass: 'preview-dialog'
    }
  );
};

// 监听课程类型变化，自动调整学生数量
watch(() => taskForm.task_type, (newVal) => {
  if (newVal === 'one_on_one') {
    taskForm.student_count = 1;
  } else {
    taskForm.student_count = 1; // 默认值，如果需要其他值，请在此处设置
  }
}, { immediate: true }); // immediate: true 确保在组件挂载时也执行一次

// 计算完成流程步骤
const getCompleteProcessStep = () => {
  // 根据当前状态返回流程步骤
  if (isEditMode.value) {
    return 1; // 编辑模式，处于填写信息阶段
  }
  
  // 根据表单完成度判断当前步骤
  if (!taskForm.title || !taskForm.subject || !taskForm.description) {
    return 1; // 基本信息未完成
  }
  
  if (!taskForm.available_time.length || !taskForm.schedule_type || !taskForm.duration) {
    return 1; // 时间安排未完成
  }
  
  if (!taskForm.location_type || !taskForm.address) {
    return 1; // 服务范围未完成
  }
  
  if (!taskForm.price_type || !taskForm.price) {
    return 1; // 收费标准未完成
  }
  
  if (!taskForm.objectives || !taskForm.commitments) {
    return 1; // 教学承诺未完成
  }
  
  return 2; // 信息填写完成，准备发布
};

// 获取当前流程描述
const getCurrentProcessDescription = () => {
  const step = getCompleteProcessStep();
  const descriptions = [
    '填写信息',
    '发布任务',
    '等待申请',
    '审核申请',
    '确认合作',
    '开始教学',
    '完成结算'
  ];
  return descriptions[step - 1] || '准备中';
};

// 初始化
onMounted(() => {
  if (isEditMode.value) {
    loadTaskData();
  }
});
</script>

<style scoped>
.create-task-page {
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
}

.complete-process-steps {
  margin: 20px 0;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
  border: 1px solid #e9ecef;
}

.process-description {
  text-align: center;
  margin-top: 15px;
  padding: 10px;
  background-color: #e3f2fd;
  border-radius: 6px;
  border: 1px solid #bbdefb;
}

.process-description p {
  margin: 0;
  color: #1976d2;
  font-size: 14px;
}

.process-description strong {
  color: #0d47a1;
  font-weight: 600;
}

.header-actions {
  margin-top: 10px;
  display: flex;
  gap: 10px;
}

.header-actions .el-button {
  border-radius: 6px;
  font-weight: 500;
}

.header-actions .el-button:hover {
  transform: translateY(-1px);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.header-actions .el-dropdown .el-button {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
  color: white;
}

.header-actions .el-dropdown .el-button:hover {
  background: linear-gradient(135deg, #764ba2 0%, #667eea 100%);
}

.task-form-container {
  max-width: 100%;
}

.task-card {
  margin-bottom: 20px;
}

.step-content {
  padding: 20px 0;
}

.task-form {
  max-width: 800px;
}

.step-actions {
  margin-top: 30px;
  display: flex;
  justify-content: flex-end;
}

.step-actions .el-button {
  margin-left: 10px;
}

.unit {
  margin-left: 10px;
  color: #606266;
}

.loading-container {
  text-align: center;
  padding: 20px;
}

.error-message {
  margin-bottom: 20px;
}

.preview-dialog .el-message-box__content {
  padding: 20px;
}

.location-coordinates {
  display: flex;
  align-items: center;
  gap: 10px;
}

.coordinate-input {
  width: 150px;
}

.coordinate-separator {
  font-size: 20px;
  color: #606266;
}

.coordinate-tip {
  margin-top: 10px;
  color: #909399;
  font-size: 12px;
}

.field-tip {
  margin-top: 5px;
  color: #909399;
  font-size: 12px;
}

.preferred-times-list {
  margin-bottom: 15px;
}

.time-slot-item {
  display: flex;
  align-items: center;
  margin-bottom: 10px;
  padding: 10px;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  background-color: #fafafa;
}

.time-slot-item:hover {
  border-color: #409eff;
  background-color: #f0f9ff;
}

.add-time-slot {
  margin-top: 10px;
}

.add-time-slot .el-button {
  border-radius: 6px;
}
</style>