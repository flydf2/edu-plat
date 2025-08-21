<template>
  <div class="tab-content">
    <div class="content-header">
      <h3>📝 申请提交</h3>
      <p>填写申请信息，展示您的优势和诚意</p>
    </div>
    
    <div v-if="selectedTask.id" class="apply-section">
      <el-form :model="applicationForm" :rules="applicationRules" ref="applicationFormRef" label-width="120px">
        <el-form-item label="申请理由" prop="message">
          <el-input
            v-model="applicationForm.message"
            type="textarea"
            :rows="4"
            placeholder="请详细说明您为什么适合这个任务，您的优势是什么..."
            :disabled="submitting"
          />
        </el-form-item>
        
        <el-form-item label="相关经验" prop="experience">
          <el-input
            v-model="applicationForm.experience"
            type="textarea"
            :rows="3"
            placeholder="请描述您的相关教学经验..."
            :disabled="submitting"
          />
        </el-form-item>
        
        <el-form-item label="教学方案" prop="plan">
          <el-input
            v-model="applicationForm.plan"
            type="textarea"
            :rows="3"
            placeholder="请简要描述您的教学计划和方案..."
            :disabled="submitting"
          />
        </el-form-item>
        
        <el-form-item label="期望价格" prop="price_offer">
          <el-input 
            v-model="applicationForm.price_offer" 
            placeholder="请输入您的期望价格"
            :disabled="submitting"
            type="number"
            min="0"
          >
            <template #append>元/{{ selectedTask.price?.unit === 'per_hour' ? '小时' : '次' }}</template>
          </el-input>
        </el-form-item>
        
        <el-form-item label="联系方式" prop="contact">
          <el-input 
            v-model="applicationForm.contact" 
            placeholder="请输入您的联系电话或微信"
            :disabled="submitting"
          />
        </el-form-item>
        
        <el-form-item label="附件上传">
          <el-upload
            action="#"
            :auto-upload="false"
            :on-change="handleFileChange"
            :file-list="fileList"
            :before-upload="beforeFileUpload"
            :disabled="submitting"
            :on-remove="handleFileRemove"
          >
            <el-button type="primary" :disabled="submitting">选择文件</el-button>
            <template #tip>
              <div class="el-upload__tip">
                可上传简历、证书等相关文件，支持jpg/png/pdf格式，单个文件不超过10MB
              </div>
            </template>
          </el-upload>
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="submitApplication" :loading="submitting">
            {{ submitting ? '提交中...' : '提交申请' }}
          </el-button>
          <el-button @click="saveDraft" :disabled="submitting">保存草稿</el-button>
          <el-button @click="loadDraft" :disabled="submitting">加载草稿</el-button>
        </el-form-item>
      </el-form>
    </div>

    <div v-else class="no-task-selected">
      <el-empty description="请先选择一个任务进行申请">
        <el-button type="primary" @click="goBackToDetail">选择任务</el-button>
      </el-empty>
    </div>

    <!-- 加载状态 -->
    <el-loading v-model:visible="loading" />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { workflowAPI } from '@/api/workflow';

const props = defineProps({
  selectedTask: {
    type: Object,
    default: () => ({})
  },
  submitting: {
    type: Boolean,
    default: false
  }
});

const emit = defineEmits([
  'submit-application',
  'save-draft',
  'go-back-to-detail',
  'application-submitted'
]);

const applicationFormRef = ref();
const loading = ref(false);

const applicationForm = reactive({
  message: '',
  experience: '',
  plan: '',
  price_offer: '',
  contact: ''
});

const applicationRules = {
  message: [{ required: true, message: '请填写申请理由', trigger: 'blur' }],
  experience: [{ required: true, message: '请填写相关经验', trigger: 'blur' }],
  plan: [{ required: true, message: '请填写教学方案', trigger: 'blur' }],
  price_offer: [
    { required: true, message: '请填写期望价格', trigger: 'blur' },
    { type: 'number', min: 0, message: '价格必须大于0', trigger: 'blur' }
  ],
  contact: [{ required: true, message: '请填写联系方式', trigger: 'blur' }]
};

