<template>
  <div class="tab-content">
    <div class="content-header">
      <h3>🤝 合作确认</h3>
      <p>双方确认合作细节，达成最终协议</p>
    </div>
    
    <div v-if="loading" class="loading-container">
      <el-skeleton :rows="8" animated />
    </div>
    
    <div v-else class="confirm-section">
      <div class="cooperation-details">
        <h4>合作详情确认</h4>
        <el-form 
          :model="cooperationForm" 
          :rules="cooperationRules" 
          ref="cooperationFormRef" 
          label-width="120px"
        >
          <el-form-item label="合作时间" prop="dateRange">
            <el-date-picker
              v-model="cooperationForm.dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              :disabled="submitting"
              :shortcuts="dateShortcuts"
              value-format="YYYY-MM-DD"
            />
          </el-form-item>
          
          <el-form-item label="上课时间" prop="classTime">
            <el-time-picker
              v-model="cooperationForm.classTime"
              placeholder="选择上课时间"
              format="HH:mm"
              :disabled="submitting"
              value-format="HH:mm"
            />
          </el-form-item>
          
          <el-form-item label="课程频率" prop="frequency">
            <el-select v-model="cooperationForm.frequency" placeholder="选择课程频率" :disabled="submitting">
              <el-option label="每周一次" value="weekly" />
              <el-option label="每周两次" value="twice_weekly" />
              <el-option label="每周三次" value="thrice_weekly" />
              <el-option label="灵活安排" value="flexible" />
            </el-select>
          </el-form-item>
          
          <el-form-item label="课程时长" prop="duration">
            <el-input 
              v-model="cooperationForm.duration" 
              placeholder="请输入课程时长"
              type="number"
              min="30"
              max="480"
              :disabled="submitting"
            >
              <template #append>分钟</template>
            </el-input>
          </el-form-item>
          
          <el-form-item label="课程地点" prop="location">
            <el-input 
              v-model="cooperationForm.location" 
              placeholder="请输入上课地点"
              :disabled="submitting"
            />
          </el-form-item>
          
          <el-form-item label="最终价格" prop="finalPrice">
            <el-input 
              v-model="cooperationForm.finalPrice" 
              placeholder="确认最终价格"
              type="number"
              min="0"
              :disabled="submitting"
            >
              <template #append>元/次</template>
            </el-input>
          </el-form-item>
          
          <el-form-item label="特殊要求">
            <el-input
              v-model="cooperationForm.specialRequirements"
              type="textarea"
              :rows="3"
              placeholder="如有特殊要求请说明..."
              :disabled="submitting"
            />
          </el-form-item>
        </el-form>
      </div>
      
      <div class="agreement-section">
        <h4>合作协议</h4>
        <div class="agreement-content">
          <p>请仔细阅读以下协议条款：</p>
          <ol>
            <li>双方应按时履行约定的教学服务</li>
            <li>如有特殊情况需提前24小时通知对方</li>
            <li>课程费用按约定方式结算</li>
            <li>双方应保持良好的沟通和合作</li>
            <li>课程质量需达到双方约定的标准</li>
            <li>如有争议，优先通过协商解决</li>
          </ol>
          
          <el-checkbox v-model="agreementChecked" :disabled="submitting">
            我已阅读并同意上述协议条款
          </el-checkbox>
        </div>
        
        <div class="action-buttons">
          <el-button 
            type="primary" 
            @click="confirmCooperation" 
            :disabled="!agreementChecked || submitting"
            :loading="submitting"
          >
            {{ submitting ? '确认中...' : '确认合作' }}
          </el-button>
          <el-button @click="negotiateTerms" :disabled="submitting">协商条款</el-button>
          <el-button @click="resetForm" :disabled="submitting">重置表单</el-button>
        </div>
      </div>

      <!-- 协商历史 -->
      <div v-if="negotiationHistory.length > 0" class="negotiation-history">
        <h4>协商历史</h4>
        <div class="history-list">
          <div v-for="(item, index) in negotiationHistory" :key="index" class="history-item">
            <div class="history-header">
              <span class="history-time">{{ formatDate(item.created_at) }}</span>
              <span class="history-type">{{ item.type === 'proposal' ? '提议' : '回复' }}</span>
            </div>
            <div class="history-content">
              <p class="history-message">{{ item.message }}</p>
              <div v-if="item.proposed_changes" class="proposed-changes">
                <h6>提议的变更：</h6>
                <ul>
                  <li v-for="(change, key) in item.proposed_changes" :key="key">
                    <strong>{{ getChangeLabel(key) }}:</strong> {{ change }}
                  </li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 协商对话框 -->
    <el-dialog
      v-model="negotiationDialogVisible"
      title="协商条款"
      width="600px"
      :close-on-click-modal="false"
    >
      <el-form :model="negotiationForm" :rules="negotiationRules" ref="negotiationFormRef" label-width="100px">
        <el-form-item label="协商内容" prop="message">
          <el-input
            v-model="negotiationForm.message"
            type="textarea"
            :rows="4"
            placeholder="请详细说明您的协商内容..."
          />
        </el-form-item>
        
        <el-form-item label="提议变更">
          <div class="change-fields">
            <el-checkbox v-model="negotiationForm.changes.startDate">合作时间</el-checkbox>
            <el-checkbox v-model="negotiationForm.changes.classTime">上课时间</el-checkbox>
            <el-checkbox v-model="negotiationForm.changes.frequency">课程频率</el-checkbox>
            <el-checkbox v-model="negotiationForm.changes.duration">课程时长</el-checkbox>
            <el-checkbox v-model="negotiationForm.changes.location">课程地点</el-checkbox>
            <el-checkbox v-model="negotiationForm.changes.finalPrice">最终价格</el-checkbox>
          </div>
        </el-form-item>
        
        <div v-if="negotiationForm.changes.startDate" class="change-field">
          <el-form-item label="提议时间">
            <el-date-picker
              v-model="negotiationForm.proposed_changes.start_date"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              value-format="YYYY-MM-DD"
            />
          </el-form-item>
        </div>
        
        <div v-if="negotiationForm.changes.classTime" class="change-field">
          <el-form-item label="提议时间">
            <el-time-picker
              v-model="negotiationForm.proposed_changes.class_time"
              placeholder="选择上课时间"
              format="HH:mm"
              value-format="HH:mm"
            />
          </el-form-item>
        </div>
        
        <div v-if="negotiationForm.changes.frequency" class="change-field">
          <el-form-item label="提议频率">
            <el-select v-model="negotiationForm.proposed_changes.frequency" placeholder="选择课程频率">
              <el-option label="每周一次" value="weekly" />
              <el-option label="每周两次" value="twice_weekly" />
              <el-option label="每周三次" value="thrice_weekly" />
              <el-option label="灵活安排" value="flexible" />
            </el-select>
          </el-form-item>
        </div>
        
        <div v-if="negotiationForm.changes.duration" class="change-field">
          <el-form-item label="提议时长">
            <el-input v-model="negotiationForm.proposed_changes.duration" type="number" min="30" max="480">
              <template #append>分钟</template>
            </el-input>
          </el-form-item>
        </div>
        
        <div v-if="negotiationForm.changes.location" class="change-field">
          <el-form-item label="提议地点">
            <el-input v-model="negotiationForm.proposed_changes.location" placeholder="请输入上课地点" />
          </el-form-item>
        </div>
        
        <div v-if="negotiationForm.changes.finalPrice" class="change-field">
          <el-form-item label="提议价格">
            <el-input v-model="negotiationForm.proposed_changes.final_price" type="number" min="0">
              <template #append>元/次</template>
            </el-input>
          </el-form-item>
        </div>
      </el-form>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="negotiationDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitNegotiation" :loading="negotiating">
            提交协商
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';

