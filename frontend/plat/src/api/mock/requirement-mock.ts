// 需求相关模拟数据API
import { ElMessage } from 'element-plus'

// 模拟延迟函数
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

// 模拟用户数据
const mockUser = {
  id: 1,
  name: '学生用户',
  role: 'student'
}

// 模拟需求数据
interface Requirement {
  id: number
  title: string
  subject: string
  difficulty: string
  grade: string
  totalHours: number
  lessonDuration: number
  startDate: string
  location: string
  locationInfo: any
  budgetRange: string
  teacherGender: string
  teacherExperience: string
  learningGoals: string
  difficulties: string
  additionalRequirements: string
  contactName: string
  contactPhone: string
  status: 'active' | 'draft' | 'completed' | 'cancelled'
  createdAt: string
  updatedAt: string
  studentId: number
}

// 模拟需求列表数据
let mockRequirements: Requirement[] = [
  {
    id: 1,
    title: '高中数学一对一辅导',
    subject: 'math',
    difficulty: 'advanced',
    grade: 'grade_11',
    totalHours: 20,
    lessonDuration: 90,
    startDate: '2024-08-15',
    location: '北京市海淀区中关村南大街5号',
    locationInfo: {
      address: '北京市海淀区中关村南大街5号',
      distance: 2.5
    },
    budgetRange: '200-300',
    teacherGender: 'any',
    teacherExperience: '3-5',
    learningGoals: '提高高考数学成绩，掌握函数、几何等难点知识',
    difficulties: '函数部分理解困难，做题速度慢',
    additionalRequirements: '有高考教学经验，熟悉全国卷考试大纲',
    contactName: '张先生',
    contactPhone: '13800138001',
    status: 'active',
    createdAt: '2024-08-01T10:00:00Z',
    updatedAt: '2024-08-01T10:00:00Z',
    studentId: mockUser.id
  },
  {
    id: 2,
    title: '英语口语提升',
    subject: 'english',
    difficulty: 'intermediate',
    grade: 'adult',
    totalHours: 15,
    lessonDuration: 60,
    startDate: '2024-08-20',
    location: '上海市浦东新区张江高科技园区',
    locationInfo: {
      address: '上海市浦东新区张江高科技园区',
      distance: 3.2
    },
    budgetRange: '150-200',
    teacherGender: 'female',
    teacherExperience: '1-2',
    learningGoals: '提高日常英语口语能力，能够进行流畅的日常交流',
    difficulties: '口语表达不流畅，词汇量不足',
    additionalRequirements: '有外教经验，发音标准',
    contactName: '李女士',
    contactPhone: '13900139001',
    status: 'draft',
    createdAt: '2024-08-02T14:30:00Z',
    updatedAt: '2024-08-02T14:30:00Z',
    studentId: mockUser.id
  }
]

// 生成唯一ID
let nextId = mockRequirements.length > 0 ? Math.max(...mockRequirements.map(r => r.id)) + 1 : 1

// 需求API模拟实现
export const requirementAPI = {
  // 创建需求（发布需求）
  createRequirement: async (data: Omit<Requirement, 'id' | 'createdAt' | 'updatedAt' | 'studentId'>): Promise<Requirement> => {
    await delay(500) // 模拟网络延迟
    
    const newRequirement: Requirement = {
      ...data,
      id: nextId++,
      status: 'active',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      studentId: mockUser.id
    }
    
    mockRequirements.push(newRequirement)
    
    ElMessage.success('需求发布成功！我们将为您匹配合适的教师。')
    
    return newRequirement
  },
  
  // 保存需求草稿
  saveDraft: async (data: Omit<Requirement, 'id' | 'createdAt' | 'updatedAt' | 'studentId'>): Promise<Requirement> => {
    await delay(300) // 模拟网络延迟
    
    const newDraft: Requirement = {
      ...data,
      id: nextId++,
      status: 'draft',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      studentId: mockUser.id
    }
    
    mockRequirements.push(newDraft)
    
    ElMessage.success('草稿保存成功')
    
    return newDraft
  },
  
  // 获取需求列表（可选）
  getRequirementList: async (params?: { page?: number, pageSize?: number, status?: string }): Promise<{ list: Requirement[], total: number }> => {
    await delay(200) // 模拟网络延迟
    
    const page = params?.page || 1
    const pageSize = params?.pageSize || 10
    
    // 过滤状态
    let filteredRequirements = mockRequirements
    if (params?.status) {
      filteredRequirements = mockRequirements.filter(req => req.status === params.status)
    }
    
    // 分页
    const startIndex = (page - 1) * pageSize
    const endIndex = startIndex + pageSize
    const paginatedRequirements = filteredRequirements.slice(startIndex, endIndex)
    
    return {
      list: paginatedRequirements,
      total: filteredRequirements.length
    }
  },
  
  // 获取需求详情（可选）
  getRequirementDetail: async (id: number): Promise<Requirement | null> => {
    await delay(200) // 模拟网络延迟
    
    const requirement = mockRequirements.find(req => req.id === id)
    return requirement || null
  },
  
  // 更新需求（可选）
  updateRequirement: async (id: number, data: Partial<Omit<Requirement, 'id' | 'createdAt' | 'studentId'>>): Promise<Requirement | null> => {
    await delay(400) // 模拟网络延迟
    
    const index = mockRequirements.findIndex(req => req.id === id)
    if (index === -1) {
      ElMessage.error('需求不存在')
      return null
    }
    
    mockRequirements[index] = {
      ...mockRequirements[index],
      ...data,
      updatedAt: new Date().toISOString()
    }
    
    ElMessage.success('需求更新成功')
    return mockRequirements[index]
  },
  
  // 删除需求（可选）
  deleteRequirement: async (id: number): Promise<boolean> => {
    await delay(300) // 模拟网络延迟
    
    const index = mockRequirements.findIndex(req => req.id === id)
    if (index === -1) {
      ElMessage.error('需求不存在')
      return false
    }
    
    mockRequirements.splice(index, 1)
    ElMessage.success('需求删除成功')
    return true
  }
}