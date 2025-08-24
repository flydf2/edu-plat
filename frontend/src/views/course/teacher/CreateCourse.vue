<template>
  <div class="create-course-page">
    <div class="container">
      <div class="page-header">
        <h1>{{ courseId ? '编辑课程' : '创建新课程' }}</h1>
        <p>{{ courseId ? '修改课程信息并发布' : '填写课程信息并发布' }}</p>
      </div>

      <div class="course-form-container">
        <!-- 加载状态 -->
        <div v-if="loading" class="loading-container">
          <el-loading :fullscreen="false" /> Loading...
        </div>

        <!-- 错误提示 -->
        <div v-if="errorMessage" class="error-message">
          <el-alert :message="errorMessage" type="error" show-icon closable @close="errorMessage = ''" /> 
        </div>

        <el-card title="课程基本信息" class="course-card">
          <el-form
            :model="courseForm"
            ref="courseFormRef"
            :rules="courseRules"
            label-width="120px"
            class="course-form"
            :disabled="loading"
          >
            <el-form-item label="课程名称" prop="title">
              <el-input v-model="courseForm.title" placeholder="请输入课程名称" />
            </el-form-item>
            <el-form-item label="课程分类" prop="category">
              <el-select v-model="courseForm.category" placeholder="请选择课程分类">
                <el-option v-for="category in categories" :key="category.id" :label="category.name" :value="category.id.toString()"></el-option>
              </el-select>
            </el-form-item>
            <el-form-item label="课程难度" prop="level">
              <el-select v-model="courseForm.level" placeholder="请选择课程难度">
                <el-option label="初级" value="beginner"></el-option>
                <el-option label="中级" value="intermediate"></el-option>
                <el-option label="高级" value="advanced"></el-option>
              </el-select>
            </el-form-item>
            <el-form-item label="课程价格" prop="price">
              <el-input
                v-model="courseForm.price"
                type="number"
                placeholder="请输入课程价格，免费请填0"
              />
            </el-form-item>

            <el-form-item label="课程价格(原价)" prop="original_price">
              <el-input
                v-model="courseForm.original_price"
                type="number"
                placeholder="请输入课程价格，免费请填0"
              />
            </el-form-item>
            <el-form-item label="课程封面" prop="cover_image">
              <div class="upload-container">
                <el-upload
                  v-model:file-list="fileList"
                  class="avatar-uploader"
                  action="#"
                  :auto-upload="false"
                  :on-change="handleImageChange"
                  :show-file-list="false"
                  :disabled="loading || uploadingImage"
                >
                  <img
                    v-if="courseForm.cover_image"
                    :src="courseForm.cover_image"
                    alt="课程封面"
                    class="upload-image"
                  />
                  <div v-else class="upload-placeholder">
                    <el-icon class="upload-icon" v-if="!uploadingImage"><Upload /></el-icon>
                    <el-icon class="upload-icon" v-else><el-loading /></el-icon>
                    <div class="upload-text" v-if="!uploadingImage">点击上传封面</div>
                    <div class="upload-text" v-else>上传中...</div>
                  </div>
                </el-upload>
                <p class="upload-tip">建议尺寸：800×400像素，支持JPG、PNG格式</p>
              </div>
            </el-form-item>
            <el-form-item label="课程简介" prop="description">
              <el-input
                v-model="courseForm.description"
                type="textarea"
                placeholder="请输入课程简介"
                :rows="4"
              />
            </el-form-item>
            <el-form-item label="课程详情" prop="detail">
              <div class="editor-container">
                <!-- 富文本编辑器 -->
                <QuillEditor
                  v-if="!loading"
                  v-model:content="courseForm.detail"
                  :options="editorOptions"
                  class="quill-editor"
                  :disabled="loading"
                  contentType="delta"
                  @ready="onEditorReady"
                />
                <div v-else class="editor-loading">
                  <el-loading :fullscreen="false" text="加载编辑器中..." />
                </div>
              </div>
            </el-form-item>

            <!-- 适合人群 -->
            <el-form-item label="适合人群" prop="targetStudents">
              <el-input
                v-model="courseForm.targetStudents"
                type="textarea"
                placeholder="请输入适合学习本课程的人群，多个用逗号分隔"
                :rows="3"
                maxlength="500"
                show-word-limit
              />
              <div class="form-tip">例如：有一定JavaScript基础的前端开发者，想要学习Vue 3的初学者</div>
            </el-form-item>

            <!-- 课程要求 -->
            <el-form-item label="课程要求" prop="requirements">
              <el-input
                v-model="courseForm.requirements"
                type="textarea"
                placeholder="请输入学习本课程的前置要求，多个用逗号分隔"
                :rows="3"
                maxlength="500"
                show-word-limit
              />
              <div class="form-tip">例如：基本的HTML、CSS、JavaScript知识，了解ES6语法</div>
            </el-form-item>

            <!-- 学习目标 -->
            <el-form-item label="学习目标" prop="learningObjectives">
              <el-input
                v-model="courseForm.learningObjectives"
                type="textarea"
                placeholder="请输入学习完本课程后能够达到的目标，多个用逗号分隔"
                :rows="3"
                maxlength="500"
                show-word-limit
              />
              <div class="form-tip">例如：掌握Vue 3核心概念，能够独立开发Vue 3应用，理解组件化开发思想</div>
            </el-form-item>

            <!-- 课程亮点 -->
            <el-form-item label="课程亮点">
              <div class="highlights-container">
                <div v-for="(highlight, index) in courseForm.courseHighlights" :key="index" class="highlight-item">
                  <el-input
                    v-model="courseForm.courseHighlights[index]"
                    placeholder="请输入课程亮点"
                    maxlength="100"
                    show-word-limit
                  >
                    <template #append>
                      <el-button type="danger" size="small" @click="removeHighlight(index)" :icon="Delete" />
                    </template>
                  </el-input>
                </div>
                <el-button type="success" size="small" @click="addHighlight" :icon="Plus">
                  添加亮点
                </el-button>
              </div>
            </el-form-item>

            <!-- 教学方法 -->
            <el-form-item label="教学方法">
              <div class="methods-container">
                <div v-for="(method, index) in courseForm.teachingMethods" :key="index" class="method-item">
                  <el-input
                    v-model="courseForm.teachingMethods[index]"
                    placeholder="请输入教学方法"
                    maxlength="100"
                    show-word-limit
                  >
                    <template #append>
                      <el-button type="danger" size="small" @click="removeMethod(index)" :icon="Delete" />
                    </template>
                  </el-input>
                </div>
                <el-button type="success" size="small" @click="addMethod" :icon="Plus">
                  添加方法
                </el-button>
              </div>
            </el-form-item>

            <!-- 学习证书 -->
            <el-form-item label="学习证书" prop="certificate">
              <el-input
                v-model="courseForm.certificate"
                placeholder="请输入完成课程后可获得的证书信息"
                maxlength="200"
                show-word-limit
              />
              <div class="form-tip">例如：完成课程并通过考核后，可获得Vue 3开发工程师证书</div>
            </el-form-item>

            <!-- 学习支持 -->
            <el-form-item label="学习支持">
              <div class="support-container">
                <div v-for="(service, index) in courseForm.supportServices" :key="index" class="support-item">
                  <el-input
                    v-model="courseForm.supportServices[index]"
                    placeholder="请输入学习支持服务"
                    maxlength="100"
                    show-word-limit
                  >
                    <template #append>
                      <el-button type="danger" size="small" @click="removeSupport(index)" :icon="Delete" />
                    </template>
                  </el-input>
                </div>
                <el-button type="success" size="small" @click="addSupport" :icon="Plus">
                  添加支持
                </el-button>
              </div>
            </el-form-item>

            <!-- 职业前景 -->
            <el-form-item label="职业前景">
              <div class="prospects-container">
                <div v-for="(prospect, index) in courseForm.careerProspects" :key="index" class="prospect-item">
                  <el-input
                    v-model="courseForm.careerProspects[index]"
                    placeholder="请输入职业发展前景"
                    maxlength="100"
                    show-word-limit
                  >
                    <template #append>
                      <el-button type="danger" size="small" @click="removeProspect(index)" :icon="Delete" />
                    </template>
                  </el-input>
                </div>
                <el-button type="success" size="small" @click="addProspect" :icon="Plus">
                  添加前景
                </el-button>
              </div>
            </el-form-item>

            <el-form-item label="课程状态" prop="status">
              <el-radio-group v-model="courseForm.status">
                <el-radio label="draft">保存为草稿</el-radio>
                <el-radio label="published">立即发布</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="submitCourseForm" :loading="loading">{{ courseId ? '更新课程' : '创建课程' }}</el-button>
              <el-button @click="resetCourseForm" :disabled="loading">取消</el-button>
              <el-button type="success" @click="fillTestData" :disabled="loading">自动填充测试数据</el-button>
            </el-form-item>
          </el-form>
        </el-card>

        <!-- 章节管理卡片 - 仅在编辑模式下显示 -->
        <el-card title="课程章节管理" class="chapters-card" v-if="courseId">
          <div class="chapters-header">
            <el-button type="primary" size="small" @click="addChapter" :loading="loadingChapters">
              <el-icon><Plus /></el-icon> 添加章节
            </el-button>
            <el-button size="small" @click="refreshChapters" :loading="loadingChapters">
              <el-icon><Refresh /></el-icon> 刷新章节
            </el-button>
          </div>

          <!-- 加载状态 -->
          <div v-if="loadingChapters" class="loading-chapters">
            <el-loading :fullscreen="false" text="加载章节数据中..." />
          </div>

          <!-- 空状态 -->
          <div v-else-if="chapters.length === 0" class="empty-chapters">
            <el-empty description="暂无章节数据" />
          </div>

          <!-- 章节列表 -->
          <div v-else class="chapters-list">
            <div v-for="(chapter, chapterIndex) in chapters" :key="chapter.id" class="chapter-item">
              <div class="chapter-header">
                <div class="chapter-info">
                  <h3>{{ chapter.title }}</h3>
                  <p v-if="chapter.description" class="chapter-description">{{ chapter.description }}</p>
                  <div class="chapter-meta">
                    <el-tag size="small" type="info">排序: {{ chapter.sort_order }}</el-tag>
                    <el-tag size="small" type="success">课时: {{ chapter.lessons?.length || 0 }}</el-tag>
                  </div>
                </div>
                <div class="chapter-actions">
                  <el-button type="primary" size="small" @click="editChapter(chapterIndex)">
                    <el-icon><Edit /></el-icon> 编辑
                  </el-button>
                  <el-button type="danger" size="small" @click="deleteChapter(chapter.id)" :loading="deletingChapterId === chapter.id">
                    <el-icon><Delete /></el-icon> 删除
                  </el-button>
                </div>
              </div>

              <!-- 课时列表 -->
              <div v-if="chapter.lessons && chapter.lessons.length > 0" class="lessons-list">
                <div v-for="(lesson, lessonIndex) in chapter.lessons" :key="lesson.id" class="lesson-item">
                  <div class="lesson-info">
                    <span class="lesson-title">{{ lesson.title }}</span>
                    <el-tag size="small" :type="getLessonTypeTag(lesson.type)">{{ getLessonTypeText(lesson.type) }}</el-tag>
                    <span v-if="lesson.duration" class="lesson-duration">{{ formatDuration(lesson.duration) }}</span>
                    <el-tag v-if="lesson.is_free" size="small" type="success" effect="plain">免费</el-tag>
                  </div>
                  <div class="lesson-actions">
                    <el-button type="text" size="small" @click="editLesson(chapterIndex, lessonIndex)">
                      <el-icon><Edit /></el-icon> 编辑
                    </el-button>
                    <el-button type="text" size="small" @click="deleteLesson(chapter.id, lesson.id)" :loading="deletingLessonId === lesson.id">
                      <el-icon><Delete /></el-icon> 删除
                    </el-button>
                  </div>
                </div>
              </div>

              <!-- 添加课时按钮 -->
              <div class="add-lesson-section">
                <el-button type="success" size="small" @click="addLesson(chapter.id, chapterIndex)">
                  <el-icon><Plus /></el-icon> 添加课时
                </el-button>
              </div>
            </div>
          </div>
        </el-card>
      </div>
    </div>

    <!-- 章节编辑对话框 -->
    <el-dialog
      v-model="chapterDialogVisible"
      :title="editingChapterIndex === -1 ? '添加章节' : '编辑章节'"
      width="600px"
      :close-on-click-modal="false"
    >
      <el-form :model="chapterForm" ref="chapterFormRef" :rules="chapterRules" label-width="100px">
        <el-form-item label="章节标题" prop="title">
          <el-input v-model="chapterForm.title" placeholder="请输入章节标题" maxlength="100" show-word-limit />
        </el-form-item>
        <el-form-item label="章节描述" prop="description">
          <el-input
            v-model="chapterForm.description"
            type="textarea"
            placeholder="请输入章节描述"
            :rows="4"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
        <el-form-item label="排序序号" prop="sort_order">
          <el-input-number v-model="chapterForm.sort_order" :min="1" :max="1000" />
          <span class="form-tip">数字越小排序越靠前</span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="chapterDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveChapter" :loading="savingChapter">确定</el-button>
        <el-button type="success" @click="fillChapterTestData">自动填充测试数据</el-button>
      </template>
    </el-dialog>

    <!-- 课时编辑对话框 -->
    <el-dialog
      v-model="lessonDialogVisible"
      :title="editingLessonIndex === -1 ? '添加课时' : '编辑课时'"
      width="700px"
      :close-on-click-modal="false"
    >
      <el-form :model="lessonForm" ref="lessonFormRef" :rules="lessonRules" label-width="100px">
        <el-form-item label="课时标题" prop="title">
          <el-input v-model="lessonForm.title" placeholder="请输入课时标题" maxlength="100" show-word-limit />
        </el-form-item>
        <el-form-item label="课时类型" prop="type">
          <el-select v-model="lessonForm.type" placeholder="请选择课时类型">
            <el-option label="视频" value="video"></el-option>
            <el-option label="文档" value="document"></el-option>
            <el-option label="测验" value="quiz"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="课时描述" prop="description">
          <el-input
            v-model="lessonForm.description"
            type="textarea"
            placeholder="请输入课时描述"
            :rows="3"
            maxlength="300"
            show-word-limit
          />
        </el-form-item>
        <el-form-item label="视频URL" v-if="lessonForm.type === 'video'">
          <el-input v-model="lessonForm.video_url" placeholder="请输入视频URL或上传视频文件" />
        </el-form-item>
        <el-form-item label="文档URL" v-if="lessonForm.type === 'document'">
          <el-input v-model="lessonForm.document_url" placeholder="请输入文档URL或上传文档文件" />
        </el-form-item>
        <el-form-item label="测验内容" v-if="lessonForm.type === 'quiz'">
          <el-input
            v-model="lessonForm.content"
            type="textarea"
            placeholder="请输入测验内容(JSON格式)"
            :rows="4"
          />
          <span class="form-tip">例如: {"questions": [{"question": "问题1", "options": ["A", "B", "C"], "answer": 0}]}</span>
        </el-form-item>
        <el-form-item label="时长(秒)" prop="duration">
          <el-input-number v-model="lessonForm.duration" :min="1" :max="36000" />
          <span class="form-tip">视频或文档的时长，单位为秒</span>
        </el-form-item>
        <el-form-item label="排序序号" prop="sort_order">
          <el-input-number v-model="lessonForm.sort_order" :min="1" :max="1000" />
        </el-form-item>
        <el-form-item label="免费试听">
          <el-switch v-model="lessonForm.is_free" active-text="是" inactive-text="否" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="lessonDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveLesson" :loading="savingLesson">确定</el-button>
        <el-button type="success" @click="fillLessonTestData">自动填充测试数据</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { QuillEditor } from '@vueup/vue-quill'