const props = defineProps({
  applicationId: {
    type: Number,
    required: false,
    default: undefined
  },
  submitting: {
    type: Boolean,
    default: false
  }
});

const emit = defineEmits([
  'confirm-cooperation',
  'negotiate-terms',
  'cooperation-confirmed'
]);

// 响应式数据
const loading = ref(false);
const negotiating = ref(false);
const cooperationFormRef = ref();
const negotiationFormRef = ref();
const negotiationDialogVisible = ref(false);
const agreementChecked = ref(false);

const cooperationForm = reactive({
  dateRange: [],
  classTime: '',
  frequency: '',
  duration: '',
  location: '',
  finalPrice: '',
  specialRequirements: ''
});

const cooperationRules = {
  dateRange: [{ required: true, message: '请选择合作时间范围', trigger: 'change' }],
  classTime: [{ required: true, message: '请选择上课时间', trigger: 'change' }],
  frequency: [{ required: true, message: '请选择课程频率', trigger: 'change' }],
  duration: [
    { required: true, message: '请输入课程时长', trigger: 'blur' },
    { type: 'number', min: 30, max: 480, message: '课程时长应在30-480分钟之间', trigger: 'blur' }
  ],
  location: [{ required: true, message: '请输入课程地点', trigger: 'blur' }],
  finalPrice: [
    { required: true, message: '请输入最终价格', trigger: 'blur' },
    { type: 'number', min: 0, message: '价格必须大于0', trigger: 'blur' }
  ]
};

