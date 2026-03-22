<template>
  <div class="course-learn-page">
    <!-- 页面头部 -->
    <div class="learn-header">
      <div class="header-content">
        <div class="course-info">
          <el-button @click="goBack" type="text" class="back-btn">
            <el-icon><ArrowLeft /></el-icon>
            返回课程详情
          </el-button>
          <div class="course-main-info">
            <h1 class="course-title">{{ course?.title || '课程学习' }}</h1>
            <!-- 学习统计信息 - 头部位置（与课程名称同一行） -->
            <div v-if="statsPosition === 'header'" class="learning-stats inline-stats" :class="{ collapsed: statsCollapsed }">
              <div class="stats-header" @click="toggleStats">
                <h4>学习统计</h4>
                <el-button type="text" size="small" class="toggle-btn">
                  <el-icon><Expand v-if="statsCollapsed" /><Fold v-else /></el-icon>
                </el-button>
              </div>
              
              <div class="stats-container" v-show="!statsCollapsed">
                <div class="stat-item">
                  <div class="stat-icon">
                    <el-icon><Clock /></el-icon>
                  </div>
                  <div class="stat-content">
                    <div class="stat-value">{{ totalStudyTime }}</div>
                    <div class="stat-label">总学习时长</div>
                  </div>
                </div>
                
                <div class="stat-item">
                  <div class="stat-icon">
                    <el-icon><Check /></el-icon>
                  </div>
                  <div class="stat-content">
                    <div class="stat-value">{{ completedLessonsCount }}</div>
                    <div class="stat-label">已完成课时</div>
                  </div>
                </div>
                
                <div class="stat-item">
                  <div class="stat-icon">
                    <el-icon><Document /></el-icon>
                  </div>
                  <div class="stat-content">
                    <div class="stat-value">{{ totalLessonsCount }}</div>
                    <div class="stat-label">总课时数</div>
                  </div>
                </div>
                
                <div class="stat-item">
                  <div class="stat-icon">
                    <el-icon><Star /></el-icon>
                  </div>
                  <div class="stat-content">
                    <div class="stat-value">{{ averageScore }}</div>
                    <div class="stat-label">平均得分</div>
                  </div>
                </div>
                
                <div class="stat-item highlight">
                  <div class="stat-icon">
                    <el-icon><Trophy /></el-icon>
                  </div>
                  <div class="stat-content">
                    <div class="stat-value">{{ Math.round(learningProgress) }}%</div>
                    <div class="stat-label">学习进度</div>
                  </div>
                  <div class="progress-ring">
                    <el-progress 
                      type="circle" 
                      :percentage="learningProgress" 
                      :width="40"
                      :stroke-width="3"
                      :color="getProgressColor(learningProgress)"
                    />
                  </div>
                </div>
              </div>
            </div>
            <div class="course-meta">
              <span class="teacher-name">{{ course?.teacher_name || '讲师' }}</span>
              <span class="divider">|</span>
              <span class="progress-text">学习进度：{{ Math.round(learningProgress) }}%</span>
            </div>
          </div>
        </div>
        <div class="header-actions">
          <el-button @click="toggleNotes" :type="showNotes ? 'primary' : 'default'">
            <el-icon><EditPen /></el-icon>
            {{ showNotes ? '隐藏笔记' : '显示笔记' }}
          </el-button>
          <el-button @click="toggleSpeed">
            倍速：{{ playbackSpeed }}x
          </el-button>
          <el-dropdown @command="handleStatsPositionChange">
            <el-button>
              统计位置
              <el-icon class="el-icon--right"><ArrowDown /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="header">头部</el-dropdown-item>
                <el-dropdown-item command="sidebar">侧边栏</el-dropdown-item>
                <el-dropdown-item command="content">内容区</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>
    </div>

    <div class="learn-content">
      <!-- 侧边栏 - 章节目录 -->
      <div class="sidebar" :class="{ collapsed: sidebarCollapsed }">
        <div class="sidebar-header">
          <h3>课程目录</h3>
          <el-button @click="toggleSidebar" type="text" class="collapse-btn">
            <el-icon><Fold v-if="!sidebarCollapsed" /><Expand v-else /></el-icon>
          </el-button>
        </div>
        
        <!-- 学习统计信息 - 侧边栏位置 -->
        <div v-if="statsPosition === 'sidebar'" class="sidebar-stats" :class="{ collapsed: statsCollapsed }">
          <div class="stats-header" @click="toggleStats">
            <h4>学习统计</h4>
            <el-button type="text" size="small" class="toggle-btn">
              <el-icon><Expand v-if="statsCollapsed" /><Fold v-else /></el-icon>
            </el-button>
          </div>
          
          <div class="stats-container" v-show="!statsCollapsed">
            <div class="stat-item">
              <div class="stat-icon">
                <el-icon><Clock /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ totalStudyTime }}</div>
                <div class="stat-label">总学习时长</div>
              </div>
            </div>
            
            <div class="stat-item">
              <div class="stat-icon">
                <el-icon><Check /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ completedLessonsCount }}</div>
                <div class="stat-label">已完成课时</div>
              </div>
            </div>
            
            <div class="stat-item">
              <div class="stat-icon">
                <el-icon><Document /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ totalLessonsCount }}</div>
                <div class="stat-label">总课时数</div>
              </div>
            </div>
            
            <div class="stat-item">
              <div class="stat-icon">
                <el-icon><Star /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ averageScore }}</div>
                <div class="stat-label">平均得分</div>
              </div>
            </div>
            
            <div class="stat-item highlight">
              <div class="stat-icon">
                <el-icon><Trophy /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ Math.round(learningProgress) }}%</div>
                <div class="stat-label">学习进度</div>
              </div>
              <div class="progress-ring">
                <el-progress 
                  type="circle" 
                  :percentage="learningProgress" 
                  :width="35"
                  :stroke-width="3"
                  :color="getProgressColor(learningProgress)"
                />
              </div>
            </div>
          </div>
        </div>
        
        <div class="chapter-list" v-if="!sidebarCollapsed">
          <div 
            v-for="(chapter, chapterIndex) in course?.chapters || []" 
            :key="chapter.id"
            class="chapter-item"
          >
            <div class="chapter-header" @click="toggleChapter(chapterIndex)">
              <div class="chapter-info">
                <el-icon class="chapter-icon">
                  <CaretRight v-if="!chapter.expanded" />
                  <CaretBottom v-else />
                </el-icon>
                <span class="chapter-title">{{ chapter.title }}</span>
              </div>
              <div class="chapter-progress">
                {{ getChapterProgress(chapter) }}%
              </div>
            </div>
            
            <!-- 章节内容列表 -->
            <div v-if="chapter.expanded" class="lesson-list">
              <div 
                v-for="(lesson, lessonIndex) in chapter.lessons || []"
                :key="lesson.id"
                class="lesson-item"
                :class="{ 
                  active: currentLesson?.id === lesson.id,
                  completed: lesson.completed 
                }"
                @click="selectLesson(lesson, chapterIndex, lessonIndex)"
              >
                <div class="lesson-info">
                  <el-icon class="lesson-icon">
                    <VideoPlay v-if="lesson.type === 'video'" />
                    <Document v-else-if="lesson.type === 'document'" />
                    <Document v-else-if="lesson.type === 'markdown'" />
                    <QuestionFilled v-else-if="lesson.type === 'quiz'" />
                    <Reading v-else />
                  </el-icon>
                  <span class="lesson-title">{{ lesson.title }}</span>
                </div>
                <div class="lesson-meta">
                  <span class="lesson-duration">{{ formatDuration(lesson.duration) }}</span>
                  <el-icon v-if="lesson.completed" class="completed-icon">
                    <Check />
                  </el-icon>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 主要内容区域 -->
      <div class="main-content" :class="{ 'sidebar-collapsed': sidebarCollapsed }">
        <!-- 学习统计信息 - 内容区位置 -->
        <div v-if="statsPosition === 'content'" class="content-stats" :class="{ collapsed: statsCollapsed }">
          <div class="stats-header" @click="toggleStats">
            <h4>学习统计</h4>
            <el-button type="text" size="small" class="toggle-btn">
              <el-icon><Expand v-if="statsCollapsed" /><Fold v-else /></el-icon>
            </el-button>
          </div>
          
          <div class="stats-container" v-show="!statsCollapsed">
            <div class="stat-item">
              <div class="stat-icon">
                <el-icon><Clock /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ totalStudyTime }}</div>
                <div class="stat-label">总学习时长</div>
              </div>
            </div>
            
            <div class="stat-item">
              <div class="stat-icon">
                <el-icon><Check /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ completedLessonsCount }}</div>
                <div class="stat-label">已完成课时</div>
              </div>
            </div>
            
            <div class="stat-item">
              <div class="stat-icon">
                <el-icon><Document /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ totalLessonsCount }}</div>
                <div class="stat-label">总课时数</div>
              </div>
            </div>
            
            <div class="stat-item">
              <div class="stat-icon">
                <el-icon><Star /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ averageScore }}</div>
                <div class="stat-label">平均得分</div>
              </div>
            </div>
            
            <div class="stat-item highlight">
              <div class="stat-icon">
                <el-icon><Trophy /></el-icon>
              </div>
              <div class="stat-content">
                <div class="stat-value">{{ Math.round(learningProgress) }}%</div>
                <div class="stat-label">学习进度</div>
              </div>
              <div class="progress-ring">
                <el-progress 
                  type="circle" 
                  :percentage="learningProgress" 
                  :width="45"
                  :stroke-width="3"
                  :color="getProgressColor(learningProgress)"
                />
              </div>
            </div>
          </div>
        </div>
        
        <div class="content-area">
          <!-- 视频播放器 -->
          <div v-if="currentLesson?.type === 'video'" class="video-container">
            <div class="video-player" ref="videoPlayerRef">
              <video 
                ref="videoRef"
                :src="currentLesson.video_url"
                controls
                @timeupdate="onVideoTimeUpdate"
                @ended="onVideoEnded"
                @loadedmetadata="onVideoLoaded"
                :playbackRate="playbackSpeed"
              >
                您的浏览器不支持视频播放
              </video>
            </div>
            
            <!-- 视频控制栏 -->
            <div class="video-controls">
              <div class="progress-bar">
                <el-slider
                  v-model="videoProgress"
                  :max="videoDuration"
                  :show-tooltip="false"
                  @change="seekVideo"
                />
              </div>
              <div class="control-buttons">
                <el-button @click="togglePlay" type="text">
                  <el-icon><VideoPlay v-if="!isPlaying" /><VideoPause v-else /></el-icon>
                </el-button>
                <span class="time-display">
                  {{ formatTime(currentTime) }} / {{ formatTime(videoDuration) }}
                </span>
              </div>
            </div>
          </div>

          <!-- 文档内容 -->
          <div v-else-if="currentLesson?.type === 'document'" class="document-container">
            <div class="document-content" v-html="currentLesson.content"></div>
          </div>

          <!-- Markdown 内容 -->
          <div v-else-if="currentLesson?.type === 'markdown'" class="markdown-container">
            <div class="markdown-content" v-html="markdownContent"></div>
          </div>

          <!-- 测验内容 -->
          <div v-else-if="currentLesson?.type === 'quiz'" class="quiz-container">
            <div class="quiz-content">
              <h3>{{ currentLesson.title }}</h3>
              <div v-for="(question, index) in currentLesson.questions || []" :key="index" class="question-item">
                <p class="question-text">{{ index + 1 }}. {{ question.question }}</p>
                <el-radio-group v-model="quizAnswers[index]" class="answer-options">
                  <el-radio 
                    v-for="(option, optionIndex) in question.options" 
                    :key="optionIndex"
                    :label="optionIndex"
                  >
                    {{ option }}
                  </el-radio>
                </el-radio-group>
              </div>
              <div class="quiz-actions">
                <el-button type="primary" @click="submitQuiz">提交答案</el-button>
              </div>
            </div>
          </div>

          <!-- 课程完成提示 -->
          <div v-if="!currentLesson" class="no-content">
            <el-empty description="请从左侧选择要学习的内容" />
          </div>
        </div>

        <!-- 学习笔记面板 -->
        <div v-if="showNotes" class="notes-panel">
          <div class="notes-header">
            <h4>学习笔记</h4>
            <el-button @click="saveNotes" type="primary" size="small" :loading="savingNotes">
              保存笔记
            </el-button>
          </div>
          <div class="notes-content">
            <el-input
              v-model="notesContent"
              type="textarea"
              :rows="15"
              placeholder="在这里记录学习笔记..."
              resize="none"
            />
          </div>
          <div class="notes-timestamp" v-if="currentLesson?.type === 'video'">
            <el-button @click="addTimestamp" size="small" type="text">
              <el-icon><Clock /></el-icon>
              添加时间戳 ({{ formatTime(currentTime) }})
            </el-button>
          </div>
        </div>
      </div>
    </div>

    <!-- 底部导航 -->
    <div class="learn-footer">
      <div class="footer-content">
        <div class="navigation-group">
          <el-button @click="previousLesson" :disabled="!hasPreviousLesson" class="nav-btn prev-btn">
            <el-icon><ArrowLeft /></el-icon>
            上一节
          </el-button>
          
          <el-button @click="nextLesson" :disabled="!hasNextLesson" class="nav-btn next-btn">
            下一节
            <el-icon><ArrowRight /></el-icon>
          </el-button>
        </div>
        
        <div class="lesson-navigation">
          <span class="current-lesson">
            {{ currentChapterIndex + 1 }}-{{ currentLessonIndex + 1 }}
          </span>
          <span class="lesson-title">{{ currentLesson?.title }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  ArrowLeft,
  ArrowRight,
  EditPen,
  Fold,
  Expand,
  CaretRight,
  CaretBottom,
  VideoPlay,
  VideoPause,
  Document,
  QuestionFilled,
  Reading,
  Check,
  Clock,
  Star,
  Trophy
} from '@element-plus/icons-vue'
import { marked } from 'marked'
import { courseAPI } from '@/api/course'
import { enrollmentAPI } from '@/api/enrollment'