import '@vueup/vue-quill/dist/vue-quill.snow.css'
import {
  Plus,
  Edit,
  Delete,
  Refresh,
  Upload,
  ArrowUp,
  ArrowDown
} from '@element-plus/icons-vue'
import {
  courseAPI,
  type CreateChapterParams,
  type UpdateChapterParams,
  type CreateLessonParams,
  type UpdateLessonParams,
  type Chapter,
  type Lesson
} from '@/api/course'
import { fileAPI } from '@/api/file'

// 路由和状态
const route = useRoute()
const router = useRouter()
const courseId = computed(() => route.params.id as string)

// 表单引用
const courseFormRef = ref()
const chapterFormRef = ref()
const lessonFormRef = ref()

// 状态变量
const loading = ref(false)
const loadingChapters = ref(false)
const savingChapter = ref(false)
const savingLesson = ref(false)
const deletingChapterId = ref<number | null>(null)
const deletingLessonId = ref<number | null>(null)
const errorMessage = ref('')

// 数据
const categories = ref<Array<{ id: number; name: string }>>([])
const chapters = ref<Chapter[]>([])

// 课程表单
const courseForm = reactive({
  id: 0,
  title: '',
  category: '',
  level: 'beginner',
  price: 0,
  original_price: 0,
  cover_image: '',
  description: '',
  detail: '',
  status: 'draft',
  outline: [] as Array<{ title: string; lessons: Array<{ title: string }> }>,
  targetStudents: '',
  requirements: '',
  learningObjectives: '',
  courseHighlights: [] as string[],
  teachingMethods: [] as string[],
  certificate: '',
  supportServices: [] as string[],
  careerProspects: [] as string[]
})

