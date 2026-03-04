<template>
  <div class="user-type-selector">
    <el-radio-group v-model="currentType" @change="handleTypeChange">
      <el-radio-button value="student">学生</el-radio-button>
      <el-radio-button value="teacher">教师</el-radio-button>
    </el-radio-group>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';

interface Props {
  currentType: 'student' | 'teacher';
}

const props = defineProps<Props>();
const emit = defineEmits<{
  (e: 'type-changed', type: 'student' | 'teacher'): void;
}>();

const currentType = ref<'student' | 'teacher'>(props.currentType);

watch(() => props.currentType, (newType) => {
  currentType.value = newType;
});

function handleTypeChange(value: 'student' | 'teacher') {
  emit('type-changed', value);
}
</script>

<style scoped>
.user-type-selector {
  padding: 12px 16px;
  background-color: #f9f9f9;
  border-bottom: 1px solid #e8e8e8;
  display: flex;
  justify-content: center;
}

:deep(.el-radio-group) {
  display: flex;
  gap: 8px;
}

:deep(.el-radio-button__inner) {
  padding: 6px 16px;
  border-radius: 16px;
}
</style>