// 位置相关接口的模拟数据
import type {
  LocationInfo,
  DistanceInfo,
  LocationValidationResult,
  PopularArea,
  Point,
  CalculateDistanceParams,
  ValidateCheckinParams,
  SearchNearbyParams
} from '@/api/location'

// 延迟函数
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms))

// 模拟地理位置数据
const mockLocations = {
  beijing: {
    address: '北京市海淀区中关村大街1号',
    latitude: 39.9042,
    longitude: 116.4074,
    district: '海淀区',
    city: '北京市',
    province: '北京市'
  },
  shanghai: {
    address: '上海市黄浦区南京东路100号',
    latitude: 31.2304,
    longitude: 121.4737,
    district: '黄浦区',
    city: '上海市',
    province: '上海市'
  },
  guangzhou: {
    address: '广州市天河区天河路200号',
    latitude: 23.1291,
    longitude: 113.2644,
    district: '天河区',
    city: '广州市',
    province: '广东省'
  }
}

// 模拟热门地区
const mockPopularAreas: PopularArea[] = [
  {
    id: '1',
    name: '中关村软件园',
    address: '北京市海淀区东北旺西路8号',
    latitude: 39.9942,
    longitude: 116.3044,
    count: 156,
    type: 'teaching'
  },
  {
    id: '2',
    name: '清华大学',
    address: '北京市海淀区清华园1号',
    latitude: 40.0021,
    longitude: 116.3256,
    count: 89,
    type: 'teaching'
  },
  {
    id: '3',
    name: '北京大学',
    address: '北京市海淀区颐和园路5号',
    latitude: 39.9911,
    longitude: 116.3059,
    count: 124,
    type: 'teaching'
  },
  {
    id: '4',
    name: '人民大学',
    address: '北京市海淀区中关村大街59号',
    latitude: 39.9683,
    longitude: 116.3190,
    count: 78,
    type: 'teaching'
  }
]

// 模拟任务数据
const mockTasks = [
  { id: 1, title: '高中数学家教', subject: '数学', price: 200, type: 'tasks' },
  { id: 2, title: '初中英语辅导', subject: '英语', price: 150, type: 'tasks' },
  { id: 3, title: '小学语文辅导', subject: '语文', price: 120, type: 'tasks' },
  { id: 4, title: '物理竞赛辅导', subject: '物理', price: 300, type: 'tasks' }
]

// 模拟教师数据
const mockTeachers = [
  { id: 1, name: '张老师', subject: '数学', rating: 4.8, experience: 5, type: 'teachers' },
  { id: 2, name: '李老师', subject: '英语', rating: 4.9, experience: 8, type: 'teachers' },
  { id: 3, name: '王老师', subject: '物理', rating: 4.7, experience: 6, type: 'teachers' }
]

// 计算两点间距离（简化版）
const calculateSimpleDistance = (lat1: number, lng1: number, lat2: number, lng2: number) => {
  const R = 6371000 // 地球半径（米）
  const dLat = (lat2 - lat1) * Math.PI / 180
  const dLng = (lng2 - lng1) * Math.PI / 180
  const a = Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(lat1 * Math.PI / 180) * Math.cos(lat2 * Math.PI / 180) *
    Math.sin(dLng / 2) * Math.sin(dLng / 2)
  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a))
  return R * c
}

