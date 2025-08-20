<template>
  <el-dialog
    v-model="visible"
    title="新建聊天"
    width="500px"
    @close="handleClose"
  >
    <el-form>
      <el-form-item label="选择学生">
        <el-select
          v-model="selectedStudent"
          filterable
          remote
          reserve-keyword
          placeholder="搜索学生姓名或邮箱"
          :remote-method="searchStudents"
          :loading="searchingStudents"
          style="width: 100%"
        >
          <el-option
            v-for="student in studentOptions"
            :key="student.id"
            :label="student.nickname || student.username"
            :value="student"
          >
            <div class="student-option">
              <img :src="student.avatar_url || 'https://picsum.photos/32/32'" :alt="student.nickname || student.username" class="option-avatar" />
              <div>
                <div>{{ student.nickname || student.username }}</div>
                <div class="option-email">{{ student.email }}</div>
              </div>
            </div>
          </el-option>
        </el-select>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="handleClose">取消</el-button>
      <el-button type="primary" @click="createChat" :disabled="!selectedStudent">开始聊天</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import type { UserInfo } from '@/api/user'

interface Props {
  modelValue: boolean
}

const props = defineProps<Props>()
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  'create-chat': [student: UserInfo]
}>()

const visible = ref(false)
const selectedStudent = ref<UserInfo | null>(null)
const studentOptions = ref<UserInfo[]>([])
const searchingStudents = ref(false)

watch(() => props.modelValue, (newVal) => {
  visible.value = newVal
})

watch(visible, (newVal) => {
  emit('update:modelValue', newVal)
})

const handleClose = () => {
  visible.value = false
  selectedStudent.value = null
  studentOptions.value = []
}

const searchStudents = async (query: string) => {
  if (!query.trim()) {
    studentOptions.value = []
    return
  }
  
  searchingStudents.value = true
  try {
    // 这里应该调用搜索学生的API
    // 模拟数据
    studentOptions.value = [
      {
        id: 1,
        username: 'zhangsan',
        email: 'zhangsan@example.com',
        nickname: '张三',
        avatar_url: 'https://picsum.photos/32/32',
        role: 'student',
        status: 'active',
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-01T00:00:00Z'
      },
      {
        id: 2,
        username: 'lisi',
        email: 'lisi@example.com',
        nickname: '李四',
        avatar_url: 'https://picsum.photos/32/32',
        role: 'student',
        status: 'active',
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-01T00:00:00Z'
      }
    ]
  } catch (error) {
    console.error('搜索学生失败:', error)
  } finally {
    searchingStudents.value = false
  }
}

const createChat = () => {
  if (selectedStudent.value) {
    emit('create-chat', selectedStudent.value)
    handleClose()
  }
}
</script>

<style lang="scss" scoped>
.student-option {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 0;

  .option-avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    object-fit: cover;
  }

  .option-email {
    font-size: 12px;
    color: #909399;
  }
}
</style>