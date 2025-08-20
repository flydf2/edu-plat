import type { Order as BaseOrder, OrderStatus, OrderItem, CreateOrderParams } from '@/api/order'
import type { LessonRecord, CreateLessonRecordParams, UpdateLessonStatusParams } from '@/api/order'

// 定义扩展的Order接口以支持OrderDetail.vue页面所需的额外属性
export interface ExtendedOrder extends BaseOrder {
  // 订单详情页面所需的额外字段
  subject: string
  difficulty: string
  teachingMethod: string
  totalHours: number
  hourlyRate: number
  teachingGoal: string
  startDate: string
  endDate: string
  weeklyFrequency: string
  availableTime: Array<{
    day: string
    startTime: string
    endTime: string
  }>
  detailedRequirements: string
  teacherGender: string
  teacherAgeRange: string
  teacherExperience: string
  files: Array<{
    id: number
    name: string
    url: string
  }>
  applications?: Array<{
    id: number
    teacherId: number
    teacherName: string
    teacherAvatar: string
    teacherRating: number
    teacherExperience: number
    message: string
  }>
  matchedTeacher: any | null
  classes: Array<{
    id: number
    date: string
    startTime: string
    endTime: string
    status: string
  }>
  reviewed: boolean
}

// 延迟函数
export const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

// 模拟教师数据
interface Teacher {
  id: number
  name: string
  avatar: string
  rating: number
  experience: number
  introduction: string
  subjects: string[]
  gender: string
  age: number
}

const mockTeachers: Teacher[] = [
  {
    id: 101,
    name: '张数学老师',
    avatar: 'https://picsum.photos/200/200?random=1',
    rating: 4.8,
    experience: 5,
    introduction: '我有5年数学教学经验，擅长几何和代数教学，曾帮助多名学生提高数学成绩。',
    subjects: ['数学'],
    gender: 'male',
    age: 32
  },
  {
    id: 102,
    name: '李英语老师',
    avatar: 'https://picsum.photos/200/200?random=2',
    rating: 4.6,
    experience: 3,
    introduction: '我是重点中学英语教师，有丰富的教学经验，能够帮助学生快速提高成绩。',
    subjects: ['英语'],
    gender: 'female',
    age: 28
  },
  {
    id: 103,
    name: '王物理老师',
    avatar: 'https://picsum.photos/200/200?random=3',
    rating: 4.9,
    experience: 7,
    introduction: '我有多年物理竞赛辅导经验，熟悉竞赛题型和解题技巧，曾指导学生获得省级奖项。',
    subjects: ['物理'],
    gender: 'male',
    age: 38
  }
]

// 模拟课程数据
interface Course {
  id: number
  title: string
  cover: string
  description: string
  subject: string
  grade: string
  price: number
}

const mockCourses: Course[] = [
  {
    id: 1,
    title: '高中数学辅导',
    cover: 'https://via.placeholder.com/300x200?text=Math',
    description: '高中数学函数、几何重点辅导',
    subject: '数学',
    grade: '高三',
    price: 200
  },
  {
    id: 2,
    title: '英语口语提升',
    cover: 'https://via.placeholder.com/300x200?text=English',
    description: '日常会话和商务英语培训',
    subject: '英语',
    grade: '成人',
    price: 250
  },
  {
    id: 3,
    title: '物理实验指导',
    cover: 'https://via.placeholder.com/300x200?text=Physics',
    description: '高中物理实验操作与理论讲解',
    subject: '物理',
    grade: '高二',
    price: 220
  }
]

// 生成订单号
export const generateOrderNo = () => {
  const date = new Date()
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  const seconds = String(date.getSeconds()).padStart(2, '0')
  const random = Math.floor(Math.random() * 1000).toString().padStart(3, '0')
  return `ORD${year}${month}${day}${hours}${minutes}${seconds}${random}`
}

// 模拟订单项数据
const generateMockOrderItems = (orderId: number, courseId: number, quantity: number = 1): OrderItem[] => {
  const course = mockCourses.find(c => c.id === courseId) || mockCourses[0]
  return [{
    id: orderId * 10 + 1,
    order_id: orderId,
    course_id: courseId,
    course_title: course.title,
    course_cover: course.cover,
    price: course.price,
    quantity: quantity,
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString()
  }]
}

