<template>
  <div class="create-course-container">
    <h1>{{ isEdit ? '编辑课程' : '创建课程' }}</h1>
    
    <el-card class="course-form-card">
      <el-form :model="courseForm" :rules="rules" ref="courseFormRef" label-width="120px">
        <el-form-item label="课程名称" prop="title">
          <el-input v-model="courseForm.title" placeholder="请输入课程名称" />
        </el-form-item>
        
        <el-form-item label="课程描述" prop="description">
          <el-input
            v-model="courseForm.description"
            type="textarea"
            :rows="4"
            placeholder="请输入课程描述"
          />
        </el-form-item>
        
        <el-form-item label="课程价格" prop="price">
          <el-input-number v-model="courseForm.price" :min="0" :step="10" placeholder="请输入课程价格" />
        </el-form-item>
        
        <el-form-item label="课程分类" prop="category">
          <el-select v-model="courseForm.category" placeholder="请选择课程分类">
            <el-option label="前端" value="前端" />
            <el-option label="后端" value="后端" />
            <el-option label="移动开发" value="移动开发" />
            <el-option label="人工智能" value="人工智能" />
            <el-option label="数据分析" value="数据分析" />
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
          <el-input v-model="courseForm.duration" placeholder="请输入课程时长，如：10小时" />
        </el-form-item>
        
        <el-form-item label="课程封面" prop="coverImage">
          <el-upload
            class="upload-demo"
            action="#"
            :on-preview="handlePreview"
            :on-remove="handleRemove"
            :file-list="fileList"
            :auto-upload="false"
            list-type="picture"
          >
            <el-button type="primary">点击上传</el-button>
            <template #tip>
              <div class="el-upload__tip">
                只能上传jpg/png文件，且不超过2MB
              </div>
            </template>
          </el-upload>
        </el-form-item>
        
        <el-form-item label="课程内容" prop="content">
          <el-input
            v-model="courseForm.content"
            type="textarea"
            :rows="8"
            placeholder="请输入课程内容"
          />
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handleSubmit" :loading="loading">保存</el-button>
          <el-button @click="navigateTo('/teacher/courses')">取消</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { courseAPI } from '../../api/course'

const router = useRouter()
const route = useRoute()
const courseFormRef = ref()

// 判断是否为编辑模式
const isEdit = computed(() => !!route.params.id)

// 课程表单数据
const courseForm = reactive({
  title: '',
  description: '',
  price: 0,
  category: '',
  level: '',
  duration: '',
  coverImage: '',
  content: ''
})

// 表单验证规则
const rules = {
  title: [
    { required: true, message: '请输入课程名称', trigger: 'blur' },
    { min: 2, max: 50, message: '课程名称长度应在2-50个字符之间', trigger: 'blur' }
  ],
  description: [
    { required: true, message: '请输入课程描述', trigger: 'blur' },
    { min: 10, message: '课程描述至少10个字符', trigger: 'blur' }
  ],
  price: [
    { required: true, message: '请输入课程价格', trigger: 'blur' },
    { type: 'number', min: 0, message: '课程价格必须大于等于0', trigger: 'blur' }
  ],
  category: [
    { required: true, message: '请选择课程分类', trigger: 'change' }
  ],
  level: [
    { required: true, message: '请选择课程难度', trigger: 'change' }
  ],
  duration: [
    { required: true, message: '请输入课程时长', trigger: 'blur' }
  ],
  coverImage: [
    { required: true, message: '请上传课程封面', trigger: 'change' }
  ],
  content: [
    { required: true, message: '请输入课程内容', trigger: 'blur' },
    { min: 20, message: '课程内容至少20个字符', trigger: 'blur' }
  ]
}

// 文件上传列表
const fileList = ref<any[]>([])

// 处理文件预览
const handlePreview = (file: any) => {
  console.log(file)
}

// 处理文件移除
const handleRemove = (file: any, fileList: any[]) => {
  console.log(file, fileList)
}

// 加载状态
const loading = ref(false)

// 提交表单
const handleSubmit = async () => {
  if (!courseFormRef.value) return
  await courseFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      loading.value = true
      try {
        if (isEdit.value) {
          // 编辑课程
          const updateData = {
            id: parseInt(route.params.id as string),
            title: courseForm.title,
            description: courseForm.description,
            price: courseForm.price,
            original_price: courseForm.price,
            level: courseForm.level,
            status: 'active',
            category_id: parseInt(courseForm.category),
            duration: parseInt(courseForm.duration),
            start_date: new Date().toISOString().split('T')[0] || '',
            end_date: new Date(Date.now() + 365 * 24 * 60 * 60 * 1000).toISOString().split('T')[0] || '',
            cover_image: courseForm.coverImage,
            detail: courseForm.content
          }
          await courseAPI.updateCourse(route.params.id as string, updateData)
          ElMessage.success('课程更新成功')
        } else {
          // 创建课程
          const createData = {
            title: courseForm.title,
            description: courseForm.description,
            price: courseForm.price,
            original_price: courseForm.price,
            level: courseForm.level,
            status: 'active',
            category_id: parseInt(courseForm.category),
            duration: parseInt(courseForm.duration),
            start_date: new Date().toISOString().split('T')[0] || '',
            end_date: new Date(Date.now() + 365 * 24 * 60 * 60 * 1000).toISOString().split('T')[0] || '',
            cover_image: courseForm.coverImage,
            detail: courseForm.content
          }
          await courseAPI.createCourse(createData)
          ElMessage.success('课程创建成功')
        }
        router.push('/teacher/courses')
      } catch (error: any) {
        ElMessage.error(error.message || (isEdit.value ? '课程更新失败' : '课程创建失败'))
      } finally {
        loading.value = false
      }
    }
  })
}

// 导航到指定页面
const navigateTo = (path: string) => {
  router.push(path)
}

// 加载课程详情
const loadCourseDetail = async () => {
  if (!isEdit.value) return
  
  loading.value = true
  try {
    const response = await courseAPI.getCourseDetail(route.params.id as string)
    const courseData = response.data
    
    // 填充表单数据
    courseForm.title = courseData.title
    courseForm.description = courseData.description
    courseForm.price = courseData.price
    courseForm.category = courseData.category_id.toString()
    courseForm.level = courseData.level
    courseForm.duration = courseData.duration.toString()
    courseForm.coverImage = courseData.cover_image
    courseForm.content = courseData.detail || ''
    
    // 填充文件列表
    if (courseData.cover_image) {
      fileList.value = [
        {
          name: 'cover.jpg',
          url: courseData.cover_image
        }
      ]
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取课程详情失败')
  } finally {
    loading.value = false
  }
}

// 组件挂载时加载课程详情
onMounted(() => {
  if (isEdit.value) {
    loadCourseDetail()
  }
})
</script>

<style scoped>
.create-course-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

.create-course-container h1 {
  margin-bottom: 30px;
  color: #303133;
}

.course-form-card {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.upload-demo {
  margin-top: 10px;
}
</style>