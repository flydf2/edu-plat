<template>
  <div class="create-live">
    <div class="create-container">
      <div class="create-header">
        <h1>🎥 创建直播间</h1>
        <p>填写以下信息来创建您的专属直播间</p>
      </div>
      
      <el-form 
        ref="createFormRef" 
        :model="createForm" 
        :rules="formRules" 
        label-width="100px"
        class="create-form"
      >
        <!-- 直播标题 -->
        <el-form-item label="直播标题" prop="title">
          <el-input
            v-model="createForm.title"
            placeholder="请输入直播标题（1-100字符）"
            :maxlength="100"
            show-word-limit
            clearable
          />
        </el-form-item>
        
        <!-- 直播分类 -->
        <el-form-item label="直播分类" prop="category">
          <el-select
            v-model="createForm.category"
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
            v-model="createForm.description"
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
              <img v-if="createForm.cover_image" :src="createForm.cover_image" class="cover-image" />
              <div v-else class="cover-placeholder">
                <el-icon class="cover-icon"><Plus /></el-icon>
                <div class="cover-text">上传封面</div>
              </div>
            </el-upload>
            <div class="cover-tips">
              <p>• 建议尺寸：16:9 (如 1280x720)</p>
              <p>• 文件大小：不超过 2MB</p>
              <p>• 支持格式：JPG、PNG</p>
            </div>
          </div>
        </el-form-item>
        
        <!-- 直播标签 -->
        <el-form-item label="直播标签">
          <div class="tags-input">
            <el-tag
              v-for="tag in createForm.tags"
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
              :disabled="createForm.tags.length >= 5"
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
            <el-checkbox v-model="createForm.is_recording">
              开启录制（直播结束后自动保存回放）
            </el-checkbox>
            <el-checkbox v-model="createForm.enable_chat">
              开启聊天（观众可以发送弹幕和评论）
            </el-checkbox>
            <el-checkbox v-model="createForm.enable_gifts">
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
              @click="autoFillForm" 
              size="large"
              plain
            >
              <el-icon><MagicStick /></el-icon>
              自动填充表单
            </el-button>
            <el-button 
              type="primary" 
              @click="handleCreate" 
              :loading="creating"
              size="large"
            >
              创建直播间
            </el-button>
          </div>
        </el-form-item>
      </el-form>
    </div>
    
    <!-- 创建成功对话框 -->
    <el-dialog
      v-model="showSuccessDialog"
      title="🎉 直播间创建成功！"
      width="500px"
      :close-on-click-modal="false"
      :close-on-press-escape="false"
    >
      <div class="success-content">
        <div class="success-info">
          <h3>{{ createdRoom?.title }}</h3>
          <p>房间ID: {{ createdRoom?.room_id }}</p>
          <p>您的直播间已创建成功，现在可以开始配置推流设置。</p>
        </div>
        
        <div class="success-actions">
          <el-button @click="goToManage">进入管理页面</el-button>
          <el-button type="primary" @click="startLive">立即开播</el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { useLiveStore } from '@/store/modules/live'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, MagicStick } from '@element-plus/icons-vue'
import type { CreateLiveRoomParams } from '@/api/live'
import { isDevelopmentMode } from '@/config/app'


const router = useRouter()
const authStore = useAuthStore()
const liveStore = useLiveStore()

// 表单引用
const createFormRef = ref()
const tagInputRef = ref()

// 表单数据
const createForm = reactive({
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
const creating = ref(false)
const showSuccessDialog = ref(false)
const createdRoom = ref<any>(null)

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
    createForm.cover_image = e.target?.result as string
  }
  reader.readAsDataURL(file)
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
  
  if (createForm.tags.includes(tag)) {
    ElMessage.warning('标签已存在')
    return
  }
  
  if (createForm.tags.length >= 5) {
    ElMessage.warning('最多只能添加5个标签')
    return
  }
  
  createForm.tags.push(tag)
  newTag.value = ''
  showTagInput.value = false
}

// 移除标签
const removeTag = (tag: string) => {
  const index = createForm.tags.indexOf(tag)
  if (index > -1) {
    createForm.tags.splice(index, 1)
  }
}

