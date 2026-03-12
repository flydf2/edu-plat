<template>
  <div class="course-content-management">
    <!-- 头部信息 -->
    <div class="content-header">
      <div class="header-left">
        <el-button type="primary" @click="navigateBack">
          <el-icon><ArrowLeft /></el-icon> 返回
        </el-button>
        <h2>{{ isEditMode ? '编辑课程内容' : '创建课程内容' }}</h2>
      </div>
      <div class="header-right">
        <el-button type="primary" @click="saveCourse" :loading="savingCourse">
          <el-icon><Check /></el-icon> 保存
        </el-button>
      </div>
    </div>

    <!-- 课程基本信息编辑 -->
    <el-card class="course-edit-card">
      <template #header>
        <div class="card-header">
          <span>课程基本信息</span>
        </div>
      </template>
      
      <el-form :model="courseForm" :rules="courseRules" ref="courseFormRef" label-width="120px">
        <el-form-item label="课程标题" prop="title">
          <el-input v-model="courseForm.title" placeholder="请输入课程标题" />
        </el-form-item>
        
        <el-form-item label="课程描述" prop="description">
          <el-input 
            v-model="courseForm.description" 
            type="textarea" 
            :rows="3"
            placeholder="请输入课程描述"
          />
        </el-form-item>
        
        <el-form-item label="课程价格" prop="price">
          <el-input-number 
            v-model="courseForm.price" 
            :min="0" 
            :precision="2" 
            :step="0.1"
            placeholder="请输入课程价格"
          />
        </el-form-item>
        
        <el-form-item label="原价" prop="original_price">
          <el-input-number 
            v-model="courseForm.original_price" 
            :min="0" 
            :precision="2" 
            :step="0.1"
            placeholder="请输入原价"
          />
        </el-form-item>
        
        <el-form-item label="课程封面" prop="cover_image">
          <el-upload
            class="avatar-uploader"
            action="/api/upload/image"
            :show-file-list="false"
            :on-success="handleCoverSuccess"
            :before-upload="beforeCoverUpload"
          >
            <img v-if="courseForm.cover_image" :src="courseForm.cover_image" class="avatar" />
            <el-icon v-else class="avatar-uploader-icon"><Plus /></el-icon>
          </el-upload>
        </el-form-item>
        
        <el-form-item label="课程分类" prop="category_id">
          <el-select v-model="courseForm.category_id" placeholder="请选择课程分类">
            <el-option label="编程开发" :value="1" />
            <el-option label="设计创意" :value="2" />
            <el-option label="商业管理" :value="3" />
            <el-option label="语言学习" :value="4" />
            <el-option label="职业技能" :value="5" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="课程状态" prop="status">
          <el-select v-model="courseForm.status" placeholder="请选择课程状态">
            <el-option label="草稿" value="draft" />
            <el-option label="已发布" value="published" />
            <el-option label="已下架" value="unpublished" />
          </el-select>
        </el-form-item>

        <el-form-item label="课程难度" prop="level">
          <el-select v-model="courseForm.level" placeholder="请选择课程难度">
            <el-option label="初级" value="初级" />
            <el-option label="中级" value="中级" />
            <el-option label="高级" value="高级" />
          </el-select>
        </el-form-item>

        <el-form-item label="课程时长" prop="duration">
          <el-input-number 
            v-model="courseForm.duration" 
            :min="0" 
            placeholder="请输入课程时长（分钟）"
          />
        </el-form-item>

        <el-form-item label="开始日期" prop="start_date">
          <el-date-picker 
            v-model="courseForm.start_date" 
            type="date" 
            placeholder="选择开始日期"
            style="width: 100%"
          />
        </el-form-item>

        <el-form-item label="结束日期" prop="end_date">
          <el-date-picker 
            v-model="courseForm.end_date" 
            type="date" 
            placeholder="选择结束日期"
            style="width: 100%"
          />
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 章节列表 -->
    <el-card class="chapters-card">
      <template #header>
        <div class="chapters-header">
          <span>章节列表</span>
          <div class="header-actions">
            <el-button size="small" type="primary" @click="addChapter">
              <el-icon><Plus /></el-icon> 添加章节
            </el-button>
            <el-button size="small" @click="expandAll">全部展开</el-button>
            <el-button size="small" @click="collapseAll">全部收起</el-button>
            <el-button size="small" type="success" @click="refreshChapters" :loading="loadingChapters">
              <el-icon><Refresh /></el-icon> 刷新数据
            </el-button>
          </div>
        </div>
      </template>

      <div class="chapters-list">
        <div v-if="loadingChapters" class="loading-container">
          <el-skeleton :rows="3" animated />
        </div>
        <div v-else-if="chapters.length === 0" class="empty-container">
          <el-empty description="暂无章节数据，请先添加章节" />
        </div>
        <div v-else v-for="(chapter, chapterIndex) in chapters" :key="chapter.id" class="chapter-item">
          <div class="chapter-header" @click="toggleChapter(chapterIndex)">
            <el-icon :class="chapter.expanded ? 'rotate-90' : ''"><ArrowRight /></el-icon>
            <div class="chapter-info">
              <h4>第{{ chapterIndex + 1 }}章：{{ chapter.title }}</h4>
              <p class="chapter-desc">{{ chapter.description }}</p>
              <div class="chapter-meta">
                <el-tag size="small" type="info">ID: {{ chapter.id }}</el-tag>
                <el-tag size="small">排序: {{ chapter.sort_order }}</el-tag>
                <el-tag size="small" type="success">创建: {{ formatDate(chapter.created_at) }}</el-tag>
                <el-tag size="small" type="warning">更新: {{ formatDate(chapter.updated_at) }}</el-tag>
              </div>
            </div>
            <div class="chapter-actions">
              <el-button size="small" @click.stop="editChapter(chapterIndex)">编辑</el-button>
              <el-button size="small" type="danger" @click.stop="deleteChapter(chapterIndex)">删除</el-button>
              <div class="sort-handle" @mousedown.stop="startDrag(chapterIndex)">
                <el-icon><Menu /></el-icon>
              </div>
            </div>
          </div>

          <div class="chapter-content" v-if="chapter.expanded">
            <div class="lessons-list">
              <div v-if="!chapter.lessons || chapter.lessons.length === 0" class="empty-lessons">
                <el-empty description="暂无课时，请添加课时" :image-size="60" />
              </div>
              <div v-else v-for="(lesson, lessonIndex) in chapter.lessons" :key="lesson.id" class="lesson-item">
                <div class="lesson-info">
                  <el-icon :class="getLessonTypeIcon(lesson.type)">
                    <component :is="getLessonTypeIcon(lesson.type)" />
                  </el-icon>
                  <div class="lesson-details">
                    <h5>{{ chapterIndex + 1 }}.{{ lessonIndex + 1 }} {{ lesson.title }}</h5>
                    <p v-if="lesson.description" class="lesson-desc">{{ lesson.description }}</p>
                    <div class="lesson-meta">
                      <span class="meta-item">
                        <el-tag size="small" :type="lesson.type === 'video' ? 'primary' : lesson.type === 'document' ? 'success' : 'warning'">
                          {{ getLessonTypeText(lesson.type) }}
                        </el-tag>
                      </span>
                      <span class="meta-item">时长: {{ formatDuration(lesson.duration) }}</span>
                      <span class="meta-item" :class="lesson.is_free ? 'free' : 'paid'">
                        {{ lesson.is_free ? '免费' : '付费' }}
                      </span>
                      <span class="meta-item">排序: {{ lesson.sort_order }}</span>
                      <el-tag v-if="lesson.video_url" size="small" type="info">视频</el-tag>
                      <el-tag v-if="lesson.document_url" size="small" type="info">文档</el-tag>
                    </div>
                  </div>
                </div>
                <div class="lesson-actions">
                  <el-button size="small" @click.stop="editLesson(chapterIndex, lessonIndex)">编辑</el-button>
                  <el-button size="small" type="danger" @click.stop="deleteLesson(chapterIndex, lessonIndex)">删除</el-button>
                  <div class="sort-handle" @mousedown.stop="startLessonDrag(chapterIndex, lessonIndex)">
                    <el-icon><Menu /></el-icon>
                  </div>
                </div>
              </div>
            </div>
            <div class="add-lesson-btn">
              <el-button size="small" type="primary" @click="addLesson(chapterIndex)">
                <el-icon><Plus /></el-icon> 添加课时
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </el-card>

    <!-- 添加/编辑章节弹窗 -->
    <el-dialog v-model="chapterDialogVisible" :title="chapterDialogTitle" width="600px">
      <el-form :model="chapterForm" :rules="chapterRules" ref="chapterFormRef" label-width="100px">
        <el-form-item label="章节标题" prop="title">
          <el-input v-model="chapterForm.title" placeholder="请输入章节标题" maxlength="100" show-word-limit />
        </el-form-item>
        <el-form-item label="章节描述" prop="description">
          <el-input 
            v-model="chapterForm.description" 
            type="textarea" 
            :rows="4" 
            placeholder="请输入章节详细描述"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
        <el-form-item label="排序序号" prop="sort_order">
          <el-input-number 
            v-model="chapterForm.sort_order" 
            :min="1" 
            :max="1000" 
            placeholder="排序序号"
          />
          <div class="form-hint">数字越小排序越靠前</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="chapterDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveChapter" :loading="savingChapter">确定</el-button>
      </template>
    </el-dialog>

    <!-- 添加/编辑课时弹窗 -->
    <el-dialog v-model="lessonDialogVisible" :title="lessonDialogTitle" width="700px">
      <el-form :model="lessonForm" :rules="lessonRules" ref="lessonFormRef" label-width="100px">
        <el-form-item label="课时标题" prop="title">
          <el-input v-model="lessonForm.title" placeholder="请输入课时标题" maxlength="100" show-word-limit />
        </el-form-item>
        
        <el-form-item label="课时描述" prop="description">
          <el-input 
            v-model="lessonForm.description" 
            type="textarea" 
            :rows="3" 
            placeholder="请输入课时描述"
            maxlength="300"
            show-word-limit
          />
        </el-form-item>
        
        <el-form-item label="课时类型" prop="type">
          <el-select v-model="lessonForm.type" placeholder="请选择课时类型" @change="handleLessonTypeChange">
            <el-option label="视频" value="video" />
            <el-option label="文档" value="document" />
            <el-option label="测验" value="quiz" />
            <el-option label="Markdown" value="markdown" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="视频文件" v-if="lessonForm.type === 'video'">
          <div class="upload-container">
            <el-upload
              class="upload-video"
              action="/api/upload/video"
              :on-success="handleVideoUploadSuccess"
              :before-upload="beforeVideoUpload"
              :file-list="videoFileList"
              :limit="1"
              accept=".mp4,.avi,.mov,.wmv,.mkv"
            >
              <el-button size="small" type="primary">
                <el-icon><Upload /></el-icon> 点击上传视频
              </el-button>
              <template #tip>
                <div class="upload-hint">支持 mp4、avi、mov、wmv、mkv 格式，最大 200MB</div>
              </template>
            </el-upload>
            <el-input 
              v-if="lessonForm.video_url" 
              v-model="lessonForm.video_url" 
              placeholder="或输入视频URL"
              class="url-input"
            />
          </div>
        </el-form-item>
        
        <el-form-item label="文档文件" v-else-if="lessonForm.type === 'document'">
          <div class="upload-container">
            <el-upload
              class="upload-document"
              action="/api/upload/document"
              :on-success="handleDocumentUploadSuccess"
              :before-upload="beforeDocumentUpload"
              :file-list="documentFileList"
              :limit="1"
              accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx,.txt,.md"
            >
              <el-button size="small" type="primary">
                <el-icon><Upload /></el-icon> 点击上传文档
              </el-button>
              <template #tip>
                <div class="upload-hint">支持 pdf、doc、docx、ppt、pptx、xls、xlsx、txt、md 格式，最大 50MB</div>
              </template>
            </el-upload>
            <el-input 
              v-if="lessonForm.document_url" 
              v-model="lessonForm.document_url" 
              placeholder="或输入文档URL"
              class="url-input"
            />
          </div>
        </el-form-item>
        
        <el-form-item label="测验内容" v-else-if="lessonForm.type === 'quiz'">
          <el-input 
            v-model="lessonForm.content" 
            type="textarea" 
            :rows="6" 
            placeholder="请输入测验内容，支持JSON格式定义题目"
          />
          <div class="upload-hint">示例格式: {"questions":[{"question":"问题?","options":["A","B"],"answer":"A"}]}</div>
        </el-form-item>
        
        <el-form-item label="Markdown内容" v-else-if="lessonForm.type === 'markdown'">
          <el-input 
            v-model="lessonForm.content" 
            type="textarea" 
            :rows="10" 
            placeholder="请输入Markdown格式的课程内容"
          />
          <div class="upload-hint">支持标准Markdown语法，包括标题、列表、链接、图片等</div>
        </el-form-item>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="课时时长" prop="duration">
              <el-input-number 
                v-model="lessonForm.duration" 
                :min="0" 
                :max="36000" 
                placeholder="时长(秒)"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="排序序号" prop="sort_order">
              <el-input-number 
                v-model="lessonForm.sort_order" 
                :min="1" 
                :max="1000" 
                placeholder="排序"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item label="是否免费">
          <el-switch v-model="lessonForm.is_free" active-text="免费" inactive-text="付费" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="lessonDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveLesson" :loading="savingLesson">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.course-content-management {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.content-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 15px;
}