// 章节表单
const chapterForm = reactive({
  id: 0, // 添加id字段
  title: '',
  description: '',
  sort_order: 1,
  course_id: 0
})

// 课时表单
const lessonForm = reactive({
  id: 0, // 添加id字段
  title: '',
  type: 'video' as 'video' | 'document' | 'quiz',
  description: '',
  video_url: '',
  document_url: '',
  content: '',
  duration: 0,
  sort_order: 1,
  is_free: false,
  chapter_id: 0
})

// 对话框状态
const chapterDialogVisible = ref(false)
const lessonDialogVisible = ref(false)
const editingChapterIndex = ref(-1)
const editingLessonIndex = ref(-1)
const editingChapterId = ref(0)

// 表单验证规则
const courseRules = {
  title: [
    { required: true, message: '请输入课程名称', trigger: 'blur' },
    { min: 2, max: 100, message: '课程名称长度在 2 到 100 个字符', trigger: 'blur' }
  ],
  category: [{ required: true, message: '请选择课程分类', trigger: 'change' }],
  level: [{ required: true, message: '请选择课程难度', trigger: 'change' }],
  price: [
    { required: true, message: '请输入课程价格', trigger: 'blur' },
    { type: 'number', min: 0, message: '价格必须大于等于0', trigger: 'blur' }
  ],
  original_price: [
    { required: true, message: '请输入原价', trigger: 'blur' },
    // { type: 'number', min: 0, message: '价格必须大于等于0', trigger: 'blur' }
  ],
  cover_image: [{ required: false, message: '请上传封面图片', trigger: 'change' }],
  description: [
    { required: true, message: '请输入课程简介', trigger: 'blur' },
    { min: 10, max: 500, message: '课程简介长度在 10 到 500 个字符', trigger: 'blur' }
  ],
  detail: [{ required: true, message: '请输入课程详情', trigger: 'blur' }],
  status: [{ required: true, message: '请选择课程状态', trigger: 'change' }],
  targetStudents: [{ required: false, message: '请输入适合人群', trigger: 'blur' }],
  requirements: [{ required: false, message: '请输入课程要求', trigger: 'blur' }],
  learningObjectives: [{ required: false, message: '请输入学习目标', trigger: 'blur' }],
  certificate: [{ required: false, message: '请输入学习证书', trigger: 'blur' }]
}

