<template>
  <div class="user-type-selector">
    <semi-radio-group v-model="currentType" @change="handleTypeChange">
      <semi-radio value="student">学生</semi-radio>
      <semi-radio value="teacher">教师</semi-radio>
    </semi-radio-group>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { RadioGroup, Radio } from '@douyinfe/semi-ui';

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

:deep(.semi-radio-group) {
  display: flex;
  gap: 16px;
}
</style>