const fileList = ref([]);

// 监听任务变化，自动加载草稿
watch(() => props.selectedTask.id, (newTaskId) => {
  if (newTaskId) {
    loadDraft();
  }
});

// 组件挂载时加载草稿
onMounted(() => {
  if (props.selectedTask.id) {
    loadDraft();
  }
});

const handleFileChange = (file) => {
  fileList.value.push(file);
};

const handleFileRemove = (file) => {
  const index = fileList.value.indexOf(file);
  if (index > -1) {
    fileList.value.splice(index, 1);
  }
};

const beforeFileUpload = (file) => {
  const isValidType = ['image/jpeg', 'image/png', 'application/pdf'].includes(file.type);
  const isLt10M = file.size / 1024 / 1024 < 10;
  
  if (!isValidType) {
    ElMessage.error('只能上传JPG/PNG/PDF格式的文件!');
    return false;
  }
  if (!isLt10M) {
    ElMessage.error('文件大小不能超过10MB!');
    return false;
  }
  return true;
};

const submitApplication = async () => {
  if (!applicationFormRef.value) return;
  
  try {
    await applicationFormRef.value.validate();
    
    loading.value = true;
    
    const data = {
      task_id: props.selectedTask.id,
      message: applicationForm.message,
      experience: applicationForm.experience,
      plan: applicationForm.plan,
      price_offer: Number(applicationForm.price_offer),
      contact: applicationForm.contact,
      files: fileList.value.map(file => file.raw || file)
    };
    
    const response = await workflowAPI.submitApplication(data);
    
    ElMessage.success('申请提交成功！');
    
    // 清空表单
    resetForm();
    
    // 通知父组件
    emit('application-submitted', response);
    
  } catch (error) {
    console.error('提交申请失败:', error);
    if (error.response?.data?.message) {
      ElMessage.error(error.response.data.message);
    } else {
      ElMessage.error('提交申请失败，请重试');
    }
  } finally {
    loading.value = false;
  }
};

const saveDraft = async () => {
  try {
    loading.value = true;
    
    const draft = {
      task_id: props.selectedTask.id,
      message: applicationForm.message,
      experience: applicationForm.experience,
      plan: applicationForm.plan,
      price_offer: Number(applicationForm.price_offer) || 0,
      contact: applicationForm.contact,
      files: fileList.value
    };
    
    await workflowAPI.saveApplicationDraft(draft);
    
    ElMessage.success('草稿保存成功！');
    emit('save-draft', draft);
    
  } catch (error) {
    console.error('保存草稿失败:', error);
    ElMessage.error('保存草稿失败，请重试');
  } finally {
    loading.value = false;
  }
};

const loadDraft = async () => {
  if (!props.selectedTask.id) return;
  
  try {
    loading.value = true;
    
    const draft = await workflowAPI.getApplicationDraft(props.selectedTask.id);
    
    if (draft) {
      applicationForm.message = draft.message || '';
      applicationForm.experience = draft.experience || '';
      applicationForm.plan = draft.plan || '';
      applicationForm.price_offer = draft.price_offer || '';
      applicationForm.contact = draft.contact || '';
      
      if (draft.files) {
        fileList.value = draft.files;
      }
      
      ElMessage.success('草稿加载成功！');
    }
    
  } catch (error) {
    console.error('加载草稿失败:', error);
    // 草稿不存在时不显示错误
  } finally {
    loading.value = false;
  }
};

const resetForm = () => {
  applicationForm.message = '';
  applicationForm.experience = '';
  applicationForm.plan = '';
  applicationForm.price_offer = '';
  applicationForm.contact = '';
  fileList.value = [];
  
  if (applicationFormRef.value) {
    applicationFormRef.value.resetFields();
  }
};

const goBackToDetail = () => {
  emit('go-back-to-detail');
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

.apply-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.no-task-selected {
  text-align: center;
  padding: 60px 20px;
}
</style>
