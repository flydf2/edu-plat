<template>
  <div class="edit-live">
    <div class="edit-container">
      <div class="edit-header">
        <h1>✏️ 编辑直播间</h1>
        <p>修改您的直播间信息</p>
      </div>
      
      <el-form 
        ref="editFormRef" 
        :model="editForm" 
        :rules="formRules" 
        label-width="100px"
        class="edit-form"
        v-loading="loading"
      >
        <!-- 直播标题 -->
        <el-form-item label="直播标题" prop="title">
          <el-input
            v-model="editForm.title"
            placeholder="请输入直播标题（1-100字符）"
            :maxlength="100"
            show-word-limit
            clearable
          />
        </el-form-item>
        
        <!-- 直播分类 -->
        <el-form-item label="直播分类" prop="category">
          <el-select
            v-model="editForm.category"
            placeholder="请选择直播分类"
            style="width: 100%"
          >
            <el-option
              v-for="category in liveStore.categories"
              :key="category.value"
              :label="category.label"
              :value="category.value"
            />
          </el-select>
        </el-form-item>
        
        <!-- 直播描述 -->
        <el-form-item label="直播描述" prop="description">
          <el-input
            v-model="editForm.description"
            type="textarea"
            :rows="4"
            placeholder="请介绍您的直播内容，让观众更好地了解..."
            :maxlength="500"
            show-word-limit
          />
        </el-form-item>
        
        <!-- 封面图片 -->
        <el-form-item label="封面图片">
          <div class="cover-upload">
            <el-upload
              class="cover-uploader"
              :show-file-list="false"
              :before-upload="beforeCoverUpload"
              :http-request="handleCoverUpload"
              accept="image/*"
            >
              <img v-if="editForm.cover_image" :src="editForm.cover_image" class="cover-image" />
              <div v-else class="cover-placeholder">
                <el-icon class="cover-icon"><Plus /></el-icon>
                <div class="cover-text">{{ originalRoom?.cover_image ? '更换封面' : '上传封面' }}</div>
              </div>
            </el-upload>
            <div class="cover-tips">
              <p>• 建议尺寸：16:9 (如 1280x720)</p>
              <p>• 文件大小：不超过 2MB</p>
              <p>• 支持格式：JPG、PNG</p>
              <el-button 
                v-if="editForm.cover_image && originalRoom?.cover_image" 
                link 
                type="danger" 
                @click="removeCover"
                size="small"
              >
                删除封面
              </el-button>
            </div>
          </div>
        </el-form-item>
        
        <!-- 直播标签 -->
        <el-form-item label="直播标签">
          <div class="tags-input">
            <el-tag
              v-for="tag in editForm.tags"
              :key="tag"
              closable
              @close="removeTag(tag)"
              class="tag-item"
            >
              {{ tag }}
            </el-tag>
            <el-input
              v-if="showTagInput"
              ref="tagInputRef"
              v-model="newTag"
              size="small"
              style="width: 120px"
              @keyup.enter="addTag"
              @blur="addTag"
            />
            <el-button
              v-else
              size="small"
              @click="showTagInputFn"
              :disabled="editForm.tags.length >= 5"
            >
              <el-icon><Plus /></el-icon>
              添加标签
            </el-button>
          </div>
          <div class="tags-tips">
            最多添加5个标签，每个标签不超过10个字符
          </div>
        </el-form-item>
        
        <!-- 高级设置 -->
        <el-form-item label="高级设置">
          <div class="advanced-settings">
            <el-checkbox v-model="editForm.is_recording">
              开启录制（直播结束后自动保存回放）
            </el-checkbox>
            <el-checkbox v-model="editForm.enable_chat">
              开启聊天（观众可以发送弹幕和评论）
            </el-checkbox>
            <el-checkbox v-model="editForm.enable_gifts">
              开启礼物（观众可以发送虚拟礼物）
            </el-checkbox>
          </div>
        </el-form-item>
        
        <!-- 操作按钮 -->
        <el-form-item>
          <div class="form-actions">
            <el-button @click="goBack" size="large">
              取消
            </el-button>
            <el-button 
              type="info" 
              @click="resetForm" 
              size="large"
              plain
            >
              <el-icon><RefreshLeft /></el-icon>
              重置
            </el-button>
            <el-button 
              type="primary" 
              @click="handleUpdate" 
              :loading="updating"
              size="large"
            >
              保存修改
            </el-button>
          </div>
        </el-form-item>
      </el-form>
    </div>
    
    <!-- 更新成功对话框 -->
    <el-dialog
      v-model="showSuccessDialog"
      title="✅ 直播间更新成功！"
      width="500px"
      :close-on-click-modal="false"
      :close-on-press-escape="false"
    >
      <div class="success-content">
        <div class="success-info">
          <h3>{{ editForm.title }}</h3>
          <p>房间ID: {{ originalRoom?.room_id }}</p>
          <p>您的直播间信息已更新成功。</p>
        </div>
        
        <div class="success-actions">
          <el-button @click="goToManage">返回管理页面</el-button>
          <el-button type="primary" @click="goToRoom">查看直播间</el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { useLiveStore } from '@/store/modules/live'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, RefreshLeft } from '@element-plus/icons-vue'