// 模拟订单数据
const mockOrders: ExtendedOrder[] = [
  {
    id: 1001,
    order_no: 'ORD20240115103045678',
    user_id: 2,
    total_amount: 1200,
    status: 'pending' as OrderStatus,
    payment_method: 'wechat',
    transaction_id: 'TXN20240115103045678',
    created_at: '2024-01-15T10:30:45Z',
    updated_at: '2024-01-15T10:35:45Z',
    items: generateMockOrderItems(1001, 1),
    // 以下是OrderDetail.vue中需要的额外字段
    subject: 'math',
    difficulty: 'intermediate',
    teachingMethod: 'both',
    totalHours: 10,
    hourlyRate: 120,
    teachingGoal: '提高数学成绩，重点攻克几何和代数部分',
    startDate: '2024-01-20',
    endDate: '2024-02-20',
    weeklyFrequency: '2',
    availableTime: [
      { day: 'mon', startTime: '19:00', endTime: '21:00' },
      { day: 'wed', startTime: '19:00', endTime: '21:00' },
      { day: 'sat', startTime: '14:00', endTime: '16:00' }
    ],
    detailedRequirements: '希望教师有耐心，善于讲解，能够根据学生情况调整教学方法。',
    teacherGender: 'any',
    teacherAgeRange: '25-40',
    teacherExperience: '3-5',
    files: [
      { id: 1, name: '数学教材.pdf', url: '#' },
      { id: 2, name: '练习册.pdf', url: '#' }
    ],
    applications: [
      {
        id: 1,
        teacherId: 101,
        teacherName: '张数学老师',
        teacherAvatar: 'https://picsum.photos/200/200?random=1',
        teacherRating: 4.8,
        teacherExperience: 5,
        message: '您好，我有5年数学教学经验，擅长几何和代数教学，期待与您合作。'
      },
      {
        id: 2,
        teacherId: 102,
        teacherName: '李英语老师',
        teacherAvatar: 'https://picsum.photos/200/200?random=2',
        teacherRating: 4.6,
        teacherExperience: 3,
        message: '我是重点中学数学教师，有丰富的教学经验，能够帮助学生快速提高成绩。'
      }
    ],
    matchedTeacher: null,
    classes: [],
    reviewed: false
  },
  {
    id: 1002,
    order_no: 'ORD20240116142030123',
    user_id: 2,
    total_amount: 1800,
    status: 'in_progress' as OrderStatus,
    payment_method: 'alipay',
    transaction_id: 'TXN20240116142030123',
    created_at: '2024-01-16T14:20:30Z',
    updated_at: '2024-01-16T14:25:30Z',
    items: generateMockOrderItems(1002, 2),
    // 以下是OrderDetail.vue中需要的额外字段
    subject: 'english',
    difficulty: 'intermediate',
    teachingMethod: 'online',
    totalHours: 15,
    hourlyRate: 120,
    teachingGoal: '提高英语口语和听力能力，准备英语考试。',
    startDate: '2024-01-20',
    endDate: '2024-02-20',
    weeklyFrequency: '3',
    availableTime: [
      { day: 'tue', startTime: '20:00', endTime: '21:00' },
      { day: 'thu', startTime: '20:00', endTime: '21:00' },
      { day: 'sun', startTime: '10:00', endTime: '11:00' }
    ],
    detailedRequirements: '希望教师有海外留学经历，发音标准，能够提供实用的口语练习。',
    teacherGender: 'any',
    teacherAgeRange: '25-45',
    teacherExperience: '3-5',
    files: [],
    applications: [],
    matchedTeacher: mockTeachers[1],
    classes: [
      {
        id: 101,
        date: '2024-01-22',
        startTime: '14:00',
        endTime: '15:00',
        status: 'completed'
      },
      {
        id: 102,
        date: '2024-01-24',
        startTime: '19:00',
        endTime: '20:00',
        status: 'upcoming'
      },
      {
        id: 103,
        date: '2024-01-28',
        startTime: '14:00',
        endTime: '15:00',
        status: 'upcoming'
      }
    ],
    reviewed: false
  },
  {
    id: 1003,
    order_no: 'ORD20240117091520456',
    user_id: 2,
    total_amount: 2000,
    status: 'completed' as OrderStatus,
    payment_method: 'wechat',
    transaction_id: 'TXN20240117091520456',
    created_at: '2024-01-17T09:15:20Z',
    updated_at: '2024-01-17T09:15:20Z',
    items: generateMockOrderItems(1003, 3),
    // 以下是OrderDetail.vue中需要的额外字段
    subject: 'physics',
    difficulty: 'advanced',
    teachingMethod: 'offline',
    totalHours: 20,
    hourlyRate: 100,
    teachingGoal: '准备物理竞赛，深入理解物理概念和解题方法。',
    startDate: '2024-01-01',
    endDate: '2024-01-15',
    weeklyFrequency: '5',
    availableTime: [
      { day: 'mon', startTime: '18:00', endTime: '19:00' },
      { day: 'tue', startTime: '18:00', endTime: '19:00' },
      { day: 'wed', startTime: '18:00', endTime: '19:00' },
      { day: 'thu', startTime: '18:00', endTime: '19:00' },
      { day: 'fri', startTime: '18:00', endTime: '19:00' }
    ],
    detailedRequirements: '有物理竞赛辅导经验，熟悉竞赛题型和解题技巧。',
    teacherGender: 'any',
    teacherAgeRange: '30-50',
    teacherExperience: '>5',
    files: [],
    applications: [],
    matchedTeacher: mockTeachers[2],
    classes: [],
    reviewed: false
  }
]