const chapterRules = {
  title: [
    { required: true, message: '请输入章节标题', trigger: 'blur' },
    { min: 2, max: 100, message: '章节标题长度在 2 到 100 个字符', trigger: 'blur' }
  ],
  description: [
    { required: true, message: '请输入章节描述', trigger: 'blur' },
    { min: 5, max: 500, message: '章节描述长度在 5 到 500 个字符', trigger: 'blur' }
  ],
  sort_order: [
    { required: true, message: '请输入排序序号', trigger: 'blur' },
    { type: 'number', min: 1, max: 1000, message: '排序序号必须在 1 到 1000 之间', trigger: 'blur' }
  ]
}

const lessonRules = {
  title: [
    { required: true, message: '请输入课时标题', trigger: 'blur' },
    { min: 2, max: 100, message: '课时标题长度在 2 到 100 个字符', trigger: 'blur' }
  ],
  type: [{ required: true, message: '请选择课时类型', trigger: 'change' }],
  duration: [
    { required: true, message: '请输入时长', trigger: 'blur' },
    { type: 'number', min: 1, max: 36000, message: '时长必须在 1 到 36000 秒之间', trigger: 'blur' }
  ],
  sort_order: [
    { required: true, message: '请输入排序序号', trigger: 'blur' },
    { type: 'number', min: 1, max: 1000, message: '排序序号必须在 1 到 1000 之间', trigger: 'blur' }
  ]
}

// 编辑器配置
const editorOptions = {
  theme: 'snow',
  placeholder: '请输入课程详情...',
  modules: {
    toolbar: [
      ['bold', 'italic', 'underline', 'strike'],
      ['blockquote', 'code-block'],
      [{ header: 1 }, { header: 2 }],
      [{ list: 'ordered' }, { list: 'bullet' }],
      [{ script: 'sub' }, { script: 'super' }],
      [{ indent: '-1' }, { indent: '+1' }],
      [{ direction: 'rtl' }],
      [{ size: ['small', false, 'large', 'huge'] }],
      [{ header: [1, 2, 3, 4, 5, 6, false] }],
      [{ color: [] }, { background: [] }],
      [{ font: [] }],
      [{ align: [] }],
      ['clean'],
      ['link', 'image', 'video']
    ]
  }
}

// 编辑器准备就绪事件
const onEditorReady = (quill: any) => {
  // 强制设置编辑器内容
  if (courseForm.detail) {
    try {
      // 尝试解析JSON并设置内容
      const content = JSON.parse(courseForm.detail)
      quill.setContents(content)
    } catch (error) {
      console.error('设置编辑器内容失败:', error)
    }
  }
}

// 文件上传处理
const fileList = ref([])
const uploadingImage = ref(false)