// 路由相关
const route = useRoute()
const router = useRouter()
const courseId = ref(Number(route.params.id))

// 页面状态
const loading = ref(true)
const showNotes = ref(false)
const sidebarCollapsed = ref(false)
const savingNotes = ref(false)
const notesContent = ref('')
const statsCollapsed = ref(false)
const statsPosition = ref('content') // 统计位置：header, sidebar, content

// 课程数据
const course = ref<any>(null)
const currentLesson = ref<any>(null)
const currentChapterIndex = ref(0)
const currentLessonIndex = ref(0)
const learningProgress = ref(0)

// 统计数据
const totalStudyTime = ref('0小时')
const completedLessonsCount = ref(0)
const totalLessonsCount = ref(0)
const averageScore = ref(0)

// 视频播放相关
const videoRef = ref<HTMLVideoElement | null>(null)
const videoPlayerRef = ref<HTMLElement | null>(null)
const isPlaying = ref(false)
const currentTime = ref(0)
const videoDuration = ref(0)
const videoProgress = ref(0)
const playbackSpeed = ref(1)

// 测验相关
const quizAnswers = ref<number[]>([])

// 计算属性
const hasPreviousLesson = computed(() => {
  if (currentChapterIndex.value === 0 && currentLessonIndex.value === 0) {
    return false
  }
  return true
})