// 模拟课时记录数据
const mockLessonRecords: LessonRecord[] = [
  {
    id: 1,
    order_id: 1001,
    lesson_id: 1,
    lesson_title: '函数基础',
    start_time: '2024-01-20T09:00:00Z',
    end_time: '2024-01-20T11:00:00Z',
    status: 'completed',
    created_at: '2024-01-18T08:00:00Z',
    updated_at: '2024-01-20T11:30:00Z'
  },
  {
    id: 2,
    order_id: 1001,
    lesson_id: 2,
    lesson_title: '几何证明',
    start_time: '2024-01-22T14:00:00Z',
    end_time: '2024-01-22T16:00:00Z',
    status: 'scheduled',
    created_at: '2024-01-18T08:00:00Z',
    updated_at: '2024-01-18T08:00:00Z'
  }
]

// 模拟订单API
export const orderAPI = {
  // 创建订单
  createOrder: async (data: CreateOrderParams) => {
    await delay(1000) // 模拟网络延迟
    
    const course = mockCourses.find(c => c.id === data.course_id) || mockCourses[0]
    const newOrder: ExtendedOrder = {
      id: mockOrders.length + 1001,
      order_no: generateOrderNo(),
      user_id: 2, // 假设当前用户ID为2
      total_amount: course.price * (data.quantity || 1),
      status: 'pending' as OrderStatus,
      payment_method: data.payment_method || 'wechat',
      transaction_id: `TXN${Date.now()}`,
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString(),
      items: generateMockOrderItems(mockOrders.length + 1001, data.course_id, data.quantity),
      // 添加ExtendedOrder所需的额外字段
      subject: course.subject,
      difficulty: 'intermediate',
      teachingMethod: 'both',
      totalHours: 10,
      hourlyRate: course.price,
      teachingGoal: '提高学习成绩',
      startDate: '2024-01-20',
      endDate: '2024-02-20',
      weeklyFrequency: '2',
      availableTime: [
        { day: 'mon', startTime: '19:00', endTime: '21:00' },
        { day: 'wed', startTime: '19:00', endTime: '21:00' }
      ],
      detailedRequirements: '希望教师有耐心，善于讲解',
      teacherGender: 'any',
      teacherAgeRange: '25-40',
      teacherExperience: '3-5',
      files: [],
      matchedTeacher: null,
      classes: [],
      reviewed: false
    }
    
    mockOrders.unshift(newOrder)
    return newOrder
  },

  // 获取订单列表
  getOrderList: async (params: { page: number, pageSize: number, status?: OrderStatus }) => {
    await delay(800) // 模拟网络延迟
    
    let filtered = [...mockOrders]
    
    // 根据状态过滤
    if (params.status) {
      filtered = filtered.filter(order => order.status === params.status)
    }
    
    // 分页
    const start = (params.page - 1) * params.pageSize
    const end = start + params.pageSize
    
    return {
      list: filtered.slice(start, end),
      total: filtered.length
    }
  },

  // 获取订单详情
  getOrderDetail: async (id: number) => {
    await delay(600) // 模拟网络延迟
    
    const order = mockOrders.find(o => o.id === id)
    if (!order) {
      throw new Error('订单不存在')
    }
    
    return order
  },

  // 取消订单
  cancelOrder: async (id: number, _reason?: string) => {
    await delay(800) // 模拟网络延迟
    
    const order = mockOrders.find(o => o.id === id)
    if (!order) {
      throw new Error('订单不存在')
    }
    
    if (order.status === 'completed') {
      throw new Error('已完成的订单无法取消')
    }
    
    order.status = 'cancelled' as OrderStatus
    order.updated_at = new Date().toISOString()
    
    return { success: true, message: '订单已取消' }
  },

  // 接受教师申请
  acceptApplication: async (applicationId: number) => {
    await delay(400) // 模拟网络延迟
    
    // 查找包含该申请的订单
    const order = mockOrders.find(o => o.applications && o.applications.some((app: any) => app.id === applicationId))
    if (!order) {
      throw new Error('找不到包含该申请的订单')
    }
    
    // 找到申请的教师
    const application = order.applications?.find((app: any) => app.id === applicationId)
    if (!application) {
      throw new Error('申请不存在')
    }
    
    // 将订单状态更新为进行中
    order.status = 'in_progress' as OrderStatus
    order.updated_at = new Date().toISOString()
    
    // 设置匹配的教师
    const matchedTeacher = mockTeachers.find(u => u.id === application.teacherId)
    if (matchedTeacher) {
      order.matchedTeacher = matchedTeacher
    }
    
    // 清空申请列表
    order.applications = []
    
    // 生成课程安排
    order.classes = generateClassSchedule(order)
    
    return { success: true }
  },

  // 拒绝教师申请
  rejectApplication: async (applicationId: number, _reason: string) => {
    await delay(400) // 模拟网络延迟
    
    // 查找包含该申请的订单
    const order = mockOrders.find(o => o.applications && o.applications.some((app: any) => app.id === applicationId))
    if (!order) {
      throw new Error('找不到包含该申请的订单')
    }
    
    // 从申请列表中移除
    if (order.applications) {
      order.applications = order.applications.filter((app: any) => app.id !== applicationId)
    }
    
    order.updated_at = new Date().toISOString()
    return { success: true }
  },

  // 提交评价
  submitReview: async (orderId: number, rating: number, _content: string) => {
    await delay(500) // 模拟网络延迟
    const order = mockOrders.find(o => o.id === orderId)
    if (!order) {
      throw new Error('订单不存在')
    }
    
    order.reviewed = true
    order.updated_at = new Date().toISOString()
    
    // 如果有匹配的教师，可以更新教师的评分
    if (order.matchedTeacher) {
      // 简单模拟更新评分，实际应该根据所有评价计算
      const teacher = mockTeachers.find(u => u.id === order.matchedTeacher.id)
      if (teacher) {
        // 模拟评分更新逻辑
        teacher.rating = Math.round((teacher.rating + rating) / 2 * 10) / 10
      }
    }
    
    return { success: true }
  },

  // 获取教师资料
  getTeacherProfile: async (teacherId: number) => {
    await delay(300) // 模拟网络延迟
    const teacher = mockTeachers.find(t => t.id === teacherId)
    if (!teacher) {
      throw new Error('教师不存在')
    }
    return teacher
  },

  // 联系教师
  contactTeacher: async (_teacherId: number, _content: string) => {
    await delay(300) // 模拟网络延迟
    return { success: true, message: '消息已发送' }
  },

  // 进入课堂
  enterClassroom: async (classId: number) => {
    await delay(300) // 模拟网络延迟
    // 在实际应用中，这里可能会生成课堂链接或重定向
    return { success: true, classroomUrl: `https://example.com/classroom/${classId}` }
  },

  // 确认订单
  confirmOrder: async (id: number) => {
    await delay(800) // 模拟网络延迟
    
    const order = mockOrders.find(o => o.id === id)
    if (!order) {
      throw new Error('订单不存在')
    }
    
    order.status = 'confirmed' as OrderStatus
    order.updated_at = new Date().toISOString()
    
    return order
  },

  // 完成订单
  completeOrder: async (id: number) => {
    await delay(800) // 模拟网络延迟
    
    const order = mockOrders.find(o => o.id === id)
    if (!order) {
      throw new Error('订单不存在')
    }
    
    order.status = 'completed' as OrderStatus
    order.updated_at = new Date().toISOString()
    
    return order
  },

  // 获取课时记录
  getLessonRecords: async (orderId: number) => {
    await delay(600) // 模拟网络延迟
    
    return mockLessonRecords.filter(record => record.order_id === orderId)
  },

  // 创建课时记录
  createLessonRecord: async (data: CreateLessonRecordParams) => {
    await delay(800) // 模拟网络延迟
    
    const newRecord: LessonRecord = {
      id: mockLessonRecords.length + 1,
      order_id: data.order_id,
      lesson_id: data.lesson_id,
      lesson_title: `课程${data.lesson_id}`,
      start_time: data.start_time,
      end_time: data.end_time,
      status: 'scheduled',
      created_at: new Date().toISOString(),
      updated_at: new Date().toISOString()
    }
    
    mockLessonRecords.push(newRecord)
    return newRecord
  },

  // 更新课时状态
  updateLessonStatus: async (data: UpdateLessonStatusParams) => {
    await delay(600) // 模拟网络延迟
    
    const record = mockLessonRecords.find(r => r.order_id === data.order_id && r.lesson_id === data.lesson_id)
    if (!record) {
      throw new Error('课时记录不存在')
    }
    
    record.status = data.status
    record.updated_at = new Date().toISOString()
    
    return { success: true, message: '课时状态已更新' }
  }
}