const handleImageChange = async (file: any) => {
  const isImage = file.raw.type.startsWith('image/')
  const isLt2M = file.raw.size / 1024 / 1024 < 2

  if (!isImage) {
    ElMessage.error('只能上传图片文件!')
    return false
  }
  if (!isLt2M) {
    ElMessage.error('图片大小不能超过 2MB!')
    return false
  }

  uploadingImage.value = true
  try {
    const formData = new FormData()
    formData.append('file', file.raw)
    
    const response = await fileAPI.upload(formData)
    // 使用类型断言处理响应
    const responseData = response as any
    courseForm.cover_image = responseData.file_url || responseData.data?.file_url || ''
    ElMessage.success('图片上传成功')
  } catch (error: any) {
    ElMessage.error('图片上传失败: ' + error.message)
  } finally {
    uploadingImage.value = false
  }
  
  return false
}

// 加载课程详情
const loadCourseDetail = async () => {
  if (!courseId.value || courseId.value === 'new') return

  loading.value = true
  try {
    const response = await courseAPI.getCourseDetail(Number(courseId.value))
    const course = response.data
    
    // 填充课程表单
    const detail = parseDetailContent(course.detail)
    
    // 使用类型断言处理扩展字段
    const extendedCourse = course as any
    
    Object.assign(courseForm, {
      title: course.title,
      category: course.category_id.toString(),
      level: course.level.toString(),
      price: course.price,
      original_price: Number(course.original_price),
      cover_image: course.cover_image,
      description: course.description,
      status: course.status,
      targetStudents: extendedCourse.target_students || extendedCourse.targetStudents || '',
      requirements: extendedCourse.requirements || '',
      learningObjectives: extendedCourse.learning_objectives || extendedCourse.learningObjectives || '',
      courseHighlights: extendedCourse.course_highlights || extendedCourse.courseHighlights || [],
      teachingMethods: extendedCourse.teaching_methods || extendedCourse.teachingMethods || [],
      certificate: extendedCourse.certificate || '',
      supportServices: extendedCourse.support_services || extendedCourse.supportServices || [],
      careerProspects: extendedCourse.career_prospects || extendedCourse.careerProspects || []
    })
    
    // 使用nextTick确保DOM更新后再设置编辑器内容
    await nextTick()
    courseForm.detail = detail
    
    // 加载章节数据
    await loadChapters()
    
    ElMessage.success('课程信息加载成功')
  } catch (error: any) {
    errorMessage.value = error.message || '加载课程信息失败'
    ElMessage.error(errorMessage.value)
  } finally {
    loading.value = false
  }
}

// 解析课程详情内容
const parseDetailContent = (detail: any) => {
  if (!detail) return ''
  
  // 如果detail是字符串，尝试解析JSON
  if (typeof detail === 'string') {
    try {
      const parsed = JSON.parse(detail)
      // 如果是Quill编辑器格式，返回原始字符串（Quill编辑器会自动解析）
      if (parsed.ops && Array.isArray(parsed.ops)) {
        return detail // 返回原始JSON字符串，Quill编辑器会自动解析
      }
      // 如果是其他格式，转换为字符串
      return JSON.stringify(parsed)
    } catch (e) {
      // 如果解析失败，说明是普通文本，直接返回
      return detail
    }
  }
  
  // 如果detail是对象，转换为JSON字符串
  if (typeof detail === 'object') {
    return JSON.stringify(detail)
  }
  
  return String(detail || '')
}

// 加载章节数据
const loadChapters = async () => {
  if (!courseId.value || courseId.value === 'new') return

  loadingChapters.value = true
  try {
    const response = await courseAPI.getCourseChapters(Number(courseId.value))
    chapters.value = response.data || []
    
    // 确保每个章节都有lessons数组
    chapters.value.forEach(chapter => {
      if (!chapter.lessons) {
        chapter.lessons = []
      }
    })
    
    ElMessage.success('章节数据加载成功')
  } catch (error: any) {
    errorMessage.value = error.message || '加载章节数据失败'
    ElMessage.error(errorMessage.value)
  } finally {
    loadingChapters.value = false
  }
}

// 刷新章节数据
const refreshChapters = async () => {
  await loadChapters()
}

// 获取课程分类
const loadCategories = async () => {
  try {
    const response = await courseAPI.getCourseCategories()
    categories.value = response.data?.list || []
  } catch (error: any) {
    ElMessage.error('加载课程分类失败: ' + error.message)
  }
}