// 计算属性：将 markdown 内容转换为 HTML
const markdownContent = computed(() => {
  if (!currentLesson.value?.content) return ''
  return marked(currentLesson.value.content)
})

const hasNextLesson = computed(() => {
  const chapters = course.value?.chapters || []
  const currentChapter = chapters[currentChapterIndex.value]
  
  if (!currentChapter) return false
  
  // 如果当前章节还有下一课
  if (currentLessonIndex.value < (currentChapter.lessons?.length || 0) - 1) {
    return true
  }
  
  // 如果还有下一章节
  if (currentChapterIndex.value < chapters.length - 1) {
    return true
  }
  
  return false
})

// 方法
const goBack = () => {
  router.push(`/courses/${courseId.value}`)
}

const toggleNotes = () => {
  showNotes.value = !showNotes.value
}

const toggleSidebar = () => {
  sidebarCollapsed.value = !sidebarCollapsed.value
}

const toggleSpeed = () => {
  const speeds = [1, 1.25, 1.5, 2]
  const currentIndex = speeds.indexOf(playbackSpeed.value)
  const nextIndex = (currentIndex + 1) % speeds.length
  playbackSpeed.value = speeds[nextIndex]
  
  if (videoRef.value) {
    videoRef.value.playbackRate = playbackSpeed.value
  }
}

const toggleChapter = (chapterIndex: number) => {
  if (course.value?.chapters) {
    course.value.chapters[chapterIndex].expanded = !course.value.chapters[chapterIndex].expanded
  }
}

const selectLesson = (lesson: any, chapterIndex: number, lessonIndex: number) => {
  // 清除所有课时的选中状态
  if (course.value?.chapters) {
    course.value.chapters.forEach((chapter: any) => {
      if (chapter.lessons) {
        chapter.lessons.forEach((lesson: any) => {
          lesson.active = false
        })
      }
    })
  }
  
  // 设置当前课时的选中状态
  if (course.value?.chapters?.[chapterIndex]?.lessons?.[lessonIndex]) {
    course.value.chapters[chapterIndex].lessons[lessonIndex].active = true
  }
  
  // 确保当前章节是展开状态
  if (course.value?.chapters?.[chapterIndex]) {
    course.value.chapters[chapterIndex].expanded = true
  }
  
  currentLesson.value = lesson
  currentChapterIndex.value = chapterIndex
  currentLessonIndex.value = lessonIndex
  
  // 重置测验答案
  if (lesson.type === 'quiz') {
    quizAnswers.value = new Array(lesson.questions?.length || 0).fill(null)
  }
  
  // 加载笔记
  loadNotes()
  
  // 更新学习进度
  updateLearningProgress()
  
  // 滚动到当前选中的课时
  nextTick(() => {
    scrollToCurrentLesson()
  })
}

const previousLesson = () => {
  if (!hasPreviousLesson.value) return
  
  const chapters = course.value?.chapters || []
  
  if (currentLessonIndex.value > 0) {
    // 当前章节的上一课
    currentLessonIndex.value--
  } else {
    // 上一章节的最后一课
    currentChapterIndex.value--
    const prevChapter = chapters[currentChapterIndex.value]
    currentLessonIndex.value = (prevChapter?.lessons?.length || 1) - 1
  }
  
  const newLesson = chapters[currentChapterIndex.value]?.lessons?.[currentLessonIndex.value]
  if (newLesson) {
    // 更新当前课程
    currentLesson.value = newLesson
    
    // 同步更新课程目录的选中状态
    updateCourseDirectorySelection()
    
    // 重置测验答案
    if (newLesson.type === 'quiz') {
      quizAnswers.value = new Array(newLesson.questions?.length || 0).fill(null)
    }
    
    // 加载笔记
    loadNotes()
    
    // 更新学习进度
    updateLearningProgress()
  }
}

