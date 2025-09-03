# 创建课程页面开发文档

## 页面概述
`CreateCourse.vue` 是教师端用于创建新课程的页面，提供课程基本信息填写、封面上传和课程大纲编辑功能。

## 当前实现分析
### 已完成功能
1. 课程基本信息表单（标题、分类、难度、价格等）
2. 课程封面上传预览功能
3. 课程大纲编辑（添加、删除、上移、下移章节和课时）
4. 表单验证逻辑
5. 基本的页面样式

### 待完善功能
1. 富文本编辑器实现（当前使用简单textarea）
2. 封面图片服务器上传功能
3. 表单数据提交到API的实现
4. 优化表单验证提示
5. 增强用户体验（如加载状态、成功/失败提示）

## 开发计划
1. 完善富文本编辑器集成
2. 实现文件上传到服务器
3. 集成API提交表单数据
4. 添加加载状态和操作反馈
5. 优化移动端响应式布局

## 技术实现
### 1. 富文本编辑器集成
计划使用TinyMCE或Quill编辑器替换当前的textarea：
```typescript
// 安装依赖
// npm install @tinymce/tinymce-vue

// 引入编辑器组件
import Editor from '@tinymce/tinymce-vue'

// 在模板中使用
<editor
  v-model="courseForm.detail"
  :init="{
    height: 500,
    menubar: true,
    plugins: ['advlist autolink lists link image charmap print preview anchor', 'searchreplace visualblocks code fullscreen', 'insertdatetime media table paste code help wordcount'],
    toolbar: 'undo redo | formatselect | bold italic backcolor | alignleft aligncenter alignright alignjustify | bullist numlist outdent indent | removeformat | help'
  }"
/>
```

### 2. 文件上传实现
```typescript
// 完善handleImageChange方法
const handleImageChange = async (file: UploadFile) => {
  try {
    const formData = new FormData();
    formData.append('file', file.raw as Blob);
    
    // 调用上传API
    const response = await courseAPI.uploadImage(formData);
    
    // 更新图片URL
    courseForm.image = response.data.url;
    fileList.value = [{
      ...file,
      url: response.data.url
    }];
  } catch (error) {
    ElMessage.error('图片上传失败');
    console.error('Failed to upload image:', error);
  }
}
```

### 3. 表单提交实现
```typescript
// 完善submitCourseForm方法
const submitCourseForm = async () => {
  courseFormRef.value?.validate(async (valid) => {
    if (valid) {
      try {
        // 显示加载状态
        loading.value = true;
        
        // 调用创建课程API
        await courseAPI.createCourse(courseForm);
        
        ElMessage.success('课程创建成功');
        router.push('/teacher/courses');
      } catch (error) {
        ElMessage.error('课程创建失败，请重试');
        console.error('Failed to create course:', error);
      } finally {
        // 隐藏加载状态
        loading.value = false;
      }
    }
  })
}
```

### 4. 添加加载状态
```typescript
// 在script中添加loading状态
const loading = ref(false);

// 在模板中添加加载遮罩
<div v-if="loading" class="loading-mask">
  <el-loading :fullscreen="false" text="提交中..." />
</div>

// 添加样式
.loading-mask {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background-color: rgba(0, 0, 0, 0.1);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 9999;
}
```

## 开发进度
- [x] 页面基本结构完成
- [x] 表单验证实现
- [x] 大纲编辑功能实现
- [ ] 富文本编辑器集成
- [ ] 文件上传功能
- [ ] API集成
- [ ] 加载状态和反馈优化

## 后续优化方向
1. 添加课程创建成功后的预览功能
2. 实现表单数据本地缓存，防止意外刷新丢失
3. 添加视频上传功能
4. 优化大纲编辑的用户体验
5. 添加课程标签和SEO相关设置