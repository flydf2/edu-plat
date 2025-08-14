<template>
  <el-dialog
    v-model="visible"
    :title="isEdit ? '编辑章节' : '添加章节'"
    width="500px"
    @close="handleClose"
  >
    <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
      <el-form-item label="章节标题" prop="title">
        <el-input v-model="form.title" placeholder="请输入章节标题" />
      </el-form-item>
      
      <el-form-item label="章节描述" prop="description">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          placeholder="请输入章节描述"
        />
      </el-form-item>
      
      <el-form-item label="排序" prop="sortOrder">
        <el-input-number
          v-model="form.sortOrder"
          :min="1"
          :max="100"
          controls-position="right"
        />
      </el-form-item>
    </el-form>
    
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button type="primary" @click="handleSave" :loading="saving">
          保存
        </el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, computed, watch, nextTick } from 'vue'
import { ElMessage } from 'element-plus'

interface Chapter {
  id?: number
  title: string
  description?: string
  sortOrder?: number
}

interface FormData {
  title: string
  description: string
  sortOrder: number
}

const props = defineProps<{
  modelValue: boolean
  chapter?: Chapter | null
}>()

const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  save: [chapter: Chapter]
}>()

const formRef = ref()
const saving = ref(false)

const form = ref<FormData>({
  title: '',
  description: '',
  sortOrder: 1
})

const rules = {
  title: [
    { required: true, message: '请输入章节标题', trigger: 'blur' },
    { min: 2, max: 50, message: '标题长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  description: [
    { max: 500, message: '描述长度不能超过 500 个字符', trigger: 'blur' }
  ],
  sortOrder: [
    { required: true, message: '请输入排序', trigger: 'blur' },
    { type: 'number', min: 1, max: 100, message: '排序必须在 1 到 100 之间', trigger: 'blur' }
  ]
}

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const isEdit = computed(() => !!props.chapter?.id)

// 监听章节数据变化
watch(
  () => props.chapter,
  (newChapter) => {
    if (newChapter) {
      form.value = {
        title: newChapter.title || '',
        description: newChapter.description || '',
        sortOrder: newChapter.sortOrder || 1
      }
    } else {
      resetForm()
    }
  },
  { immediate: true }
)

const resetForm = () => {
  form.value = {
    title: '',
    description: '',
    sortOrder: 1
  }
}

const handleSave = async () => {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    
    saving.value = true
    
    // 模拟API调用
    await new Promise(resolve => setTimeout(resolve, 500))
    
    const chapterData: Chapter = {
      ...props.chapter,
      ...form.value
    }
    
    emit('save', chapterData)
    
  } catch (error) {
    console.error('表单验证失败:', error)
  } finally {
    saving.value = false
  }
}

const handleClose = () => {
  visible.value = false
  nextTick(() => {
    formRef.value?.resetFields()
    resetForm()
  })
}
</script>

<style scoped>
.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>