// 提交课程表单
const submitCourseForm = async () => {
  try {
    await courseFormRef.value.validate()
    
    loading.value = true
    let response
    
    if (courseId.value && courseId.value !== 'new') {
      // 更新课程
      courseForm.id = Number(courseId.value)
      // 确保detail字段正确处理
      const detailContent = processDetailForSubmission(courseForm.detail)
      
      // 使用类型断言处理扩展字段
      const updateData = {
        id: Number(courseId.value),
        title: courseForm.title,
        category_id: Number(courseForm.category),
        level: courseForm.level,
        original_price: Number(courseForm.original_price),
        price: Number(courseForm.price),
        cover_image: courseForm.cover_image,
        description: courseForm.description,
        detail: detailContent,
        status: courseForm.status
      } as any
      
      // 添加扩展字段
      if (courseForm.targetStudents) updateData.target_students = courseForm.targetStudents
      if (courseForm.requirements) updateData.requirements = courseForm.requirements
      if (courseForm.learningObjectives) updateData.learning_objectives = courseForm.learningObjectives
      if (courseForm.courseHighlights.length > 0) updateData.course_highlights = courseForm.courseHighlights
      if (courseForm.teachingMethods.length > 0) updateData.teaching_methods = courseForm.teachingMethods
      if (courseForm.certificate) updateData.certificate = courseForm.certificate
      if (courseForm.supportServices.length > 0) updateData.support_services = courseForm.supportServices
      if (courseForm.careerProspects.length > 0) updateData.career_prospects = courseForm.careerProspects
      
      response = await courseAPI.updateCourse(updateData)
      ElMessage.success('课程更新成功')
    } else {
      // 创建新课程
      // 确保detail字段正确处理
      const detailContent = processDetailForSubmission(courseForm.detail)
      
      // 使用类型断言处理扩展字段
      const createData = {
        title: courseForm.title,
        category_id: Number(courseForm.category),
        level: courseForm.level,
        original_price: Number(courseForm.original_price),
        price: Number(courseForm.price),
        cover_image: courseForm.cover_image,
        description: courseForm.description,
        detail: detailContent,
        status: courseForm.status
      } as any
      
      // 添加扩展字段
      if (courseForm.targetStudents) createData.target_students = courseForm.targetStudents
      if (courseForm.requirements) createData.requirements = courseForm.requirements
      if (courseForm.learningObjectives) createData.learning_objectives = courseForm.learningObjectives
      if (courseForm.courseHighlights.length > 0) createData.course_highlights = courseForm.courseHighlights
      if (courseForm.teachingMethods.length > 0) createData.teaching_methods = courseForm.teachingMethods
      if (courseForm.certificate) createData.certificate = courseForm.certificate
      if (courseForm.supportServices.length > 0) createData.support_services = courseForm.supportServices
      if (courseForm.careerProspects.length > 0) createData.career_prospects = courseForm.careerProspects
      
      response = await courseAPI.createCourse(createData)
      ElMessage.success('课程创建成功')
      
      // 跳转到编辑页面
      router.push(`/teacher/courses/edit/${response.data.id}`)
      return
    }
    
  } catch (error: any) {
    errorMessage.value = error.message || '操作失败'
    ElMessage.error(errorMessage.value)
  } finally {
    loading.value = false
  }
}

// 处理提交时的详情内容
const processDetailForSubmission = (detail: any) => {
  if (!detail) return ''
  
  // 如果detail已经是字符串，直接返回
  if (typeof detail === 'string') {
    return detail
  }
  
  // 如果detail是对象，转换为JSON字符串
  if (typeof detail === 'object') {
    return JSON.stringify(detail)
  }
  
  return String(detail || '')
}

// 重置课程表单
const resetCourseForm = () => {
  router.push('/teacher/courses')
}

// 自动填充测试数据
const fillTestData = () => {
  courseForm.title = 'Vue 3 实战课程'
  courseForm.category = '1' // 假设分类ID为1
  courseForm.level = 'intermediate'
  courseForm.price = 199
  courseForm.original_price = 299
  courseForm.cover_image = 'https://via.placeholder.com/300x150'
  courseForm.description = '这是一门关于Vue 3实战的课程，帮助你掌握Vue 3的核心概念和最佳实践。'
  courseForm.detail = '<p>Vue 3 实战课程介绍</p><p>本课程将带你深入了解Vue 3的核心概念和最佳实践。</p><p>课程内容包括：</p><ul><li>Vue 3 基础语法</li><li>组件化开发</li><li>状态管理</li><li>路由与导航</li><li>Vue 3 生态系统</li></ul><p>适合人群：</p><ul><li>有一定JavaScript基础的前端开发者</li><li>想要学习Vue 3的初学者</li><li>想要提升Vue 3开发能力的开发者</li></ul>'
  courseForm.status = 'published'
  courseForm.targetStudents = '有一定JavaScript基础的前端开发者，想要学习Vue 3的初学者'
  courseForm.requirements = '基本的HTML、CSS、JavaScript知识，了解ES6语法'
  courseForm.learningObjectives = '掌握Vue 3核心概念，能够独立开发Vue 3应用，理解组件化开发思想'
  courseForm.courseHighlights = ['Vue 3 核心概念讲解清晰', '实战项目覆盖全面', '课程内容及时更新']
  courseForm.teachingMethods = ['理论讲解 + 实践操作', '小组讨论 + 案例分析', '实时答疑']
  courseForm.certificate = '完成课程并通过考核后，可获得Vue 3开发工程师证书'
  courseForm.supportServices = ['课程资料永久下载', '在线答疑', '社群交流']
  courseForm.careerProspects = ['Vue 3 开发工程师', '前端架构师', '技术专家']
  ElMessage.success('课程表单已自动填充测试数据')
}

// 自动填充章节测试数据
const fillChapterTestData = () => {
  chapterForm.title = '第一章：Vue 3 基础入门'
  chapterForm.description = '本章将带你了解Vue 3的基础概念，包括Vue实例、模板语法、数据绑定等核心知识。通过实际案例，让你快速掌握Vue 3的开发方式。'
  chapterForm.sort_order = chapters.value.length + 1
  ElMessage.success('章节表单已自动填充测试数据')
}

// 自动填充课时测试数据
const fillLessonTestData = () => {
  lessonForm.title = '1.1 Vue 3 简介与环境搭建'
  lessonForm.type = 'video'
  lessonForm.description = '本节课将介绍Vue 3的新特性，并指导你搭建开发环境，包括Node.js安装、Vue CLI配置等。'
  lessonForm.video_url = 'https://example.com/video/vue3-intro.mp4'
  lessonForm.duration = 1800 // 30分钟
  lessonForm.sort_order = 1
  lessonForm.is_free = true
  ElMessage.success('课时表单已自动填充测试数据')
}

// 章节操作
const addChapter = () => {
  editingChapterIndex.value = -1
  Object.assign(chapterForm, {
    title: '',
    description: '',
    sort_order: chapters.value.length + 1,
    course_id: Number(courseId.value)
  })
  chapterDialogVisible.value = true
}

const editChapter = (index: number) => {
  editingChapterIndex.value = index
  const chapter = chapters.value[index]
  Object.assign(chapterForm, {
    title: chapter.title,
    description: chapter.description || '',
    sort_order: chapter.sort_order,
    course_id: Number(courseId.value),
    id: chapter.id
  })
  chapterDialogVisible.value = true
}

