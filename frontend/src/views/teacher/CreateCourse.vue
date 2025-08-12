<template>
  <div class="create-course-page">
    <div class="container">
      <div class="page-header">
        <h1>{{ courseId ? '编辑课程' : '创建新课程' }}</h1>
        <p>{{ courseId ? '修改课程信息' : '填写课程信息并发布' }}</p>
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
            <el-form-item label="课程封面" prop="image">
              <div class="upload-container">
                <el-upload
                  v-model:file-list="fileList"
                  class="avatar-uploader"
                  action="#"
                  :auto-upload="false"
                  :on-change="handleImageChange"
                  :show-file-list="false"
                  :disabled="loading"
                >
                  <img
                    v-if="courseForm.image"
                    :src="courseForm.image"
                    alt="课程封面"
                    class="upload-image"
                  />
                  <div v-else class="upload-placeholder">
                    <el-icon class="upload-icon"><Upload /></el-icon>
                    <div class="upload-text">点击上传封面</div>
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
                rows="4"
              />
            </el-form-item>
            <el-form-item label="课程详情" prop="detail">
              <div class="editor-container">
                <!-- 富文本编辑器 -->
                <QuillEditor
                  v-model:content="courseForm.detail"
                  :options="editorOptions"
                  class="quill-editor"
                  :disabled="loading"
                />
              </div>
            </el-form-item>
            <el-form-item label="课程状态" prop="status">
              <el-radio-group v-model="courseForm.status">
                <el-radio label="draft">保存为草稿</el-radio>
                <el-radio label="published">立即发布</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="submitCourseForm" :loading="loading">提交</el-button>
              <el-button @click="resetCourseForm" :disabled="loading">取消</el-button>
            </el-form-item>
          </el-form>
        </el-card>

        <el-card title="课程大纲" class="outline-card">
          <div class="outline-editor">
            <div v-for="(section, sectionIndex) in courseForm.outline" :key="sectionIndex" class="section-item">
              <div class="section-header">
                <el-input
                  v-model="section.title"
                  placeholder="输入章节标题"
                  class="section-title-input"
                  :disabled="loading"
                />
                <div class="section-actions">
                  <el-button
                    v-if="sectionIndex > 0"
                    type="text"
                    size="small"
                    @click="moveSectionUp(sectionIndex)"
                    :disabled="loading"
                  >
                    <el-icon><ArrowUp /></el-icon> 上移
                  </el-button>
                  <el-button
                    v-if="sectionIndex < courseForm.outline.length - 1"
                    type="text"
                    size="small"
                    @click="moveSectionDown(sectionIndex)"
                    :disabled="loading"
                  >
                    <el-icon><ArrowDown /></el-icon> 下移
                  </el-button>
                  <el-button
                    type="text"
                    size="small"
                    @click="removeSection(sectionIndex)"
                    :disabled="loading"
                  >
                    <el-icon><Delete /></el-icon> 删除
                  </el-button>
                </div>
              </div>
              <div class="lessons-container">
                <div
                  v-for="(lesson, lessonIndex) in section.lessons"
                  :key="lessonIndex"
                  class="lesson-item"
                >
                  <el-input
                    v-model="lesson.title"
                    placeholder="输入课时标题"
                    class="lesson-title-input"
                    :disabled="loading"
                  />
                  <div class="lesson-actions">
                    <el-button
                      v-if="lessonIndex > 0"
                      type="text"
                      size="small"
                      @click="moveLessonUp(sectionIndex, lessonIndex)"
                      :disabled="loading"
                    >
                      <el-icon><ArrowUp /></el-icon> 上移
                    </el-button>
                    <el-button
                      v-if="lessonIndex < section.lessons.length - 1"
                      type="text"
                      size="small"
                      @click="moveLessonDown(sectionIndex, lessonIndex)"
                      :disabled="loading"
                    >
                      <el-icon><ArrowDown /></el-icon> 下移
                    </el-button>
                    <el-button
                      type="text"
                      size="small"
                      @click="removeLesson(sectionIndex, lessonIndex)"
                      :disabled="loading"
                    >
                      <el-icon><Delete /></el-icon> 删除
                    </el-button>
                  </div>
                </div>
                <el-button
                  type="primary"
                  size="small"
                  @click="addLesson(sectionIndex)"
                  class="add-lesson-btn"
                  :disabled="loading"
                >
                  <el-icon><Plus /></el-icon> 添加课时
                </el-button>
              </div>
            </div>
            <el-button
              type="primary"
              size="small"
              @click="addSection"
              class="add-section-btn"
              :disabled="loading"
            >
              <el-icon><Plus /></el-icon> 添加章节
            </el-button>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { Upload, ArrowUp, ArrowDown, Delete, Plus } from '@element-plus/icons-vue'
