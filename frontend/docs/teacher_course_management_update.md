# 教师课程管理功能更新记录

## 问题分析

在检查`CourseManage.vue`文件后，发现以下问题需要修复和改进：

1. **导入缺失**：`deleteCourse`方法中使用了`ElMessageBox.confirm`，但未导入`ElMessageBox`
2. **类型定义缺失**：缺少`Course`、`CreateCourseParams`、`UpdateCourseParams`、`SearchCourseParams`等类型定义
3. **封面图片上传**：目前仅实现了前端预览，未实际上传到服务器
4. **表单验证**：`original_price`字段缺少验证规则

## 修改实现

### 1. 修复导入缺失问题

```vue
<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElForm, ElPagination, ElUpload, ElMessageBox } from 'element-plus'
// 其他导入保持不变
</script>
```

### 2. 添加类型定义

```vue
<script setup lang="ts">
// 在现有类型定义后添加

declare interface Course {
  id: number
  title: string
  description: string
  price: number
  original_price?: number
  category_id: number
  tags?: string[]
  cover_image: string
  status: 'draft' | 'published' | 'unpublished'
  student_count: number
  updated_at: string
  teacher_id: number
}

declare interface CreateCourseParams {
  title: string
  description: string
  price: number
  original_price?: number
  category_id: number
  tags?: string[]
  cover_image: string
  teacher_id: number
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
</script>
```

### 3. 完善封面图片上传功能

```vue
<script setup lang="ts">
// 修改handleCoverImageChange方法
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
</script>
```

### 4. 添加原价字段验证规则

```vue
<script setup lang="ts">
// 修改courseRules
const courseRules = {
  title: [{ required: true, message: '请输入课程标题', trigger: 'blur' }],
  description: [{ required: true, message: '请输入课程描述', trigger: 'blur' }],
  price: [
    { required: true, message: '请输入课程价格', trigger: 'blur' },
    { type: 'number', min: 0, message: '价格不能为负数', trigger: 'blur' }
  ],
  original_price: [
    { type: 'number', min: 0, message: '原价不能为负数', trigger: 'blur' },
    {
      validator: (rule: any, value: number, callback: any) => {
        if (value && value < courseForm.price) {
          callback(new Error('原价不能小于售价'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  category_id: [{ required: true, message: '请选择课程分类', trigger: 'change' }],
  cover_image: [{ required: true, message: '请上传封面图片', trigger: 'blur' }]
}
</script>
```

### 5. 改进导航方式

```vue
<script setup lang="ts">
// 修改viewCourseDetail方法，使用Vue Router进行导航
import { useRouter } from 'vue-router'

const router = useRouter()

const viewCourseDetail = (courseId: number) => {
  router.push(`/teacher/courses/${courseId}`)
}
</script>
```

## 修改总结

1. 修复了导入缺失问题，添加了`ElMessageBox`的导入
2. 完善了类型定义，添加了`Course`、`CreateCourseParams`等必要的类型
3. 改进了封面图片上传功能，实现了服务器上传，并保留了本地预览作为备选
4. 添加了原价字段的验证规则，确保原价不小于售价且不为负数
5. 使用Vue Router替代原生`window.location.href`进行导航，提升用户体验

这些修改确保了课程管理功能的完整性和健壮性，同时提升了代码质量和用户体验。