import type { UpdateLiveRoomParams, LiveRoom } from '@/api/live'
import { isDevelopmentMode } from '@/config/app'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()
const liveStore = useLiveStore()

// 表单引用
const editFormRef = ref()
const tagInputRef = ref()

// 获取房间ID
const roomId = computed(() => route.params.roomId as string)

// 原始房间数据
const originalRoom = ref<LiveRoom | null>(null)

// 表单数据
const editForm = reactive({
  title: '',
  category: '',
  description: '',
  cover_image: '',
  tags: [] as string[],
  is_recording: true,
  enable_chat: true,
  enable_gifts: false
})

// 状态数据
const loading = ref(false)
const updating = ref(false)
const showSuccessDialog = ref(false)

// 标签输入
const showTagInput = ref(false)
const newTag = ref('')

// 表单验证规则
const formRules = {
  title: [
    { required: true, message: '请输入直播标题', trigger: 'blur' },
    { min: 1, max: 100, message: '标题长度在1-100个字符之间', trigger: 'blur' }
  ],
  category: [
    { required: true, message: '请选择直播分类', trigger: 'change' }
  ],
  description: [
    { max: 500, message: '描述不能超过500个字符', trigger: 'blur' }
  ]
}

// 封面图片上传前验证
const beforeCoverUpload = (file: File) => {
  const isImage = file.type.startsWith('image/')
  const isLt2M = file.size / 1024 / 1024 < 2
  
  if (!isImage) {
    ElMessage.error('只能上传图片文件！')
    return false
  }
  if (!isLt2M) {
    ElMessage.error('图片大小不能超过 2MB！')
    return false
  }
  return true
}

// 处理封面图片上传
const handleCoverUpload = (option: any) => {
  const file = option.file
  const reader = new FileReader()
  reader.onload = (e) => {
    editForm.cover_image = e.target?.result as string
  }
  reader.readAsDataURL(file)
}

// 删除封面
const removeCover = () => {
  editForm.cover_image = ''
}

// 显示标签输入框
const showTagInputFn = () => {
  showTagInput.value = true
  nextTick(() => {
    tagInputRef.value?.focus()
  })
}

// 添加标签
const addTag = () => {
  const tag = newTag.value.trim()
  if (!tag) {
    showTagInput.value = false
    return
  }
  
  if (tag.length > 10) {
    ElMessage.warning('标签不能超过10个字符')
    return
  }
  
  if (editForm.tags.includes(tag)) {
    ElMessage.warning('标签已存在')
    return
  }
  
  if (editForm.tags.length >= 5) {
    ElMessage.warning('最多只能添加5个标签')
    return
  }
  
  editForm.tags.push(tag)
  newTag.value = ''
  showTagInput.value = false
}

// 移除标签
const removeTag = (tag: string) => {
  const index = editForm.tags.indexOf(tag)
  if (index > -1) {
    editForm.tags.splice(index, 1)
  }
}

