// 模拟数据生成工具
import type { LiveRoom } from '@/api/live'

// 模拟直播分类
export const mockCategories = [
  { label: '数学', value: '数学', count: 23 },
  { label: '英语', value: '英语', count: 18 },
  { label: '物理', value: '物理', count: 15 },
  { label: '化学', value: '化学', count: 12 },
  { label: '语文', value: '语文', count: 20 },
  { label: '编程', value: '编程', count: 8 },
  { label: '其他', value: '其他', count: 5 }
]

// 模拟主播信息
const mockHosts = [
  { id: 1, name: '张老师', avatar: '/avatars/teacher1.jpg' },
  { id: 2, name: '李老师', avatar: '/avatars/teacher2.jpg' },
  { id: 3, name: '王老师', avatar: '/avatars/teacher3.jpg' },
  { id: 4, name: '刘老师', avatar: '/avatars/teacher4.jpg' },
  { id: 5, name: '陈老师', avatar: '/avatars/teacher5.jpg' },
  { id: 6, name: '杨老师', avatar: '/avatars/teacher6.jpg' },
  { id: 7, name: '赵老师', avatar: '/avatars/teacher7.jpg' },
  { id: 8, name: '周老师', avatar: '/avatars/teacher8.jpg' }
]

// 模拟直播间标题
const mockTitles = [
  '高考数学冲刺班 - 函数专题',
  '英语口语训练 - 日常对话',
  '物理实验课 - 电磁感应',
  '化学基础 - 元素周期表',
  '语文作文 - 议论文写作',
  'Python入门 - 基础语法',
  '历史课堂 - 中国古代史',
  '地理知识 - 地形地貌',
  '生物课程 - 细胞结构',
  '数学竞赛 - 几何证明',
  '英语阅读 - 长难句分析',
  '物理力学 - 牛顿定律',
  '化学实验 - 酸碱反应',
  '语文古诗 - 唐诗宋词',
  'JavaScript进阶 - 异步编程'
]

// 生成随机数
const random = (min: number, max: number) => Math.floor(Math.random() * (max - min + 1)) + min

// 生成随机时间
const randomDate = (start: Date, end: Date) => {
  return new Date(start.getTime() + Math.random() * (end.getTime() - start.getTime()))
}

// 生成模拟直播间数据
export const generateMockLiveRooms = (count: number = 20): LiveRoom[] => {
  const rooms: LiveRoom[] = []
  
  for (let i = 0; i < count; i++) {
    const host = mockHosts[random(0, mockHosts.length - 1)]
    const category = mockCategories[random(0, mockCategories.length - 1)]
    const title = mockTitles[random(0, mockTitles.length - 1)]
    const status = ['live', 'live', 'live', 'idle', 'closed'][random(0, 4)] as any
    
    const createdAt = randomDate(new Date(2024, 0, 1), new Date())
    const startedAt = status === 'live' ? randomDate(new Date(Date.now() - 3600000), new Date()) : undefined
    
    const room: LiveRoom = {
      id: i + 1,
      room_id: `live_${Date.now()}_${i}`,
      user_id: host.id,
      title: title,
      description: `这是一个关于${category.label}的精品课程，适合所有年龄段的学习者。`,
      cover_image: `/covers/live-cover-${random(1, 10)}.jpg`,
      category: category.value,
      tags: generateRandomTags(category.label),
      status: status,
      stream_key: `key_${i}_${Date.now()}`,
      stream_url: status === 'live' ? `rtmp://localhost:1935/live/${i}` : '',
      play_url: status === 'live' ? `http://localhost:8080/hls/${i}.m3u8` : '',
      hls_play_url: status === 'live' ? `http://localhost:8080/hls/${i}.m3u8` : '',
      record_url: '',
      viewer_count: status === 'live' ? random(10, 5000) : 0,
      like_count: random(0, 1000),
      share_count: random(0, 200),
      duration: status === 'live' && startedAt ? Math.floor((Date.now() - startedAt.getTime()) / 1000) : 0,
      max_viewers: status === 'live' ? random(100, 8000) : 0,
      is_recording: status === 'live' ? Math.random() > 0.3 : false,
      is_public: true,
      started_at: startedAt?.toISOString(),
      ended_at: status === 'closed' ? randomDate(startedAt || createdAt, new Date()).toISOString() : undefined,
      created_at: createdAt.toISOString(),
      updated_at: createdAt.toISOString(),
      // 前端展示用的计算属性
      host_name: host.name,
      host_avatar: host.avatar,
      host_id: host.id.toString()
    }
    
    rooms.push(room)
  }
  
  return rooms
}

// 生成随机标签
const generateRandomTags = (category: string): string => {
  const tagPools = {
    '数学': ['高考', '竞赛', '基础', '进阶', '解题技巧'],
    '英语': ['口语', '听力', '阅读', '写作', '语法'],
    '物理': ['力学', '电学', '光学', '热学', '实验'],
    '化学': ['有机', '无机', '实验', '反应', '元素'],
    '语文': ['作文', '古诗', '阅读', '文言文', '现代文'],
    '编程': ['基础', '进阶', '项目', '算法', '框架'],
    '其他': ['基础', '进阶', '实践', '理论', '应用']
  }
  
  const pool = tagPools[category as keyof typeof tagPools] || tagPools['其他']
  const count = random(1, 3)
  const selectedTags: string[] = []
  
  for (let i = 0; i < count; i++) {
    const tag = pool[random(0, pool.length - 1)]
    if (!selectedTags.includes(tag)) {
      selectedTags.push(tag)
    }
  }
  
  return selectedTags.join(',')
}

// 模拟搜索结果
export const mockSearchResults = (keyword: string, allRooms: LiveRoom[]): LiveRoom[] => {
  if (!keyword.trim()) return allRooms
  
  const lowerKeyword = keyword.toLowerCase()
  return allRooms.filter(room => 
    room.title.toLowerCase().includes(lowerKeyword) ||
    (room.host_name && room.host_name.toLowerCase().includes(lowerKeyword)) ||
    room.description.toLowerCase().includes(lowerKeyword) ||
    (room.tags && room.tags.toLowerCase().includes(lowerKeyword))
  )
}

// 模拟分类筛选
export const mockFilterByCategory = (category: string, allRooms: LiveRoom[]): LiveRoom[] => {
  if (!category) return allRooms
  return allRooms.filter(room => room.category === category)
}

// 模拟状态筛选
export const mockFilterByStatus = (status: string, allRooms: LiveRoom[]): LiveRoom[] => {
  if (!status) return allRooms
  return allRooms.filter(room => room.status === status)
}

// 模拟排序
export const mockSortRooms = (rooms: LiveRoom[], sortBy: string, order: 'asc' | 'desc' = 'desc'): LiveRoom[] => {
  const sorted = [...rooms].sort((a, b) => {
    let comparison = 0
    
    switch (sortBy) {
      case 'viewer_count':
        comparison = a.viewer_count - b.viewer_count
        break
      case 'created_at':
        comparison = new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
        break
      case 'started_at':
        const aTime = a.started_at ? new Date(a.started_at).getTime() : 0
        const bTime = b.started_at ? new Date(b.started_at).getTime() : 0
        comparison = aTime - bTime
        break
      default:
        comparison = 0
    }
    
    return order === 'desc' ? -comparison : comparison
  })
  
  return sorted
}