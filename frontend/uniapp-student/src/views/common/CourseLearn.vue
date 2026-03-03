<template>
  <div class="course-learn">
    <!-- 加载状态 -->
    <div v-if="isLoading" class="loading-state">
      <div class="loading-spinner"></div>
      <p>加载课程中...</p>
    </div>

    <!-- 错误状态 -->
    <div v-else-if="error" class="error-state">
      <div class="error-icon">⚠️</div>
      <h3>{{ error }}</h3>
      <button class="btn btn-primary" @click="$router.back()">返回</button>
    </div>

    <!-- 课程内容 -->
    <template v-else>
      <div class="learn-header">
        <div class="course-info">
          <h1 class="course-title">{{ course.title || '课程标题' }}</h1>
          <div class="course-progress">
            <div class="progress-bar">
              <div class="progress-fill" :style="{ width: course.progress + '%' }"></div>
            </div>
            <span class="progress-text">{{ course.progress }}% 已完成</span>
          </div>
        </div>
      </div>
      <div class="learn-content">
        <div class="sidebar">
          <div class="chapter-list">
            <div v-for="chapter in course.chapters" :key="chapter.id" class="chapter">
              <div class="chapter-title" @click="toggleChapter(chapter.id)">
                {{ chapter.title }}
                <span class="toggle-icon">{{ expandedChapters.includes(chapter.id) ? '▼' : '▶' }}</span>
              </div>
              <div v-if="expandedChapters.includes(chapter.id)" class="lesson-list">
                <div 
                  v-for="lesson in chapter.lessons" 
                  :key="lesson.id" 
                  class="lesson" 
                  :class="{ active: currentLessonId === lesson.id, completed: lesson.completed || completedLessons.includes(lesson.id) }"
                  @click="selectLesson(lesson.id)"
                >
                  <span class="lesson-icon">{{ lesson.completed || completedLessons.includes(lesson.id) ? '✓' : '' }}</span>
                  <span class="lesson-name">{{ lesson.title }}</span>
                  <span class="lesson-duration">{{ lesson.duration }}分钟</span>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div class="main-content">
          <div v-if="currentLesson" class="lesson-content">
            <h2 class="lesson-title">{{ currentLesson.title }}</h2>
            
            <!-- 视频课程 -->
            <div v-if="currentLesson.type === 'video'" class="lesson-video">
              <div v-if="currentLesson.video_url" class="video-player">
                <video controls :src="currentLesson.video_url" class="video-element" @ended="handleVideoEnd"></video>
              </div>
              <div v-else class="video-placeholder">
                <div class="video-icon">▶</div>
                <p>视频播放器</p>
              </div>
            </div>
            
            <!-- 文档课程 -->
            <div v-else-if="currentLesson.type === 'document'" class="lesson-document">
              <div class="document-content" v-html="currentLesson.content" @scroll="handleDocumentScroll"></div>
            </div>
            
            <!-- 测验课程 -->
            <div v-else-if="currentLesson.type === 'quiz'" class="lesson-quiz">
              <h3>测验</h3>
              <div class="quiz-content">
                <!-- 测验内容将在后续实现 -->
                <p>测验功能开发中...</p>
              </div>
            </div>
            
            <!-- Markdown课程 -->
            <div v-else-if="currentLesson && currentLesson.type === 'markdown'" class="lesson-markdown">
              <div class="markdown-content" v-html="parsedMarkdown" @scroll="handleDocumentScroll"></div>
            </div>
            
            <!-- 学习笔记 -->
            <div class="lesson-notes">
              <div class="notes-header">
                <h3>学习笔记</h3>
                <button class="btn btn-sm btn-primary" @click="saveNotes" :disabled="isSavingNotes">
                  {{ isSavingNotes ? '保存中...' : '保存笔记' }}
                </button>
                <span v-if="notesSaved" class="notes-saved">保存成功！</span>
              </div>
              <textarea 
                v-model="notes" 
                placeholder="在此输入学习笔记..."
                class="notes-textarea"
              ></textarea>
            </div>
            
            <div class="lesson-actions">
              <button v-if="prevLesson" class="btn btn-default" @click="goToPrevLesson">上一课</button>
              <button v-if="nextLesson" class="btn btn-primary" @click="goToNextLesson">下一课</button>
              <button class="btn btn-secondary" @click="markLessonComplete" :disabled="currentLesson?.completed || completedLessons.includes(currentLessonId)">
                {{ currentLesson?.completed || completedLessons.includes(currentLessonId) ? '已完成' : '标记完成' }}
              </button>
            </div>
          </div>
          <div v-else class="empty-lesson">
            <p>请选择一个课时开始学习</p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { enrollmentApi } from '../../api/enrollment'
