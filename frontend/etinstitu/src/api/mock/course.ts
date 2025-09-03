import type { 
  ApiResponse, 
  PageResponse, 
  Course, 
  CourseQueryParams, 
  CourseStatistics,
  CourseReview
} from '@/types/api'

// 课程模拟数据生成器

// 生成模拟课程数据
export function generateMockCourses(): Course[] {
  const mockData: Course[] = []
  const subjects = ['英语', '数学', '语文', '物理', '化学', '生物', '历史', '地理', '政治', '计算机']
  const types = ['hobby', 'education', 'skill', 'language', 'certification', 'youth']
  const difficulties = ['beginner', 'intermediate', 'advanced']
  const teachingMethods = ['online', 'offline', 'hybrid']
  const statuses = ['active', 'inactive', 'upcoming', 'ended']
  
  for (let i = 1; i <= 20; i++) {
    const subject = subjects[i % subjects.length]
    const type = types[i % types.length]
    const difficulty = difficulties[i % difficulties.length]
    const teachingMethod = teachingMethods[i % teachingMethods.length]
    const status = statuses[i % statuses.length]
    
    mockData.push({
      id: i,
      name: `${subject}${getTypeLabel(type)}课程${i}`,
      institutionId: Math.floor(Math.random() * 10) + 1,
      description: `这是一门专业的${subject}${getTypeLabel(type)}课程，适合${getDifficultyLabel(difficulty)}水平的学习者。课程内容丰富，教学方法先进，帮助学员快速提升${subject}能力。`,
      coverImage: `https://picsum.photos/seed/course${i}/800/450`,
      images: [
        `https://picsum.photos/seed/course${i}_1/800/450`,
        `https://picsum.photos/seed/course${i}_2/800/450`,
        `https://picsum.photos/seed/course${i}_3/800/450`
      ],
      price: Math.floor(Math.random() * 2000) + 500,
      originalPrice: Math.floor(Math.random() * 500) + 2500,
      subject,
      type,
      duration: Math.floor(Math.random() * 60) + 30,
      lessonHours: Math.floor(Math.random() * 20) + 10,
      difficulty,
      teachingMethod,
      location: '深圳市南山区',
      startDate: new Date(Date.now() + Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
      endDate: new Date(Date.now() + (30 + Math.random() * 60) * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
      schedule: '每周二、四、六 19:00-21:00',
      maxStudents: Math.floor(Math.random() * 50) + 20,
      syllabus: '课程大纲：1. 基础知识讲解 2. 实战演练 3. 复习巩固 4. 模拟考试 5. 总结提升',
      materials: ['教材', '练习册', '在线资源', '视频资料'],
      refundPolicy: '开课前7天可全额退款，开课后3天内可退50%',
      discountRules: '早鸟优惠：开课前30天报名享受8折优惠',
      tags: [subject, getTypeLabel(type), getDifficultyLabel(difficulty)],
      status,
      sortWeight: Math.floor(Math.random() * 100),
      rating: Math.floor(Math.random() * 20) / 10 + 3.5,
      reviewCount: Math.floor(Math.random() * 500) + 50,
      enrollmentCount: Math.floor(Math.random() * 200) + 30,
      createdAt: new Date(Date.now() - Math.random() * 365 * 24 * 60 * 60 * 1000).toISOString(),
      updatedAt: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString()
    })
  }
  
  return mockData
}

// 生成模拟课程详情数据
export function generateMockCourseDetail(): Course {
  return {
    id: 1,
    name: '英语听力强化训练课程',
    institutionId: 1,
    description: '本课程针对英语听力能力提升而设计，通过系统的训练方法，帮助学员快速提高英语听力水平。课程采用现代化的教学方法，结合大量实战练习，让学员在短时间内掌握英语听力的核心技巧。\n\n课程特色：\n1. 专业师资：拥有多年英语教学经验的外教团队\n2. 科学方法：采用国际先进的听力训练方法\n3. 实战练习：大量真实场景的听力练习\n4. 个性化指导：根据学员水平提供针对性指导\n5. 持续跟踪：定期评估学习效果，及时调整教学计划',
    coverImage: 'https://picsum.photos/seed/course1/800/450',
    images: [
      'https://picsum.photos/seed/course1_1/800/450',
      'https://picsum.photos/seed/course1_2/800/450',
      'https://picsum.photos/seed/course1_3/800/450'
    ],
    price: 1800,
    originalPrice: 2200,
    subject: '英语',
    type: 'language',
    duration: 60,
    lessonHours: 24,
    difficulty: 'intermediate',
    teachingMethod: 'hybrid',
    location: '深圳市南山区科技园',
    startDate: '2024-02-01',
    endDate: '2024-04-30',
    schedule: '每周二、四、六 19:00-21:00',
    maxStudents: 30,
    syllabus: '课程大纲：\n1. 听力基础训练 - 语音识别与理解\n2. 日常会话听力 - 情景对话理解\n3. 新闻听力 - 快速信息获取\n4. 学术讲座听力 - 专业内容理解\n5. 听力技巧提升 - 预测与推断\n6. 实战模拟训练 - 各类考试听力练习\n7. 听力笔记技巧 - 高效记录关键信息\n8. 总结与测试 - 能力评估与提升',
    materials: ['英语听力教材', '练习册', '在线听力资源', '视频资料', '音频文件'],
    refundPolicy: '开课前7天可全额退款，开课后3天内可退50%，开课后7天后不予退款',
    discountRules: '早鸟优惠：开课前30天报名享受8折优惠\n团报优惠：3人以上团报享受9折优惠\n老学员优惠：老学员复报享受95折优惠',
    tags: ['英语', '听力', '中级', '强化训练'],
    status: 'active',
    sortWeight: 95,
    rating: 4.8,
    reviewCount: 156,
    enrollmentCount: 28,
    createdAt: '2024-01-15T00:00:00.000Z',
    updatedAt: '2024-01-20T10:30:00.000Z'
  }
}

// 生成模拟课程评价数据
export function generateMockCourseReviews(reviewCount: number): CourseReview[] {
  const mockData: CourseReview[] = []
  const mockNames = ['张学员', '李学员', '王学员', '赵学员', '孙学员', '周学员', '吴学员', '郑学员', '陈学员', '刘学员']
  const mockContents = [
    '老师讲课很生动，知识点讲解得很清楚，收获很大！',
    '课程安排合理，学习进度适中，很适合我的学习节奏。',
    '教学质量很高，老师很负责任，推荐给其他同学。',
    '学习环境很好，设备齐全，学习氛围浓厚。',
    '课程内容实用，对工作很有帮助，性价比很高。',
    '老师经验丰富，教学方法多样，学习效果很好。',
    '服务态度很好，有问题及时解答，很满意。',
    '课程设置科学，循序渐进，适合不同基础的学生。',
    '本课程针对考试大纲设计，重点突出，难点解析清晰，配有大量习题和模拟考试，帮助学员顺利通过考试。',
    '课程内容深入浅出，理论与实践相结合，学习效果显著。'
  ]
  
  for (let i = 0; i < reviewCount; i++) {
    const rating = Math.floor(Math.random() * 20) / 10 + 3.5
    mockData.push({
      id: i + 1,
      userName: mockNames[i % mockNames.length],
      rating,
      content: mockContents[i % mockContents.length],
      createdAt: new Date(Date.now() - Math.random() * 365 * 24 * 60 * 60 * 1000).toISOString()
    })
  }
  
  // 按评分排序
  mockData.sort((a, b) => b.rating - a.rating)
  
  return mockData
}

// 获取课程类型标签
function getTypeLabel(type: string): string {
  const typeMap: Record<string, string> = {
    hobby: '兴趣特长',
    education: '学历提升',
    skill: '职业技能',
    language: '语言培训',
    certification: '考试认证',
    youth: '青少年教育'
  }
  return typeMap[type] || type
}

// 获取难度标签
function getDifficultyLabel(difficulty: string): string {
  const difficultyMap: Record<string, string> = {
    beginner: '初级',
    intermediate: '中级',
    advanced: '高级'
  }
  return difficultyMap[difficulty] || difficulty
}
