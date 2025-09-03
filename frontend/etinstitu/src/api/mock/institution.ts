import type { 
  ApiResponse, 
  PageResponse, 
  Institution, 
  InstitutionQueryParams, 
  InstitutionStatistics,
  Review
} from '@/types/api'

// 机构模拟数据生成器

// 生成模拟机构数据
export function generateMockInstitution(id: number, isHot: boolean = false, isRecommended: boolean = false): Institution {
  const types = ['training', 'education', 'consulting', 'international', 'language', 'art', 'vocational']
  const levels = ['primary', 'intermediate', 'advanced', 'special']
  const scales = ['small', 'medium', 'large', 'superLarge']
  const statuses = ['normal', 'suspended', 'upcoming', 'closed']
  
  const type = types[Math.floor(Math.random() * types.length)]
  const level = levels[Math.floor(Math.random() * levels.length)]
  const scale = scales[Math.floor(Math.random() * scales.length)]
  const status = statuses[Math.floor(Math.random() * statuses.length)]
  
  return {
    id,
    name: `${getTypeLabel(type)}${id}${getRandomName()}`,
    shortName: `${getTypeLabel(type)}${id}`,
    type,
    level,
    phone: `13${Math.floor(Math.random() * 100000000).toString().padStart(8, '0')}`,
    email: `contact@edu${id}.com`,
    website: `https://www.edu${id}.com`,
    establishmentYear: 2010 + Math.floor(Math.random() * 14),
    scale,
    status,
    province: '广东省',
    city: '深圳市',
    district: '南山区',
    street: '科技园路',
    address: `广东省深圳市南山区科技园路${Math.floor(Math.random() * 100) + 1}号`,
    longitude: 114.0579 + Math.random() * 0.1 - 0.05,
    latitude: 22.5431 + Math.random() * 0.1 - 0.05,
    description: '这是一家专业的教育培训机构，致力于为学员提供高质量的教育服务，帮助学员实现学业和职业目标。',
    advantages: '师资力量雄厚，教学经验丰富',
    recruitmentScope: '面向全国招生',
    businessLicense: `粤教${Math.floor(Math.random() * 10000000).toString().padStart(7, '0')}`,
    legalPerson: '张三',
    contactPersonPhone: `13${Math.floor(Math.random() * 100000000).toString().padStart(8, '0')}`,
    businessHours: '周一至周五 9:00-18:00',
    coverImage: `https://picsum.photos/seed/cover${id}/1920/600`,
    logo: `https://picsum.photos/seed/logo${id}/200/200`,
    isHot: isHot || Math.random() > 0.8,
    isRecommended: isRecommended || Math.random() > 0.8,
    rating: Math.floor(Math.random() * 20) / 10 + 3.5,
    sortWeight: Math.floor(Math.random() * 100),
    courseCount: Math.floor(Math.random() * 50) + 5,
    reviewCount: Math.floor(Math.random() * 500) + 50,
    teacherCount: Math.floor(Math.random() * 50) + 10,
    studentCount: Math.floor(Math.random() * 5000) + 1000,
    createdAt: new Date(Date.now() - Math.random() * 365 * 24 * 60 * 60 * 1000).toISOString(),
    updatedAt: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString()
  }
}