const nextLesson = () => {
  if (!hasNextLesson.value) return
  
  const chapters = course.value?.chapters || []
  const currentChapter = chapters[currentChapterIndex.value]
  
  if (currentLessonIndex.value < (currentChapter?.lessons?.length || 0) - 1) {
    // 当前章节的下一课
    currentLessonIndex.value++
  } else {
    // 下一章节的第一课
    currentChapterIndex.value++
    currentLessonIndex.value = 0
  }
  
  const newLesson = chapters[currentChapterIndex.value]?.lessons?.[currentLessonIndex.value]
  if (newLesson) {
    // 更新当前课程
    currentLesson.value = newLesson
    
    // 同步更新课程目录的选中状态
    updateCourseDirectorySelection()
    
    // 重置测验答案
    if (newLesson.type === 'quiz') {
      quizAnswers.value = new Array(newLesson.questions?.length || 0).fill(null)
    }
    
    // 加载笔记
    loadNotes()
    
    // 更新学习进度
    updateLearningProgress()
  }
}

// 同步更新课程目录的选中状态
const updateCourseDirectorySelection = () => {
  if (!course.value?.chapters) return
  
  // 清除所有课时的选中状态
  course.value.chapters.forEach((chapter: any) => {
    if (chapter.lessons) {
      chapter.lessons.forEach((lesson: any) => {
        lesson.active = false
      })
    }
  })
  
  // 设置当前课时的选中状态
  const currentChapter = course.value.chapters[currentChapterIndex.value]
  if (currentChapter?.lessons) {
    const currentLessonInChapter = currentChapter.lessons[currentLessonIndex.value]
    if (currentLessonInChapter) {
      currentLessonInChapter.active = true
    }
  }
  
  // 确保当前章节是展开状态
  if (currentChapter) {
    currentChapter.expanded = true
  }
  
  // 滚动到当前选中的课时
  nextTick(() => {
    scrollToCurrentLesson()
  })
}

// 滚动到当前选中的课时
const scrollToCurrentLesson = () => {
  const activeLessonElement = document.querySelector('.lesson-item.active')
  if (activeLessonElement) {
    activeLessonElement.scrollIntoView({
      behavior: 'smooth',
      block: 'center'
    })
  }
}

// 视频相关方法
const togglePlay = () => {
  if (!videoRef.value) return
  
  if (isPlaying.value) {
    videoRef.value.pause()
  } else {
    videoRef.value.play()
  }
  isPlaying.value = !isPlaying.value
}

const seekVideo = (value: number) => {
  if (videoRef.value) {
    videoRef.value.currentTime = value
  }
}

const onVideoTimeUpdate = () => {
  if (videoRef.value) {
    currentTime.value = videoRef.value.currentTime
    videoProgress.value = videoRef.value.currentTime
  }
}

const onVideoEnded = async () => {
  isPlaying.value = false
  
  // 标记当前课程为已完成
  if (currentLesson.value && !currentLesson.value.completed) {
    currentLesson.value.completed = true
    try {
      await enrollmentAPI.markLessonCompleted(courseId.value, currentLesson.value.id)
    } catch (error) {
      console.error('标记课程完成失败:', error)
    }
    updateLearningProgress()
  }
  
  // 自动播放下一课
  if (hasNextLesson.value) {
    setTimeout(() => {
      nextLesson()
    }, 2000)
  }
}

const onVideoLoaded = () => {
  if (videoRef.value) {
    videoDuration.value = videoRef.value.duration
  }
}

// 工具方法
const formatDuration = (seconds: number) => {
  if (!seconds || seconds <= 0) return '0:00'
  const minutes = Math.floor(seconds / 60)
  const remainingSeconds = seconds % 60
  return `${minutes}:${remainingSeconds.toString().padStart(2, '0')}`
}

const formatTime = (seconds: number) => {
  if (!seconds || seconds <= 0) return '0:00'
  const minutes = Math.floor(seconds / 60)
  const remainingSeconds = Math.floor(seconds % 60)
  return `${minutes}:${remainingSeconds.toString().padStart(2, '0')}`
}

const getChapterProgress = (chapter: any) => {
  if (!chapter.lessons || chapter.lessons.length === 0) return 0
  const completedLessons = chapter.lessons.filter((lesson: any) => lesson.completed).length
  return Math.round((completedLessons / chapter.lessons.length) * 100)
}

// 笔记相关方法
const loadNotes = async () => {
  if (!currentLesson.value) return
  
  try {
    const response = await enrollmentAPI.getLearningNotes(courseId.value, currentLesson.value.id)
    notesContent.value = response.data.notes || ''
  } catch (error) {
    console.error('加载笔记失败:', error)
    notesContent.value = ''
  }
}

const saveNotes = async () => {
  if (!currentLesson.value) return
  
  try {
    savingNotes.value = true
    await enrollmentAPI.saveLearningNotes(courseId.value, currentLesson.value.id, notesContent.value)
    ElMessage.success('笔记保存成功')
  } catch (error) {
    ElMessage.error('笔记保存失败')
    console.error('保存笔记失败:', error)
  } finally {
    savingNotes.value = false
  }
}

const addTimestamp = () => {
  const timestamp = `[${formatTime(currentTime.value)}] `
  const cursorPosition = (document.querySelector('.notes-content textarea') as HTMLTextAreaElement)?.selectionStart || 0
  const beforeCursor = notesContent.value.substring(0, cursorPosition)
  const afterCursor = notesContent.value.substring(cursorPosition)
  notesContent.value = beforeCursor + timestamp + afterCursor
}

// 测验相关方法
const submitQuiz = async () => {
  if (!currentLesson.value?.questions) return
  
  try {
    // 检查是否所有题目都已回答
    const unanswered = quizAnswers.value.some(answer => answer === null)
    if (unanswered) {
      ElMessage.warning('请回答所有题目')
      return
    }
    
    // 提交测验答案
    const response = await enrollmentAPI.submitQuizAnswers(
      courseId.value, 
      currentLesson.value.id, 
      quizAnswers.value
    )
    
    const { score, correct_count, total_count, passed } = response.data
    
    ElMessage.success(`测验完成！您的得分：${score}分 (${correct_count}/${total_count})`)
    
    // 标记为已完成
    if (passed) {
      currentLesson.value.completed = true
      await enrollmentAPI.markLessonCompleted(courseId.value, currentLesson.value.id)
    }
    
    updateLearningProgress()
    
  } catch (error) {
    ElMessage.error('提交测验失败')
    console.error('提交测验失败:', error)
  }
}