const negotiationForm = reactive({
  message: '',
  changes: {
    startDate: false,
    classTime: false,
    frequency: false,
    duration: false,
    location: false,
    finalPrice: false
  },
  proposed_changes: {
    start_date: '',
    class_time: '',
    frequency: '',
    duration: '',
    location: '',
    final_price: ''
  }
});

const negotiationRules = {
  message: [
    { required: true, message: '请输入协商内容', trigger: 'blur' },
    { min: 10, message: '协商内容至少需要10个字符', trigger: 'blur' }
  ]
};

const negotiationHistory = ref([]);

// 日期快捷选项
const dateShortcuts = [
  {
    text: '最近一周',
    value: () => {
      const end = new Date();
      const start = new Date();
      start.setTime(start.getTime() - 3600 * 1000 * 24 * 7);
      return [start, end];
    }
  },
  {
    text: '最近一个月',
    value: () => {
      const end = new Date();
      const start = new Date();
      start.setMonth(start.getMonth() - 1);
      return [start, end];
    }
  },
  {
    text: '最近三个月',
    value: () => {
      const end = new Date();
      const start = new Date();
      start.setMonth(start.getMonth() - 3);
      return [start, end];
    }
  }
];

// 计算属性
const hasChanges = computed(() => {
  return Object.values(negotiationForm.changes).some(change => change);
});

const totalPrice = computed(() => {
  if (!cooperationForm.dateRange || cooperationForm.dateRange.length < 2) return 0;
  
  const startDate = new Date(cooperationForm.dateRange[0]);
  const endDate = new Date(cooperationForm.dateRange[1]);
  const daysDiff = Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24));
  
  let frequencyMultiplier = 1;
  switch (cooperationForm.frequency) {
    case 'daily':
      frequencyMultiplier = daysDiff;
      break;
    case 'weekly':
      frequencyMultiplier = Math.ceil(daysDiff / 7);
      break;
    case 'biweekly':
      frequencyMultiplier = Math.ceil(daysDiff / 14);
      break;
    case 'monthly':
      frequencyMultiplier = Math.ceil(daysDiff / 30);
      break;
  }
  
  return Number(cooperationForm.finalPrice) * frequencyMultiplier;
});

// 方法
const confirmCooperation = async () => {
  if (!cooperationFormRef.value) return;
  
  try {
    await cooperationFormRef.value.validate();
    
    if (!agreementChecked.value) {
      ElMessage.warning('请先同意合作条款');
      return;
    }
    
    const data = {
      start_date: cooperationForm.dateRange[0],
      end_date: cooperationForm.dateRange[1],
      class_time: cooperationForm.classTime,
      frequency: cooperationForm.frequency,
      duration: Number(cooperationForm.duration),
      location: cooperationForm.location,
      final_price: Number(cooperationForm.finalPrice),
      special_requirements: cooperationForm.specialRequirements
    };
    
    // 模拟确认合作，因为原API已删除
    console.log('模拟确认合作:', data);
    ElMessage.success('合作确认成功！');
    emit('cooperation-confirmed', data);
    
  } catch (error) {
    if (error !== 'cancel') {
      console.error('确认合作失败:', error);
      ElMessage.error('确认合作失败，请重试');
    }
  }
};

// 协商条款
const negotiateTerms = () => {
  negotiationDialogVisible.value = true;
  resetNegotiationForm();
};

