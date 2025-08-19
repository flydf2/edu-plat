<template>
  <div class="message-input-area">
    <div class="input-toolbar">
      <el-button
        type="text"
        :icon="Picture"
        @click="triggerImageUpload"
        :disabled="uploading"
        title="发送图片"
      />
      <el-button
        type="text"
        :icon="Document"
        @click="triggerFileUpload"
        :disabled="uploading"
        title="发送文件"
      />
      <input
        ref="imageInputRef"
        type="file"
        accept="image/*"
        style="display: none"
        @change="handleImageUpload"
        multiple
      />
      <input
        ref="fileInputRef"
        type="file"
        style="display: none"
        @change="handleFileUpload"
        multiple
      />
    </div>
    
    <div class="input-content">
      <el-input
        v-model="messageText"
        type="textarea"
        :rows="2"
        placeholder="输入消息..."
        @keyup.enter="handleSendMessage"
        :disabled="sending || uploading"
        resize="none"
      />
      <el-button
        type="primary"
        @click="handleSendMessage"
        :loading="sending || uploading"
        :disabled="!canSend"
      >
        发送
      </el-button>
    </div>
    
    <!-- 文件预览区域 -->
    <div v-if="previewFiles.length > 0" class="file-preview">
      <div
        v-for="(file, index) in previewFiles"
        :key="index"
        class="preview-item"
      >
        <img
          v-if="file.type === 'image'"
          :src="file.url"
          class="preview-image"
          @click="previewImage(file.url)"
        />
        <div v-else class="preview-file">
          <el-icon size="24"><Document /></el-icon>
          <span class="file-name">{{ file.name }}</span>
          <span class="file-size">{{ formatFileSize(file.size) }}</span>
        </div>
        <el-button
          type="text"
          :icon="Close"
          @click="removePreviewFile(index)"
          class="remove-btn"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { Picture, Document, Close } from '@element-plus/icons-vue'
import { ElMessage, ElImage } from 'element-plus'

interface PreviewFile {
  type: 'image' | 'file'
  file: File
  url: string
  name: string
  size: number
}

interface Props {
  sending?: boolean
  uploading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  sending: false,
  uploading: false
})

const emit = defineEmits<{
  'send-message': [content: string, type: string]
  'send-files': [files: PreviewFile[]]
}>()

const messageText = ref('')
const imageInputRef = ref<HTMLInputElement>()
const fileInputRef = ref<HTMLInputElement>()
const previewFiles = ref<PreviewFile[]>([])

const canSend = computed(() => {
  return messageText.value.trim() || previewFiles.value.length > 0
})

const triggerImageUpload = () => {
  imageInputRef.value?.click()
}

const triggerFileUpload = () => {
  fileInputRef.value?.click()
}

const handleImageUpload = (event: Event) => {
  const target = event.target as HTMLInputElement
  const files = target.files
  if (!files) return
  
  Array.from(files).forEach(file => {
    if (file.type.startsWith('image/')) {
      const url = URL.createObjectURL(file)
      previewFiles.value.push({
        type: 'image',
        file,
        url,
        name: file.name,
        size: file.size
      })
    }
  })
  
  target.value = ''
}

const handleFileUpload = (event: Event) => {
  const target = event.target as HTMLInputElement
  const files = target.files
  if (!files) return
  
  Array.from(files).forEach(file => {
    const url = URL.createObjectURL(file)
    previewFiles.value.push({
      type: 'file',
      file,
      url,
      name: file.name,
      size: file.size
    })
  })
  
  target.value = ''
}

const removePreviewFile = (index: number) => {
  const file = previewFiles.value[index]
  URL.revokeObjectURL(file.url)
  previewFiles.value.splice(index, 1)
}

const handleSendMessage = () => {
  if (!canSend.value) return
  
  if (previewFiles.value.length > 0) {
    emit('send-files', previewFiles.value)
    previewFiles.value = []
  } else if (messageText.value.trim()) {
    emit('send-message', messageText.value, 'text')
    messageText.value = ''
  }
}

const previewImage = (url: string) => {
  ElImage({
    src: url,
    previewSrcList: [url],
    zIndex: 2000
  })
}

const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}
</script>

<style lang="scss" scoped>
.message-input-area {
  border-top: 1px solid #eee;
  padding: 15px 20px;
  background-color: white;

  .input-toolbar {
    display: flex;
    gap: 10px;
    margin-bottom: 10px;
  }

  .input-content {
    display: flex;
    gap: 10px;
    align-items: flex-end;

    .el-textarea {
      flex: 1;
    }

    .el-button {
      align-self: flex-end;
    }
  }

  .file-preview {
    margin-top: 10px;
    display: flex;
    flex-wrap: wrap;
    gap: 10px;

    .preview-item {
      position: relative;
      border: 1px solid #eee;
      border-radius: 4px;
      padding: 8px;
      display: flex;
      align-items: center;
      gap: 8px;
      background-color: #f9fafc;

      .preview-image {
        width: 60px;
        height: 60px;
        object-fit: cover;
        border-radius: 4px;
        cursor: pointer;
      }

      .preview-file {
        display: flex;
        align-items: center;
        gap: 8px;

        .file-name {
          font-size: 12px;
          max-width: 100px;
          overflow: hidden;
          text-overflow: ellipsis;
          white-space: nowrap;
        }

        .file-size {
          font-size: 11px;
          color: #909399;
        }
      }

      .remove-btn {
        position: absolute;
        top: -8px;
        right: -8px;
        padding: 2px;
        background-color: white;
        border-radius: 50%;
        border: 1px solid #ddd;
        color: #909399;

        &:hover {
          color: #f56c6c;
          border-color: #f56c6c;
        }
      }
    }
  }
}
</style>