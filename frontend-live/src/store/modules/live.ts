import { defineStore } from 'pinia'
import { liveAPI, viewerAPI, type LiveRoom, type LiveRoomListParams } from '@/api/live'
import { isDevelopmentMode } from '@/config/app'
import { 
  mockCategories, 
  generateMockLiveRooms, 
  mockSearchResults, 
  mockFilterByCategory, 
  mockFilterByStatus, 
  mockSortRooms 
} from '@/utils/mockData'

interface LiveState {
  // 直播间列表
  liveRooms: LiveRoom[]
  // 当前直播间
  currentRoom: LiveRoom | null
  // 分页信息
  pagination: {
    page: number
    pageSize: number
    total: number
    hasMore: boolean
  }
  // 加载状态
  loading: {
    list: boolean
    detail: boolean
    operation: boolean
  }
  // 搜索参数
  searchParams: LiveRoomListParams
  // 直播分类
  categories: Array<{ label: string, value: string, count: number }>
}

export const useLiveStore = defineStore('live', {
  state: (): LiveState => ({
    liveRooms: [],
    currentRoom: null,
    pagination: {
      page: 1,
      pageSize: 20,
      total: 0,
      hasMore: false
    },
    loading: {
      list: false,
      detail: false,
      operation: false
    },
    searchParams: {
      page: 1,
      page_size: 20,
      status: 'live',
      sort_by: 'viewer_count',
      sort_order: 'desc'
    },
    categories: []
  }),

  getters: {
    // 正在直播的房间
    livingRooms: (state) => state.liveRooms.filter(room => room.status === 'live'),
    
    // 按分类分组的直播间
    roomsByCategory: (state) => {
      const grouped: Record<string, LiveRoom[]> = {}
      state.liveRooms.forEach(room => {
        if (!grouped[room.category]) {
          grouped[room.category] = []
        }
        grouped[room.category].push(room)
      })
      return grouped
    },

    // 热门直播间（按观看人数排序）
    popularRooms: (state) => {
      return [...state.liveRooms]
        .filter(room => room.status === 'live')
        .sort((a, b) => b.viewer_count - a.viewer_count)
        .slice(0, 10)
    },

    // 最新直播间
    latestRooms: (state) => {
      return [...state.liveRooms]
        .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
        .slice(0, 10)
    }
  },

  actions: {
    // 获取直播间列表（开发环境使用模拟数据）
    async fetchLiveRooms(params: LiveRoomListParams = {}) {
      this.loading.list = true
      try {
        const mergedParams = { ...this.searchParams, ...params }
        
        // 开发环境使用模拟数据
        if (isDevelopmentMode()) {
          // 模拟网络延迟
          await new Promise(resolve => setTimeout(resolve, 500))
          
          let mockRooms = generateMockLiveRooms(60)
          
          // 应用筛选
          if (mergedParams.category) {
            mockRooms = mockFilterByCategory(mergedParams.category, mockRooms)
          }
          if (mergedParams.status) {
            mockRooms = mockFilterByStatus(mergedParams.status, mockRooms)
          }
          
          // 应用排序
          if (mergedParams.sort_by) {
            mockRooms = mockSortRooms(mockRooms, mergedParams.sort_by, mergedParams.sort_order)
          }
          
          // 分页处理
          const page = mergedParams.page || 1
          const pageSize = mergedParams.page_size || 20
          const startIndex = (page - 1) * pageSize
          const endIndex = startIndex + pageSize
          const paginatedRooms = mockRooms.slice(startIndex, endIndex)
          
          const mockResponse = {
            list: paginatedRooms,
            total: mockRooms.length,
            page: page,
            page_size: pageSize,
            has_more: endIndex < mockRooms.length
          }
          
          if (mergedParams.page === 1) {
            this.liveRooms = mockResponse.list
          } else {
            this.liveRooms.push(...mockResponse.list)
          }
          
          this.pagination = {
            page: mockResponse.page,
            pageSize: mockResponse.page_size,
            total: mockResponse.total,
            hasMore: mockResponse.has_more
          }
          
          this.searchParams = mergedParams
          return mockResponse
        } else {
          // 生产环境使用真实API
          const response = await liveAPI.getLiveRooms(mergedParams)
          
          // axios响应拦截器已处理数据，直接访问字段
          const data = response as any
          const rooms = data.data?.rooms || []
          const pagination = data.data?.pagination || { page: 1, page_size: 20, total: 0 }
          
          if (mergedParams.page === 1) {
            this.liveRooms = rooms
          } else {
            this.liveRooms.push(...rooms)
          }
          
          this.pagination = {
            page: pagination.page,
            pageSize: pagination.page_size,
            total: pagination.total,
            hasMore: (pagination.page * pagination.page_size) < pagination.total
          }
          
          this.searchParams = mergedParams
          return { list: rooms, ...pagination, has_more: this.pagination.hasMore }
        }
      } catch (error) {
        console.error('获取直播间列表失败:', error)
        throw error
      } finally {
        this.loading.list = false
      }
    },

    // 搜索直播间（开发环境使用模拟数据）
    async searchLiveRooms(keyword: string, params: Omit<LiveRoomListParams, 'keyword'> = {}) {
      this.loading.list = true
      try {
        const mergedParams = { ...this.searchParams, ...params, keyword }
        
        // 开发环境使用模拟数据
        if (isDevelopmentMode()) {
          // 模拟网络延迟
          await new Promise(resolve => setTimeout(resolve, 300))
          
          let mockRooms = generateMockLiveRooms(60)
          
          // 应用搜索
          mockRooms = mockSearchResults(keyword, mockRooms)
          
          // 应用其他筛选
          if (mergedParams.category) {
            mockRooms = mockFilterByCategory(mergedParams.category, mockRooms)
          }
          if (mergedParams.status) {
            mockRooms = mockFilterByStatus(mergedParams.status, mockRooms)
          }
          
          // 应用排序
          if (mergedParams.sort_by) {
            mockRooms = mockSortRooms(mockRooms, mergedParams.sort_by, mergedParams.sort_order)
          }
          
          const mockResponse = {
            list: mockRooms.slice(0, 20), // 默认返回前20个结果
            total: mockRooms.length,
            page: 1,
            page_size: 20,
            has_more: mockRooms.length > 20
          }
          
          this.liveRooms = mockResponse.list
          this.pagination = {
            page: mockResponse.page,
            pageSize: mockResponse.page_size,
            total: mockResponse.total,
            hasMore: mockResponse.has_more
          }
          
          this.searchParams = mergedParams
          return mockResponse
        } else {
          // 生产环境使用真实API
          const response = await liveAPI.searchLiveRooms(keyword, params)
          
          const data = response as any
          const rooms = data.data?.rooms || []
          const pagination = data.data?.pagination || { page: 1, page_size: 20, total: 0 }
          
          this.liveRooms = rooms
          this.pagination = {
            page: pagination.page,
            pageSize: pagination.page_size,
            total: pagination.total,
            hasMore: (pagination.page * pagination.page_size) < pagination.total
          }
          
          this.searchParams = mergedParams
          return { list: rooms, ...pagination, has_more: this.pagination.hasMore }
        }
      } catch (error) {
        console.error('搜索直播间失败:', error)
        throw error
      } finally {
        this.loading.list = false
      }
    },

    // 获取直播间详情（开发环境使用模拟数据）
    async fetchLiveRoomDetail(roomId: string) {
      this.loading.detail = true
      try {
        // 开发环境使用模拟数据
        if (isDevelopmentMode()) {
          // 模拟网络延迟
          await new Promise(resolve => setTimeout(resolve, 800))
          
          // 生成模拟直播间数据
          const mockRooms = generateMockLiveRooms(20)
          const room = mockRooms.find(r => r.room_id === roomId)
          
          if (!room) {
            throw new Error('直播间不存在')
          }
          
          this.currentRoom = room
          return room
        } else {
          // 生产环境使用真实API
          console.log('使用真实API获取直播间详情:', roomId)
          const response = await liveAPI.getLiveRoomDetail(roomId)
          console.log('API响应:', response)
          
          const roomData = (response as any).data
          console.log('提取的房间数据:', roomData)
          
          if (!roomData) {
            throw new Error('服务器返回的数据为空')
          }
          
          this.currentRoom = roomData
          return roomData
        }
      } catch (error) {
        console.error('获取直播间详情失败:', error)
        this.currentRoom = null
        throw error
      } finally {
        this.loading.detail = false
      }
    },

    // 加载更多直播间
    async loadMoreRooms() {
      if (!this.pagination.hasMore || this.loading.list) {
        return
      }
      
      const nextPage = this.pagination.page + 1
      return this.fetchLiveRooms({ ...this.searchParams, page: nextPage })
    },

    // 刷新直播间列表
    async refreshRooms() {
      return this.fetchLiveRooms({ ...this.searchParams, page: 1 })
    },

    // 按分类筛选
    async filterByCategory(category: string) {
      return this.fetchLiveRooms({ 
        ...this.searchParams, 
        category, 
        page: 1 
      })
    },

    // 按状态筛选
    async filterByStatus(status: string) {
      return this.fetchLiveRooms({ 
        ...this.searchParams, 
        status, 
        page: 1 
      })
    },

    // 设置排序
    async setSorting(sortBy: string, sortOrder: 'asc' | 'desc' = 'desc') {
      return this.fetchLiveRooms({ 
        ...this.searchParams, 
        sort_by: sortBy, 
        sort_order: sortOrder,
        page: 1 
      })
    },

    // 获取直播分类（开发环境使用模拟数据）
    async fetchCategories() {
      try {
        // 开发环境使用模拟数据
        if (isDevelopmentMode()) {
          // 模拟网络延迟
          await new Promise(resolve => setTimeout(resolve, 200))
          console.log('使用模拟分类数据:', mockCategories)
          this.categories = mockCategories
          return mockCategories
        } else {
          // 生产环境使用真实API
          const response = await liveAPI.getCategories()
          this.categories = (response as any).data
          return (response as any).data
        }
      } catch (error) {
        console.error('获取直播分类失败:', error)
        // 如果API失败，回退到模拟数据
        console.log('回退到模拟分类数据:', mockCategories)
        this.categories = mockCategories
        return mockCategories
      }
    },

    // 进入直播间
    async joinRoom(roomId: string) {
      this.loading.operation = true
      try {
        await viewerAPI.joinRoom(roomId, { platform: 'web' })
        // 更新观看人数
        if (this.currentRoom && this.currentRoom.room_id === roomId) {
          this.currentRoom.viewer_count += 1
        }
        
        const roomIndex = this.liveRooms.findIndex(room => room.room_id === roomId)
        if (roomIndex !== -1) {
          this.liveRooms[roomIndex].viewer_count += 1
        }
      } catch (error) {
        console.error('进入直播间失败:', error)
        throw error
      } finally {
        this.loading.operation = false
      }
    },

    // 离开直播间
    async leaveRoom(roomId: string) {
      try {
        await viewerAPI.leaveRoom(roomId)
        // 更新观看人数
        if (this.currentRoom && this.currentRoom.room_id === roomId) {
          this.currentRoom.viewer_count = Math.max(0, this.currentRoom.viewer_count - 1)
        }
        
        const roomIndex = this.liveRooms.findIndex(room => room.room_id === roomId)
        if (roomIndex !== -1) {
          this.liveRooms[roomIndex].viewer_count = Math.max(0, this.liveRooms[roomIndex].viewer_count - 1)
        }
      } catch (error) {
        console.error('离开直播间失败:', error)
        throw error
      }
    },

    // 创建直播间
    async createLiveRoom(params: { title: string; description?: string; category: string; tags?: string }) {
      this.loading.operation = true
      try {
        const response = await liveAPI.createLiveRoom(params)
        const newRoom = (response as any).data
        
        // 添加到列表首位
        this.liveRooms.unshift(newRoom)
        this.pagination.total += 1
        
        return newRoom
      } catch (error) {
        console.error('创建直播间失败:', error)
        throw error
      } finally {
        this.loading.operation = false
      }
    },

    // 更新直播间
    async updateLiveRoom(roomId: string, params: { title: string; description?: string; category: string; tags?: string }) {
      this.loading.operation = true
      try {
        const response = await liveAPI.updateLiveRoom(roomId, params)
        const updatedRoom = (response as any).data
        
        // 更新列表中的房间
        const roomIndex = this.liveRooms.findIndex(room => room.room_id === roomId)
        if (roomIndex !== -1) {
          this.liveRooms[roomIndex] = updatedRoom
        }
        
        // 更新当前房间
        if (this.currentRoom && this.currentRoom.room_id === roomId) {
          this.currentRoom = updatedRoom
        }
        
        return updatedRoom
      } catch (error) {
        console.error('更新直播间失败:', error)
        throw error
      } finally {
        this.loading.operation = false
      }
    },

    // 删除直播间
    async deleteLiveRoom(roomId: string) {
      this.loading.operation = true
      try {
        await liveAPI.deleteLiveRoom(roomId)
        
        // 从列表中移除
        const roomIndex = this.liveRooms.findIndex(room => room.room_id === roomId)
        if (roomIndex !== -1) {
          this.liveRooms.splice(roomIndex, 1)
          this.pagination.total -= 1
        }
        
        // 清空当前房间（如果匹配）
        if (this.currentRoom && this.currentRoom.room_id === roomId) {
          this.currentRoom = null
        }
      } catch (error) {
        console.error('删除直播间失败:', error)
        throw error
      } finally {
        this.loading.operation = false
      }
    },

    // 开始直播
    async startLive(roomId: string) {
      this.loading.operation = true
      try {
        const response = await liveAPI.startLive(roomId)
        const updatedRoom = (response as any).data
        
        // 更新房间状态
        this.updateRoomInList(updatedRoom)
        
        return updatedRoom
      } catch (error) {
        console.error('开始直播失败:', error)
        throw error
      } finally {
        this.loading.operation = false
      }
    },

    // 结束直播
    async stopLive(roomId: string) {
      this.loading.operation = true
      try {
        const response = await liveAPI.stopLive(roomId)
        const updatedRoom = (response as any).data
        
        // 更新房间状态
        this.updateRoomInList(updatedRoom)
        
        return updatedRoom
      } catch (error) {
        console.error('结束直播失败:', error)
        throw error
      } finally {
        this.loading.operation = false
      }
    },

    // 暂停直播
    async pauseLive(roomId: string) {
      this.loading.operation = true
      try {
        const response = await liveAPI.pauseLive(roomId)
        const updatedRoom = (response as any).data
        
        // 更新房间状态
        this.updateRoomInList(updatedRoom)
        
        return updatedRoom
      } catch (error) {
        console.error('暂停直播失败:', error)
        throw error
      } finally {
        this.loading.operation = false
      }
    },

    // 获取我的直播间
    async getMyRooms(params: { page?: number; page_size?: number } = {}) {
      this.loading.list = true
      try {
        const response = await liveAPI.getMyRooms(params)
        const data = response as any
        const rooms = data.data?.rooms || []
        const pagination = data.data?.pagination || { page: 1, page_size: 20, total: 0 }
        
        this.liveRooms = rooms
        this.pagination = {
          page: pagination.page,
          pageSize: pagination.page_size,
          total: pagination.total,
          hasMore: (pagination.page * pagination.page_size) < pagination.total
        }
        
        return { list: rooms, ...pagination }
      } catch (error) {
        console.error('获取我的直播间失败:', error)
        throw error
      } finally {
        this.loading.list = false
      }
    },

    // 辅助方法：更新列表中的房间
    updateRoomInList(updatedRoom: LiveRoom) {
      // 更新列表中的房间
      const roomIndex = this.liveRooms.findIndex(room => room.room_id === updatedRoom.room_id)
      if (roomIndex !== -1) {
        this.liveRooms[roomIndex] = updatedRoom
      }
      
      // 更新当前房间
      if (this.currentRoom && this.currentRoom.room_id === updatedRoom.room_id) {
        this.currentRoom = updatedRoom
      }
    },

    // 清空数据
    clearData() {
      this.liveRooms = []
      this.currentRoom = null
      this.pagination = {
        page: 1,
        pageSize: 20,
        total: 0,
        hasMore: false
      }
    },

    // 重置搜索参数
    resetSearchParams() {
      this.searchParams = {
        page: 1,
        page_size: 20,
        status: 'live',
        sort_by: 'viewer_count',
        sort_order: 'desc'
      }
    }
  }
})