// 生成模拟机构列表数据
export function generateMockInstitutionList(params?: InstitutionQueryParams): ApiResponse<PageResponse<Institution>> {
  const pageNum = params?.pageNum || 1
  const pageSize = params?.pageSize || 20
  const total = 100
  
  const institutions: Institution[] = []
  for (let i = 1; i <= pageSize; i++) {
    const id = (pageNum - 1) * pageSize + i
    institutions.push(generateMockInstitution(id))
  }
  
  // 应用简单的筛选逻辑
  let filteredInstitutions = [...institutions]
  
  if (params?.name) {
    const keyword = params.name.toLowerCase()
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.name.toLowerCase().includes(keyword) ||
      institution.description.toLowerCase().includes(keyword)
    )
  }
  
  if (params?.type) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.type === params.type
    )
  }
  
  if (params?.status) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.status === params.status
    )
  }
  
  if (params?.minRating !== undefined) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.rating && institution.rating >= params.minRating!
    )
  }
  
  if (params?.province) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.province === params.province
    )
  }
  
  if (params?.city) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.city === params.city
    )
  }
  
  if (params?.district) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.district === params.district
    )
  }
  
  if (params?.isHot !== undefined) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.isHot === params.isHot
    )
  }
  
  if (params?.isRecommended !== undefined) {
    filteredInstitutions = filteredInstitutions.filter(institution => 
      institution.isRecommended === params.isRecommended
    )
  }
  
  // 简单排序
  if (params?.sortBy) {
    const sortBy = params.sortBy
    const sortOrder = params.sortOrder || 'asc'
    
    filteredInstitutions.sort((a, b) => {
      let compareResult = 0
      
      if (sortBy === 'rating') {
        compareResult = (a.rating || 0) - (b.rating || 0)
      } else if (sortBy === 'courseCount') {
        compareResult = (a.courseCount || 0) - (b.courseCount || 0)
      } else if (sortBy === 'teacherCount') {
        compareResult = (a.teacherCount || 0) - (b.teacherCount || 0)
      } else if (sortBy === 'studentCount') {
        compareResult = (a.studentCount || 0) - (b.studentCount || 0)
      } else if (sortBy === 'sortWeight') {
        compareResult = (a.sortWeight || 0) - (b.sortWeight || 0)
      } else if (sortBy === 'distance' && a.distance !== undefined && b.distance !== undefined) {
        compareResult = a.distance - b.distance
      } else if (sortBy === 'createdAt' && a.createdAt && b.createdAt) {
        compareResult = new Date(a.createdAt).getTime() - new Date(b.createdAt).getTime()
      }
      
      return sortOrder === 'desc' ? -compareResult : compareResult
    })
  }
  
  return {
    success: true,
    code: 200,
    message: 'success',
    data: {
      list: filteredInstitutions,
      total,
      pageNum,
      pageSize,
      totalPages: Math.ceil(total / pageSize)
    }
  }
}

// 生成模拟机构详情数据
export function generateMockInstitutionDetail(): Institution {
  const mockInstitution: Institution = {
    id: 1,
    name: '深圳卓越教育培训中心',
    shortName: '卓越教育',
    type: 'training',
    level: 'advanced',
    phone: '0755-88888888',
    email: 'contact@zhuoyue.com',
    website: 'https://www.zhuoyue.com',
    establishmentYear: 2015,
    scale: 'large',
    status: 'normal',
    province: '广东省',
    city: '深圳市',
    district: '南山区',
    street: '科技园路',
    address: '广东省深圳市南山区科技园路88号',
    longitude: 114.0579,
    latitude: 22.5431,
    description: '深圳卓越教育培训中心成立于2015年，是一家专业的教育培训机构。我们致力于为学员提供高质量的教育服务，帮助学员实现学业和职业目标。\n\n我们的优势：\n1. 师资力量雄厚：拥有来自知名高校和企业的专业教师\n2. 课程体系完善：涵盖多个学科领域，满足不同学员需求\n3. 教学方法先进：采用现代化的教学理念和方法\n4. 学习环境优越：提供舒适的学习环境和先进的教学设备\n5. 服务态度良好：以学员为中心，提供贴心周到的服务',
    advantages: '师资力量雄厚，教学经验丰富，课程体系完善，教学方法先进',
    recruitmentScope: '面向全国招生，重点服务珠三角地区',
    businessLicense: '粤教20230001',
    legalPerson: '李卓越',
    contactPersonPhone: '13800138000',
    businessHours: '周一至周日 8:00-22:00',
    coverImage: 'https://picsum.photos/seed/cover1/1920/600',
    logo: 'https://picsum.photos/seed/logo1/200/200',
    isHot: true,
    isRecommended: true,
    rating: 4.8,
    sortWeight: 95,
    courseCount: 25,
    reviewCount: 1280,
    teacherCount: 35,
    studentCount: 3200,
    createdAt: '2015-03-15T00:00:00.000Z',
    updatedAt: '2024-01-15T10:30:00.000Z'
  }
  
  return mockInstitution
}

