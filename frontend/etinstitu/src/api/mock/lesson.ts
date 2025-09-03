import type { 
  ApiResponse, 
  PageResponse, 
  Lesson, 
  LessonQueryParams, 
  LessonStatistics
} from '@/types/api'

// 课时模拟数据生成器

// 生成模拟课时数据
export function generateMockLessons(courseId: number = 1): Lesson[] {
  const mockData: Lesson[] = []
  const lessonNames = [
    '课程介绍与学习目标',
    '基础知识讲解',
    '核心概念深入',
    '实战案例分析',
    '技巧与方法总结',
    '综合练习与测试',
    '常见问题解答',
    '学习成果展示',
    '进阶内容拓展',
    '课程总结与回顾'
  ]
  
  const teachingMethods = ['lecture', 'discussion', 'practice', 'demonstration', 'interactive']
  const statuses = ['active', 'inactive', 'upcoming', 'completed']
  
  for (let i = 0; i < lessonNames.length; i++) {
    const teachingMethod = teachingMethods[i % teachingMethods.length]
    const status = statuses[i % statuses.length]
    
    mockData.push({
      id: i + 1,
      courseId,
      name: lessonNames[i],
      description: `这是第${i + 1}课时：${lessonNames[i]}。本课时将帮助学员掌握相关知识点，通过理论学习和实践练习相结合的方式，确保学习效果。`,
      content: `课时内容：\n1. 知识点概述\n2. 详细讲解\n3. 实例分析\n4. 练习作业\n5. 总结回顾`,
      duration: Math.floor(Math.random() * 60) + 45, // 45-105分钟
      lessonOrder: i + 1,
      videoUrl: `https://example.com/video/lesson${i + 1}.mp4`,
      materials: [
        `课时${i + 1}课件.pdf`,
        `课时${i + 1}练习题.doc`,
        `课时${i + 1}参考资料.zip`
      ],
      teachingMethod,
      location: '线上教室',
      startTime: new Date(Date.now() + (i + 1) * 7 * 24 * 60 * 60 * 1000).toISOString(),
      endTime: new Date(Date.now() + (i + 1) * 7 * 24 * 60 * 60 * 1000 + 90 * 60 * 1000).toISOString(),
      status,
      isFree: i < 2, // 前两课时免费
      previewUrl: `https://example.com/preview/lesson${i + 1}.mp4`,
      sortWeight: 100 - i,
      createdAt: new Date(Date.now() - (lessonNames.length - i) * 7 * 24 * 60 * 60 * 1000).toISOString(),
      updatedAt: new Date(Date.now() - i * 7 * 24 * 60 * 60 * 1000).toISOString()
    })
  }
  
  return mockData
}

// 生成模拟课时详情数据
export function generateMockLessonDetail(): Lesson {
  return {
    id: 1,
    courseId: 1,
    name: '英语听力基础训练',
    description: '本课时将帮助学员掌握英语听力的基础知识，包括语音识别、语调理解、语速适应等核心技能。通过大量的听力练习和实战训练，让学员快速提升听力水平。',
    content: `课时内容：\n\n1. 语音识别训练\n   - 音标发音练习\n   - 单词听力识别\n   - 句子语调理解\n\n2. 听力技巧讲解\n   - 关键词捕捉\n   - 上下文推断\n   - 笔记记录方法\n\n3. 实战练习\n   - 日常对话听力\n   - 新闻听力训练\n   - 学术讲座听力\n\n4. 作业与测试\n   - 听力理解测试\n   - 口语模仿练习\n   - 听力笔记作业\n\n5. 学习建议\n   - 每日听力练习计划\n   - 听力材料推荐\n   - 学习方法指导`,
    duration: 90,
    lessonOrder: 1,
    videoUrl: 'https://example.com/video/lesson1.mp4',
    materials: [
      '英语听力基础课件.pdf',
      '听力练习音频.mp3',
      '练习题及答案.doc',
      '学习资料包.zip'
    ],
    teachingMethod: 'interactive',
    location: '线上教室',
    startTime: '2024-02-01T19:00:00.000Z',
    endTime: '2024-02-01T20:30:00.000Z',
    status: 'active',
    isFree: true,
    previewUrl: 'https://example.com/preview/lesson1.mp4',
    sortWeight: 100,
    createdAt: '2024-01-15T00:00:00.000Z',
    updatedAt: '2024-01-20T10:30:00.000Z'
  }
}

// 生成模拟课时列表数据
export function generateMockLessonList(courseId: number = 1, params?: LessonQueryParams): ApiResponse<PageResponse<Lesson>> {
  const pageNum = params?.pageNum || 1
  const pageSize = params?.pageSize || 10
  const total = 20
  
  const lessons = generateMockLessons(courseId)
  
  // 应用筛选逻辑
  let filteredLessons = [...lessons]
  
  if (params?.status) {
    filteredLessons = filteredLessons.filter(lesson => 
      lesson.status === params.status
    )
  }
  
  if (params?.isFree !== undefined) {
    filteredLessons = filteredLessons.filter(lesson => 
      lesson.isFree === params.isFree
    )
  }
  
  // 应用分页
  const startIndex = (pageNum - 1) * pageSize
  const endIndex = startIndex + pageSize
  const paginatedLessons = filteredLessons.slice(startIndex, endIndex)
  
  return {
    success: true,
    code: 200,
    message: 'success',
    data: {
      list: paginatedLessons,
      total: filteredLessons.length,
      pageNum,
      pageSize,
      totalPages: Math.ceil(filteredLessons.length / pageSize)
    }
  }
}
