<template>
  <div class="course-content-management">
    <!-- 头部信息 -->
    <div class="content-header">
      <div class="header-left">
        <el-button type="primary" @click="navigateBack">
          <el-icon><ArrowLeft /></el-icon> 返回
        </el-button>
        <h2>课程内容管理</h2>
      </div>
      <div class="header-right">
        <el-button type="primary" @click="addChapter">
          <el-icon><Plus /></el-icon> 添加章节
        </el-button>
      </div>
    </div>

    <!-- 课程基本信息 -->
    <el-card class="course-info-card" v-if="courseInfo">
      <div class="course-info">
        <img :src="courseInfo.cover" alt="课程封面" class="course-cover">
        <div class="info-details">
          <h3>{{ courseInfo.title }}</h3>
          <p class="course-desc">{{ courseInfo.description }}</p>
          <div class="course-meta">
            <span class="meta-item"><el-icon><User /></el-icon> {{ courseInfo.teacherName }}</span>
            <span class="meta-item"><el-icon><Reading /></el-icon> {{ courseInfo.studentCount }} 名学生</span>
            <span class="meta-item"><el-icon><Star /></el-icon> {{ courseInfo.rating }} 评分</span>
          </div>
        </div>
      </div>
    </el-card>

    <!-- 章节列表 -->
    <el-card class="chapters-card">
      <template #header>
        <div class="chapters-header">
          <span>章节列表</span>
          <div class="header-actions">
            <el-button size="small" @click="expandAll">全部展开</el-button>
            <el-button size="small" @click="collapseAll">全部收起</el-button>
          </div>
        </div>
      </template>

      <div class="chapters-list">
        <div v-for="(chapter, chapterIndex) in chapters" :key="chapter.id" class="chapter-item">
          <div class="chapter-header" @click="toggleChapter(chapterIndex)">
            <el-icon :class="chapter.expanded ? 'rotate-90' : ''"><ArrowRight /></el-icon>
            <div class="chapter-info">
              <h4>第{{ chapterIndex + 1 }}章：{{ chapter.title }}</h4>
              <p class="chapter-desc">{{ chapter.description }}</p>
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
              <div v-for="(lesson, lessonIndex) in chapter.lessons" :key="lesson.id" class="lesson-item">
                <div class="lesson-info">
                  <el-icon><Play /></el-icon>
                  <div class="lesson-details">
                    <h5>{{ chapterIndex + 1 }}.{{ lessonIndex + 1 }} {{ lesson.title }}</h5>
                    <div class="lesson-meta">
                      <span class="meta-item">{{ formatDuration(lesson.duration) }}</span>
                      <span class="meta-item" :class="lesson.isFree ? 'free' : 'paid'">
                        {{ lesson.isFree ? '免费' : '付费' }}
                      </span>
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
    <el-dialog v-model="chapterDialogVisible" title="{{ chapterDialogTitle }}" width="500px">
      <el-form :model="chapterForm" :rules="chapterRules" ref="chapterFormRef">
        <el-form-item label="章节标题" prop="title">
          <el-input v-model="chapterForm.title" placeholder="请输入章节标题" />
        </el-form-item>
        <el-form-item label="章节描述" prop="description">
          <el-input v-model="chapterForm.description" type="textarea" placeholder="请输入章节描述" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="chapterDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveChapter">确定</el-button>
      </template>
    </el-dialog>

    <!-- 添加/编辑课时弹窗 -->
    <el-dialog v-model="lessonDialogVisible" title="{{ lessonDialogTitle }}" width="600px">
      <el-form :model="lessonForm" :rules="lessonRules" ref="lessonFormRef">
        <el-form-item label="课时标题" prop="title">
          <el-input v-model="lessonForm.title" placeholder="请输入课时标题" />
        </el-form-item>
        <el-form-item label="课时类型" prop="type">
          <el-select v-model="lessonForm.type" placeholder="请选择课时类型">
            <el-option label="视频" value="video" />
            <el-option label="文档" value="document" />
            <el-option label="测验" value="quiz" />
          </el-select>
        </el-form-item>
        <el-form-item label="课时内容" prop="content" v-if="lessonForm.type === 'video'">
          <div class="upload-container">
            <el-upload
              class="upload-video"
              action="/api/upload/video"
              :on-success="handleVideoUploadSuccess"
              :before-upload="beforeVideoUpload"
              :file-list="videoFileList"
              accept=".mp4,.avi,.mov,.wmv"
            >
              <el-button size="small" type="primary">点击上传视频</el-button>
              <div class="upload-hint">支持 mp4、avi、mov、wmv 格式，最大 200MB</div>
            </el-upload>
          </div>
        </el-form-item>
        <el-form-item label="课时内容" prop="content" v-else-if="lessonForm.type === 'document'">
          <div class="upload-container">
            <el-upload
              class="upload-document"
              action="/api/upload/document"
              :on-success="handleDocumentUploadSuccess"
              :before-upload="beforeDocumentUpload"
              :file-list="documentFileList"
              accept=".pdf,.doc,.docx,.ppt,.pptx,.xls,.xlsx"
            >
              <el-button size="small" type="primary">点击上传文档</el-button>
              <div class="upload-hint">支持 pdf、doc、docx、ppt、pptx、xls、xlsx 格式，最大 50MB</div>
            </el-upload>
          </div>
        </el-form-item>
        <el-form-item label="课时内容" prop="content" v-else-if="lessonForm.type === 'quiz'">
          <el-input v-model="lessonForm.content" type="textarea" placeholder="请输入测验题目JSON" />
          <div class="upload-hint">使用JSON格式定义测验题目</div>
        </el-form-item>
        <el-form-item label="课时时长" prop="duration">
          <el-input v-model="lessonForm.duration" placeholder="请输入课时时长(秒)" type="number" />
        </el-form-item>
        <el-form-item label="是否免费">
          <el-switch v-model="lessonForm.isFree" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="lessonDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveLesson">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, Plus, ArrowRight, Menu, Play, User, Reading, Star } from '@element-plus/icons-vue'
