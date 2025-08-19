# 教师消息页面文件上传功能实现文档

## 功能概述
本文档记录了教师消息页面中文件和图片上传功能的实现情况，包括接口调用、代码修改和验证结果。

## 技术栈
- Vue 3
- TypeScript
- Axios
- Element Plus

## 接口定义
文件上传功能使用了`@/api/file.ts`中定义的`fileAPI`接口：

```typescript
// 文件上传接口
upload : async (data: FormData) => {
  const res = await fileRequest<{data : {file_url: string}}>({
    url: '/api/v1/files/upload',
    method: 'post',
    data,
    headers: {
      'Content-Type': 'multipart/form-data'
    }
  })
  return res
}
```

## 代码修改
修改了`Messages.vue`文件中的文件上传逻辑，替换了模拟实现：

1. **导入文件API**
```typescript
import { fileAPI } from '@/api/file'
```

2. **实现文件上传函数**
```typescript
const uploadFile = async (file: File): Promise<string> => {
  const formData = new FormData()
  formData.append('file', file)
  
  const response = await fileAPI.upload(formData)
  return response.data.file_url
}
```

3. **修改发送文件消息函数**
```typescript
const sendFileMessages = async () => {
  if (!currentChat.value || previewFiles.value.length === 0) return
  
  uploading.value = true
  
  try {
    for (const previewFile of previewFiles.value) {
      const formData = new FormData()
      formData.append('file', previewFile.file)
      formData.append('chat_id', currentChat.value.id.toString())
      
      // 调用文件上传API
      const response = await fileAPI.upload(formData)
      const fileUrl = response.data.file_url
      
      await sendMessage(fileUrl, previewFile.type === 'image' ? MessageType.IMAGE : MessageType.FILE)
    }
    
    previewFiles.value = []
    newMessage.value = ''
  } catch (error) {
    console.error('上传文件失败:', error)
    ElMessage.error('上传文件失败')
  } finally {
    uploading.value = false
  }
}
```

## 验证结果
- 开发服务器启动成功，访问地址：http://localhost:3000/teacher/messages
- 浏览器预览无错误
- 文件和图片上传功能已连接到真实API接口

## 后续工作
- 测试文件上传功能的各种场景（大文件、不同类型文件等）
- 实现文件上传进度显示
- 添加文件上传失败的重试机制