.header-left h2 {
  margin: 0;
  color: #303133;
}

.header-right {
  display: flex;
  gap: 10px;
}

.course-edit-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.card-header {
  font-weight: bold;
  color: #303133;
}

.avatar-uploader {
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  width: 178px;
  height: 178px;
}

.avatar-uploader:hover {
  border-color: #409eff;
}

.avatar-uploader-icon {
  font-size: 28px;
  color: #8c939d;
  width: 178px;
  height: 178px;
  text-align: center;
  line-height: 178px;
}

.avatar {
  width: 178px;
  height: 178px;
  display: block;
  object-fit: cover;
}

.chapters-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.chapters-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.chapters-list {
  margin-top: 20px;
}

.chapter-item {
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  margin-bottom: 10px;
}

.chapter-header {
  display: flex;
  align-items: center;
  padding: 15px;
  background-color: #f5f7fa;
  cursor: pointer;
  user-select: none;
}

.chapter-header .el-icon {
  transition: transform 0.2s;
  margin-right: 10px;
}

.rotate-90 {
  transform: rotate(90deg);
}

.chapter-info {
  flex: 1;
}

.chapter-info h4 {
  margin: 0 0 5px 0;
  color: #303133;
}

.chapter-desc {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.chapter-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.sort-handle {
  cursor: move;
  padding: 5px;
  color: #c0c4cc;
}

.sort-handle:hover {
  color: #909399;
}

.chapter-content {
  padding: 15px;
  border-top: 1px solid #e4e7ed;
}

.lessons-list {
  margin-bottom: 15px;
}

.lesson-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  margin-bottom: 8px;
  background-color: #fafafa;
}