// 生成模拟评价数据
export function generateMockReviews(count = 5): Review[] {
  const mockData: Review[] = []
  const mockNames = ['张学员', '李学员', '王学员', '赵学员', '孙学员', '周学员', '吴学员', '郑学员']
  const mockContents = [
    '老师讲课很生动，知识点讲解得很清楚，收获很大！',
    '课程安排合理，学习进度适中，很适合我的学习节奏。',
    '教学质量很高，老师很负责任，推荐给其他同学。',
    '学习环境很好，设备齐全，学习氛围浓厚。',
    '课程内容实用，对工作很有帮助，性价比很高。',
    '老师经验丰富，教学方法多样，学习效果很好。',
    '服务态度很好，有问题及时解答，很满意。',
    '课程设置科学，循序渐进，适合不同基础的学生。'
  ]
  
  for (let i = 0; i < count; i++) {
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

// 生成模拟附近机构数据
export function generateMockNearbyInstitutions(): Institution[] {
  const mockData: Institution[] = []
  const mockNames = [
    '新东方', '学而思', '好未来', '猿辅导', '作业帮', '掌门1对1', 'VIPKID', '51Talk'
  ]
  
  // 模拟当前位置（北京）
  const currentLat = 39.9042
  const currentLng = 116.4074
  
  for (let i = 0; i < 10; i++) {
    const distance = Math.floor(Math.random() * 5000) + 500 // 500-5500米
    
    mockData.push({
      id: i + 200,
      name: mockNames[i % mockNames.length] + '分校',
      shortName: mockNames[i % mockNames.length],
      type: 'training',
      level: 'advanced',
      phone: `010-${Math.floor(Math.random() * 10000000).toString().padStart(7, '0')}`,
      email: `contact@${mockNames[i % mockNames.length].toLowerCase()}.com`,
      website: `https://www.${mockNames[i % mockNames.length].toLowerCase()}.com`,
      establishmentYear: 2010 + Math.floor(Math.random() * 14),
      scale: 'large',
      status: 'normal',
      province: '北京市',
      city: '北京市',
      district: '海淀区',
      street: '中关村大街',
      address: `北京市海淀区${mockNames[i % mockNames.length]}路${i + 100}号`,
      longitude: currentLng + (Math.random() - 0.5) * 0.01,
      latitude: currentLat + (Math.random() - 0.5) * 0.01,
      description: '专业的教育培训机构，提供优质的教育服务。',
      advantages: '师资力量雄厚，教学经验丰富',
      recruitmentScope: '面向全国招生',
      businessLicense: `京教${Math.floor(Math.random() * 10000000).toString().padStart(7, '0')}`,
      legalPerson: '张老师',
      contactPersonPhone: `13${Math.floor(Math.random() * 100000000).toString().padStart(8, '0')}`,
      businessHours: '周一至周日 9:00-21:00',
      coverImage: `https://picsum.photos/seed/nearby${i}/800/400`,
      logo: `https://picsum.photos/seed/logo${i}/150/150`,
      isHot: Math.random() > 0.7,
      isRecommended: Math.random() > 0.7,
      rating: Math.floor(Math.random() * 20) / 10 + 3.5,
      sortWeight: Math.floor(Math.random() * 100),
      courseCount: Math.floor(Math.random() * 50) + 5,
      reviewCount: Math.floor(Math.random() * 500) + 50,
      teacherCount: Math.floor(Math.random() * 50) + 10,
      studentCount: Math.floor(Math.random() * 5000) + 1000,
      distance,
      createdAt: new Date(Date.now() - Math.random() * 365 * 24 * 60 * 60 * 1000).toISOString(),
      updatedAt: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString()
    })
  }
  
  // 按距离排序
  mockData.sort((a, b) => {
    return (a.distance || 0) - (b.distance || 0)
  })
  
  return mockData
}

// 获取机构类型标签
function getTypeLabel(type: string): string {
  const typeMap: Record<string, string> = {
    training: '培训',
    education: '教育',
    consulting: '咨询',
    international: '国际',
    language: '语言',
    art: '艺术',
    vocational: '职业'
  }
  return typeMap[type] || type
}

// 获取随机机构名称后缀
function getRandomName(): string {
  const names = ['机构', '培训中心', '学习中心', '书院', '学院', '培训班', '学堂', '研修院']
  return names[Math.floor(Math.random() * names.length)]
}