// 更新学习进度
const updateLearningProgress = async () => {
  if (!course.value?.chapters) return
  
  let totalLessons = 0
  let completedLessons = 0
  
  course.value.chapters.forEach((chapter: any) => {
    if (chapter.lessons) {
      totalLessons += chapter.lessons.length
      completedLessons += chapter.lessons.filter((lesson: any) => lesson.completed).length
    }
  })
  
  learningProgress.value = totalLessons > 0 ? (completedLessons / totalLessons) * 100 : 0
  
  // 更新统计数据
  completedLessonsCount.value = completedLessons
  totalLessonsCount.value = totalLessons
  
  try {
    // 更新服务器端的学习进度
    await enrollmentAPI.updateProgress(courseId.value, {
      progress: learningProgress.value,
      current_lesson_id: currentLesson.value?.id,
      last_study_time: new Date().toISOString()
    })
  } catch (error) {
    console.error('更新学习进度失败:', error)
  }
}

// 获取进度颜色
const getProgressColor = (progress: number) => {
  if (progress >= 80) return '#67c23a'
  if (progress >= 60) return '#e6a23c'
  if (progress >= 40) return '#f56c6c'
  return '#909399'
}

// 加载课程数据
const loadCourseData = async () => {
  try {
    loading.value = true
    
    // 获取课程详情
    const courseResponse = await courseAPI.getCourseDetail(courseId.value)
    course.value = courseResponse.data
    
    // 获取课程章节和课时信息
    try {
      const chaptersResponse = await enrollmentAPI.getCourseChapters(courseId.value)
      
      // 根据实际接口返回的数据结构处理
      const chaptersData = chaptersResponse.data || []
      
      // 确保chaptersData是数组类型，然后进行排序
      if (Array.isArray(chaptersData)) {
        // 按 sort_order 排序章节（如果存在该属性）
        const sortedChapters = [...chaptersData].sort((a: any, b: any) => (a.sort_order || 0) - (b.sort_order || 0))
        
        course.value.chapters = sortedChapters.map((chapter: any) => ({
          ...chapter,
          expanded: (chapter.sort_order || 0) === 1, // 默认展开第一章
          // 按 sort_order 排序课时（如果存在该属性）
          lessons: Array.isArray(chapter.lessons) ? [...chapter.lessons].sort((a: any, b: any) => (a.sort_order || 0) - (b.sort_order || 0)) : []
        }))
      } else {
        course.value.chapters = []
      }
      
    } catch (error) {
      console.log('使用模拟章节数据')
      // 如果API不存在，使用模拟数据
      course.value.chapters = [
        {
          id: 1,
          title: '第一章：基础入门',
          expanded: true,
          sort_order: 1,
          lessons: [
            {
              id: 1,
              title: '课程介绍',
              type: 'video',
              duration: 600,
              video_url: 'https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_1mb.mp4',
              completed: false,
              sort_order: 1
            },
            {
              id: 2,
              title: '基础概念',
              type: 'document',
              duration: 300,
              content: '<h3>基础概念</h3><p>这里是课程的基础概念内容...</p>',
              completed: false,
              sort_order: 2
            },
            {
              id: 3,
              title: '章节测验',
              type: 'quiz',
              duration: 900,
              questions: [
                {
                  question: '这是第一个问题？',
                  options: ['选项A', '选项B', '选项C', '选项D'],
                  correct: 0
                }
              ],
              completed: false,
              sort_order: 3
            }
          ]
        },
        {
          id: 2,
          title: '第二章：进阶学习',
          expanded: false,
          sort_order: 2,
          lessons: [
            {
              id: 4,
              title: '进阶概念讲解',
              type: 'video',
              duration: 900,
              video_url: 'https://sample-videos.com/zip/10/mp4/SampleVideo_1280x720_2mb.mp4',
              completed: false,
              sort_order: 1
            }
          ]
        }
      ]
    }
    
    // 计算并设置统计数据
    calculateLearningStats()
    
    // 获取学习进度
    try {
      const progressResponse = await enrollmentAPI.getLearningProgress(courseId.value)
      const { completed_lessons, progress, current_lesson_id } = progressResponse.data
      
      // 更新完成状态
      course.value.chapters?.forEach((chapter: any) => {
        chapter.lessons?.forEach((lesson: any) => {
          if (completed_lessons.includes(lesson.id)) {
            lesson.completed = true
          }
        })
      })
      
      learningProgress.value = progress
      
      // 设置当前课程
      if (current_lesson_id) {
        let found = false
        course.value.chapters?.forEach((chapter: any, chapterIndex: number) => {
          chapter.lessons?.forEach((lesson: any, lessonIndex: number) => {
            if (lesson.id === current_lesson_id && !found) {
              selectLesson(lesson, chapterIndex, lessonIndex)
              found = true
            }
          })
        })
      }
    } catch (error) {
      console.log('获取学习进度失败，使用默认设置')
    }
    
    // 如果没有设置当前课程，设置默认选中第一个课程
    if (!currentLesson.value && course.value.chapters?.[0]?.lessons?.[0]) {
      selectLesson(course.value.chapters[0].lessons[0], 0, 0)
    }
    
  } catch (error) {
    ElMessage.error('加载课程数据失败')
    console.error('加载课程数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 计算学习统计数据
const calculateLearningStats = () => {
  if (!course.value?.chapters) return
  
  let totalLessons = 0
  let completedLessons = 0
  let totalDuration = 0
  let totalScore = 0
  let quizCount = 0
  
  course.value.chapters.forEach((chapter: any) => {
    if (chapter.lessons) {
      chapter.lessons.forEach((lesson: any) => {
        totalLessons++
        if (lesson.completed) {
          completedLessons++
        }
        if (lesson.duration) {
          totalDuration += lesson.duration
        }
        if (lesson.type === 'quiz' && lesson.score) {
          totalScore += lesson.score
          quizCount++
        }
      })
    }
  })
  
  // 更新统计数据
  totalLessonsCount.value = totalLessons
  completedLessonsCount.value = completedLessons
  
  // 计算总学习时长
  const totalHours = Math.round(totalDuration / 3600 * 10) / 10
  totalStudyTime.value = totalHours > 0 ? `${totalHours}小时` : '0小时'
  
  // 计算平均得分
  averageScore.value = quizCount > 0 ? Math.round(totalScore / quizCount) : 0
}

const toggleStats = () => {
  statsCollapsed.value = !statsCollapsed.value
}

const handleStatsPositionChange = (position: string) => {
  statsPosition.value = position
  // 展开统计面板
  statsCollapsed.value = false
}

// 键盘快捷键
const handleKeyPress = (event: KeyboardEvent) => {
  if (event.target && (event.target as HTMLElement).tagName === 'TEXTAREA') {
    return // 在笔记输入框中不响应快捷键
  }
  
  switch (event.key) {
    case ' ':
      event.preventDefault()
      togglePlay()
      break
    case 'ArrowLeft':
      if (event.ctrlKey) {
        event.preventDefault()
        previousLesson()
      }
      break
    case 'ArrowRight':
      if (event.ctrlKey) {
        event.preventDefault()
        nextLesson()
      }
      break
    case 'n':
      if (event.ctrlKey) {
        event.preventDefault()
        toggleNotes()
      }
      break
  }
}

// 生命周期
onMounted(() => {
  loadCourseData()
  document.addEventListener('keydown', handleKeyPress)
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeyPress)
})

// 监听视频播放速度变化
watch(() => playbackSpeed.value, (newSpeed) => {
  if (videoRef.value) {
    videoRef.value.playbackRate = newSpeed
  }
})
</script>

<style lang="scss" scoped>
.course-learn-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  display: flex;
  flex-direction: column;
}

.learn-header {
  background: white;
  border-bottom: 1px solid #e4e7ed;
  padding: 16px 0;
  position: sticky;
  top: 0;
  z-index: 100;
  
  .header-content {
    max-width: 1400px;
    margin: 0 auto;
    padding: 0 20px;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  
  .course-info {
    .back-btn {
      margin-bottom: 8px;
      color: #666;
      
      &:hover {
        color: #409eff;
      }
    }
    
    .course-main-info {
      display: flex;
      flex-wrap: wrap;
      align-items: flex-start;
      gap: 20px;
      width: 100%;
    }
    
    .course-title {
      flex: 1;
      min-width: 200px;
      margin: 0 0 8px 0;
      font-size: 24px;
      font-weight: 600;
      color: #333;
    }
    
    .course-meta {
      width: 100%;
      color: #666;
      font-size: 14px;
      
      .divider {
        margin: 0 12px;
      }
    }
  }
  
  .inline-stats {
    flex: 1;
    min-width: 400px;
    padding: 0;
    border: none;
    background: transparent;
    
    .stats-header {
      padding: 0;
      border: none;
      margin-bottom: 8px;
      
      h4 {
        font-size: 14px;
        color: #666;
      }
    }
    
    .stats-container {
      gap: 8px;
    }
    
    .stat-item {
      padding: 8px 6px;
      
      .stat-icon {
        font-size: 16px;
      }
      
      .stat-content {
        .stat-value {
          font-size: 14px;
        }
        
        .stat-label {
          font-size: 9px;
        }
      }
    }
  }
  
  .header-actions {
    display: flex;
    gap: 12px;
  }
}

.learn-content {
  flex: 1;
  display: flex;
  max-width: 1400px;
  margin: 0 auto;
  width: 100%;
  min-height: calc(100vh - 200px); /* 防止内容区域高度变化导致屏幕跳动 */
  padding-bottom: 80px; /* 为固定底部导航留出空间 */
}

.sidebar {
  width: 320px;
  background: white;
  border-right: 1px solid #e4e7ed;
  transition: all 0.3s ease;
  
  &.collapsed {
    width: 60px;
  }
  
  .sidebar-header {
    padding: 20px;
    border-bottom: 1px solid #e4e7ed;
    display: flex;
    justify-content: space-between;
    align-items: center;
    
    h3 {
      margin: 0;
      font-size: 16px;
      font-weight: 600;
    }
    
    .collapse-btn {
      padding: 4px;
    }
  }
  
  .chapter-list {
    height: calc(100vh - 200px);
    overflow-y: auto;
  }
  
  .chapter-item {
    border-bottom: 1px solid #f0f0f0;
    
    .chapter-header {
      padding: 16px 20px;
      cursor: pointer;
      display: flex;
      justify-content: space-between;
      align-items: center;
      transition: background-color 0.2s;
      
      &:hover {
        background-color: #f5f7fa;
      }
      
      .chapter-info {
        display: flex;
        align-items: center;
        gap: 8px;
        
        .chapter-icon {
          color: #666;
        }
        
        .chapter-title {
          font-weight: 600;
          color: #333;
        }
      }
      
      .chapter-progress {
        font-size: 12px;
        color: #666;
      }
    }
  }
  
  .lesson-list {
    background-color: #fafafa;
    
    .lesson-item {
      padding: 12px 20px 12px 48px;
      cursor: pointer;
      display: flex;
      justify-content: space-between;
      align-items: center;
      transition: all 0.2s;
      border-left: 3px solid transparent;
      
      &:hover {
        background-color: #f0f0f0;
      }
      
      &.active {
        background-color: #e6f7ff;
        border-left-color: #409eff;
        
        .lesson-title {
          color: #409eff;
          font-weight: 600;
        }
      }
      
      &.completed {
        .lesson-title {
          color: #67c23a;
        }
      }
      
      .lesson-info {
        display: flex;
        align-items: center;
        gap: 8px;
        flex: 1;
        
        .lesson-icon {
          color: #666;
          font-size: 14px;
        }
        
        .lesson-title {
          font-size: 14px;
          color: #333;
        }
      }
      
      .lesson-meta {
        display: flex;
        align-items: center;
        gap: 8px;
        
        .lesson-duration {
          font-size: 12px;
          color: #999;
        }
        
        .completed-icon {
          color: #67c23a;
          font-size: 14px;
        }
      }
    }
  }
}

.main-content {
  flex: 1;
  display: flex;
  transition: all 0.3s ease;
  min-height: calc(100vh - 200px); /* 防止内容区域高度变化导致屏幕跳动 */
  
  &.sidebar-collapsed {
    margin-left: 0;
  }
  
  .content-area {
    flex: 1;
    padding: 20px;
    min-height: calc(100vh - 200px); /* 防止内容区域高度变化导致屏幕跳动 */
    
    .video-container {
      background: white;
      border-radius: 8px;
      overflow: hidden;
      box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
      min-height: 400px; /* 设置最小高度防止切换时跳动 */
      
      .video-player {
        position: relative;
        width: 100%;
        padding-top: 56.25%; /* 16:9 宽高比 */
        
        video {
          position: absolute;
          top: 0;
          left: 0;
          width: 100%;
          height: 100%;
        }
      }
      
      .video-controls {
        padding: 16px;
        background: white;
        
        .progress-bar {
          margin-bottom: 12px;
        }
        
        .control-buttons {
          display: flex;
          align-items: center;
          gap: 12px;
          
          .time-display {
            font-size: 14px;
            color: #666;
          }
        }
      }
    }
    
    .document-container,
    .markdown-container {
      background: white;
      border-radius: 8px;
      padding: 24px;
      box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
      min-height: 400px; /* 设置最小高度防止切换时跳动 */
    }
    
    .document-content {
      line-height: 1.6;
      color: #333;
      
      h3 {
        color: #409eff;
        margin-bottom: 16px;
      }
    }
    
    .markdown-content {
      line-height: 1.6;
      color: #333;
      
      h1, h2, h3, h4, h5, h6 {
        color: #303133;
        margin-top: 20px;
        margin-bottom: 10px;
        font-weight: 600;
      }
      
      h1 {
        font-size: 24px;
        border-bottom: 1px solid #e4e7ed;
        padding-bottom: 10px;
      }
      
      h2 {
        font-size: 20px;
        border-bottom: 1px solid #f0f0f0;
        padding-bottom: 8px;
      }
      
      h3 {
        font-size: 16px;
      }
      
      p {
        margin-bottom: 16px;
      }
      
      ul, ol {
        margin-bottom: 16px;
        padding-left: 24px;
      }
      
      li {
        margin-bottom: 8px;
      }
      
      code {
        background-color: #f5f7fa;
        border: 1px solid #e4e7ed;
        border-radius: 4px;
        padding: 2px 6px;
        font-size: 14px;
        font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
      }
      
      pre {
        background-color: #f5f7fa;
        border: 1px solid #e4e7ed;
        border-radius: 6px;
        padding: 16px;
        margin-bottom: 16px;
        overflow-x: auto;
        
        code {
          background-color: transparent;
          border: none;
          padding: 0;
        }
      }
      
      blockquote {
        border-left: 4px solid #409eff;
        padding: 10px 16px;
        margin-bottom: 16px;
        background-color: #f5f7fa;
        border-radius: 0 4px 4px 0;
      }
      
      table {
        width: 100%;
        border-collapse: collapse;
        margin-bottom: 16px;
      }
      
      th, td {
        padding: 8px 12px;
        border: 1px solid #e4e7ed;
        text-align: left;
      }
      
      th {
        background-color: #f5f7fa;
        font-weight: 600;
      }
      
      tr:nth-child(even) {
        background-color: #fafafa;
      }
    }
    
    .quiz-container {
      background: white;
      border-radius: 8px;
      padding: 24px;
      box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
      min-height: 400px; /* 设置最小高度防止切换时跳动 */
      
      .quiz-content {
        h3 {
          color: #409eff;
          margin-bottom: 24px;
        }
        
        .question-item {
          margin-bottom: 24px;
          
          .question-text {
            font-weight: 600;
            margin-bottom: 12px;
            color: #333;
          }
          
          .answer-options {
            display: flex;
            flex-direction: column;
            gap: 8px;
          }
        }
        
        .quiz-actions {
          text-align: center;
          margin-top: 32px;
        }
      }
    }
    
    .no-content {
      display: flex;
      align-items: center;
      justify-content: center;
      height: 400px;
      min-height: 400px; /* 设置最小高度防止切换时跳动 */
    }
  }
  
  .notes-panel {
    width: 300px;
    background: white;
    border-left: 1px solid #e4e7ed;
    display: flex;
    flex-direction: column;
    min-height: calc(100vh - 200px); /* 防止内容区域高度变化导致屏幕跳动 */
    
    .notes-header {
      padding: 16px;
      border-bottom: 1px solid #e4e7ed;
      display: flex;
      justify-content: space-between;
      align-items: center;
      
      h4 {
        margin: 0;
        font-size: 16px;
        font-weight: 600;
      }
    }
    
    .notes-content {
      flex: 1;
      padding: 16px;
      
      :deep(.el-textarea__inner) {
        border: none;
        box-shadow: none;
        resize: none;
        height: 100% !important;
      }
    }
    
    .notes-timestamp {
      padding: 12px 16px;
      border-top: 1px solid #e4e7ed;
    }
  }
}

.learn-footer {
  background: white;
  border-top: 1px solid #e4e7ed;
  padding: 16px 0;
  position: fixed; /* 改为固定定位 */
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 1000; /* 提高层级确保在最上层 */
  box-shadow: 0 -2px 10px rgba(0, 0, 0, 0.1);
  
  .footer-content {
    max-width: 1400px;
    margin: 0 auto;
    padding: 0 20px;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
  
  .navigation-group {
    display: flex;
    gap: 12px;
  }

  .nav-btn {
    padding: 8px 12px;
    border-radius: 8px;
    background-color: #f5f7fa;
    color: #333;
    border: 1px solid #e4e7ed;
    display: flex;
    align-items: center;
    gap: 8px;
    transition: all 0.2s ease;

    &:hover {
      background-color: #e4e7ed;
      color: #409eff;
    }

    &:disabled {
      opacity: 0.6;
      cursor: not-allowed;
      color: #909399;
    }
  }
  
  .lesson-navigation {
    text-align: center;
    
    .current-lesson {
      display: block;
      font-size: 12px;
      color: #666;
      margin-bottom: 4px;
    }
    
    .lesson-title {
      font-weight: 600;
      color: #333;
    }
  }
}

.learning-stats,
.sidebar-stats,
.content-stats {
  background: linear-gradient(135deg, #f5f7fa 0%, #e4e7ed 100%);
  display: flex;
  flex-direction: column;
  transition: all 0.3s ease;

  &.collapsed {
    .stats-header {
      border-bottom: none;
      margin-bottom: 0;
      .toggle-btn {
        transform: rotate(180deg);
      }
    }
    .stats-container {
      display: none; /* Hide content when collapsed */
    }
  }

  .stats-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding-bottom: 8px;
    border-bottom: 1px solid #e4e7ed;
    margin-bottom: 8px;
    cursor: pointer;

    h4 {
      margin: 0;
      font-size: 13px;
      font-weight: 600;
    }

    .toggle-btn {
      padding: 4px;
      transition: transform 0.3s ease;
    }
  }

  .stats-container {
    display: grid;
    gap: 10px;
    width: 100%;
  }

  .stat-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    background: white;
    border-radius: 6px;
    padding: 12px 8px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
    transition: all 0.3s ease;
    position: relative;
    overflow: hidden;

    &:hover {
      transform: translateY(-1px);
      box-shadow: 0 3px 12px rgba(0, 0, 0, 0.08);
    }

    &::before {
      content: '';
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 2px;
      background: linear-gradient(90deg, #409eff, #67c23a);
    }

    .stat-icon {
      font-size: 18px;
      color: #409eff;
      margin-bottom: 4px;
    }

    .stat-content {
      text-align: center;

      .stat-value {
        font-size: 16px;
        font-weight: 700;
        color: #303133;
        margin-bottom: 2px;
        line-height: 1;
      }

      .stat-label {
        font-size: 10px;
        color: #606266;
        font-weight: 500;
      }
    }
  }

  .highlight {
    background: linear-gradient(135deg, #e6f7ff 0%, #d9ecff 100%);
    border: 1px solid #409eff;
    transform: scale(1.02);

    &::before {
      background: linear-gradient(90deg, #409eff, #67c23a);
      height: 3px;
    }

    .stat-value {
      color: #409eff;
    }

    .stat-label {
      color: #409eff;
    }

    .stat-icon {
      color: #409eff;
    }

    .progress-ring {
      margin-top: 4px;
      
      .el-progress {
        margin: 0;
      }
    }
  }
}

/* 头部统计样式 */
.learning-stats {
  padding: 14px 20px;
  border-bottom: 1px solid #e4e7ed;
  
  &.collapsed {
    padding: 10px 20px;
    .stats-header {
      justify-content: center;
    }
  }
  
  .stats-container {
    grid-template-columns: repeat(auto-fit, minmax(110px, 1fr));
    max-width: 1200px;
  }
}

/* 侧边栏统计样式 */
.sidebar-stats {
  padding: 12px 16px;
  border-bottom: 1px solid #e4e7ed;
  
  &.collapsed {
    padding: 8px 16px;
    .stats-header {
      justify-content: center;
    }
  }
  
  .stats-container {
    grid-template-columns: 1fr;
    gap: 8px;
  }
  
  .stat-item {
    flex-direction: row;
    justify-content: space-between;
    align-items: center;
    text-align: left;
    padding: 10px 12px;
    
    .stat-icon {
      margin-bottom: 0;
      margin-right: 10px;
      font-size: 16px;
    }
    
    .stat-content {
      flex: 1;
      text-align: left;
      
      .stat-value {
        font-size: 14px;
      }
      
      .stat-label {
        font-size: 9px;
      }
    }
    
    .progress-ring {
      margin-top: 0;
      margin-left: 8px;
    }
  }
}

/* 内容区统计样式 */
.content-stats {
  padding: 12px 16px;
  border-bottom: 1px solid #e4e7ed;
  margin-bottom: 16px;
  border-radius: 6px;
  
  &.collapsed {
    padding: 8px 16px;
    margin-bottom: 16px;
  }
  
  .stats-container {
    grid-template-columns: repeat(auto-fit, minmax(100px, 1fr));
  }
}

// 响应式设计
@media (max-width: 1200px) {
  .learning-stats {
    .stats-container {
      grid-template-columns: repeat(auto-fit, minmax(100px, 1fr));
      gap: 8px;
    }

    .stat-item {
      padding: 12px 8px;

      .stat-icon {
        font-size: 18px;
      }

      .stat-content {
        .stat-value {
          font-size: 16px;
        }

        .stat-label {
          font-size: 10px;
        }
      }
    }
  }
  
  .content-stats {
    .stats-container {
      grid-template-columns: repeat(auto-fit, minmax(90px, 1fr));
      gap: 8px;
    }
  }
}

@media (max-width: 768px) {
  .learn-content {
    flex-direction: column;
    padding-bottom: 80px;
  }
  
  .sidebar {
    width: 100%;
    height: auto;
    border-right: none;
    border-bottom: 1px solid #e4e7ed;
    
    .chapter-list {
      height: auto;
      max-height: 300px;
    }
  }
  
  .main-content {
    .notes-panel {
      width: 100%;
      border-left: none;
      border-top: 1px solid #e4e7ed;
    }
  }
  
  .learn-header {
    .header-content {
      flex-direction: column;
      gap: 16px;
      align-items: flex-start;
    }
    
    .course-info {
      .course-main-info {
        flex-direction: column;
        gap: 12px;
      }
      
      .course-title {
        min-width: 100%;
        font-size: 20px;
      }
      
      .inline-stats {
        min-width: 100%;
        
        .stats-container {
          grid-template-columns: repeat(2, 1fr);
        }
      }
    }
  }
  
  .learning-stats {
    padding: 12px 16px;

    .stats-container {
      grid-template-columns: repeat(2, 1fr);
      gap: 8px;
    }

    .stat-item {
      padding: 10px 6px;

      .stat-icon {
        font-size: 16px;
        margin-bottom: 4px;
      }

      .stat-content {
        .stat-value {
          font-size: 14px;
        }

        .stat-label {
          font-size: 9px;
        }
      }
    }

    .highlight {
      transform: none;
    }
  }
  
  .content-stats {
    padding: 10px 14px;
    margin-bottom: 12px;
    
    .stats-container {
      grid-template-columns: repeat(2, 1fr);
      gap: 8px;
    }
  }
  
  .sidebar-stats {
    .stat-item {
      padding: 8px 10px;
      
      .stat-icon {
        font-size: 14px;
        margin-right: 8px;
      }
      
      .stat-content {
        .stat-value {
          font-size: 12px;
        }
        
        .stat-label {
          font-size: 8px;
        }
      }
    }
  }
  
  .learn-footer {
    .footer-content {
      flex-direction: column;
      gap: 12px;
      
      .navigation-group {
        order: 1;
      }
      
      .lesson-navigation {
        order: 2;
      }
    }
    
    .navigation-group {
      justify-content: center;
    }
  }
}

@media (max-width: 480px) {
  .learning-stats {
    .stats-container {
      grid-template-columns: 1fr;
    }
    
    .stat-item {
      flex-direction: row;
      justify-content: space-between;
      align-items: center;
      text-align: left;
      
      .stat-icon {
        margin-bottom: 0;
        margin-right: 12px;
      }
      
      .stat-content {
        text-align: left;
        flex: 1;
      }
    }
  }
  
  .content-stats {
    .stats-container {
      grid-template-columns: 1fr;
    }
    
    .stat-item {
      flex-direction: row;
      justify-content: space-between;
      align-items: center;
      text-align: left;
      
      .stat-icon {
        margin-bottom: 0;
        margin-right: 10px;
      }
      
      .stat-content {
        text-align: left;
        flex: 1;
      }
    }
  }
  
  .sidebar-stats {
    .stat-item {
      padding: 6px 8px;
      
      .stat-icon {
        font-size: 12px;
        margin-right: 6px;
      }
      
      .stat-content {
        .stat-value {
          font-size: 11px;
        }
        
        .stat-label {
          font-size: 7px;
        }
      }
      
      .progress-ring {
        .el-progress {
          width: 30px !important;
        }
      }
    }
  }
}
</style>