// 填充表单数据
const fillFormData = (room: LiveRoom) => {
  editForm.title = room.title
  editForm.category = room.category
  editForm.description = room.description || ''
  editForm.cover_image = room.cover_image || ''
  editForm.tags = room.tags ? room.tags.split(',').filter(tag => tag.trim()) : []
  editForm.is_recording = room.is_recording
  editForm.enable_chat = true // 这些字段可能在后端模型中没有，使用默认值
  editForm.enable_gifts = false
}

// 重置表单
const resetForm = () => {
  if (originalRoom.value) {
    fillFormData(originalRoom.value)
    ElMessage.success('表单已重置为原始数据')
  }
}

// 检测表单是否有变化
const hasChanges = computed(() => {
  if (!originalRoom.value) return false
  
  const originalTags = originalRoom.value.tags ? originalRoom.value.tags.split(',').filter(tag => tag.trim()) : []
  const currentTags = editForm.tags
  
  return (
    editForm.title !== originalRoom.value.title ||
    editForm.category !== originalRoom.value.category ||
    editForm.description !== (originalRoom.value.description || '') ||
    editForm.cover_image !== (originalRoom.value.cover_image || '') ||
    JSON.stringify(currentTags) !== JSON.stringify(originalTags) ||
    editForm.is_recording !== originalRoom.value.is_recording
  )
})

// 更新直播间
const handleUpdate = async () => {
  // 验证表单
  const valid = await editFormRef.value.validate()
  if (!valid) return
  
  // 检查是否有修改
  if (!hasChanges.value) {
    ElMessage.info('没有检测到任何修改')
    return
  }
  
  updating.value = true
  try {
    const updateParams: UpdateLiveRoomParams = {
      title: editForm.title,
      description: editForm.description,
      category: editForm.category,
      tags: editForm.tags.join(',') // 将数组转为逗号分隔的字符串
    }
    
    // 在开发环境模拟更新
    if (isDevelopmentMode()) {
      await new Promise(resolve => setTimeout(resolve, 1000))
      
      // 模拟更新成功
      if (originalRoom.value) {
        originalRoom.value = {
          ...originalRoom.value,
          ...updateParams,
          updated_at: new Date().toISOString()
        }
      }
    } else {
      // 生产环境调用真实API
      const updatedRoom = await liveStore.updateLiveRoom(roomId.value, updateParams)
      originalRoom.value = updatedRoom
    }
    
    ElMessage.success('直播间信息更新成功！')
    showSuccessDialog.value = true
  } catch (error: any) {
    ElMessage.error(error.message || '更新直播间失败')
  } finally {
    updating.value = false
  }
}

// 返回上页
const goBack = async () => {
  if (hasChanges.value) {
    try {
      await ElMessageBox.confirm(
        '您有未保存的修改，确定要离开吗？',
        '提示',
        {
          confirmButtonText: '确定离开',
          cancelButtonText: '继续编辑',
          type: 'warning',
        }
      )
    } catch {
      return // 用户取消
    }
  }
  
  router.back()
}

// 返回管理页面
const goToManage = () => {
  showSuccessDialog.value = false
  router.push('/live/manage')
}

// 查看直播间
const goToRoom = () => {
  showSuccessDialog.value = false
  if (originalRoom.value?.room_id) {
    router.push(`/live/room/${originalRoom.value.room_id}`)
  }
}

// 页面初始化
onMounted(async () => {
  // 检查权限
  if (!authStore.canCreateLive) {
    ElMessage.error('您没有编辑直播间的权限')
    router.push('/live/home')
    return
  }
  
  if (!roomId.value) {
    ElMessage.error('房间ID不能为空')
    router.push('/live/home')
    return
  }
  
  loading.value = true
  
  try {
    // 加载分类数据
    await liveStore.fetchCategories()
    
    // 加载直播间详情
    const room = await liveStore.fetchLiveRoomDetail(roomId.value)
    originalRoom.value = room
    
    // 检查是否是房间所有者
    const currentUserId = authStore.user?.id
    const roomUserId = room.user_id
    
    // 类型转换以确保正确比较
    const normalizedCurrentUserId = typeof currentUserId === 'string' ? parseInt(currentUserId) : currentUserId
    const normalizedRoomUserId = typeof roomUserId === 'string' ? parseInt(roomUserId) : roomUserId
    
    if (normalizedRoomUserId !== normalizedCurrentUserId) {
      ElMessage.error('您只能编辑自己的直播间')
      router.push('/live/home')
      return
    }
    
    // 填充表单数据
    fillFormData(room)
  } catch (error: any) {
    ElMessage.error(error.message || '加载直播间信息失败')
    router.push('/live/home')
  } finally {
    loading.value = false
  }
})
</script>

