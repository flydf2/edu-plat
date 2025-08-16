<template>
  <div class="teacher-task-edit">
    <div class="page-header">
      <h1>{{ $route.params.id ? '编辑教学任务' : '创建教学任务' }}</h1>
      <div class="header-actions">
        <el-button @click="handleCancel">取消</el-button>
        <el-button type="primary" @click="handleSubmit">保存</el-button>
      </div>
    </div>

    <el-form ref="taskFormRef" :model="taskForm" :rules="taskRules" class="task-form">
      <el-card class="form-card">
        <template #header>
          <div class="card-header">
            <span>基本信息</span>
          </div>
        </template>
        <el-row :gutter="20">
          <el-col :span="24">
            <el-form-item label="任务标题" prop="title">
              <el-input v-model="taskForm.title" placeholder="请输入任务标题" :maxlength="100" show-word-limit></el-input>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="科目" prop="subject">
              <el-select v-model="taskForm.subject" placeholder="请选择科目">
                <el-option label="数学" value="数学"></el-option>
                <el-option label="语文" value="语文"></el-option>
                <el-option label="英语" value="英语"></el-option>
                <el-option label="物理" value="物理"></el-option>
                <el-option label="化学" value="化学"></el-option>
                <el-option label="生物" value="生物"></el-option>
                <el-option label="历史" value="历史"></el-option>
                <el-option label="地理" value="地理"></el-option>
                <el-option label="政治" value="政治"></el-option>
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="年级" prop="grade">
              <el-select v-model="taskForm.grade" placeholder="请选择年级">
                <el-option label="初一" value="初一"></el-option>
                <el-option label="初二" value="初二"></el-option>
                <el-option label="初三" value="初三"></el-option>
                <el-option label="高一" value="高一"></el-option>
                <el-option label="高二" value="高二"></el-option>
                <el-option label="高三" value="高三"></el-option>
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="教学类型" prop="type">
              <el-select v-model="taskForm.type" placeholder="请选择教学类型">
                <el-option label="一对一" value="一对一"></el-option>
                <el-option label="小班课" value="小班课"></el-option>
                <el-option label="大班课" value="大班课"></el-option>
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
      </el-card>

      <el-card class="form-card">
        <template #header>
          <div class="card-header">
            <span>教学内容</span>
          </div>
        </template>
        <el-form-item label="教学描述" prop="description">
          <el-input v-model="taskForm.description" type="textarea" placeholder="请详细描述教学内容和目标" :rows="4"></el-input>
        </el-form-item>
        <el-form-item label="适合人群" prop="suitable_for">
          <el-input v-model="taskForm.suitable_for" placeholder="请描述适合的学生群体" :maxlength="200" show-word-limit></el-input>
        </el-form-item>
      </el-card>

      <el-card class="form-card">
        <template #header>
          <div class="card-header">
            <span>教学地点</span>
          </div>
        </template>
        <el-form-item label="教学方式" prop="location_type">
          <el-radio-group v-model="taskForm.location_type">
            <el-radio label="online">线上教学</el-radio>
            <el-radio label="offline">线下教学</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="taskForm.location_type === 'offline'" label="详细地址" prop="location_address">
          <el-input v-model="taskForm.location_address" placeholder="请输入详细地址" :maxlength="200" show-word-limit></el-input>
        </el-form-item>
      </el-card>

      <el-card class="form-card">
        <template #header>
          <div class="card-header">
          </div>
        </template>
        <el-form-item label="联系方式" prop="contact_info">
          <el-input v-model="taskForm.contact_info" placeholder="请输入您的联系方式" :maxlength="50" show-word-limit></el-input>
        </el-form-item>
      </el-card>

      <el-card class="form-card">
        <template #header>
          <div class="card-header">
            <span>其他设置</span>
          </div>
        </template>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="状态" prop="status" v-if="taskId">
              <el-select v-model="taskForm.status" placeholder="请选择任务状态">
                <el-option label="激活" value="active"></el-option>
                <el-option label="暂停" value="paused"></el-option>
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="标签" prop="tags">
              <el-input v-model="tagsStr" placeholder="多个标签用逗号分隔" @change="updateTags"></el-input>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="价格" prop="price.amount">
              <el-input v-model.number="taskForm.price.amount" placeholder="请输入价格" suffix="元/小时"></el-input>
            </el-form-item>
          </el-col>
        </el-row>
      </el-card>
    </el-form>
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, onMounted } from 'vue';
import { ElMessage } from 'element-plus';
import { useRouter, useRoute } from 'vue-router';
import { taskAPIWrapper } from '../../api/task-mock';
import type { TaskStatus, TaskType } from '../../api/task';