.lesson-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.lesson-details h5 {
  margin: 0 0 5px 0;
  color: #303133;
}

.lesson-meta {
  display: flex;
  gap: 15px;
  font-size: 13px;
}

.meta-item.free {
  color: #67c23a;
}

.meta-item.paid {
  color: #f56c6c;
}

.lesson-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.add-lesson-btn {
  text-align: center;
}

.upload-container {
  width: 100%;
}

.upload-hint {
  color: #909399;
  font-size: 12px;
  margin-top: 5px;
}

.form-hint {
  color: #909399;
  font-size: 12px;
  margin-top: 5px;
}

.url-input {
  margin-top: 10px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .course-content-management {
    padding: 10px;
  }
  
  .content-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .header-right {
    width: 100%;
    justify-content: flex-end;
  }
  
  .chapter-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .chapter-actions {
    width: 100%;
    justify-content: flex-end;
  }
  
  .lesson-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .lesson-actions {
    width: 100%;
    justify-content: flex-end;
  }
}
</style>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  ArrowLeft, 
  Plus, 
  ArrowRight, 
  Menu, 
  Check,
  Refresh,
  Upload,
  Document,
  Edit,
  Film
} from '@element-plus/icons-vue'
import { courseAPI } from '../../api/course'
import type { Chapter, Lesson, Course, CreateCourseParams } from '../../api/course'