// 模拟位置API
export const locationAPIMock = {
  // 地址解析为坐标
  geocode: async (address: string): Promise<LocationInfo> => {
    await delay(500)
    
    // 根据地址关键词返回不同位置
    if (address.includes('北京')) {
      return mockLocations.beijing
    } else if (address.includes('上海')) {
      return mockLocations.shanghai
    } else if (address.includes('广州')) {
      return mockLocations.guangzhou
    } else {
      return {
        address: address,
        latitude: 39.9042 + (Math.random() - 0.5) * 0.01,
        longitude: 116.4074 + (Math.random() - 0.5) * 0.01,
        district: '模拟区域',
        city: '模拟城市',
        province: '模拟省份'
      }
    }
  },

  // 坐标解析为地址
  reverseGeocode: async (lat: number, lng: number): Promise<LocationInfo> => {
    await delay(400)
    
    // 根据坐标范围返回不同地址
    if (lat > 39 && lat < 41 && lng > 115 && lng < 117) {
      return mockLocations.beijing
    } else if (lat > 30 && lat < 32 && lng > 120 && lng < 122) {
      return mockLocations.shanghai
    } else if (lat > 22 && lat < 24 && lng > 112 && lng < 114) {
      return mockLocations.guangzhou
    } else {
      return {
        address: `模拟地址(${lat.toFixed(4)}, ${lng.toFixed(4)})`,
        latitude: lat,
        longitude: lng,
        district: '模拟区域',
        city: '模拟城市',
        province: '模拟省份'
      }
    }
  },

  // 计算距离
  calculateDistance: async (data: CalculateDistanceParams): Promise<DistanceInfo> => {
    await delay(600)
    
    const distance = calculateSimpleDistance(
      data.origin.lat,
      data.origin.lng,
      data.destination.lat,
      data.destination.lng
    )
    
    // 根据出行方式计算不同时间
    let duration = 0
    switch (data.mode) {
      case 'driving':
        duration = Math.round(distance / 500 * 60) // 假设平均速度30km/h
        break
      case 'walking':
        duration = Math.round(distance / 80 * 60) // 假设步行速度5km/h
        break
      case 'bicycling':
        duration = Math.round(distance / 200 * 60) // 假设骑行速度12km/h
        break
      case 'transit':
        duration = Math.round(distance / 300 * 60) // 假设公交速度18km/h
        break
    }
    
    return {
      distance: Math.round(distance),
      duration: duration,
      route: [
        { lat: data.origin.lat, lng: data.origin.lng },
        { lat: data.destination.lat, lng: data.destination.lng }
      ]
    }
  },

  // 验证签到位置
  validateCheckin: async (data: ValidateCheckinParams): Promise<LocationValidationResult> => {
    await delay(300)
    
    const distance = calculateSimpleDistance(
      data.current_location.lat,
      data.current_location.lng,
      data.expected_location.lat,
      data.expected_location.lng
    )
    
    const isValid = distance <= 100 // 100米内认为有效
    
    return {
      is_valid: isValid,
      distance: Math.round(distance),
      threshold: 100,
      message: isValid ? '签到成功' : '距离过远，签到失败'
    }
  },

  // 搜索附近
  searchNearby: async (params: SearchNearbyParams) => {
    await delay(700)
    
    const { location, radius, type } = params
    
    // 根据搜索类型返回不同数据
    let results = []
    
    switch (type) {
      case 'tasks':
        results = mockTasks.map(task => ({
          id: task.id,
          title: task.title,
          subject: task.subject,
          price: task.price,
          distance: Math.round(Math.random() * radius),
          type: 'tasks'
        }))
        break
      case 'teachers':
        results = mockTeachers.map(teacher => ({
          id: teacher.id,
          name: teacher.name,
          subject: teacher.subject,
          rating: teacher.rating,
          experience: teacher.experience,
          distance: Math.round(Math.random() * radius),
          type: 'teachers'
        }))
        break
      default:
        results = [
          ...mockTasks.map(task => ({
            id: task.id,
            title: task.title,
            subject: task.subject,
            price: task.price,
            distance: Math.round(Math.random() * radius),
            type: 'tasks'
          })),
          ...mockTeachers.map(teacher => ({
            id: teacher.id,
            name: teacher.name,
            subject: teacher.subject,
            rating: teacher.rating,
            experience: teacher.experience,
            distance: Math.round(Math.random() * radius),
            type: 'teachers'
          }))
        ]
    }
    
    // 按距离排序
    results.sort((a, b) => a.distance - b.distance)
    
    return {
      list: results.slice(0, 20),
      total: results.length
    }
  },

  // 获取热门地区
  getPopularAreas: async () => {
    await delay(300)
    return {
      list: mockPopularAreas,
      total: mockPopularAreas.length
    }
  }
}

// 导出默认实例
export default locationAPIMock