// 提交协商
const submitNegotiation = async () => {
  if (!negotiationFormRef.value) return;
  
  try {
    await negotiationFormRef.value.validate();
    
    if (!hasChanges.value) {
      ElMessage.warning('请至少选择一个要协商的条款');
      return;
    }
    
    negotiating.value = true;
    
    const proposedChanges = {};
    Object.keys(negotiationForm.changes).forEach(key => {
      if (negotiationForm.changes[key] && negotiationForm.proposed_changes[key]) {
        proposedChanges[key] = negotiationForm.proposed_changes[key];
      }
    });
    
    const data = {
      message: negotiationForm.message,
      proposed_changes: proposedChanges
    };
    
    // 模拟提交协商，因为原API已删除
    console.log('模拟提交协商:', data);
    ElMessage.success('协商提交成功！');
    negotiationDialogVisible.value = false;
    
    // 刷新协商历史
    await loadNegotiationHistory();
    
  } catch (error) {
    console.error('提交协商失败:', error);
    ElMessage.error('提交协商失败，请重试');
  } finally {
    negotiating.value = false;
  }
};

// 重置表单
const resetForm = () => {
  cooperationForm.dateRange = [];
  cooperationForm.classTime = '';
  cooperationForm.frequency = '';
  cooperationForm.duration = '';
  cooperationForm.location = '';
  cooperationForm.finalPrice = '';
  cooperationForm.specialRequirements = '';
  agreementChecked.value = false;
  
  if (cooperationFormRef.value) {
    cooperationFormRef.value.resetFields();
  }
};

// 重置协商表单
const resetNegotiationForm = () => {
  negotiationForm.message = '';
  Object.keys(negotiationForm.changes).forEach(key => {
    negotiationForm.changes[key] = false;
  });
  Object.keys(negotiationForm.proposed_changes).forEach(key => {
    negotiationForm.proposed_changes[key] = '';
  });
  
  if (negotiationFormRef.value) {
    negotiationFormRef.value.resetFields();
  }
};

// 格式化日期
const formatDate = (date) => {
  if (!date) return '';
  const d = new Date(date);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};

// 获取变更标签
const getChangeLabel = (key) => {
  const labelMap = {
    start_date: '合作时间',
    class_time: '上课时间',
    frequency: '课程频率',
    duration: '课程时长',
    location: '课程地点',
    final_price: '最终价格'
  };
  return labelMap[key] || key;
};
</script>

<style scoped>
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

.loading-container {
  padding: 20px;
  text-align: center;
}

.confirm-section {
  display: grid;
  gap: 30px;
}

.cooperation-details {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.cooperation-details h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.agreement-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.agreement-section h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.agreement-content {
  margin-bottom: 20px;
}

.agreement-content p {
  margin-bottom: 15px;
  color: #666;
}

.agreement-content ol {
  margin: 15px 0;
  padding-left: 20px;
}

.agreement-content li {
  margin-bottom: 8px;
  color: #666;
}

.action-buttons {
  display: flex;
  gap: 15px;
  justify-content: center;
  margin-top: 30px;
}

.negotiation-history {
  margin-top: 30px;
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.negotiation-history h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

.history-list {
  max-height: 300px;
  overflow-y: auto;
}

.history-item {
  border-bottom: 1px solid #eee;
  padding-bottom: 15px;
  margin-bottom: 15px;
}

.history-header {
  font-size: 14px;
  color: #999;
  margin-bottom: 8px;
}

.history-time {
  margin-right: 10px;
}

.history-type {
  font-weight: bold;
  color: #409eff;
}

.history-content {
  font-size: 15px;
  color: #666;
  line-height: 1.6;
}

.history-message {
  margin-bottom: 10px;
  font-style: italic;
}

.proposed-changes h6 {
  font-size: 16px;
  font-weight: bold;
  color: #333;
  margin-bottom: 10px;
}

.proposed-changes ul {
  padding-left: 20px;
}

.proposed-changes li {
  margin-bottom: 5px;
  color: #555;
}

.change-fields {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
  margin-top: 10px;
}

.change-field {
  margin-top: 10px;
}

@media (max-width: 768px) {
  .action-buttons {
    flex-direction: column;
    align-items: center;
  }
  
  .change-fields {
    flex-direction: column;
    gap: 10px;
  }
}
</style>