// 动态加载mermaid库
const loadMermaid = async () => {
  if (typeof window !== 'undefined' && !window.mermaid) {
    try {
      const mermaidModule = await import('mermaid')
      window.mermaid = mermaidModule.default
      window.mermaid.initialize({
        startOnLoad: false,
        theme: 'default'
      })
    } catch (error) {
      console.error('Failed to load mermaid:', error)
    }
  }
}

// 渲染mermaid图表
const renderMermaid = async () => {
  await loadMermaid()
  await nextTick()
  if (window.mermaid) {
    window.mermaid.run()
  }
}

// 路由和导航
const route = useRoute()
const router = useRouter()
const courseId = computed(() => route.params.id as string)

// 判断是否为编辑模式
const isEditMode = computed(() => !!courseId.value && courseId.value !== 'new')

// 课程信息
const courseInfo = ref<Course | null>(null)
const chapters = ref<(Chapter & { expanded: boolean })[]>([])

// 状态管理
const loading = ref(false)
const savingCourse = ref(false)
const loadingChapters = ref(false)
const savingChapter = ref(false)
const savingLesson = ref(false)

// 课程表单数据
const courseForm = reactive<CreateCourseParams>({
  title: '',
  description: '',
  price: 0,
  original_price: 0,
  cover_image: '',
  category_id: 1,
  status: 'draft',
  level: '初级',
  duration: 0,
  start_date: '',
  end_date: ''
})