const router = useRouter();
const route = useRoute();
const taskId = route.params.id as string;
const taskFormRef = ref<any>(null);

const taskForm = reactive({
  title: '',
  subject: '',
  grade: '',
  type: '',
  description: '',
  suitable_for: '',
  location_type: 'online',
  location_address: '',
  contact_info: '',
  status: 'active',
  price: {
    amount: 0,
    unit: 'per_hour'
  },
  tags: [] as string[]
});

const tagsStr = ref('');

const taskRules = {
  title: [
    { required: true, message: '请输入任务标题', trigger: 'blur' },
    { min: 5, max: 100, message: '标题长度在5到100个字符之间', trigger: 'blur' }
  ],
  subject: [
    { required: true, message: '请选择科目', trigger: 'change' }
  ],
  grade: [
    { required: true, message: '请选择年级', trigger: 'change' }
  ],
  type: [
    { required: true, message: '请选择教学类型', trigger: 'change' }
  ],
  description: [
    { required: true, message: '请输入教学描述', trigger: 'blur' },
    { min: 20, max: 1000, message: '描述长度在20到1000个字符之间', trigger: 'blur' }
  ],
  suitable_for: [
    { required: true, message: '请描述适合人群', trigger: 'blur' },
    { min: 10, max: 200, message: '描述长度在10到200个字符之间', trigger: 'blur' }
  ],
  contact_info: [
    { required: true, message: '请输入联系方式', trigger: 'blur' },
    { min: 5, max: 50, message: '联系方式长度在5到50个字符之间', trigger: 'blur' }
  ],
  'price.amount': [
    { required: true, message: '请输入价格', trigger: 'blur' },
    { type: 'number', min: 1, message: '价格必须大于0', trigger: 'blur' }
  ],
  location_address: [
    { required: () => taskForm.location_type === 'offline', message: '请输入详细地址', trigger: 'blur' },
    { min: 5, max: 200, message: '地址长度在5到200个字符之间', trigger: 'blur' }
  ]
};

// 加载任务数据
const loadTaskData = async () => {
  if (taskId) {
    try {
      const response = await taskAPIWrapper.getTaskDetail(Number(taskId));
      if (response.code === 200) {
        Object.assign(taskForm, response.data);
        // 将tags数组转换为字符串
        tagsStr.value = taskForm.tags.join(',');
      } else {
        ElMessage.error(response.message || '加载任务数据失败');
      }
    } catch (error) {
      ElMessage.error('加载任务数据失败');
    }
  }
};

// 更新标签
const updateTags = () => {
  taskForm.tags = tagsStr.value.split(',').map(tag => tag.trim()).filter(tag => tag);
};

// 提交表单
const handleSubmit = async () => {
  try {
    // 表单验证
    await taskFormRef.value.validate();
    
    try {
      let response;
      if (taskId) {
        // 更新任务
        response = await taskAPIWrapper.updateTask(Number(taskId), taskForm);
      } else {
        // 创建任务
        response = await taskAPIWrapper.createTask(taskForm);
      }
      
      if (response.code === 200) {
        ElMessage.success(response.message || (taskId ? '任务更新成功' : '任务创建成功'));
        router.push('/teacher/tasks');
      } else {
        ElMessage.error(response.message || '操作失败');
      }
    } catch (error) {
      ElMessage.error('操作失败');
    }
  } catch (error) {
    // 表单验证失败，Element Plus会自动显示错误提示
    ElMessage.warning('请检查表单中的错误项');
  }
};

// 取消操作
const handleCancel = () => {
  router.push('/teacher/tasks');
};

// 页面加载时执行
onMounted(() => {
  loadTaskData();
});
</script>

<style lang="scss" scoped>
.teacher-task-edit {
  padding: 20px;
  .page-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 20px;
  }
  .header-actions {
    display: flex;
    gap: 10px;
  }
  .form-card {
    margin-bottom: 20px;
  }
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  .submit-button {
    width: 120px;
  }
  .cancel-button {
    width: 100px;
  }
}

@media (max-width: 768px) {
  .teacher-task-edit {
    padding: 10px;
  }
  .page-header {
    flex-direction: column;
    align-items: flex-start;
  }
  .header-actions {
    margin-top: 10px;
    width: 100%;
  }
}
</style>