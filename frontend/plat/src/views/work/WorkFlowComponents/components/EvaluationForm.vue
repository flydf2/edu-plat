<template>
  <div class="evaluation-form">
    <h4>评价反馈</h4>
    <el-form :model="formData" label-width="100px">
      <el-form-item label="整体评分">
        <el-rate v-model="formData.overallRating" />
      </el-form-item>
      
      <el-form-item label="教学质量">
        <el-rate v-model="formData.teachingQuality" />
      </el-form-item>
      
      <el-form-item label="沟通效果">
        <el-rate v-model="formData.communication" />
      </el-form-item>
      
      <el-form-item label="时间守时">
        <el-rate v-model="formData.punctuality" />
      </el-form-item>
      
      <el-form-item label="评价内容">
        <el-input
          v-model="formData.comment"
          type="textarea"
          :rows="4"
          placeholder="请分享您的工作体验和感受..."
        />
      </el-form-item>
      
      <el-form-item label="改进建议">
        <el-input
          v-model="formData.suggestions"
          type="textarea"
          :rows="3"
          placeholder="如有改进建议请说明..."
        />
      </el-form-item>
      
      <el-form-item>
        <el-button type="primary" @click="handleSubmit">提交评价</el-button>
        <el-button @click="handleSaveDraft">保存草稿</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';

interface EvaluationFormData {
  overallRating: number;
  teachingQuality: number;
  communication: number;
  punctuality: number;
  comment: string;
  suggestions: string;
}

interface Props {
  modelValue: EvaluationFormData;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:modelValue': [value: EvaluationFormData];
  'submit': [data: EvaluationFormData];
  'save-draft': [data: EvaluationFormData];
}>();

const formData = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
});

const handleSubmit = () => {
  emit('submit', { ...formData.value });
};

const handleSaveDraft = () => {
  emit('save-draft', { ...formData.value });
};
</script>

<style scoped>
.evaluation-form {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.evaluation-form h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 20px;
}

@media (max-width: 768px) {
  .evaluation-form {
    padding: 20px;
  }
  
  .evaluation-form h4 {
    font-size: 18px;
  }
}
</style>