// 辅助函数：生成课程安排
function generateClassSchedule(order: ExtendedOrder) {
  const classes: Array<{
    id: number
    date: string
    startTime: string
    endTime: string
    status: string
  }> = []
  const startDate = new Date(order.startDate)
  const classCount = Math.min(order.totalHours, 10) // 最多生成10个课时
  
  // 根据每周频率生成课程日期
  let currentDate = new Date(startDate)
  let classIndex = 1
  
  // 从可用时间中选择
  const availableDays = order.availableTime.map((time) => time.day)
  const availableTimeRanges = order.availableTime
  
  while (classes.length < classCount) {
    // 查找下一个可用日期
    while (!availableDays.includes(getDayAbbr(currentDate.getDay())) && classIndex <= 30) {
      currentDate.setDate(currentDate.getDate() + 1)
      classIndex++
    }
    
    if (classIndex > 30) break // 防止无限循环
    
    // 获取当天的可用时间段
    const dayAbbr = getDayAbbr(currentDate.getDay())
    const timeRange = availableTimeRanges.find((range) => range.day === dayAbbr)
    
    if (timeRange) {
      const classDate = currentDate.toISOString().split('T')[0]
      
      classes.push({
        id: 100 + classes.length,
        date: classDate,
        startTime: timeRange.startTime,
        endTime: timeRange.endTime,
        status: 'upcoming'
      })
    }
    
    // 移动到下一天
    currentDate.setDate(currentDate.getDate() + 1)
    classIndex++
  }
  
  return classes
}

// 辅助函数：获取星期几的缩写
function getDayAbbr(day: number) {
  const dayMap = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat']
  return dayMap[day]
}

export default orderAPI