import { ElMessage, ElForm, ElLoading } from 'element-plus'
import { QuillEditor } from '@vueup/vue-quill'
import '@vueup/vue-quill/dist/vue-quill.snow.css'
import { courseAPI } from '@/api/course'
import { fileAPI } from '@/api/file'


declare interface CourseForm {
  title: string
  category: string
  level: string
  price: number
  image: string
  description: string
  detail: string
  status: string
  outline: CourseSection[]
}

declare interface CourseSection {
  title: string
  lessons: CourseLesson[]
}

declare interface CourseLesson {
  title: string
}

declare interface UploadFile {
  uid: string
  name: string
  url?: string
  raw?: File
}

declare interface Category {
  id: number
  name: string
}

const router = useRouter()
const route = useRoute()
const courseId = computed(() => route.params.id as string | undefined)
const courseForm = reactive<CourseForm>({
  title: '',
  category: '',
  level: '',
  price: 0,
  image: '',
  description: '',
  detail: '',
  status: 'draft',
  outline: [
    {
      title: '第一章',
      lessons: [
        { title: '第一节' }
      ]
    }
  ]
})
const fileList = ref<UploadFile[]>([])
const courseFormRef = ref<InstanceType<typeof ElForm>>()
const loading = ref(false)
const errorMessage = ref('')
const categories = ref<Category[]>([])
const editorOptions = {
  theme: 'snow',
  modules: {
    toolbar: [
      ['bold', 'italic', 'underline', 'strike'],
      [{ color: [] }, { background: [] }],
      [{ font: [] }],
      [{ align: [] }],
      ['link', 'image'],
      ['clean']
    ]
  }
}

// 验证规则
const courseRules = {
  title: [{ required: true, message: '请输入课程名称', trigger: 'blur' }],
  category: [{ required: true, message: '请选择课程分类', trigger: 'change' }],
  level: [{ required: true, message: '请选择课程难度', trigger: 'change' }],
  // price: [
  //   { required: true, message: '请输入课程价格', trigger: 'blur' },
  //   { type: 'number', message: '请输入有效的数字', trigger: 'blur' },
  //   { min: 0, message: '价格不能为负数', trigger: 'blur' }
  // ],
  description: [{ required: true, message: '请输入课程简介', trigger: 'blur' }],
  detail: [{ required: true, message: '请输入课程详情', trigger: 'blur' }]
}

// 上传文件到服务器
const uploadFile = async (file: File): Promise<string> => {
  loading.value = true
  try {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('type', 'course_cover')

    const response = await fileAPI.upload(formData)

    loading.value = false
    return response.data.url
  } catch (error) {
    loading.value = false
    errorMessage.value = '文件上传失败，请重试'
    throw error
  }
}

// 处理图片上传
const handleImageChange = async (file: UploadFile) => {
  try {
    if (file.raw) {
      // 上传文件到服务器
      const imageUrl = await uploadFile(file.raw)
      courseForm.image = imageUrl
      fileList.value = [file]
    }
  } catch (error) {
    console.error('图片上传失败:', error)
  }
}

