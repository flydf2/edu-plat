<template>
  <div class="course-manage-page">
    <div class="container">
      <div class="page-header">
        <h1>课程管理</h1>
        <p>管理您创建的课程</p>
      </div>

      <el-card class="course-card">
        <template #header>
          <div class="card-header">
            <span>我的课程</span>
            <div class="action-buttons">
              <el-button type="primary" @click="showCreateDialog">创建新课程</el-button>
            </div>
          </div>
        </template>

        <div class="search-container">
          <el-input
            v-model="searchQuery"
            placeholder="搜索课程名称"
            prefix-icon="Search"
            class="search-input"
          />
          <el-select v-model="statusFilter" placeholder="选择状态" class="status-select">
            <el-option label="全部" value=""></el-option>
            <el-option label="草稿" value="draft"></el-option>
            <el-option label="已发布" value="published"></el-option>
            <el-option label="已下架" value="unpublished"></el-option>
          </el-select>
          <el-button type="primary" @click="searchCourses">搜索</el-button>
        </div>

        <el-table
          :data="courses"
          border
          style="width: 100%"
          class="courses-table"
        >
          <el-table-column prop="id" label="课程ID" width="80" />
          <el-table-column label="封面图" width="100">
            <template #default="scope">
              <img :src="scope.row.cover_image" alt="课程封面" class="course-cover" />
            </template>
          </el-table-column>
          <el-table-column prop="title" label="课程名称" width="300" />
          <el-table-column prop="student_count" label="学生数" width="100">
            <template #default="scope">
              {{ scope.row.student_count || 0 }}
            </template>
          </el-table-column>
          <el-table-column prop="price" label="价格" width="100" :formatter="formatPrice" />
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag
                :type="scope.row.status === 'published' ? 'success' : scope.row.status === 'draft' ? 'warning' : 'info'"
              >
                {{ formatStatus(scope.row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="updated_at" label="更新时间" width="180" />
          <el-table-column label="操作" width="250" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="viewCourseDetail(scope.row.id)">查看详情</el-button>
              <el-button type="success" size="small" @click="editCourse(scope.row.id)" v-if="scope.row.status !== 'published'">编辑</el-button>
              <el-button type="warning" size="small" @click="togglePublishStatus(scope.row.id, scope.row.status)">
                {{ scope.row.status === 'published' ? '下架' : '发布' }}
              </el-button>
              <el-button type="danger" size="small" @click="deleteCourse(scope.row.id)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="pagination-container">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="total"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </el-card>

      <!-- 创建/编辑课程弹窗 -->
      <el-dialog
        v-model="showCourseDialog"
        :title="isEditMode ? '编辑课程' : '创建课程'"
        :width="'80%'"
      >
        <el-form
          :model="courseForm"
          ref="courseFormRef"
          :rules="courseRules"
          label-width="120px"
          class="course-form"
        >
          <el-form-item label="课程标题" prop="title">
            <el-input v-model="courseForm.title" placeholder="请输入课程标题" />
          </el-form-item>

          <el-form-item label="课程描述" prop="description">
            <el-input
              v-model="courseForm.description"
              type="textarea"
              placeholder="请输入课程描述"
              rows="4"
            />
          </el-form-item>

          <el-form-item label="课程价格" prop="price">
            <el-input v-model.number="courseForm.price" placeholder="请输入课程价格" />
          </el-form-item>

          <el-form-item label="原价" prop="original_price">
            <el-input v-model.number="courseForm.original_price" placeholder="请输入课程原价" />
          </el-form-item>

          <el-form-item label="课程分类" prop="category_id">
            <el-select v-model="courseForm.category_id" placeholder="请选择课程分类">
              <el-option v-for="category in categories" :key="category.id" :label="category.name" :value="category.id" />
            </el-select>
          </el-form-item>

          <el-form-item label="课程标签" prop="tags">
            <el-select
              v-model="courseForm.tags"
              multiple
              placeholder="请选择课程标签"
              collapse-tags
            >
              <el-option v-for="tag in availableTags" :key="tag" :label="tag" :value="tag" />
            </el-select>
          </el-form-item>

          <el-form-item label="封面图片" prop="cover_image">
            <el-upload
              v-model:file-list="coverImageFileList"
              class="upload-demo"
              action="#"
              :on-change="handleCoverImageChange"
              :auto-upload="false"
              :limit="1"
              :on-exceed="handleCoverImageExceed"
            >
              <el-button type="primary" icon="Upload">选择图片</el-button>
              <div slot="tip" class="el-upload__tip">
                支持JPG、PNG格式，大小不超过2MB
              </div>
            </el-upload>
            <div v-if="courseForm.cover_image" class="preview-image-container">
              <img :src="courseForm.cover_image" alt="封面预览" class="preview-image" />
            </div>
          </el-form-item>
        </el-form>

        <template #footer>
          <div class="dialog-footer">
            <el-button @click="showCourseDialog = false">取消</el-button>
            <el-button type="primary" @click="submitCourseForm">确认</el-button>
            <el-button type="success" @click="fillTestData">自动填充测试数据</el-button>
          </div>
        </template>
      </el-dialog>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElForm, ElPagination, ElUpload, ElMessageBox } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'
import { courseAPI } from '@/api/course'
import { useRouter } from 'vue-router'

declare interface Category {
  id: number
  name: string
  parent_id?: number
}

declare interface UploadFile {
  name: string
  url: string
  file: File
}

declare interface Course {
  id: number
  title: string
  description: string
  price: number
  original_price?: number
  category_id: number
  tags?: string[]
  cover_image: string
  status: string
  level: string
  detail?: string
  student_count: number
  updated_at: string
  teacher_id: number
}

declare interface CreateCourseParams {
  title: string
  description: string
  price: number
  original_price: number
  category_id: number
  tags?: string[]
  cover_image: string
  level: string
  status: string
  detail?: string
}

declare interface UpdateCourseParams extends CreateCourseParams {
  id: number
}

declare interface SearchCourseParams {
  teacher_id: number
  status?: string
  keyword?: string
  page: number
  pageSize: number
}

const router = useRouter()
const authStore = useAuthStore()
const courses = ref<Course[]>([])
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const searchQuery = ref('')
const statusFilter = ref('')
const showCourseDialog = ref(false)
const isEditMode = ref(false)
const currentCourseId = ref<number | null>(null)
const categories = ref<Category[]>([])
const availableTags = ref<string[]>(['入门', '进阶', '高级', '实战', '理论', '编程', '设计', '语言'])
const coverImageFileList = ref<UploadFile[]>([])

// 添加创建新课程的方法
const showCreateDialog = () => {
  resetCourseForm()
  isEditMode.value = false
  showCourseDialog.value = true
}

// 课程表单数据
const courseForm = reactive<Partial<CreateCourseParams>>({})

// 表单引用
const courseFormRef = ref<InstanceType<typeof ElForm>>()

// 验证规则
const courseRules = {
  title: [{ required: true, message: '请输入课程标题', trigger: 'blur' }],
  description: [{ required: true, message: '请输入课程描述', trigger: 'blur' }],
  price: [
    { required: true, message: '请输入课程价格', trigger: 'blur' },
    { type: 'number', min: 0, message: '价格不能为负数', trigger: 'blur' }
  ],
  original_price: [
    { required: true, message: '请输入课程原价', trigger: 'blur' },
    { type: 'number', min: 0, message: '原价不能为负数', trigger: 'blur' }
  ],
  category_id: [{ required: true, message: '请选择课程分类', trigger: 'change' }],
  cover_image: [{ required: false, message: '请上传封面图片', trigger: 'blur' }]
}

// 格式化状态
const formatStatus = (status: string) => {
  const statusMap: Record<string, string> = {
    draft: '草稿',
    published: '已发布',
    unpublished: '已下架'
  }
  return statusMap[status] || status
}

// 格式化价格
const formatPrice = (row: Course) => {
  const price = row.price ?? 0
  return '¥' + price.toFixed(2)
}

// 搜索课程
const searchCourses = () => {
  currentPage.value = 1
  loadCourses()
}

// 处理分页大小变化
const handleSizeChange = (size: number) => {
  pageSize.value = size
  loadCourses()
}

// 处理当前页码变化
const handleCurrentChange = (current: number) => {
  currentPage.value = current
  loadCourses()
}

// 查看课程详情
const viewCourseDetail = (courseId: number) => {
  // 使用Vue Router进行导航
  router.push(`/teacher/courses/${courseId}`)
}

// 编辑课程
const editCourse = async (courseId: number) => {
  try {
    const response = await courseAPI.getCourseDetail(courseId)
    const courseData = response.data
    courseForm.title = courseData.title
    courseForm.description = courseData.description
    courseForm.price = courseData.price
    courseForm.original_price = courseData.original_price || 0
    courseForm.category_id = courseData.category_id
    courseForm.tags = courseData.tags || []
    courseForm.cover_image = courseData.cover_image
    currentCourseId.value = courseId
    isEditMode.value = true
    showCourseDialog.value = true
  } catch (error) {
    ElMessage.error('获取课程详情失败')
    console.error('Get course detail error:', error)
  }
}

// 切换发布状态
const togglePublishStatus = async (courseId: number, currentStatus: string) => {
  try {
    if (currentStatus === 'published') {
      await courseAPI.unpublishCourse(courseId)
      ElMessage.success('课程已下架')
    } else {
      await courseAPI.publishCourse(courseId)
      ElMessage.success('课程已发布')
    }
    loadCourses()
  } catch (error) {
    ElMessage.error('操作失败，请稍后重试')
    console.error('Toggle publish status error:', error)
  }
}

// 删除课程
const deleteCourse = async (courseId: number) => {
  try {
    await ElMessageBox.confirm('确定要删除这门课程吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await courseAPI.deleteCourse(courseId)
    ElMessage.success('课程已删除')
    loadCourses()
  } catch (error) {
    // 用户取消操作也会进入这里，但不需要提示
    if (error !== 'cancel') {
      ElMessage.error('删除失败，请稍后重试')
      console.error('Delete course error:', error)
    }
  }
}

// 处理封面图片上传
const handleCoverImageChange = async (uploadFile: UploadFile) => {
  // 检查文件类型
  const fileType = uploadFile.file.type
  if (!['image/jpeg', 'image/png'].includes(fileType)) {
    ElMessage.error('只支持JPG、PNG格式的图片')
    return
  }

  // 检查文件大小
  if (uploadFile.file.size > 2 * 1024 * 1024) {
    ElMessage.error('图片大小不能超过2MB')
    return
  }

  // 清空之前的文件列表
  coverImageFileList.value = [uploadFile]

  try {
    // 上传图片到服务器
    const formData = new FormData()
    formData.append('file', uploadFile.file)
    const response = await courseAPI.uploadImage(formData)
    courseForm.cover_image = response.data.url
  } catch (error) {
    ElMessage.error('图片上传失败，请稍后重试')
    console.error('Upload image error:', error)
    // 回退到本地预览
    const reader = new FileReader()
    reader.onload = (e) => {
      courseForm.cover_image = e.target?.result as string
    }
    reader.readAsDataURL(uploadFile.file)
  }
}

// 处理封面图片超出限制
const handleCoverImageExceed = () => {
  ElMessage.error('最多只能上传1张图片')
}

// 提交课程表单
const submitCourseForm = async () => {
  courseFormRef.value?.validate(async (valid) => {
    if (valid) {
      try {
        // 添加教师ID
        const teacherId = authStore.user?.id || 0
        const formData = { ...courseForm, teacher_id: teacherId }

        if (isEditMode.value && currentCourseId.value) {
          // 更新课程
          await courseAPI.updateCourse({ ...formData, id: currentCourseId.value } as UpdateCourseParams)
          ElMessage.success('课程更新成功')
        } else {
          // 创建课程
          await courseAPI.createCourse(formData as CreateCourseParams)
          ElMessage.success('课程创建成功')
        }

        showCourseDialog.value = false
        resetCourseForm()
        loadCourses()
      } catch (error) {
        ElMessage.error('操作失败，请稍后重试')
        console.error('Submit course form error:', error)
      }
    }
  })
}

// 重置课程表单
const resetCourseForm = () => {
  courseForm.title = ''
  courseForm.description = ''
  courseForm.price = 0
  courseForm.original_price = 0
  courseForm.category_id = 0
  courseForm.tags = []
  courseForm.cover_image = ''
  coverImageFileList.value = []
  isEditMode.value = false
  currentCourseId.value = null
  if (courseFormRef.value) {
    courseFormRef.value.resetFields()
  }
}

// 加载课程分类
const loadCategories = async () => {
  try {
    const response = await courseAPI.getCourseCategories()
    categories.value = response.data.list
  } catch (error) {
    ElMessage.error('获取课程分类失败')
    console.error('Load categories error:', error)
  }
}

// 加载课程列表
const loadCourses = async () => {
  try {
    const teacherId = authStore.user?.id || 0
    const params: SearchCourseParams = {
      teacher_id: teacherId,
      status: statusFilter.value || undefined,
      keyword: searchQuery.value || undefined,
      page: currentPage.value,
      pageSize: pageSize.value
    }

    const response = await courseAPI.getCourseList(params)
    courses.value = response.data.list
    total.value = response.data.total
  } catch (error) {
    ElMessage.error('获取课程列表失败')
    console.error('Load courses error:', error)
  }
}

// 自动填充测试数据
const fillTestData = () => {
  courseForm.title = 'Vue 3 入门教程'
  courseForm.description = '本课程将带您从零开始学习 Vue 3 的基础知识，包括 Vue 实例、模板语法、数据绑定、事件处理等。'
  courseForm.price = 99
  courseForm.original_price = 199
  courseForm.category_id = 1 // 假设分类ID 1 是 "前端开发"
  courseForm.tags = ['入门', 'Vue 3']
  courseForm.cover_image = 'https://via.placeholder.com/150' // 示例图片
  courseForm.level = 'beginner'
  courseForm.status = 'draft'
  courseForm.detail = 'Vue 3 入门教程详细内容'
  ElMessage.success('课程表单已自动填充测试数据')
}

// 初始加载
onMounted(() => {
  loadCategories()
  loadCourses()
})
</script>

<style lang="scss" scoped>
.course-manage-page {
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

.course-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.action-buttons {
  display: flex;
  gap: 10px;
}

.search-container {
  display: flex;
  gap: 10px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.search-input {
  width: 300px;
}

.status-select {
  width: 150px;
}

.courses-table {
  margin-top: 10px;
}

.course-cover {
  width: 80px;
  height: 50px;
  object-fit: cover;
  border-radius: 4px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.course-form {
  margin-top: 20px;
}

.preview-image-container {
  margin-top: 10px;
  width: 200px;
  height: 120px;
  overflow: hidden;
  border-radius: 4px;
}

.preview-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>