// 课程表单验证规则
const courseRules = {
  title: [{ required: true, message: '请输入课程标题', trigger: 'blur' }],
  description: [{ required: true, message: '请输入课程描述', trigger: 'blur' }],
  price: [{ required: true, message: '请输入课程价格', trigger: 'blur' }],
  cover_image: [{ required: true, message: '请上传课程封面', trigger: 'change' }],
  category_id: [{ required: true, message: '请选择课程分类', trigger: 'change' }],
  status: [{ required: true, message: '请选择课程状态', trigger: 'change' }],
  level: [{ required: true, message: '请选择课程难度', trigger: 'change' }],
  duration: [{ required: true, message: '请输入课程时长', trigger: 'blur' }],
  start_date: [{ required: true, message: '请选择开始日期', trigger: 'change' }],
  end_date: [{ required: true, message: '请选择结束日期', trigger: 'change' }]
}

// 弹窗状态
const chapterDialogVisible = ref(false)
const lessonDialogVisible = ref(false)
const chapterDialogTitle = ref('添加章节')
const lessonDialogTitle = ref('添加课时')

// 表单数据
const chapterForm = reactive<Partial<Chapter & { course_id?: number }>>({
  title: '',
  description: '',
  sort_order: 1
})
const lessonForm = reactive<Partial<Lesson & { chapter_id?: number }>>({
  title: '',
  description: '',
  type: 'video' as const,
  is_free: false,
  duration: 0,
  sort_order: 1,
  video_url: '',
  document_url: '',
  content: ''
})
const editingChapterIndex = ref(-1)
const editingLessonChapterIndex = ref(-1)
const editingLessonIndex = ref(-1)

// 文件上传
const videoFileList = ref<any[]>([])
const documentFileList = ref<any[]>([])

// 表单验证规则
const chapterRules = {
  title: [
    { required: true, message: '请输入章节标题', trigger: 'blur' },
    { min: 2, max: 100, message: '标题长度在 2 到 100 个字符', trigger: 'blur' }
  ],
  description: [
    { required: true, message: '请输入章节描述', trigger: 'blur' },
    { min: 5, max: 500, message: '描述长度在 5 到 500 个字符', trigger: 'blur' }
  ],
  sort_order: [
    { required: true, message: '请输入排序序号', trigger: 'blur' },
    { type: 'number', min: 1, max: 1000, message: '排序序号必须在 1 到 1000 之间', trigger: 'blur' }
  ]
}