import { marked } from 'marked'
import mermaid from 'mermaid'

// 配置marked，添加mermaid支持
marked.setOptions({
  breaks: true,
  gfm: true,
  headerIds: true,
  mangle: false,
  sanitize: false,
  smartLists: true,
  smartypants: false,
  highlight: (code, lang) => {
    if (lang === 'mermaid') {
      console.log('Mermaid code found:', code)
      return `<pre class="mermaid">${code}</pre>`
    }
    return code
  }
})

// 初始化mermaid
let mermaidInitialized = false
const initMermaid = () => {
  if (!mermaidInitialized) {
    console.log('Initializing mermaid...')
    mermaid.initialize({
      startOnLoad: false,
      theme: 'default',
      securityLevel: 'loose',
      flowchart: {
        useMaxWidth: true,
        htmlLabels: true,
        curve: 'basis'
      },
      sequence: {
        useMaxWidth: true
      },
      gantt: {
        useMaxWidth: true
      }
    })
    mermaidInitialized = true
    console.log('Mermaid initialized')
  }
}

// 渲染mermaid图表
const renderMermaid = async () => {
  console.log('Rendering mermaid...')
  await nextTick()
  
  // 确保mermaid已初始化
  initMermaid()
  
  // 查找所有mermaid元素
  const mermaidElements = document.querySelectorAll('.mermaid:not([data-processed])')
  console.log('Found mermaid elements:', mermaidElements.length)
  
  if (mermaidElements.length === 0) return
  
  // 渲染所有mermaid图表
  const renderPromises = Array.from(mermaidElements).map(async (element) => {
    try {
      // 确保元素有唯一ID
      if (!element.id) {
        element.id = `mermaid-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`
      }
      
      const id = element.id
      const mermaidCode = element.textContent.trim()
      
      if (!mermaidCode) {
        element.setAttribute('data-processed', 'true')
        return
      }
      
      console.log('Rendering mermaid code:', mermaidCode)
      
      // 使用mermaid.render方法渲染图表
      const renderId = id + '-svg'
      const result = await mermaid.render(renderId, mermaidCode)
      
      // 替换元素内容为SVG
      if (result && result.svg) {
        element.innerHTML = result.svg
        console.log('Mermaid rendered successfully')
        
        // 确保SVG宽度为100%
        await nextTick()
        const svgElement = element.querySelector('svg')
        if (svgElement) {
          svgElement.style.width = '100%'
          svgElement.style.maxWidth = '100%'
          svgElement.style.height = 'auto'
          // 保持宽高比
          if (svgElement.getAttribute('viewBox')) {
            svgElement.removeAttribute('width')
            svgElement.removeAttribute('height')
          }
        }
      } else {
        throw new Error('Mermaid 渲染返回格式不正确')
      }
      
      // 标记为已处理
      element.setAttribute('data-processed', 'true')
    } catch (error) {
      console.error('Mermaid 渲染失败:', error)
      console.error('Mermaid 代码:', element.textContent)
      const errorMsg = error.message || error.toString() || '未知错误'
      element.innerHTML = `<div class="mermaid-error">Mermaid 图表渲染失败: ${errorMsg}<br/>请检查 Mermaid 语法是否正确</div>`
      element.setAttribute('data-processed', 'true')
    }
  })
  
  await Promise.all(renderPromises)
  console.log('Mermaid render completed')
}