// 自动填充表单
const autoFillForm = () => {
  // 示例数据列表
  const sampleData = [
    {
      title: '高中数学基础知识精讲',
      category: 'math',
      description: '本次直播将为同学们详细讲解高中数学基础知识点，包括函数、方程、不等式等重要内容。适合高一高二的同学们收看，老师将通过实例和练习帮助大家掌握解题技巧。',
      tags: ['数学', '高中', '基础', '函数']
    },
    {
      title: '英语口语训练营 - 日常交流篇',
      category: 'english',
      description: '提升英语口语表达能力，从日常对话开始。本次课程将教授实用的英语口语表达，包括问候、购物、餐厅用餐等场景对话，让你的英语更加流利自然。',
      tags: ['英语', '口语', '日常', '交流']
    },
    {
      title: '物理实验课 - 电学基础',
      category: 'physics',
      description: '通过生动有趣的物理实验，深入理解电学基本原理。我们将在线演示各种电学实验，包括串并联电路、欧姆定律验证等，理论与实践相结合。',
      tags: ['物理', '实验', '电学', '原理']
    },
    {
      title: '化学元素周期表详解',
      category: 'chemistry',
      description: '深入解析化学元素周期表的规律和应用。从原子结构到元素性质，从化学键到化学反应，全面系统地讲解化学基础知识。',
      tags: ['化学', '元素', '周期表', '反应']
    },
    {
      title: '编程入门 - Python基础语法',
      category: 'programming',
      description: '零基础学Python编程，从变量、数据类型开始，逐步掌握条件判断、循环结构、函数定义等核心概念。通过实际编程练习，快速入门编程世界。',
      tags: ['编程', 'Python', '入门', '语法']
    }
  ]
  
  // 随机选择一个示例数据
  const randomData = sampleData[Math.floor(Math.random() * sampleData.length)]
  
  // 填充表单
  createForm.title = randomData.title
  createForm.category = randomData.category
  createForm.description = randomData.description
  createForm.tags = [...randomData.tags]
  
  // 随机设置高级选项
  createForm.is_recording = Math.random() > 0.3 // 70%概率开启录制
  createForm.enable_chat = Math.random() > 0.2 // 80%概率开启聊天
  createForm.enable_gifts = Math.random() > 0.5 // 50%概率开启礼物
  
  ElMessage.success('表单已自动填充，您可以根据需要进行调整')
}

// 创建直播间
const handleCreate = async () => {
  // 验证表单
  const valid = await createFormRef.value.validate()
  if (!valid) return
  
  creating.value = true
  try {
    const createParams: CreateLiveRoomParams = {
      title: createForm.title,
      description: createForm.description,
      category: createForm.category,
      tags: createForm.tags.join(',') // 将数组转为逗号分隔的字符串
    }
    
    // 在开发环境模拟创建
    if (isDevelopmentMode()) {
      await new Promise(resolve => setTimeout(resolve, 1000))
      
      // 模拟创建成功的直播间数据
      createdRoom.value = {
        id: Date.now(),
        room_id: `live_${Date.now()}`,
        user_id: 1,
        title: createForm.title,
        category: createForm.category,
        description: createForm.description,
        tags: createForm.tags.join(','),
        status: 'created' as const,
        cover_image: '',
        stream_key: '',
        stream_url: '',
        play_url: '',
        hls_play_url: '',
        record_url: '',
        viewer_count: 0,
        like_count: 0,
        share_count: 0,
        duration: 0,
        max_viewers: 0,
        is_recording: false,
        is_public: true,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString()
      }
    } else {
      // 生产环境调用真实API
      createdRoom.value = await liveStore.createLiveRoom?.(createParams)
    }
    
    ElMessage.success('直播间创建成功！')
    showSuccessDialog.value = true
  } catch (error: any) {
    ElMessage.error(error.message || '创建直播间失败')
  } finally {
    creating.value = false
  }
}

// 返回上页
const goBack = () => {
  router.push('/live/home')
}

// 进入管理页面
const goToManage = () => {
  showSuccessDialog.value = false
  router.push('/live/manage')
}

// 立即开播
const startLive = () => {
  showSuccessDialog.value = false
  if (createdRoom.value?.room_id) {
    router.push(`/live/studio/${createdRoom.value.room_id}`)
  }
}

// 页面初始化
onMounted(async () => {
  // 检查权限
  if (!authStore.canCreateLive) {
    ElMessage.error('您没有创建直播间的权限')
    router.push('/live/home')
    return
  }
  
  // 加载分类数据
  try {
    await liveStore.fetchCategories()
  } catch (error) {
    console.error('加载分类失败:', error)
  }
})
</script>

<style lang="scss" scoped>
.create-live {
  min-height: calc(100vh - 60px);
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
  display: flex;
  align-items: center;
  justify-content: center;

  .create-container {
    width: 100%;
    max-width: 800px;
    background: white;
    border-radius: 16px;
    box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);
    overflow: hidden;

    .create-header {
      background: linear-gradient(135deg, #409eff 0%, #36d1dc 100%);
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

    .create-form {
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
            color: #409eff;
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
  .create-live {
    padding: 10px;

    .create-container {
      margin: 0;

      .create-header {
        padding: 20px;

        h1 {
          font-size: 24px;
        }

        p {
          font-size: 14px;
        }
      }

      .create-form {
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