const lessonRules = {
  title: [
    { required: true, message: '请输入课时标题', trigger: 'blur' },
    { min: 2, max: 100, message: '标题长度在 2 到 100 个字符', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择课时类型', trigger: 'change' }
  ],
  duration: [
    { required: true, message: '请输入课时时长', trigger: 'blur' },
    { type: 'number', min: 1, max: 36000, message: '时长必须在 1 到 36000 秒之间', trigger: 'blur' }
  ],
  sort_order: [
    { required: true, message: '请输入排序序号', trigger: 'blur' },
    { type: 'number', min: 1, max: 1000, message: '排序序号必须在 1 到 1000 之间', trigger: 'blur' }
  ]
}

// 引用
const courseFormRef = ref<any>(null)
const chapterFormRef = ref<any>(null)
const lessonFormRef = ref<any>(null)

// 初始加载
onMounted(() => {
  if (isEditMode.value) {
    loadCourseData()
  } else {
    // 新建课程模式，初始化空数据
    courseForm.status = 'draft'
  }
})

// 监听课程ID变化，重新加载数据
watch(() => courseId.value, (newId) => {
  if (newId && newId !== 'new') {
    loadCourseData()
  }
})

// 加载课程数据（编辑模式）
const loadCourseData = async () => {
  if (!isEditMode.value) return
  
  loading.value = true
  loadingChapters.value = true
  try {
    // 并行加载课程详情和章节列表
    const [courseResponse, chaptersResponse] = await Promise.all([
      courseAPI.getCourseDetail(courseId.value),
      courseAPI.getCourseChapters(courseId.value)
    ])
    
    // 填充课程信息
    courseInfo.value = courseResponse.data
    courseForm.title = courseResponse.data.title
    courseForm.description = courseResponse.data.description
    courseForm.price = courseResponse.data.price
    courseForm.original_price = courseResponse.data.original_price || 0
    courseForm.cover_image = courseResponse.data.cover_image
    courseForm.category_id = courseResponse.data.category_id
    courseForm.status = courseResponse.data.status
    courseForm.level = courseResponse.data.level
    courseForm.duration = courseResponse.data.duration
    courseForm.start_date = courseResponse.data.start_date
    courseForm.end_date = courseResponse.data.end_date
    
    // 填充章节信息
    updateChaptersData(chaptersResponse.data)
    
  } catch (error) {
    ElMessage.error('加载课程数据失败')
    console.error('Failed to load course data:', error)
  } finally {
    loading.value = false
    loadingChapters.value = false
  }
}

// 独立获取章节数据
const refreshChapters = async () => {
  if (!isEditMode.value) {
    ElMessage.warning('请先创建课程基本信息')
    return
  }
  
  loadingChapters.value = true
  try {
    const response = await courseAPI.getCourseChapters(courseId.value)
    updateChaptersData(response.data)
    ElMessage.success('章节数据刷新成功')
  } catch (error) {
    ElMessage.error('获取章节数据失败')
    console.error('Failed to refresh chapters:', error)
  } finally {
    loadingChapters.value = false
  }
}

// 更新章节数据结构
const updateChaptersData = (chaptersData: Chapter[]) => {
  const chaptersWithExpanded = chaptersData.map(chapter => ({
    ...chapter,
    expanded: true,
    lessons: chapter.lessons || []
  }))
  chapters.value = chaptersWithExpanded
}

// 切换章节展开/收起
const toggleChapter = (index: number) => {
  const chapter = chapters.value[index]
  if (chapter) {
    chapter.expanded = !chapter.expanded
  }
}

// 全部展开
const expandAll = () => {
  chapters.value.forEach(chapter => {
    chapter.expanded = true
  })
}

// 全部收起
const collapseAll = () => {
  chapters.value.forEach(chapter => {
    chapter.expanded = false
  })
}

// 添加章节
const addChapter = () => {
  chapterDialogTitle.value = '添加章节'
  chapterForm.title = ''
  chapterForm.description = ''
  chapterForm.sort_order = chapters.value.length + 1
  chapterForm.course_id = Number(courseId.value)
  editingChapterIndex.value = -1
  chapterDialogVisible.value = true
}

// 编辑章节
const editChapter = (index: number) => {
  chapterDialogTitle.value = '编辑章节'
  const chapter = chapters.value[index]
  if (chapter) {
    chapterForm.id = chapter.id
    chapterForm.title = chapter.title
    chapterForm.description = chapter.description
    chapterForm.sort_order = chapter.sort_order
    chapterForm.course_id = chapter.course_id
    editingChapterIndex.value = index
    chapterDialogVisible.value = true
  }
}

// 删除章节
const deleteChapter = async (index: number) => {
  const chapter = chapters.value[index]
  if (!chapter) return
  
  try {
    await ElMessageBox.confirm(
      `确定要删除章节《${chapter.title}》吗？删除后将无法恢复。`,
      '确认删除',
      { type: 'warning' }
    )
    // 这里需要添加删除章节的 API 调用
    chapters.value.splice(index, 1)
    ElMessage.success('章节删除成功')
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('章节删除失败')
      console.error('Failed to delete chapter:', error)
    }
  }
}

// 保存章节
const saveChapter = async () => {
  try {
    await chapterFormRef.value.validate()
    
    // 确保课程已创建
    if (!isEditMode.value) {
      ElMessage.warning('请先保存课程基本信息')
      return
    }
    
    savingChapter.value = true
    
    if (editingChapterIndex.value === -1) {
      // 添加新章节
      const response = await courseAPI.createChapter({
        course_id: Number(courseId.value),
        title: chapterForm.title!,
        description: chapterForm.description!,
        sort_order: chapterForm.sort_order!
      })
      chapters.value.push({
        ...response.data,
        expanded: true,
        lessons: []
      })
      ElMessage.success('章节添加成功')
    } else {
      // 编辑现有章节
      const chapter = chapters.value[editingChapterIndex.value]
      if (chapter) {
        const response = await courseAPI.updateChapter(chapter.id, {
          course_id: chapter.course_id,
          title: chapterForm.title!,
          description: chapterForm.description!,
          sort_order: chapterForm.sort_order!
        })
        chapters.value[editingChapterIndex.value] = {
          ...response.data,
          expanded: chapter.expanded,
          lessons: chapter.lessons
        }
        ElMessage.success('章节更新成功')
      }
    }
    chapterDialogVisible.value = false
  } catch (error) {
    if (typeof error === 'string') {
      ElMessage.error(error)
    } else {
      ElMessage.error('保存章节失败')
      console.error('Failed to save chapter:', error)
    }
  } finally {
    savingChapter.value = false
  }
}