// 路由实例
const route = useRoute()
// 展开的章节ID列表
const expandedChapters = ref<number[]>([])
// 当前课时ID
const currentLessonId = ref<number | null>(null)
// 已完成的课时ID列表
const completedLessons = ref<number[]>([])
// 课程数据
const course = ref({
  id: 0,
  title: '',
  progress: 0,
  chapters: [] as Array<{
    id: number,
    title: string,
    order: number,
    lessons: Array<{
      id: number,
      title: string,
      type: 'video' | 'document' | 'quiz' | 'markdown',
      duration: number,
      video_url?: string,
      content?: string,
      questions?: Array<{
        question: string,
        options: string[],
        correct: number
      }>,
      completed: boolean,
      order: number
    }>
  }>
})
// 加载状态
const isLoading = ref(true)
// 错误信息
const error = ref('')

// 学习笔记相关
const notes = ref('')
const isSavingNotes = ref(false)
const notesSaved = ref(false)

const currentLesson = computed(() => {
  if (!currentLessonId.value) return null
  for (const chapter of course.value.chapters) {
    const lesson = chapter.lessons.find(l => l.id === currentLessonId.value)
    if (lesson) return lesson
  }
  return null
})

// 计算属性：解析markdown内容
const parsedMarkdown = computed(() => {
  if (!currentLesson.value || !currentLesson.value.content) {
    return '';
  }
  
  // 使用marked解析markdown
  let html = marked(currentLesson.value.content);
  
  // 处理mermaid代码块
  const mermaidRegex = /<pre><code class="language-mermaid">([\s\S]*?)<\/code><\/pre>/gi;
  html = html.replace(mermaidRegex, (match, mermaidCode) => {
    // HTML转义处理
    const escapedCode = mermaidCode
      .replace(/&lt;/g, '<')
      .replace(/&gt;/g, '>')
      .replace(/&amp;/g, '&')
      .replace(/&quot;/g, '"')
      .replace(/&#39;/g, "'")
      .trim();
    
    return `<div class="mermaid-container"><div class="mermaid">${escapedCode}</div></div>`;
  });
  
  // 在下一个tick渲染mermaid
  setTimeout(() => {
    renderMermaid();
  }, 100);
  
  return html;
});

// 暂时移除watch函数，避免语法错误

const prevLesson = computed(() => {
  if (!currentLessonId.value) return null
  const allLessons = course.value.chapters.flatMap(chapter => chapter.lessons)
  const currentIndex = allLessons.findIndex(l => l.id === currentLessonId.value)
  return currentIndex > 0 ? allLessons[currentIndex - 1] : null
})

const nextLesson = computed(() => {
  if (!currentLessonId.value) return null
  const allLessons = course.value.chapters.flatMap(chapter => chapter.lessons)
  const currentIndex = allLessons.findIndex(l => l.id === currentLessonId.value)
  return currentIndex < allLessons.length - 1 ? allLessons[currentIndex + 1] : null
})

const toggleChapter = (chapterId: number) => {
  const index = expandedChapters.value.indexOf(chapterId)
  if (index === -1) {
    expandedChapters.value.push(chapterId)
  } else {
    expandedChapters.value.splice(index, 1)
  }
}

const selectLesson = async (lessonId: number) => {
  currentLessonId.value = lessonId
  // 记录学习进度
  await updateProgress()
  // 获取该课时的学习笔记
  await fetchNotes()
  // 渲染mermaid图表（如果是markdown课时）
  const lesson = currentLesson.value
  if (lesson && lesson.type === 'markdown') {
    await renderMermaid()
  }
}

const goToPrevLesson = async () => {
  if (prevLesson.value) {
    currentLessonId.value = prevLesson.value.id
    await updateProgress()
    // 获取该课时的学习笔记
    await fetchNotes()
    // 渲染mermaid图表（如果是markdown课时）
    const lesson = currentLesson.value
    if (lesson && lesson.type === 'markdown') {
      await renderMermaid()
    }
  }
}

const goToNextLesson = async () => {
  if (nextLesson.value) {
    currentLessonId.value = nextLesson.value.id
    await updateProgress()
    // 获取该课时的学习笔记
    await fetchNotes()
    // 渲染mermaid图表（如果是markdown课时）
    const lesson = currentLesson.value
    if (lesson && lesson.type === 'markdown') {
      await renderMermaid()
    }
  }
}

const markLessonComplete = async () => {
  if (!currentLessonId.value) return
  
  try {
    await enrollmentApi.markLessonCompleted(Number(route.params.id), currentLessonId.value)
    // 更新本地状态
    const lesson = currentLesson.value
    if (lesson) {
      lesson.completed = true
      if (!completedLessons.value.includes(currentLessonId.value)) {
        completedLessons.value.push(currentLessonId.value)
      }
    }
    // 更新课程进度
    await fetchLearningProgress(Number(route.params.id))
  } catch (err) {
    console.error('标记课程完成失败:', err)
  }
}

// 记录学习时长
const recordStudyTime = async (duration: number) => {
  if (!currentLessonId.value) return
  
  try {
    await enrollmentApi.recordStudyTime(Number(route.params.id), currentLessonId.value, duration)
  } catch (err) {
    console.error('记录学习时长失败:', err)
  }
}

// 获取学习笔记
const fetchNotes = async () => {
  if (!currentLessonId.value) return
  
  try {
    const response = await enrollmentApi.getLearningNotes(Number(route.params.id), currentLessonId.value)
    if (response && response.data) {
      notes.value = response.data.notes || ''
    }
  } catch (err) {
    console.error('获取学习笔记失败:', err)
  }
}

// 保存学习笔记
const saveNotes = async () => {
  if (!currentLessonId.value) return
  
  try {
    isSavingNotes.value = true
    await enrollmentApi.saveLearningNotes(Number(route.params.id), currentLessonId.value, notes.value)
    notesSaved.value = true
    // 3秒后隐藏保存成功提示
    setTimeout(() => {
      notesSaved.value = false
    }, 3000)
  } catch (err) {
    console.error('保存学习笔记失败:', err)
  } finally {
    isSavingNotes.value = false
  }
}

// 处理视频播放结束事件
const handleVideoEnd = async () => {
  if (!currentLessonId.value) return
  
  // 检查该课时是否已经完成
  if (currentLesson.value?.completed || completedLessons.value.includes(currentLessonId.value)) {
    return
  }
  
  // 标记课时完成
  await markLessonComplete()
}

// 处理文档滚动到底部事件
const handleDocumentScroll = async (event: Event) => {
  if (!currentLessonId.value) return
  
  const target = event.target as HTMLElement
  const { scrollTop, scrollHeight, clientHeight } = target
  
  // 当滚动到距底部100px以内时标记完成
  if (scrollHeight - scrollTop - clientHeight < 100) {
    // 检查该课时是否已经完成
    if (currentLesson.value?.completed || completedLessons.value.includes(currentLessonId.value)) {
      return
    }
    
    // 标记课时完成
    await markLessonComplete()
    // 移除滚动事件监听器，避免重复触发
    target.removeEventListener('scroll', handleDocumentScroll)
  }
}

const updateProgress = async () => {
  if (!currentLessonId.value) return
  
  try {
    await enrollmentApi.updateProgress(Number(route.params.id), {
      progress: course.value.progress,
      current_lesson_id: currentLessonId.value,
      last_study_time: new Date().toISOString()
    })
  } catch (err) {
    console.error('更新学习进度失败:', err)
  }
}

const fetchCourseChapters = async (courseId: number) => {
  try {
    const response = await enrollmentApi.getCourseChapters(courseId)
    console.log('获取课程章节响应:', response)
    
    // 处理不同的响应格式
    const data = response.data || response
    const chaptersData = Array.isArray(data) ? data : (data.chapters || [])
    
    // 转换章节数据结构
    course.value.chapters = chaptersData.map((chapter: any) => ({
      id: chapter.id,
      title: chapter.title,
      order: chapter.sort_order || chapter.order,
      lessons: chapter.lessons.map((lesson: any) => ({
        id: lesson.id,
        title: lesson.title,
        type: lesson.type as 'video' | 'document' | 'quiz' | 'markdown',
        duration: lesson.duration,
        video_url: lesson.video_url ? lesson.video_url.replace(/`/g, '').trim() : undefined,
        content: lesson.content,
        completed: false,
        order: lesson.sort_order || lesson.order
      }))
    }))
    
    // 按排序字段排序章节
    course.value.chapters.sort((a, b) => a.order - b.order)
    
    // 按排序字段排序每个章节的课时
    course.value.chapters.forEach(chapter => {
      chapter.lessons.sort((a: any, b: any) => a.order - b.order)
    })
    
    // 默认展开所有章节
    expandedChapters.value = course.value.chapters.map(chapter => chapter.id)
    
    // 设置第一个课时为当前课时
    if (course.value.chapters && course.value.chapters.length > 0) {
      const firstChapter = course.value.chapters[0]
      if (firstChapter && firstChapter.lessons && firstChapter.lessons.length > 0) {
        currentLessonId.value = firstChapter.lessons[0].id
      }
    }
    
    console.log('转换后的课程章节:', course.value.chapters)
  } catch (err) {
    console.error('获取课程章节失败:', err)
    error.value = '获取课程章节失败'
  }
}

const fetchLearningProgress = async (courseId: number) => {
  try {
    const response = await enrollmentApi.getLearningProgress(courseId)
    console.log('获取学习进度响应:', response)
    
    // 检查response是否有data属性，或者直接使用response本身
    if (response) {
      // 处理不同的响应格式
      const data = response.data || response
      course.value.progress = data.progress || 0
      completedLessons.value = data.completed_lessons || []
      if (data.current_lesson_id) {
        currentLessonId.value = data.current_lesson_id
      }
      // 同时设置课程标题
      if (data.title) {
        course.value.title = data.title
      }
    }
  } catch (err) {
    console.error('获取学习进度失败:', err)
    // 学习进度获取失败不影响页面渲染
  }
}

onMounted(async () => {
  const courseId = Number(route.params.id)
  if (isNaN(courseId)) {
    error.value = '无效的课程ID'
    isLoading.value = false
    return
  }
  
  try {
    isLoading.value = true
    // 并行获取课程章节和学习进度
    await Promise.all([
      fetchCourseChapters(courseId),
      fetchLearningProgress(courseId)
    ])
    
    // 获取当前课时的学习笔记
    if (currentLessonId.value) {
      await fetchNotes()
      // 渲染mermaid图表（如果是markdown课时）
      const lesson = currentLesson.value
      if (lesson && lesson.type === 'markdown') {
        await renderMermaid()
      }
    }
    

  } catch (err) {
    console.error('加载课程失败:', err)
    error.value = '加载课程失败'
  } finally {
    isLoading.value = false
  }
})

// 监听课程ID变化
watch(() => route.params.id, async (newId) => {
  const courseId = Number(newId)
  if (!isNaN(courseId)) {
    isLoading.value = true
    error.value = ''
    await Promise.all([
      fetchCourseChapters(courseId),
      fetchLearningProgress(courseId)
    ])
    // 获取当前课时的学习笔记
    if (currentLessonId.value) {
      await fetchNotes()
      // 渲染mermaid图表（如果是markdown课时）
      const lesson = currentLesson.value
      if (lesson && lesson.type === 'markdown') {
        await renderMermaid()
      }
    }
    isLoading.value = false
  }
})
</script>

<style scoped>
.course-learn {
  background-color: #f5f5f5;
  min-height: 100vh;
}

.learn-header {
  background-color: #fff;
  padding: 20px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.course-title {
  font-size: 20px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 16px;
}

.course-progress {
  display: flex;
  align-items: center;
  gap: 12px;
}

.progress-bar {
  flex: 1;
  height: 8px;
  background-color: #ebeef5;
  border-radius: 4px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background-color: #67c23a;
  transition: width 0.3s ease;
}

.progress-text {
  font-size: 14px;
  color: #606266;
  min-width: 100px;
}

.learn-content {
  display: flex;
  gap: 20px;
  padding: 0 20px 20px;
}

.sidebar {
  width: 300px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  padding: 16px;
  max-height: 80vh;
  overflow-y: auto;
}

.chapter-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.chapter {
  border: 1px solid #ebeef5;
  border-radius: 4px;
  overflow: hidden;
}

.chapter-title {
  padding: 12px 16px;
  background-color: #f5f7fa;
  font-size: 14px;
  font-weight: 500;
  color: #303133;
  cursor: pointer;
  display: flex;
  justify-content: space-between;
  align-items: center;
  transition: background-color 0.3s ease;
}

.chapter-title:hover {
  background-color: #ecf5ff;
}

.toggle-icon {
  font-size: 12px;
  color: #909399;
}

.lesson-list {
  padding: 8px 0;
}

.lesson {
  padding: 10px 16px;
  font-size: 14px;
  color: #606266;
  cursor: pointer;
  transition: all 0.3s ease;
  display: flex;
  align-items: center;
  gap: 8px;
}

.lesson:hover {
  background-color: #f5f7fa;
}

.lesson.active {
  background-color: #ecf5ff;
  color: #409eff;
}

.lesson.completed {
  color: #67c23a;
}

.lesson-icon {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background-color: #67c23a;
  color: #fff;
  display: flex;
  justify-content: center;
  align-items: center;
  font-size: 12px;
  flex-shrink: 0;
}

.lesson-name {
  flex: 1;
}

.lesson-duration {
  font-size: 12px;
  color: #909399;
  flex-shrink: 0;
}

.main-content {
  flex: 1;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  padding: 20px;
}

.lesson-title {
  font-size: 18px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 20px;
}

.lesson-video {
  margin-bottom: 24px;
  border-radius: 8px;
  overflow: hidden;
  background-color: #f5f5f5;
}

.video-placeholder {
  height: 400px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  background-color: #f5f5f5;
}

.video-icon {
  font-size: 48px;
  color: #909399;
  margin-bottom: 16px;
}

.video-placeholder p {
  font-size: 16px;
  color: #909399;
}

.lesson-description {
  margin-bottom: 24px;
}

.lesson-description h3 {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin-bottom: 12px;
}

.lesson-description p {
  font-size: 14px;
  color: #606266;
  line-height: 1.5;
}

.lesson-actions {
  display: flex;
  gap: 12px;
  justify-content: flex-end;
}

.btn {
  padding: 10px 20px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s ease;
}

.btn-primary {
  background-color: #409eff;
  color: #fff;
}

.btn-primary:hover {
  background-color: #66b1ff;
}

.btn-default {
  background-color: #f5f7fa;
  color: #606266;
  border: 1px solid #dcdfe6;
}

.btn-default:hover {
  background-color: #e4e7ed;
}

.btn-secondary {
  background-color: #67c23a;
  color: #fff;
}

.btn-secondary:hover:not(:disabled) {
  background-color: #85ce61;
}

.btn-secondary:disabled {
  background-color: #c0c4cc;
  cursor: not-allowed;
}

/* 加载状态 */
.loading-state {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  min-height: 80vh;
  gap: 16px;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #409eff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* 错误状态 */
.error-state {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  min-height: 80vh;
  gap: 16px;
  padding: 0 20px;
  text-align: center;
}

.error-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.error-state h3 {
  font-size: 18px;
  color: #f56c6c;
  margin-bottom: 24px;
}

/* 空课时状态 */
.empty-lesson {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 400px;
  color: #909399;
  font-size: 16px;
}

/* 视频播放器 */
.video-player {
  width: 100%;
  border-radius: 8px;
  overflow: hidden;
}

.video-element {
  width: 100%;
  height: auto;
  min-height: 400px;
}

/* 文档内容 */
.lesson-document {
  margin-bottom: 24px;
}

.document-content {
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 8px;
  line-height: 1.6;
  font-size: 14px;
  color: #303133;
}

.document-content h1, .document-content h2, .document-content h3 {
  margin-top: 20px;
  margin-bottom: 10px;
  color: #303133;
}

.document-content p {
  margin-bottom: 12px;
}

.document-content ul, .document-content ol {
  margin-bottom: 12px;
  padding-left: 24px;
}

/* 测验内容 */
.lesson-quiz {
  margin-bottom: 24px;
}

.quiz-content {
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 8px;
}

/* Markdown内容 */
.lesson-markdown {
  margin-bottom: 24px;
}

.markdown-content {
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 8px;
  line-height: 1.6;
  font-size: 14px;
  color: #303133;
  min-height: 400px;
  overflow-y: auto;
}

/* Markdown 颜色类 */
.markdown-content .text-red {
  color: #f56c6c;
}

.markdown-content .text-orange {
  color: #e6a23c;
}

.markdown-content .text-yellow {
  color: #fadb14;
}

.markdown-content .text-green {
  color: #67c23a;
}

.markdown-content .text-cyan {
  color: #409eff;
}

.markdown-content .text-blue {
  color: #1890ff;
}

.markdown-content .text-purple {
  color: #909399;
}

.markdown-content .bg-red {
  background-color: #fef0f0;
  color: #f56c6c;
  padding: 2px 4px;
  border-radius: 3px;
}

.markdown-content .bg-orange {
  background-color: #fdf6ec;
  color: #e6a23c;
  padding: 2px 4px;
  border-radius: 3px;
}

.markdown-content .bg-yellow {
  background-color: #fdfaec;
  color: #fadb14;
  padding: 2px 4px;
  border-radius: 3px;
}

.markdown-content .bg-green {
  background-color: #f0f9eb;
  color: #67c23a;
  padding: 2px 4px;
  border-radius: 3px;
}

.markdown-content .bg-cyan {
  background-color: #ecf5ff;
  color: #409eff;
  padding: 2px 4px;
  border-radius: 3px;
}

.markdown-content .bg-blue {
  background-color: #e6f7ff;
  color: #1890ff;
  padding: 2px 4px;
  border-radius: 3px;
}

.markdown-content .bg-purple {
  background-color: #f5f7fa;
  color: #909399;
  padding: 2px 4px;
  border-radius: 3px;
}

/* Mermaid 样式 */
.mermaid-container {
  margin: 1.5em 0;
  padding: 1.5em;
  background: #ffffff;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  overflow-x: auto;
  width: 100%;
  box-sizing: border-box;
}

.mermaid {
  display: block;
  width: 100%;
  max-width: 100%;
}

.mermaid svg {
  width: 100% !important;
  max-width: 100% !important;
  height: auto;
  display: block;
}

.mermaid-error {
  padding: 1em;
  background: #ffebee;
  color: #d32f2f;
  border-radius: 4px;
  border-left: 4px solid #d32f2f;
  font-size: 0.9em;
}

.markdown-content h1, .markdown-content h2, .markdown-content h3, .markdown-content h4, .markdown-content h5, .markdown-content h6 {
  margin-top: 20px;
  margin-bottom: 10px;
  color: #303133;
  font-weight: 600;
}

.markdown-content h1 {
  font-size: 24px;
  border-bottom: 1px solid #eaecef;
  padding-bottom: 0.3em;
}

.markdown-content h2 {
  font-size: 20px;
  border-bottom: 1px solid #eaecef;
  padding-bottom: 0.3em;
}

.markdown-content h3 {
  font-size: 18px;
}

.markdown-content h4 {
  font-size: 16px;
}

.markdown-content h5 {
  font-size: 14px;
}

.markdown-content h6 {
  font-size: 12px;
  color: #6a737d;
}

.markdown-content p {
  margin-bottom: 12px;
}

.markdown-content ul, .markdown-content ol {
  margin-bottom: 12px;
  padding-left: 24px;
}

.markdown-content ul li, .markdown-content ol li {
  margin-bottom: 6px;
}

.markdown-content code {
  padding: 0.2em 0.4em;
  margin: 0;
  font-size: 85%;
  background-color: rgba(27,31,35,0.05);
  border-radius: 3px;
  font-family: SFMono-Regular,Menlo,Monaco,Consolas,"Liberation Mono","Courier New",monospace;
}

.markdown-content pre {
  padding: 16px;
  overflow: auto;
  font-size: 85%;
  line-height: 1.45;
  background-color: #f6f8fa;
  border-radius: 6px;
  margin-bottom: 12px;
}

.markdown-content pre code {
  display: block;
  padding: 0;
  margin: 0;
  background: transparent;
  border: 0;
}

.markdown-content blockquote {
  padding: 0 1em;
  color: #6a737d;
  border-left: 0.25em solid #dfe2e5;
  margin-bottom: 12px;
}

.markdown-content a {
  color: #0366d6;
  text-decoration: none;
}

.markdown-content a:hover {
  text-decoration: underline;
}

.markdown-content img {
  max-width: 100%;
  border-radius: 4px;
  margin: 10px 0;
}

/* 学习笔记 */
.lesson-notes {
  margin-bottom: 24px;
  border: 1px solid #ebeef5;
  border-radius: 8px;
  overflow: hidden;
}

.notes-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  background-color: #f5f7fa;
  border-bottom: 1px solid #ebeef5;
}

.notes-header h3 {
  font-size: 16px;
  font-weight: 500;
  color: #303133;
  margin: 0;
}

.btn-sm {
  padding: 6px 12px;
  font-size: 12px;
}

.notes-saved {
  font-size: 12px;
  color: #67c23a;
  margin-left: 10px;
}

.notes-textarea {
  width: 100%;
  min-height: 120px;
  padding: 16px;
  border: none;
  resize: vertical;
  font-size: 14px;
  line-height: 1.5;
  font-family: inherit;
}

.notes-textarea:focus {
  outline: none;
  box-shadow: inset 0 0 0 2px rgba(64, 158, 255, 0.2);
}

@media (max-width: 768px) {
  .learn-header {
    padding: 12px;
  }
  
  .learn-content {
    flex-direction: column;
    padding: 0 12px 12px;
  }
  
  .sidebar {
    width: 100%;
    max-height: 300px;
  }
  
  .main-content {
    padding: 16px;
  }
  
  .video-placeholder {
    height: 200px;
  }
  
  .video-element {
    min-height: 200px;
  }
  
  .lesson-actions {
    flex-direction: column;
  }
  
  .btn {
    width: 100%;
  }
  
  .notes-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  
  .notes-header h3 {
    margin-bottom: 8px;
  }
  
  .notes-saved {
    margin-left: 0;
  }
  
  .notes-textarea {
    min-height: 100px;
  }
  
  .loading-state,
  .error-state,
  .empty-lesson {
    padding: 40px 12px;
  }
}
</style>