import { courseAPI } from '@/api/course'
import type { Chapter, Lesson, CourseDetail } from '@/api/course'

// 路由和导航
const route = useRoute()
const router = useRouter()
const courseId = computed(() => route.params.id as string)

// 课程信息
const courseInfo = ref<CourseDetail | null>(null)
const chapters = ref<Chapter[]>([])

// 弹窗状态
const chapterDialogVisible = ref(false)
const lessonDialogVisible = ref(false)
const chapterDialogTitle = ref('添加章节')
const lessonDialogTitle = ref('添加课时')

// 表单数据
const chapterForm = reactive<Partial<Chapter>>({})
const lessonForm = reactive<Partial<Lesson>>({})
const editingChapterIndex = ref(-1)
const editingLessonChapterIndex = ref(-1)
const editingLessonIndex = ref(-1)

// 文件上传
const videoFileList = ref<any[]>([])
const documentFileList = ref<any[]>([])

// 表单验证规则
const chapterRules = {
  title: [{ required: true, message: '请输入章节标题', trigger: 'blur' }],
  description: [{ required: true, message: '请输入章节描述', trigger: 'blur' }]
}

const lessonRules = {
  title: [{ required: true, message: '请输入课时标题', trigger: 'blur' }],
  type: [{ required: true, message: '请选择课时类型', trigger: 'change' }],
  content: [{ required: true, message: '请上传课时内容', trigger: 'change' }],
  duration: [{ required: true, message: '请输入课时时长', trigger: 'blur' }]
}

// 引用
const chapterFormRef = ref<any>(null)
const lessonFormRef = ref<any>(null)

// 初始加载
onMounted(() => {
  loadCourseInfo()
  loadChapters()
})

// 加载课程信息
const loadCourseInfo = async () => {
  try {
    const response = await courseAPI.getCourseDetail(courseId.value)
    courseInfo.value = response.data
  } catch (error) {
    ElMessage.error('获取课程信息失败')
    console.error('Failed to load course info:', error)
  }
}

// 加载章节列表
const loadChapters = async () => {
  try {
    const response = await courseAPI.getChapters(courseId.value)
    // 初始化展开状态
    const chaptersWithExpanded = response.data.map(chapter => ({
      ...chapter,
      expanded: true
    }))
    chapters.value = chaptersWithExpanded
  } catch (error) {
    ElMessage.error('获取章节列表失败')
    console.error('Failed to load chapters:', error)
  }
}

// 切换章节展开/收起
const toggleChapter = (index: number) => {
  chapters.value[index].expanded = !chapters.value[index].expanded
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
  editingChapterIndex.value = -1
  chapterDialogVisible.value = true
}

// 编辑章节
const editChapter = (index: number) => {
  chapterDialogTitle.value = '编辑章节'
  const chapter = chapters.value[index]
  chapterForm.title = chapter.title
  chapterForm.description = chapter.description
  editingChapterIndex.value = index
  chapterDialogVisible.value = true
}

// 删除章节
const deleteChapter = async (index: number) => {
  const chapter = chapters.value[index]
  try {
    await ElMessageBox.confirm(
      `确定要删除章节