// 添加课时
const addLesson = (chapterIndex: number) => {
  const chapter = chapters.value[chapterIndex]
  if (!chapter) return
  
  lessonDialogTitle.value = '添加课时'
  lessonForm.title = ''
  lessonForm.description = ''
  lessonForm.video_url = ''
  lessonForm.document_url = ''
  lessonForm.content = ''
  lessonForm.type = 'video'
  lessonForm.duration = 0
  lessonForm.sort_order = (chapter.lessons?.length || 0) + 1
  lessonForm.is_free = false
  lessonForm.chapter_id = chapter.id
  editingLessonIndex.value = -1
  editingLessonChapterIndex.value = chapterIndex
  lessonDialogVisible.value = true
}

// 编辑课时
const editLesson = (chapterIndex: number, lessonIndex: number) => {
  lessonDialogTitle.value = '编辑课时'
  const chapter = chapters.value[chapterIndex]
  if (!chapter || !chapter.lessons) return
  
  const lesson = chapter.lessons[lessonIndex]
  if (!lesson) return
  
  lessonForm.id = lesson.id
  lessonForm.title = lesson.title
  lessonForm.description = lesson.description || ''
  lessonForm.video_url = lesson.video_url || ''
  lessonForm.document_url = lesson.document_url || ''
  lessonForm.content = lesson.content || ''
  lessonForm.type = lesson.type || 'video'
  lessonForm.duration = lesson.duration || 0
  lessonForm.sort_order = lesson.sort_order || 1
  lessonForm.is_free = lesson.is_free || false
  lessonForm.chapter_id = chapter.id
  editingLessonIndex.value = lessonIndex
  editingLessonChapterIndex.value = chapterIndex
  lessonDialogVisible.value = true
}

// 删除课时
const deleteLesson = async (chapterIndex: number, lessonIndex: number) => {
  try {
    const chapter = chapters.value[chapterIndex]
    if (!chapter || !chapter.lessons) return
    
    const lesson = chapter.lessons[lessonIndex]
    if (!lesson) return
    
    await ElMessageBox.confirm(
      `确定要删除课时"${lesson.title}"吗？此操作不可恢复！`,
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 这里需要添加删除课时的 API 调用
    chapter.lessons.splice(lessonIndex, 1)
    ElMessage.success('课时删除成功')
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除课时失败')
      console.error('Failed to delete lesson:', error)
    }
  }
}

// 保存课时
const saveLesson = async () => {
  try {
    await lessonFormRef.value.validate()
    
    savingLesson.value = true
    
    if (editingLessonIndex.value === -1) {
      // 添加新课时
      const response = await courseAPI.createLesson({
        chapter_id: lessonForm.chapter_id!,
        title: lessonForm.title!,
        description: lessonForm.description!,
        video_url: lessonForm.video_url!,
        document_url: lessonForm.document_url!,
        content: lessonForm.content!,
        type: lessonForm.type!,
        duration: lessonForm.duration!,
        sort_order: lessonForm.sort_order!,
        is_free: lessonForm.is_free!
      })
      
      const newLesson = response.data
      const chapter = chapters.value[editingLessonChapterIndex.value]
      if (chapter) {
        if (!chapter.lessons) {
          chapter.lessons = []
        }
        chapter.lessons.push(newLesson)
        ElMessage.success('课时添加成功')
      }
    } else {
      // 编辑现有课时
      const chapter = chapters.value[editingLessonChapterIndex.value]
      if (chapter && chapter.lessons) {
        const lesson = chapter.lessons[editingLessonIndex.value]
        if (lesson) {
          const response = await courseAPI.updateLesson(lesson.id, {
            chapter_id: lesson.chapter_id,
            title: lessonForm.title!,
            description: lessonForm.description!,
            video_url: lessonForm.video_url!,
            document_url: lessonForm.document_url!,
            content: lessonForm.content!,
            type: lessonForm.type!,
            duration: lessonForm.duration!,
            sort_order: lessonForm.sort_order!,
            is_free: lessonForm.is_free!
          })
          chapter.lessons[editingLessonIndex.value] = response.data
          ElMessage.success('课时更新成功')
        }
      }
    }
    lessonDialogVisible.value = false
  } catch (error) {
    if (typeof error === 'string') {
      ElMessage.error(error)
    } else {
      ElMessage.error('保存课时失败')
      console.error('Failed to save lesson:', error)
    }
  } finally {
    savingLesson.value = false
  }
}

