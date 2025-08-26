<template>
  <div class="websocket-message-analyzer">
    <div class="analyzer-header">
      <h1>WebSocket消息分析器</h1>
      <p>用于分析WebSocket观看端点接收到的消息类型和内容</p>
    </div>

    <div class="analyzer-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>分析配置</span>
          </template>
          <el-form :model="config" label-width="120px">
            <el-form-item label="房间ID">
              <el-input v-model="config.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item label="分析时长(秒)">
              <el-input-number v-model="config.duration" :min="10" :max="300" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="startAnalysis" :loading="isAnalyzing" :disabled="isAnalyzing">开始分析</el-button>
              <el-button type="danger" @click="stopAnalysis" :disabled="!isAnalyzing">停止分析</el-button>
              <el-button type="info" @click="clearAnalysis">清空分析</el-button>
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
                  <div class="stat-value">{{ stats.totalMessages }}</div>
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
                  <div class="stat-value">{{ stats.jsonDataCount }}</div>
                  <div class="stat-label">JSON数据</div>
                </div>
              </el-col>
              <el-col :span="6">
                <div class="stat-item">
                  <div class="stat-value">{{ stats.textDataCount }}</div>
                  <div class="stat-label">文本数据</div>
                </div>
              </el-col>
            </el-row>
          </div>
        </el-card>
      </div>

      <!-- 消息类型分布面板 -->
      <div class="message-types-panel">
        <el-card>
          <template #header>
            <span>消息类型分布</span>
          </template>
          <div class="message-types-info">
            <el-table :data="messageTypeData" style="width: 100%" size="small">
              <el-table-column prop="type" label="消息类型" width="180" />
              <el-table-column prop="count" label="数量" width="180" />
              <el-table-column label="百分比">
                <template #default="scope">
                  {{ stats.totalMessages > 0 ? ((scope.row.count / stats.totalMessages) * 100).toFixed(2) : '0.00' }}%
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
            <span>分析状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="getAnalysisStatusType()">
              {{ getAnalysisStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>房间ID:</strong> {{ config.roomId }}</p>
              <p><strong>连接状态:</strong> {{ connectionStatus }}</p>
              <p><strong>分析时间:</strong> {{ analysisTime }}</p>
              <p><strong>剩余时间:</strong> {{ remainingTime }}秒</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 详细分析面板 -->
      <div class="detailed-analysis-panel">
        <el-card>
          <template #header>
            <span>详细分析</span>
          </template>
          <div class="detailed-analysis-info">
            <el-tabs v-model="activeTab">
              <el-tab-pane label="最近消息" name="recent">
                <div class="recent-messages">
                  <div 
                    v-for="(message, index) in recentMessages" 
                    :key="index" 
                    class="message-item"
                  >
                    <div class="message-header">
                      <span class="message-id">[#{{ message.id }}]</span>
                      <span class="message-time">{{ formatTime(message.timestamp) }}</span>
                      <el-tag :type="getMessageTypeTag(message.type)">{{ message.type }}</el-tag>
                      <span v-if="message.size > 0" class="message-size">{{ formatSize(message.size) }}</span>
                    </div>
                    <div class="message-content">
                      <pre>{{ message.content }}</pre>
                    </div>
                  </div>
                </div>
              </el-tab-pane>
              <el-tab-pane label="完整统计" name="stats">
                <div class="full-stats">
                  <pre>{{ JSON.stringify(fullStats, null, 2) }}</pre>
                </div>
              </el-tab-pane>
            </el-tabs>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { WebSocketMessageAnalyzer } from '@/utils/websocketMessageAnalyzer.js'

// 响应式数据
const config = reactive({
  roomId: '1756192783_9bf75d38',
  duration: 30 // 秒
})

const isAnalyzing = ref(false)
const connectionStatus = ref('未连接')
const analysisTime = ref('')
const remainingTime = ref(0)
const activeTab = ref('recent')
const stats = reactive({
  totalMessages: 0,
  binaryDataCount: 0,
  jsonDataCount: 0,
  textDataCount: 0,
  messageTypeDistribution: {} as Record<string, number>
})

const fullStats = ref({})
const recentMessages = ref<Array<any>>([])

// WebSocket分析器实例
let webSocketAnalyzer: WebSocketMessageAnalyzer | null = null
let analysisTimer: number | null = null
let countdownTimer: number | null = null

// 计算属性
const messageTypeData = computed(() => {
  return Object.entries(stats.messageTypeDistribution).map(([type, count]) => ({
    type,
    count
  }))
})

// 格式化时间
const formatTime = (timestamp: string) => {
  return new Date(timestamp).toLocaleTimeString()
}

// 格式化大小
const formatSize = (bytes: number) => {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(2)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

// 获取消息类型标签
const getMessageTypeTag = (type: string) => {
  switch (type) {
    case 'binary': return 'info'
    case 'json': return 'success'
    case 'text': return 'warning'
    default: return 'default'
  }
}

// 获取分析状态类型
const getAnalysisStatusType = () => {
  if (isAnalyzing.value) {
    return 'success'
  }
  return 'info'
}

// 获取分析状态文本
const getAnalysisStatusText = () => {
  if (isAnalyzing.value) {
    return '分析中'
  }
  return '未分析'
}

// 更新统计信息
const updateStats = () => {
  if (webSocketAnalyzer) {
    const statsData = webSocketAnalyzer.getStats();
    stats.totalMessages = statsData.total;
    stats.binaryDataCount = statsData.binary;
    stats.jsonDataCount = statsData.json;
    stats.textDataCount = statsData.text;
    stats.messageTypeDistribution = statsData.byType || {};
    
    // 更新最近消息
    recentMessages.value = statsData.messages || [];
    
    // 更新完整统计
    fullStats.value = webSocketAnalyzer.getDetailedAnalysis();
  }
}

// 开始分析
const startAnalysis = async () => {
  try {
    if (!config.roomId) {
      ElMessage.error('请输入房间ID')
      return
    }
    
    isAnalyzing.value = true
    connectionStatus.value = '连接中...'
    analysisTime.value = new Date().toLocaleString()
    remainingTime.value = config.duration
    ElMessage.info('开始分析WebSocket消息...')
    
    // 创建WebSocket分析器实例
    webSocketAnalyzer = new WebSocketMessageAnalyzer()
    
    // 连接到观看端点
    await webSocketAnalyzer.connect(config.roomId)
    
    connectionStatus.value = '已连接'
    ElMessage.success('WebSocket连接已建立!')
    
    // 启动统计更新定时器
    analysisTimer = window.setInterval(() => {
      updateStats();
    }, 1000);
    
    // 启动倒计时
    countdownTimer = window.setInterval(() => {
      remainingTime.value--;
      if (remainingTime.value <= 0) {
        stopAnalysis();
      }
    }, 1000);
    
    // 设置分析结束定时器
    setTimeout(() => {
      if (isAnalyzing.value) {
        stopAnalysis();
      }
    }, config.duration * 1000);
    
  } catch (error: any) {
    isAnalyzing.value = false
    connectionStatus.value = '连接失败'
    ElMessage.error(`分析失败: ${error.message}`)
  }
}

// 停止分析
const stopAnalysis = () => {
  try {
    isAnalyzing.value = false
    connectionStatus.value = '已停止'
    
    // 清理定时器
    if (analysisTimer) {
      clearInterval(analysisTimer);
      analysisTimer = null;
    }
    
    if (countdownTimer) {
      clearInterval(countdownTimer);
      countdownTimer = null;
    }
    
    // 断开WebSocket连接
    if (webSocketAnalyzer) {
      webSocketAnalyzer.disconnect();
      webSocketAnalyzer = null;
    }
    
    // 更新最终统计
    updateStats();
    
    ElMessage.info('分析已停止')
  } catch (error: any) {
    ElMessage.error(`停止分析失败: ${error.message}`)
  }
}

// 清空分析
const clearAnalysis = () => {
  try {
    // 重置统计数据
    stats.totalMessages = 0
    stats.binaryDataCount = 0
    stats.jsonDataCount = 0
    stats.textDataCount = 0
    stats.messageTypeDistribution = {}
    
    // 清空消息
    recentMessages.value = []
    fullStats.value = {}
    
    ElMessage.info('分析数据已清空')
  } catch (error: any) {
    ElMessage.error(`清空分析失败: ${error.message}`)
  }
}

// 组件卸载时清理资源
onUnmounted(() => {
  stopAnalysis()
})
</script>

<style lang="scss" scoped>
.websocket-message-analyzer {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
  
  .analyzer-header {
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
  
  .analyzer-content {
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
    
    .detailed-analysis-panel {
      grid-column: 1 / 3;
      
      .recent-messages {
        max-height: 400px;
        overflow-y: auto;
        
        .message-item {
          border-bottom: 1px solid #e5e7eb;
          padding: 12px 0;
          
          .message-header {
            display: flex;
            align-items: center;
            gap: 12px;
            margin-bottom: 8px;
            
            .message-id {
              font-family: monospace;
              color: #6b7280;
            }
            
            .message-time {
              font-size: 12px;
              color: #9ca3af;
            }
            
            .message-size {
              font-size: 12px;
              color: #6b7280;
            }
          }
          
          .message-content {
            pre {
              margin: 0;
              padding: 8px;
              background: #f9fafb;
              border-radius: 4px;
              font-size: 12px;
              max-height: 200px;
              overflow-y: auto;
            }
          }
        }
      }
      
      .full-stats {
        pre {
          margin: 0;
          padding: 12px;
          background: #f9fafb;
          border-radius: 4px;
          font-size: 12px;
          max-height: 400px;
          overflow-y: auto;
        }
      }
    }
  }
}

@media (max-width: 768px) {
  .websocket-message-analyzer {
    .analyzer-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .stats-panel,
      .message-types-panel,
      .detailed-analysis-panel {
        grid-column: 1;
      }
    }
  }
}
</style>