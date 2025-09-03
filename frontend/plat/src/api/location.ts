import request from '@/utils/request'

// 地点类型枚举
export enum LocationType {
  TASKS = 'tasks',
  TEACHERS = 'teachers'
}

// 出行方式枚举
export enum TravelMode {
  DRIVING = 'driving',
  WALKING = 'walking',
  BICYCLING = 'bicycling',
  TRANSIT = 'transit'
}

// 地点信息接口
export interface LocationInfo {
  address: string
  latitude: number
  longitude: number
  district?: string
  city: string
  province: string
}

// 距离信息接口
export interface DistanceInfo {
  distance: number  // 米
  duration: number  // 分钟
  route?: any[]
}

// 位置验证结果接口
export interface LocationValidationResult {
  is_valid: boolean
  distance: number
  message: string
}

// 热门地区接口
export interface PopularArea {
  id: string
  name: string
  address: string
  latitude: number
  longitude: number
  count: number
  type: string
}

// 坐标点接口
export interface Point {
  lat: number
  lng: number
}

// 计算距离参数接口
export interface CalculateDistanceParams {
  origin: Point
  destination: Point
  mode: TravelMode
}

// 验证签到位置参数接口
export interface ValidateCheckinParams {
  current_location: Point
  target_location: Point
  tolerance: number
}

// 搜索附近项目参数接口
export interface SearchNearbyParams {
  lat: number
  lng: number
  radius: number
  type: LocationType
  page: number
  pageSize: number
}

export const locationAPI = {
  // 地址解析为坐标
  geocode: (address: string) => {
    return request<LocationInfo>({
      url: '/api/v1/location/geocode',
      method: 'get',
      params: { address }
    })
  },

  // 坐标解析为地址
  reverseGeocode: (lat: number, lng: number) => {
    return request<LocationInfo>({
      url: '/api/v1/location/reverse-geocode',
      method: 'get',
      params: { lat, lng }
    })
  },

  // 计算距离
  calculateDistance: (data: CalculateDistanceParams) => {
    return request<DistanceInfo>({
      url: '/api/v1/location/distance',
      method: 'post',
      data
    })
  },

  // 验证签到位置
  validateCheckin: (data: ValidateCheckinParams) => {
    return request<LocationValidationResult>({
      url: '/api/v1/location/validate-checkin',
      method: 'post',
      data
    })
  },

  // 搜索附近的任务/教师
  searchNearby: (params: SearchNearbyParams) => {
    return request<{ list: any[], total: number }>({
      url: '/api/v1/location/nearby',
      method: 'get',
      params
    })
  },

  // 获取热门地区
  getPopularAreas: () => {
    return request<{ list: PopularArea[], total: number }>({
      url: '/api/v1/location/popular-areas',
      method: 'get'
    })
  }
}