// 视频上传前检查
const beforeVideoUpload = (file: File) => {
  const isVideo = /\.(mp4|avi|mov|wmv)$/i.test(file.name)
  const isLt200M = file.size / 1024 / 1024 < 200

  if (!isVideo) {
    ElMessage.error('请上传mp4、avi、mov或wmv格式的视频')
    return false
  }
  if (!isLt200M) {
    ElMessage.error('视频大小不能超过200MB')
    return false
  }
  return true
}

// 视频上传成功处理
const handleVideoUploadSuccess = (response: any) => {
  lessonForm.video_url = response.data.url
  videoFileList.value = [{ name: response.data.name, url: response.data.url }]
  ElMessage.success('视频上传成功')
}

// 文档上传前检查
const beforeDocumentUpload = (file: File) => {
  const isDocument = /\.(pdf|doc|docx|ppt|pptx|xls|xlsx)$/i.test(file.name)
  const isLt50M = file.size / 1024 / 1024 < 50

  if (!isDocument) {
    ElMessage.error('请上传pdf、doc、docx、ppt、pptx、xls或xlsx格式的文档')
    return false
  }
  if (!isLt50M) {
    ElMessage.error('文档大小不能超过50MB')
    return false
  }
  return true
}

// 文档上传成功处理
const handleDocumentUploadSuccess = (response: any) => {
  lessonForm.document_url = response.data.url
  documentFileList.value = [{ name: response.data.name, url: response.data.url }]
  ElMessage.success('文档上传成功')
}

// 处理封面上传成功
const handleCoverSuccess = (response: any) => {
  courseForm.cover_image = response.data.url
}

// 上传封面前检查
const beforeCoverUpload = (file: File) => {
  const isImage = /^image\/(jpeg|png|gif|webp)$/i.test(file.type)
  const isLt5M = file.size / 1024 / 1024 < 5

  if (!isImage) {
    ElMessage.error('请上传jpg、png、gif或webp格式的图片')
    return false
  }
  if (!isLt5M) {
    ElMessage.error('图片大小不能超过5MB')
    return false
  }
  return true
}

// 格式化时长（秒转分:秒）
const formatDuration = (seconds: number) => {
  const mins = Math.floor(seconds / 60)
  const secs = Math.floor(seconds % 60)
  return `${mins}:${secs < 10 ? '0' : ''}${secs}`
}

// 格式化日期
const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// 获取课时类型图标
const getLessonTypeIcon = (type: string) => {
  switch (type) {
    case 'video':
      return Film
    case 'document':
      return Document
    case 'markdown':
      return Document
    default:
      return Edit
  }
}

// 获取课时类型文本
const getLessonTypeText = (type: string) => {
  switch (type) {
    case 'video':
      return '视频'
    case 'document':
      return '文档'
    case 'quiz':
      return '测验'
    case 'markdown':
      return 'Markdown'
    default:
      return '未知'
  }
}

// 处理课时类型变化
const handleLessonTypeChange = () => {
  // 清空相关字段
  lessonForm.video_url = ''
  lessonForm.document_url = ''
  lessonForm.content = ''
  videoFileList.value = []
  documentFileList.value = []
}

// 保存课程
const saveCourse = async () => {
  try {
    await courseFormRef.value.validate()
    savingCourse.value = true
    
    const courseData = {
      ...courseForm
    }
    
    let courseIdToUse: string
    
    if (isEditMode.value) {
      // 编辑现有课程
      await courseAPI.updateCourse(courseId.value, { ...courseData, id: Number(courseId.value) })
      courseIdToUse = courseId.value
      ElMessage.success('课程更新成功')
    } else {
      // 创建新课程
      const response = await courseAPI.createCourse(courseData)
      courseIdToUse = response.data.id.toString()
      
      // 更新URL为编辑模式
      router.replace(`/teacher/courses/${courseIdToUse}/content`)
      
      ElMessage.success('课程创建成功')
    }
    
  } catch (error) {
    ElMessage.error(isEditMode.value ? '课程更新失败' : '课程创建失败')
    console.error('Failed to save course:', error)
  } finally {
    savingCourse.value = false
  }
}

// 返回上一页
const navigateBack = () => {
  router.go(-1)
}

// 章节拖拽排序相关函数
const startDrag = (index: number) => {
  // 这里只是示例，实际拖拽功能需要额外实现
  console.log('开始拖拽章节:', index)
}

// 课时拖拽排序相关函数
const startLessonDrag = (chapterIndex: number, lessonIndex: number) => {
  // 这里只是示例，实际拖拽功能需要额外实现
  console.log('开始拖拽课时:', chapterIndex, lessonIndex)
}
</script>