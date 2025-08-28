<template>
  <div class="websocket-message-test">
    <div class="test-header">
      <h1>WebSocket消息接收测试</h1>
      <p>用于测试和验证WebSocket观看端点的消息接收情况 (支持V1/V2协议)</p>
    </div>

    <div class="test-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>测试配置</span>
          </template>
          <el-form :model="testConfig" label-width="120px">
            <el-form-item label="房间ID">
            <el-input v-model="testConfig.roomId" placeholder="请输入房间ID" />
          </el-form-item>
          <el-form-item label="协议版本">
            <el-radio-group v-model="testConfig.protocolVersion">
              <el-radio :label="'v1'">V1协议</el-radio>
              <el-radio :label="'v2'">V2协议</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="测试时长(秒)">
            <el-input-number v-model="testConfig.duration" :min="10" :max="300" />
          </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="startTest" :loading="isTesting" :disabled="isTesting">开始测试</el-button>
              <el-button type="danger" @click="stopTest" :disabled="!isTesting">停止测试</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 统计面板 -->
      <div class="stats-panel">
        <el-card>
          <template #header>
            <span>消息统计</span>
          </template>
          <div class="stats-info">
            <el-row :gutter="20">
              <el-col :span="6">
                <div class="stat-item">
                  <div class="stat-value">{{ stats.messageCount }}</div>
                  <div class="stat-label">总消息数</div>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="stat-item">
                  <div class="stat-value">{{ stats.binaryDataCount }}</div>
                  <div class="stat-label">二进制数据</div>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="stat-item">
                  <div class="stat-value">{{ stats.textDataCount }}</div>
                  <div class="stat-label">文本数据</div>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="stat-item">
                  <div class="stat-value">{{ Object.keys(stats.messageTypes).length }}</div>
                  <div class="stat-label">消息类型</div>
                </div>
              </el-col>
            </el-row>
          </div>
        </el-card>
      </div>

      <!-- 消息类型面板 -->
      <div class="message-types-panel">
        <el-card>
          <template #header>
            <span>消息类型统计</span>
          </template>
          <div class="message-types-info">
            <el-table :data="messageTypesData" style="width: 100%" size="small">
              <el-table-column prop="type" label="消息类型" width="180" />
              <el-table-column prop="count" label="数量" width="180" />
              <el-table-column label="百分比">
                <template #default="scope">
                  {{ ((scope.row.count / stats.messageCount) * 100).toFixed(2) }}%
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-card>
      </div>

      <!-- 状态面板 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>测试状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="getTestStatusType()">
              {{ getTestStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>房间ID:</strong> {{ testConfig.roomId }}</p>
          <p><strong>协议版本:</strong> {{ testConfig.protocolVersion }}</p>
          <p><strong>连接状态:</strong> {{ connectionStatus }}</p>
              <p><strong>测试时间:</strong> {{ testTime }}</p>
              <p><strong>剩余时间:</strong> {{ remainingTime }}秒</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 消息面板 -->
      <div class="message-panel">
        <el-card>
          <template #header>
            <span>消息记录</span>
            <el-button size="small" @click="clearMessages" style="float: right;">清空消息</el-button>
          </template>
          <div class="message-container">
            <div 
              v-for="(message, index) in messages" 
              :key="index" 
              :class="['message-item', message.type]"
            >
              <span class="message-time">[{{ message.time }}]</span>
              <span class="message-content">{{ message.content }}</span>
            </div>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { WebSocketMessageTest } from '@/utils/websocketMessageTest.js'

// 响应式数据
const testConfig = reactive({
  roomId: '1756192783_9bf75d38',
  protocolVersion: 'v2', // 默认使用V2协议
  duration: 30 // 秒
})

const isTesting = ref(false)
const connectionStatus = ref('未连接')
const testTime = ref('')
const remainingTime = ref(0)
const messages = ref<Array<{ time: string; content: string; type: 'info' | 'success' | 'error' | 'warn' }>>([])
const stats = reactive({
  messageCount: 0,
  binaryDataCount: 0,
  textDataCount: 0,
  messageTypes: {} as Record<string, number>
})

// WebSocket测试实例
let webSocketTester: WebSocketMessageTest | null = null
let testTimer: number | null = null
let countdownTimer: number | null = null

// 计算属性
const messageTypesData = computed(() => {
  return Object.entries(stats.messageTypes).map(([type, count]) => ({
    type,
    count
  }))
})

// 添加消息
const addMessage = (content: string, type: 'info' | 'success' | 'error' | 'warn' = 'info') => {
  const now = new Date()
  const time = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`
  
  messages.value.push({
    time,
    content,
    type
  })
  
  // 限制消息数量
  if (messages.value.length > 200) {
    messages.value.shift()
  }
  
  console.log(`[${time}] ${content}`)
}

// 清空消息
const clearMessages = () => {
  messages.value = []
}

// 获取测试状态类型
const getTestStatusType = () => {
  if (isTesting.value) {
    return 'success'
  }
  return 'info'
}

// 获取测试状态文本
const getTestStatusText = () => {
  if (isTesting.value) {
    return '测试中'
  }
  return '未测试'
}

// 更新统计信息
const updateStats = () => {
  if (webSocketTester) {
    const statsData = webSocketTester.getStats();
    stats.messageCount = statsData.messageCount;
    stats.binaryDataCount = statsData.binaryDataCount;
    stats.textDataCount = statsData.textDataCount;
    stats.messageTypes = statsData.messageTypes;
  }
}

// 开始测试
const startTest = async () => {
  try {
    if (!testConfig.roomId) {
      addMessage('请输入房间ID', 'error')
      ElMessage.error('请输入房间ID')
      return
    }
    
    isTesting.value = true
    connectionStatus.value = '连接中...'
    testTime.value = new Date().toLocaleString()
    remainingTime.value = testConfig.duration
    addMessage(`开始测试WebSocket消息接收，房间ID: ${testConfig.roomId}，协议版本: ${testConfig.protocolVersion}，测试时长: ${testConfig.duration}秒`)
    
    // 创建WebSocket测试实例
    webSocketTester = new WebSocketMessageTest()
    
    // 连接到观看端点
    await webSocketTester.connect(testConfig.roomId, testConfig.protocolVersion)
    
    connectionStatus.value = '已连接'
    addMessage('WebSocket连接已建立!', 'success')
    ElMessage.success('WebSocket连接已建立!')
    
    // 启动统计更新定时器
    testTimer = window.setInterval(() => {
      updateStats();
    }, 1000);
    
    // 启动倒计时
    countdownTimer = window.setInterval(() => {
      remainingTime.value--;
      if (remainingTime.value <= 0) {
        stopTest();
      }
    }, 1000);
    
    // 设置测试结束定时器
    setTimeout(() => {
      if (isTesting.value) {
        stopTest();
      }
    }, testConfig.duration * 1000);
    
  } catch (error: any) {
    isTesting.value = false
    connectionStatus.value = '连接失败'
    addMessage(`测试失败: ${error.message}`, 'error')
    ElMessage.error(`测试失败: ${error.message}`)
  }
}

// 停止测试
const stopTest = () => {
  try {
    isTesting.value = false
    connectionStatus.value = '已停止'
    
    // 清理定时器
    if (testTimer) {
      clearInterval(testTimer);
      testTimer = null;
    }
    
    if (countdownTimer) {
      clearInterval(countdownTimer);
      countdownTimer = null;
    }
    
    // 断开WebSocket连接
    if (webSocketTester) {
      webSocketTester.disconnect();
      webSocketTester = null;
    }
    
    // 更新最终统计
    updateStats();
    
    addMessage('测试已停止', 'info')
    ElMessage.info('测试已停止')
  } catch (error: any) {
    addMessage(`停止测试失败: ${error.message}`, 'error')
    ElMessage.error(`停止测试失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  stopTest()
})
</script>

<style lang="scss" scoped>
.websocket-message-test {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
  
  .test-header {
    text-align: center;
    margin-bottom: 30px;
    
    h1 {
      color: #1f2937;
      margin-bottom: 8px;
    }
    
    p {
      color: #6b7280;
    }
  }
  
  .test-content {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
    
    .config-panel {
      grid-column: 1 / 3;
    }
    
    .stats-panel {
      grid-column: 1 / 3;
      
      .stats-info {
        .stat-item {
          text-align: center;
          padding: 10px 0;
          
          .stat-value {
            font-size: 24px;
            font-weight: bold;
            color: #667eea;
            margin-bottom: 4px;
          }
          
          .stat-label {
            font-size: 14px;
            color: #6b7280;
          }
        }
      }
    }
    
    .message-types-panel {
      grid-column: 1 / 3;
    }
    
    .status-panel {
      .status-info {
        .el-tag {
          margin-bottom: 16px;
        }
        
        .status-details {
          p {
            margin: 8px 0;
            font-size: 14px;
            
            strong {
              color: #374151;
            }
          }
        }
      }
    }
    
    .message-panel {
      grid-column: 1 / 3;
      
      .message-container {
        max-height: 300px;
        overflow-y: auto;
        background: #1f2937;
        border-radius: 4px;
        padding: 12px;
        
        .message-item {
          margin-bottom: 4px;
          font-family: monospace;
          font-size: 12px;
          color: #e5e7eb;
          
          &.success {
            color: #4ade80;
          }
          
          &.error {
            color: #f87171;
          }
          
          &.warn {
            color: #fbbf24;
          }
          
          .message-time {
            color: #9ca3af;
            margin-right: 8px;
          }
        }
      }
    }
  }
}

@media (max-width: 768px) {
  .websocket-message-test {
    .test-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .stats-panel,
      .message-types-panel,
      .message-panel {
        grid-column: 1;
      }
    }
  }
}
</style>