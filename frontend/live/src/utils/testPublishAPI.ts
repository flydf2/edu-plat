/**
 * 推流API测试工具
 * 用于验证推流API是否正常工作
 */

import { publishAPI } from '@/api/publish'

// 测试房间ID
const TEST_ROOM_ID = '123456'

export const testPublishAPI = async () => {
  console.log('开始测试推流API...')
  
  try {
    // 1. 测试获取推流信息
    console.log('1. 测试获取推流信息...')
    const infoResponse = await publishAPI.getPublishInfo(TEST_ROOM_ID)
    console.log('获取推流信息成功:', infoResponse)
    
    // 2. 测试获取推流状态
    console.log('2. 测试获取推流状态...')
    const statusResponse = await publishAPI.getPublishStatus(TEST_ROOM_ID)
    console.log('获取推流状态成功:', statusResponse)
    
    // 3. 测试设备测试
    console.log('3. 测试设备测试...')
    const deviceResponse = await publishAPI.testDevice(TEST_ROOM_ID, {
      device_type: 'camera',
      test_duration: 5
    })
    console.log('设备测试成功:', deviceResponse)
    
    console.log('所有API测试通过!')
    return true
  } catch (error) {
    console.error('API测试失败:', error)
    return false
  }
}

// 如果直接运行此文件，则执行测试
if (import.meta.url === new URL('', import.meta.url).href) {
  testPublishAPI()
}