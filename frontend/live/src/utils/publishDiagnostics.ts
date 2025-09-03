/**
 * 推流API诊断工具
 * 用于详细诊断推流API的问题
 */

import { publishAPI, type PublishInfo, type StreamSettings } from '@/api/publish'

// 诊断结果类型
interface DiagnosticResult {
  success: boolean
  message: string
  data?: any
  error?: any
}

// 诊断步骤类型
interface DiagnosticStep {
  name: string
  description: string
  execute: () => Promise<DiagnosticResult>
}

export class PublishDiagnostics {
  private roomId: string
  private streamSettings: StreamSettings
  
  constructor(roomId: string = '123456') {
    this.roomId = roomId
    this.streamSettings = {
      resolution: '1280x720',
      bitrate: 2000,
      frame_rate: 30,
      audio_bitrate: 128
    }
  }
  
  // 设置房间ID
  setRoomId(roomId: string) {
    this.roomId = roomId
  }
  
  // 设置推流设置
  setStreamSettings(settings: Partial<StreamSettings>) {
    this.streamSettings = { ...this.streamSettings, ...settings }
  }
  
  // 诊断步骤：检查网络连接
  private async checkNetwork(): Promise<DiagnosticResult> {
    try {
      console.log('检查网络连接...')
      // 简单的网络检查
      const response = await fetch('/api/v1/live/publish/health', { method: 'HEAD' })
      return {
        success: true,
        message: '网络连接正常',
        data: { status: response.status }
      }
    } catch (error) {
      return {
        success: false,
        message: '网络连接异常',
        error: error
      }
    }
  }
  
  // 诊断步骤：获取推流信息
  private async getPublishInfo(): Promise<DiagnosticResult> {
    try {
      console.log(`获取房间 ${this.roomId} 的推流信息...`)
      const response = await publishAPI.getPublishInfo(this.roomId)
      return {
        success: true,
        message: '获取推流信息成功',
        data: response
      }
    } catch (error: any) {
      return {
        success: false,
        message: '获取推流信息失败',
        error: {
          message: error.message,
          status: error.response?.status,
          data: error.response?.data
        }
      }
    }
  }
  
  // 诊断步骤：获取推流状态
  private async getPublishStatus(): Promise<DiagnosticResult> {
    try {
      console.log(`获取房间 ${this.roomId} 的推流状态...`)
      const response = await publishAPI.getPublishStatus(this.roomId)
      return {
        success: true,
        message: '获取推流状态成功',
        data: response
      }
    } catch (error: any) {
      return {
        success: false,
        message: '获取推流状态失败',
        error: {
          message: error.message,
          status: error.response?.status,
          data: error.response?.data
        }
      }
    }
  }
  
  // 诊断步骤：开始推流
  private async startPublish(): Promise<DiagnosticResult> {
    try {
      console.log(`开始房间 ${this.roomId} 的推流...`)
      const response = await publishAPI.startPublish(this.roomId, this.streamSettings)
      return {
        success: true,
        message: '开始推流成功',
        data: response
      }
    } catch (error: any) {
      return {
        success: false,
        message: '开始推流失败',
        error: {
          message: error.message,
          status: error.response?.status,
          data: error.response?.data
        }
      }
    }
  }
  
  // 诊断步骤：停止推流
  private async stopPublish(): Promise<DiagnosticResult> {
    try {
      console.log(`停止房间 ${this.roomId} 的推流...`)
      const response = await publishAPI.stopPublish(this.roomId)
      return {
        success: true,
        message: '停止推流成功',
        data: response
      }
    } catch (error: any) {
      return {
        success: false,
        message: '停止推流失败',
        error: {
          message: error.message,
          status: error.response?.status,
          data: error.response?.data
        }
      }
    }
  }
  
  // 诊断步骤：设备测试
  private async testDevice(): Promise<DiagnosticResult> {
    try {
      console.log(`测试房间 ${this.roomId} 的设备...`)
      const response = await publishAPI.testDevice(this.roomId, {
        device_type: 'camera',
        test_duration: 5
      })
      return {
        success: true,
        message: '设备测试成功',
        data: response
      }
    } catch (error: any) {
      return {
        success: false,
        message: '设备测试失败',
        error: {
          message: error.message,
          status: error.response?.status,
          data: error.response?.data
        }
      }
    }
  }
  
  // 获取所有诊断步骤
  private getDiagnosticSteps(): DiagnosticStep[] {
    return [
      {
        name: 'network',
        description: '网络连接检查',
        execute: () => this.checkNetwork()
      },
      {
        name: 'getInfo',
        description: '获取推流信息',
        execute: () => this.getPublishInfo()
      },
      {
        name: 'getStatus',
        description: '获取推流状态',
        execute: () => this.getPublishStatus()
      },
      {
        name: 'start',
        description: '开始推流',
        execute: () => this.startPublish()
      },
      {
        name: 'stop',
        description: '停止推流',
        execute: () => this.stopPublish()
      },
      {
        name: 'device',
        description: '设备测试',
        execute: () => this.testDevice()
      }
    ]
  }
  
  // 运行单个诊断步骤
  async runStep(stepName: string): Promise<DiagnosticResult> {
    const steps = this.getDiagnosticSteps()
    const step = steps.find(s => s.name === stepName)
    
    if (!step) {
      return {
        success: false,
        message: `未找到诊断步骤: ${stepName}`
      }
    }
    
    console.log(`运行诊断步骤: ${step.description}`)
    return await step.execute()
  }
  
  // 运行所有诊断步骤
  async runAll(): Promise<DiagnosticResult[]> {
    console.log('开始运行所有推流API诊断步骤...')
    const steps = this.getDiagnosticSteps()
    const results: DiagnosticResult[] = []
    
    for (const step of steps) {
      console.log(`\n--- ${step.description} ---`)
      try {
        const result = await step.execute()
        results.push(result)
        console.log(result.success ? '✓ 成功' : '✗ 失败')
      } catch (error) {
        const result: DiagnosticResult = {
          success: false,
          message: `执行步骤时发生异常: ${step.description}`,
          error: error
        }
        results.push(result)
        console.log('✗ 异常')
      }
    }
    
    console.log('\n--- 诊断完成 ---')
    return results
  }
  
  // 格式化诊断结果
  formatResults(results: DiagnosticResult[]): string {
    let output = '推流API诊断结果:\n\n'
    
    results.forEach((result, index) => {
      output += `${index + 1}. ${result.message}\n`
      if (result.data) {
        output += `   数据: ${JSON.stringify(result.data, null, 2)}\n`
      }
      if (result.error) {
        output += `   错误: ${JSON.stringify(result.error, null, 2)}\n`
      }
      output += '\n'
    })
    
    const successCount = results.filter(r => r.success).length
    output += `总计: ${successCount}/${results.length} 个步骤成功\n`
    
    return output
  }
}

// 创建默认诊断实例
export const publishDiagnostics = new PublishDiagnostics()

// 导出诊断函数
export const diagnosePublishAPI = async (roomId?: string) => {
  if (roomId) {
    publishDiagnostics.setRoomId(roomId)
  }
  
  const results = await publishDiagnostics.runAll()
  console.log(publishDiagnostics.formatResults(results))
  return results
}

export default PublishDiagnostics