const saveChapter = async () => {
  try {
    await chapterFormRef.value.validate()
    
    savingChapter.value = true
    
    if (editingChapterIndex.value === -1) {
      // 创建新章节
      const response = await courseAPI.createChapter({
        title: chapterForm.title,
        description: chapterForm.description,
        sort_order: chapterForm.sort_order,
        course_id: Number(courseId.value)
      } as CreateChapterParams)
      
      chapters.value.push({
        ...response.data,
        lessons: []
      })
      ElMessage.success('章节创建成功')
    } else {
      // 更新章节
      const response = await courseAPI.updateChapter({
        id: chapterForm.id,
        title: chapterForm.title,
        description: chapterForm.description,
        sort_order: chapterForm.sort_order,
        course_id: Number(courseId.value)
      } as UpdateChapterParams)
      
      chapters.value[editingChapterIndex.value] = {
        ...chapters.value[editingChapterIndex.value],
        ...response.data
      }
      ElMessage.success('章节更新成功')
    }
    
    chapterDialogVisible.value = false
  } catch (error: any) {
    ElMessage.error(error.message || '操作失败')
  } finally {
    savingChapter.value = false
  }
}

const deleteChapter = async (chapterId: number) => {
  try {
    await ElMessageBox.confirm('确定要删除这个章节吗？章节下的所有课时也会被删除。', '确认删除', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    deletingChapterId.value = chapterId
    await courseAPI.deleteChapter(Number(courseId.value), chapterId)
    
    // 从列表中移除
    const index = chapters.value.findIndex(c => c.id === chapterId)
    if (index > -1) {
      chapters.value.splice(index, 1)
    }
    
    ElMessage.success('章节删除成功')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '删除失败')
    }
  } finally {
    deletingChapterId.value = null
  }
}

// 课时操作
const addLesson = (chapterId: number, chapterIndex: number) => {
  editingLessonIndex.value = -1
  editingChapterId.value = chapterId
  editingChapterIndex.value = chapterIndex
  
  Object.assign(lessonForm, {
    title: '',
    type: 'video',
    description: '',
    video_url: '',
    document_url: '',
    content: '',
    duration: 0,
    sort_order: (chapters.value[chapterIndex]?.lessons?.length || 0) + 1,
    is_free: false,
    chapter_id: chapterId
  })
  lessonDialogVisible.value = true
}

const editLesson = (chapterIndex: number, lessonIndex: number) => {
  const chapter = chapters.value[chapterIndex]
  const lesson = chapter.lessons![lessonIndex]
  
  editingLessonIndex.value = lessonIndex
  editingChapterIndex.value = chapterIndex
  editingChapterId.value = chapter.id
  
  Object.assign(lessonForm, {
    title: lesson.title,
    type: lesson.type,
    description: lesson.description || '',
    video_url: lesson.video_url || '',
    document_url: lesson.document_url || '',
    content: lesson.content || '',
    duration: lesson.duration || 0,
    sort_order: lesson.sort_order,
    is_free: lesson.is_free || false,
    chapter_id: chapter.id,
    id: lesson.id
  })
  lessonDialogVisible.value = true
}

const saveLesson = async () => {
  try {
    await lessonFormRef.value.validate()
    
    savingLesson.value = true
    
    if (editingLessonIndex.value === -1) {
      // 创建新课时
      const response = await courseAPI.createLesson({
        title: lessonForm.title,
        type: lessonForm.type,
        description: lessonForm.description,
        video_url: lessonForm.video_url,
        document_url: lessonForm.document_url,
        content: lessonForm.content,
        duration: lessonForm.duration,
        sort_order: lessonForm.sort_order,
        is_free: lessonForm.is_free,
        chapter_id: lessonForm.chapter_id
      } as CreateLessonParams)
      
      // 添加到对应章节
      if (chapters.value[editingChapterIndex.value]) {
        if (!chapters.value[editingChapterIndex.value].lessons) {
          chapters.value[editingChapterIndex.value].lessons = []
        }
        chapters.value[editingChapterIndex.value].lessons!.push(response.data)
      }
      ElMessage.success('课时创建成功')
    } else {
      // 更新课时
      const response = await courseAPI.updateLesson({
        id: lessonForm.id,
        title: lessonForm.title,
        type: lessonForm.type,
        description: lessonForm.description,
        video_url: lessonForm.video_url,
        document_url: lessonForm.document_url,
        content: lessonForm.content,
        duration: lessonForm.duration,
        sort_order: lessonForm.sort_order,
        is_free: lessonForm.is_free,
        chapter_id: lessonForm.chapter_id
      } as UpdateLessonParams)
      
      // 更新到对应章节
      if (chapters.value[editingChapterIndex.value]) {
        chapters.value[editingChapterIndex.value].lessons![editingLessonIndex.value] = response.data
      }
      ElMessage.success('课时更新成功')
    }
    
    lessonDialogVisible.value = false
  } catch (error: any) {
    ElMessage.error(error.message || '操作失败')
  } finally {
    savingLesson.value = false
  }
}

const deleteLesson = async (chapterId: number, lessonId: number) => {
  try {
    await ElMessageBox.confirm('确定要删除这个课时吗？', '确认删除', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    deletingLessonId.value = lessonId
    await courseAPI.deleteLesson(chapterId, lessonId)
    
    // 从对应章节中移除
    const chapterIndex = chapters.value.findIndex(c => c.id === chapterId)
    if (chapterIndex > -1 && chapters.value[chapterIndex].lessons) {
      const lessonIndex = chapters.value[chapterIndex].lessons!.findIndex(l => l.id === lessonId)
      if (lessonIndex > -1) {
        chapters.value[chapterIndex].lessons!.splice(lessonIndex, 1)
      }
    }
    
    ElMessage.success('课时删除成功')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '删除失败')
    }
  } finally {
    deletingLessonId.value = null
  }
}

