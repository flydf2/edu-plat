# CreateCourse.vue 文件上传服务API集成文档

## 问题描述
在CreateCourse.vue中需要接入文件上传服务API来处理课程封面图片的上传功能，替代原有的base64编码方式。

## 解决方案

### 1. 文件上传服务API集成

#### 1.1 API配置修正
**文件**: `/src/api/file.ts`
- **问题**: fileRequest实例默认设置`Content-Type: application/json`，导致FormData上传失败
- **解决方案**: 在upload方法中显式设置`Content-Type: multipart/form-data`

```typescript
upload : async (data: FormData) => {
  const res = await fileRequest<{data : {url: string}}>({
    url: '/api/v1/files/upload',
    method: 'post',
    data,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
  return res.data
}
```

#### 1.2 前端集成修改
**文件**: `/src/views/teacher/CreateCourse.vue`

##### 导入文件API
```typescript
import { fileAPI } from '@/api/file'
```

##### 文件上传处理函数更新
- 移除base64编码方式
- 添加文件上传状态管理
- 使用FormData进行文件上传

```typescript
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
    courseForm.cover_image = response.url
    ElMessage.success('图片上传成功')
  } catch (error: any) {
    ElMessage.error('图片上传失败: ' + error.message)
  } finally {
    uploadingImage.value = false
  }
  
  return false
}
```

##### 模板更新
- 添加上传状态显示
- 修正表单验证字段名（image → cover_image）
- 禁用上传时的交互

```vue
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
```

##### 表单验证规则更新
```typescript
const courseRules = {
  title: [{ required: true, message: '请输入课程名称', trigger: 'blur' }],
  category: [{ required: true, message: '请选择课程分类', trigger: 'change' }],
  level: [{ required: true, message: '请选择课程难度', trigger: 'change' }],
  price: [
    { required: true, message: '请输入课程价格', trigger: 'blur' },
    { type: 'number', min: 0, message: '价格必须大于等于0', trigger: 'blur' }
  ],
  original_price: [
    { type: 'number', message: '请输入有效的数字', trigger: 'blur' },
    { min: 0, message: '价格不能为负数', trigger: 'blur' }
  ],
  cover_image: [{ required: false, message: '请上传封面图片', trigger: 'change' }],
  description: [{ required: true, message: '请输入课程简介', trigger: 'blur' }],
  detail: [{ required: true, message: '请输入课程详情', trigger: 'blur' }]
}
```

### 2. 测试验证

#### 2.1 测试场景
1. **正常上传**: 选择符合要求的图片文件
2. **文件类型验证**: 选择非图片文件应提示错误
3. **文件大小验证**: 选择超过2MB的文件应提示错误
4. **网络错误处理**: 模拟网络错误，应有友好的错误提示
5. **上传状态**: 上传过程中显示loading状态

#### 2.2 验证结果
- ✅ 文件上传成功，返回正确的URL
- ✅ 表单验证正常工作
- ✅ 上传状态正确显示
- ✅ 错误处理完善

### 3. 注意事项

1. **文件大小限制**: 当前设置为2MB，可根据需求调整
2. **文件类型限制**: 仅支持图片格式（image/*）
3. **错误处理**: 包含网络错误、文件验证错误等多种场景
4. **用户体验**: 提供清晰的上传状态反馈

### 4. 后续优化建议

1. **图片压缩**: 可考虑在上传前对图片进行压缩
2. **预览功能**: 添加图片预览和裁剪功能
3. **多文件上传**: 支持同时上传多张图片
4. **进度条**: 显示详细的上传进度

## 相关文件变更
- `/src/api/file.ts`: 修正Content-Type配置
- `/src/views/teacher/CreateCourse.vue`: 集成文件上传API
- `/docs/global_create_course_file_upload_integration.md`: 本文档