// 提交课程表单
const submitCourseForm = async () => {
  loading.value = true
  try {
    await courseFormRef.value?.validate()

    // 处理课程大纲格式
    const formattedOutline = courseForm.outline.map((section, index) => ({
      title: section.title,
      sort_order: index + 1,
      lessons: section.lessons.map((lesson, lessonIndex) => ({
        title: lesson.title,
        sort_order: lessonIndex + 1,
        duration: 0 // 默认时长
      }))
    }))

    // 准备提交数据
    const submitData = {
      title: courseForm.title,
      description: courseForm.description,
      detail: courseForm.detail,
      price: courseForm.price,
      cover_image: courseForm.image,
      category_id: parseInt(courseForm.category),
      status: courseForm.status,
      outline: formattedOutline
    }

    // 调用API提交或更新课程
    if (courseId.value) {
      await courseAPI.updateCourse({
        id: Number(courseId.value),
        ...submitData
      })
      ElMessage.success('课程更新成功')
    } else {
      await courseAPI.createCourseExt(submitData)
      ElMessage.success('课程创建成功')
    }

    router.push('/teacher/courses')
  } catch (error) {
    console.error('提交课程失败:', error)
    errorMessage.value = courseId.value ? '更新课程失败，请检查表单数据并重试' : '提交课程失败，请检查表单数据并重试'
  } finally {
    loading.value = false
  }
}

// 重置课程表单
const resetCourseForm = () => {
  courseFormRef.value?.resetFields()
  courseForm.outline = [
    {
      title: '第一章',
      lessons: [
        { title: '第一节' }
      ]
    }
  ]
  fileList.value = []
  errorMessage.value = ''
}

// 获取课程分类
const fetchCategories = async () => {
  try {
    const response = await courseAPI.getCourseCategories()
    categories.value = response.data.list
  } catch (error) {
    console.error('获取课程分类失败:', error)
    errorMessage.value = '获取课程分类失败，请刷新页面重试'
  }
}

// 组件挂载时获取课程分类和课程数据
onMounted(() => {
  fetchCategories()
  if (courseId.value) {
    fetchCourseData()
  }
})

// 添加章节
const addSection = () => {
  courseForm.outline.push({
    title: `第${courseForm.outline.length + 1}章`,
    lessons: [
      { title: '第一节' }
    ]
  })
}

// 删除章节
const removeSection = (index: number) => {
  if (courseForm.outline.length > 1) {
    courseForm.outline.splice(index, 1)
  } else {
    ElMessage.warning('至少保留一个章节')
  }
}

// 上移章节
const moveSectionUp = (index: number) => {
  if (index > 0) {
    const temp = courseForm.outline[index]
    courseForm.outline[index] = courseForm.outline[index - 1]
    courseForm.outline[index - 1] = temp
  }
}

// 下移章节
const moveSectionDown = (index: number) => {
  if (index < courseForm.outline.length - 1) {
    const temp = courseForm.outline[index]
    courseForm.outline[index] = courseForm.outline[index + 1]
    courseForm.outline[index + 1] = temp
  }
}

// 添加课时
const addLesson = (sectionIndex: number) => {
  const section = courseForm.outline[sectionIndex]
  section.lessons.push({
    title: `第${section.lessons.length + 1}节`
  })
}

// 删除课时
const removeLesson = (sectionIndex: number, lessonIndex: number) => {
  const section = courseForm.outline[sectionIndex]
  if (section.lessons.length > 1) {
    section.lessons.splice(lessonIndex, 1)
  } else {
    ElMessage.warning('每个章节至少保留一个课时')
  }
}

// 上移课时
const moveLessonUp = (sectionIndex: number, lessonIndex: number) => {
  const section = courseForm.outline[sectionIndex]
  if (lessonIndex > 0) {
    const temp = section.lessons[lessonIndex]
    section.lessons[lessonIndex] = section.lessons[lessonIndex - 1]
    section.lessons[lessonIndex - 1] = temp
  }
}