// 工具函数
const getLessonTypeText = (type: string) => {
  const typeMap: Record<string, string> = {
    video: '视频',
    document: '文档',
    quiz: '测验'
  }
  return typeMap[type] || type
}

const getLessonTypeTag = (type: string) => {
  const tagMap: Record<string, string> = {
    video: 'primary',
    document: 'success',
    quiz: 'warning'
  }
  return tagMap[type] || 'info'
}

const formatDuration = (seconds: number) => {
  if (seconds < 60) {
    return `${seconds}秒`
  } else if (seconds < 3600) {
    return `${Math.floor(seconds / 60)}分${seconds % 60}秒`
  } else {
    const hours = Math.floor(seconds / 3600)
    const minutes = Math.floor((seconds % 3600) / 60)
    const secs = seconds % 60
    return `${hours}时${minutes}分${secs}秒`
  }
}

// 添加课程亮点
const addHighlight = () => {
  courseForm.courseHighlights.push('')
}

// 移除课程亮点
const removeHighlight = (index: number) => {
  courseForm.courseHighlights.splice(index, 1)
}

// 添加教学方法
const addMethod = () => {
  courseForm.teachingMethods.push('')
}

// 移除教学方法
const removeMethod = (index: number) => {
  courseForm.teachingMethods.splice(index, 1)
}

// 添加学习支持
const addSupport = () => {
  courseForm.supportServices.push('')
}

// 移除学习支持
const removeSupport = (index: number) => {
  courseForm.supportServices.splice(index, 1)
}

// 添加职业前景
const addProspect = () => {
  courseForm.careerProspects.push('')
}

// 移除职业前景
const removeProspect = (index: number) => {
  courseForm.careerProspects.splice(index, 1)
}

// 监听课程ID变化
watch(courseId, (newId) => {
  if (newId && newId !== 'new') {
    loadCourseDetail()
  }
})

// 初始化
onMounted(() => {
  loadCategories()
  if (courseId.value && courseId.value !== 'new') {
    loadCourseDetail()
  }
})
</script>

<style scoped>
.create-course-page {
  min-height: 100vh;
  background-color: #f5f5f5;
  padding: 20px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.page-header {
  text-align: center;
  margin-bottom: 30px;
}

.page-header h1 {
  font-size: 32px;
  color: #333;
  margin-bottom: 10px;
}

.page-header p {
  font-size: 16px;
  color: #666;
}

.course-form-container {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.course-card,
.chapters-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.course-form {
  max-width: 800px;
  margin: 0 auto;
}

.upload-container {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.avatar-uploader {
  border: 2px dashed #d9d9d9;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  transition: border-color 0.3s;
}

.avatar-uploader:hover {
  border-color: #409eff;
}

.upload-image {
  width: 300px;
  height: 150px;
  object-fit: cover;
  border-radius: 6px;
}

.upload-placeholder {
  width: 300px;
  height: 150px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #8c939d;
}

.upload-icon {
  font-size: 28px;
  margin-bottom: 8px;
}

.upload-text {
  font-size: 14px;
}

.upload-tip {
  margin-top: 8px;
  font-size: 12px;
  color: #666;
}

.editor-container {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
}

.quill-editor {
  min-height: 200px;
}

.loading-container,
.loading-chapters {
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 40px;
}

.error-message {
  margin-bottom: 20px;
}

.chapters-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding: 0 20px;
}

.empty-chapters {
  text-align: center;
  padding: 40px;
}

.chapters-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.chapter-item {
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 20px;
  background-color: #fff;
}

.chapter-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 15px;
}

.chapter-info h3 {
  margin: 0 0 8px 0;
  font-size: 18px;
  color: #303133;
}

.chapter-description {
  margin: 0 0 10px 0;
  color: #606266;
  font-size: 14px;
}

.chapter-meta {
  display: flex;
  gap: 10px;
}

.chapter-actions {
  display: flex;
  gap: 10px;
}

.lessons-list {
  margin-top: 15px;
  margin-bottom: 15px;
}

.lesson-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 15px;
  margin-bottom: 8px;
  background-color: #f5f7fa;
  border-radius: 6px;
}

.lesson-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.lesson-title {
  font-weight: 500;
  color: #303133;
}

.lesson-duration {
  color: #909399;
  font-size: 12px;
}

.lesson-actions {
  display: flex;
  gap: 5px;
}

.add-lesson-section {
  margin-top: 10px;
}

.form-tip {
  margin-left: 10px;
  color: #909399;
  font-size: 12px;
}

.highlights-container,
.methods-container,
.support-container,
.prospects-container {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 10px;
}

.highlight-item,
.method-item,
.support-item,
.prospect-item {
  flex: 1;
  min-width: 200px; /* Adjust as needed */
}

.highlight-item .el-input,
.method-item .el-input,
.support-item .el-input,
.prospect-item .el-input {
  width: 100%;
}

.highlight-item .el-input .el-button,
.method-item .el-input .el-button,
.support-item .el-input .el-button,
.prospect-item .el-input .el-button {
  margin-left: 5px;
}

@media (max-width: 768px) {
  .container {
    padding: 0 10px;
  }
  
  .page-header h1 {
    font-size: 24px;
  }
  
  .course-form {
    max-width: 100%;
  }
  
  .upload-image,
  .upload-placeholder {
    width: 100%;
    max-width: 300px;
  }
  
  .chapter-header {
    flex-direction: column;
    align-items: flex-start;
  }
  
  .chapter-actions {
    margin-top: 10px;
  }
  
  .lesson-item {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .lesson-actions {
    margin-top: 5px;
  }
}
</style>