<style lang="scss" scoped>
.edit-live {
  min-height: calc(100vh - 60px);
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
  display: flex;
  align-items: center;
  justify-content: center;

  .edit-container {
    width: 100%;
    max-width: 800px;
    background: white;
    border-radius: 16px;
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);
    overflow: hidden;

    .edit-header {
      background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
      color: white;
      padding: 30px;
      text-align: center;

      h1 {
        font-size: 28px;
        margin: 0 0 8px;
        font-weight: 600;
      }

      p {
        font-size: 16px;
        opacity: 0.9;
        margin: 0;
      }
    }

    .edit-form {
      padding: 40px;

      .el-form-item {
        margin-bottom: 24px;

        :deep(.el-form-item__label) {
          font-weight: 600;
          color: #1f2937;
        }
      }

      // 封面上传样式
      .cover-upload {
        display: flex;
        gap: 20px;
        align-items: flex-start;

        .cover-uploader {
          :deep(.el-upload) {
            border: 2px dashed #d1d5db;
            border-radius: 8px;
            cursor: pointer;
            position: relative;
            overflow: hidden;
            transition: all 0.3s;
            width: 200px;
            height: 120px;
            display: flex;
            align-items: center;
            justify-content: center;

            &:hover {
              border-color: #409eff;
            }
          }

          .cover-image {
            width: 200px;
            height: 120px;
            object-fit: cover;
            border-radius: 6px;
          }

          .cover-placeholder {
            text-align: center;
            color: #8c939d;

            .cover-icon {
              font-size: 28px;
              margin-bottom: 8px;
            }

            .cover-text {
              font-size: 14px;
            }
          }
        }

        .cover-tips {
          flex: 1;
          font-size: 12px;
          color: #6b7280;
          line-height: 1.5;

          p {
            margin: 0 0 4px;
          }
        }
      }

      // 标签输入样式
      .tags-input {
        display: flex;
        flex-wrap: wrap;
        gap: 8px;
        align-items: center;
        margin-bottom: 8px;

        .tag-item {
          margin: 0;
        }
      }

      .tags-tips {
        font-size: 12px;
        color: #6b7280;
      }

      // 高级设置样式
      .advanced-settings {
        display: flex;
        flex-direction: column;
        gap: 12px;

        .el-checkbox {
          margin: 0;

          :deep(.el-checkbox__label) {
            font-size: 14px;
            color: #374151;
          }
        }
      }

      // 操作按钮样式
      .form-actions {
        display: flex;
        gap: 16px;
        justify-content: center;
        margin-top: 30px;

        .el-button {
          min-width: 120px;
        }
      }
    }
  }

  // 成功对话框样式
  :deep(.el-dialog) {
    .success-content {
      text-align: center;

      .success-info {
        margin-bottom: 30px;

        h3 {
          color: #1f2937;
          margin-bottom: 12px;
          font-size: 18px;
        }

        p {
          color: #6b7280;
          margin: 8px 0;
          line-height: 1.5;

          &:first-of-type {
            font-weight: 600;
            color: #f093fb;
          }
        }
      }

      .success-actions {
        display: flex;
        gap: 16px;
        justify-content: center;

        .el-button {
          min-width: 120px;
        }
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .edit-live {
    padding: 10px;

    .edit-container {
      margin: 0;

      .edit-header {
        padding: 20px;

        h1 {
          font-size: 24px;
        }

        p {
          font-size: 14px;
        }
      }

      .edit-form {
        padding: 20px;

        .cover-upload {
          flex-direction: column;
          align-items: center;
          text-align: center;
        }

        .advanced-settings {
          gap: 8px;
        }

        .form-actions {
          flex-direction: column;
          align-items: center;

          .el-button {
            width: 100%;
            max-width: 200px;
          }
        }
      }
    }
  }
}
</style>