// 下移课时
const moveLessonDown = (sectionIndex: number, lessonIndex: number) => {
  const section = courseForm.outline[sectionIndex]
  if (lessonIndex < section.lessons.length - 1) {
    const temp = section.lessons[lessonIndex]
    section.lessons[lessonIndex] = section.lessons[lessonIndex + 1]
    section.lessons[lessonIndex + 1] = temp
  }
}

// 加载课程数据
const fetchCourseData = async () => {
  if (!courseId.value) return

  loading.value = true
  try {
    const response = await courseAPI.getCourseDetail(Number(courseId.value))
    const course = response.data

    // 填充课程基本信息
    courseForm.title = course.title
    courseForm.category = course.category_id.toString()
    courseForm.level = course.level
    courseForm.price = course.price
    courseForm.image = course.cover_image
    courseForm.description = course.description
    courseForm.detail = course.detail
    courseForm.status = course.status

    // 处理课程大纲
    if (course.outline && Array.isArray(course.outline)) {
      courseForm.outline = course.outline.map(section => ({
        title: section.title,
        lessons: section.lessons.map(lesson => ({
          title: lesson.title
        }))
      }))
    }

    // 设置文件列表
    if (courseForm.image) {
      fileList.value = [{
        uid: Date.now().toString(),
        name: 'cover.jpg',
        url: courseForm.image
      }]
    }
  } catch (error) {
    console.error('获取课程数据失败:', error)
    errorMessage.value = '获取课程数据失败，请刷新页面重试'
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.create-course-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.page-header {
  margin-bottom: 30px;

  h1 {
    font-size: 2rem;
    color: #303133;
    margin-bottom: 10px;
  }

  p {
    font-size: 1.1rem;
    color: #606266;
  }
}

.course-form-container {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  padding: 20px;
  position: relative;
}

/* 加载状态样式 */
.loading-container {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(255, 255, 255, 0.8);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 100;
  border-radius: 8px;
}

/* 错误提示样式 */
.error-message {
  margin-bottom: 20px;
}

.course-card,
.outline-card {
  margin-bottom: 20px;
}

.course-form {
  margin-top: 20px;
}

.upload-container {
  width: 100%;

  .upload-image {
    width: 300px;
    height: 150px;
    object-fit: cover;
    border-radius: 4px;
    cursor: pointer;
  }

  .upload-placeholder {
    width: 300px;
    height: 150px;
    border: 1px dashed #dcdcdc;
    border-radius: 4px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: border-color 0.3s;

    &:hover {
      border-color: #409eff;
    }

    .upload-icon {
      font-size: 24px;
      color: #dcdcdc;
      margin-bottom: 10px;
    }

    .upload-text {
      color: #909399;
    }
  }

  .upload-tip {
    margin-top: 10px;
    font-size: 0.8rem;
    color: #909399;
  }
}

.editor-container {
  width: 100%;
  min-height: 400px;
  border: 1px solid #dcdcdc;
  border-radius: 4px;
  overflow: hidden;
}

.quill-editor {
  height: 100%;
  min-height: 400px;
}

.outline-editor {
  margin-top: 20px;
}

.section-item {
  margin-bottom: 20px;
  padding: 15px;
  border: 1px solid #ebeef5;
  border-radius: 4px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;

  .section-title-input {
    width: 300px;
  }
}

.section-actions {
  display: flex;
  gap: 10px;
}

.lessons-container {
  margin-left: 20px;
}

.lesson-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  padding: 10px;
  border: 1px dashed #ebeef5;
  border-radius: 4px;

  .lesson-title-input {
    width: 250px;
  }
}

.lesson-actions {
  display: flex;
  gap: 10px;
}

.add-lesson-btn,
.add-section-btn {
  margin-top: 10px;
}

@media (max-width: 768px) {
  .section-header,
  .lesson-item {
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }

  .section-title-input,
  .lesson-title-input {
    width: 100%;
  }

  .section-actions,
  .lesson-actions {
    justify-content: flex-end;
  }
}
</style>