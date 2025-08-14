<template>
  <el-dialog
    v-model="visible"
    title="群组成员"
    width="400px"
    @close="handleClose"
  >
    <div class="members-list">
      <div v-for="member in members" :key="member.id" class="member-item">
        <img :src="member.avatar || 'https://picsum.photos/32/32'" :alt="member.username" class="member-avatar" />
        <span>{{ member.nickname || member.username }}</span>
        <el-tag v-if="member.role === 'admin'" size="small" type="success">管理员</el-tag>
      </div>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'

interface Member {
  id: number
  username: string
  nickname?: string
  avatar?: string
  role?: string
}

interface Props {
  modelValue: boolean
  members: Member[]
}

const props = defineProps<Props>()
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
}>()

const visible = ref(false)

watch(() => props.modelValue, (newVal) => {
  visible.value = newVal
})

watch(visible, (newVal) => {
  emit('update:modelValue', newVal)
})

const handleClose = () => {
  visible.value = false
}
</script>

<style lang="scss" scoped>
.members-list {
  max-height: 400px;
  overflow-y: auto;

  .member-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 0;
    border-bottom: 1px solid #eee;

    &:last-child {
      border-bottom: none;
    }

    .member-avatar {
      width: 32px;
      height: 32px;
      border-radius: 50%;
      object-fit: cover;
    }

    span {
      flex: 1;
    }
  }
}
</style>