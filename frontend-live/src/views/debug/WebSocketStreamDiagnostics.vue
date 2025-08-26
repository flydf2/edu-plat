<template>
  <div class="websocket-stream-diagnostics">
    <div class="diagnostics-header">
      <h1>WebSocket流接收诊断</h1>
      <p>用于诊断WebSocket观看端点的连接和流接收问题</p>
    </div>

    <div class="diagnostics-content">
      <!-- 配置面板 -->
      <div class="config-panel">
        <el-card>
          <template #header>
            <span>诊断配置</span>
          </template>
          <el-form :model="config" label-width="120px">
            <el-form-item label="房间ID">
              <el-input v-model="config.roomId" placeholder="请输入房间ID" />
            </el-form-item>
            <el-form-item label="诊断时长(秒)">
              <el-input-number v-model="config.duration" :min="10" :max="60" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="runDiagnostics" :loading="isRunning">运行诊断</el-button>
              <el-button type="info" @click="clearResults">清空结果</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 诊断状态面板 -->
      <div class="status-panel">
        <el-card>
          <template #header>
            <span>诊断状态</span>
          </template>
          <div class="status-info">
            <el-tag :type="getDiagnosticsStatusType()">
              {{ getDiagnosticsStatusText() }}
            </el-tag>
            <div class="status-details">
              <p><strong>房间ID:</strong> {{ config.roomId }}</p>
              <p><strong>诊断时间:</strong> {{ diagnosticsTime }}</p>
              <p><strong>运行状态:</strong> {{ isRunning ? '正在运行' : '已停止' }}</p>
            </div>
          </div>
        </el-card>
      </div>

      <!-- 诊断结果面板 -->
      <div class="results-panel" v-if="diagnosticsReport">
        <el-card>
          <template #header>
            <span>诊断结果</span>
          </template>
          <div class="results-info">
            <el-tabs v-model="activeTab">
              <!-- 连接诊断 -->
              <el-tab-pane label="连接诊断" name="connection">
                <div class="diagnostic-section">
                  <h3>WebSocket连接状态</h3>
                  <el-descriptions :column="1" border>
                    <el-descriptions-item label="连接状态">
                      <el-tag :type="getConnectionStatusTag()">{{ diagnosticsReport.diagnostics.connection.status }}</el-tag>
                    </el-descriptions-item>
                    <el-descriptions-item label="连接时间">
                      {{ diagnosticsReport.diagnostics.connection.timestamp || 'N/A' }}
                    </el-descriptions-item>
                    <el-descriptions-item label="错误信息" v-if="diagnosticsReport.diagnostics.connection.error">
                      <el-alert
                        :title="diagnosticsReport.diagnostics.connection.error"
                        type="error"
                        :closable="false"
                      />
                    </el-descriptions-item>
                  </el-descriptions>
                </div>
              </el-tab-pane>

              <!-- 消息诊断 -->
              <el-tab-pane label="消息诊断" name="messages">
                <div class="diagnostic-section">
                  <h3>消息接收情况</h3>
                  <el-descriptions :column="1" border>
                    <el-descriptions-item label="总消息数">
                      {{ diagnosticsReport.diagnostics.messages.total }}
                    </el-descriptions-item>
                    <el-descriptions-item label="消息类型分布">
                      <div v-for="(count, type) in diagnosticsReport.diagnostics.messages.byType" :key="type">
                        {{ type }}: {{ count }}
                      </div>
                    </el-descriptions-item>
                    <el-descriptions-item label="最后消息" v-if="diagnosticsReport.diagnostics.messages.lastMessage">
                      <div>
                        <p>ID: {{ diagnosticsReport.diagnostics.messages.lastMessage.id }}</p>
                        <p>时间: {{ diagnosticsReport.diagnostics.messages.lastMessage.timestamp }}</p>
                        <p>类型: {{ diagnosticsReport.diagnostics.messages.lastMessage.type }}</p>
                        <p v-if="diagnosticsReport.diagnostics.messages.lastMessage.size > 0">
                          大小: {{ formatSize(diagnosticsReport.diagnostics.messages.lastMessage.size) }}
                        </p>
                      </div>
                    </el-descriptions-item>
                  </el-descriptions>
                </div>
              </el-tab-pane>

              <!-- 流诊断 -->
              <el-tab-pane label="流诊断" name="stream">
                <div class="diagnostic-section">
                  <h3>流接收状态</h3>
                  <el-descriptions :column="1" border>
                    <el-descriptions-item label="流状态">
                      <el-tag :type="getStreamStatusTag()">{{ diagnosticsReport.diagnostics.stream.status }}</el-tag>
                    </el-descriptions-item>
                    <el-descriptions-item label="是否有远程流">
                      <el-tag :type="diagnosticsReport.diagnostics.stream.hasRemoteStream ? 'success' : 'danger'">
                        {{ diagnosticsReport.diagnostics.stream.hasRemoteStream ? '是' : '否' }}
                      </el-tag>
                    </el-descriptions-item>
                    <el-descriptions-item label="轨道数量" v-if="diagnosticsReport.diagnostics.stream.trackCount > 0">
                      {{ diagnosticsReport.diagnostics.stream.trackCount }}
                    </el-descriptions-item>
                    <el-descriptions-item label="轨道类型" v-if="diagnosticsReport.diagnostics.stream.trackTypes.length > 0">
                      <el-tag
                        v-for="(type, index) in diagnosticsReport.diagnostics.stream.trackTypes"
                        :key="index"
                        style="margin-right: 8px;"
                      >
                        {{ type }}
                      </el-tag>
                    </el-descriptions-item>
                  </el-descriptions>
                </div>
              </el-tab-pane>

              <!-- PeerConnection诊断 -->
              <el-tab-pane label="PeerConnection诊断" name="peerConnection">
                <div class="diagnostic-section">
                  <h3>PeerConnection状态</h3>
                  <el-descriptions :column="1" border>
                    <el-descriptions-item label="初始化状态">
                      <el-tag :type="getPeerConnectionStatusTag()">
                        {{ diagnosticsReport.diagnostics.peerConnection.status }}
                      </el-tag>
                    </el-descriptions-item>
                    <el-descriptions-item label="ICE连接状态" v-if="diagnosticsReport.diagnostics.peerConnection.iceState">
                      {{ diagnosticsReport.diagnostics.peerConnection.iceState }}
                    </el-descriptions-item>
                    <el-descriptions-item label="信令状态" v-if="diagnosticsReport.diagnostics.peerConnection.signalingState">
                      {{ diagnosticsReport.diagnostics.peerConnection.signalingState }}
                    </el-descriptions-item>
                    <el-descriptions-item label="连接状态" v-if="diagnosticsReport.diagnostics.peerConnection.connectionState">
                      {{ diagnosticsReport.diagnostics.peerConnection.connectionState }}
                    </el-descriptions-item>
                  </el-descriptions>
                </div>
              </el-tab-pane>

              <!-- 完整报告 -->
              <el-tab-pane label="完整报告" name="full">
                <div class="diagnostic-section">
                  <h3>完整诊断报告</h3>
                  <pre class="report-content">{{ JSON.stringify(diagnosticsReport, null, 2) }}</pre>
                </div>
              </el-tab-pane>
            </el-tabs>
          </div>
        </el-card>
      </div>

      <!-- 诊断说明 -->
      <div class="instructions-panel">
        <el-card>
          <template #header>
            <span>诊断说明</span>
          </template>
          <div class="instructions-info">
            <h3>诊断流程</h3>
            <ol>
              <li>输入要诊断的房间ID</li>
              <li>设置诊断时长（建议10-30秒）</li>
              <li>点击"运行诊断"开始诊断</li>
              <li>等待诊断完成，查看各部分诊断结果</li>
            </ol>
            
            <h3>常见问题</h3>
            <ul>
              <li><strong>连接失败</strong>：检查WebSocket服务器是否运行，防火墙设置，房间ID是否正确</li>
              <li><strong>无消息接收</strong>：确认推流端是否正在推流，房间ID是否匹配</li>
              <li><strong>无流接收</strong>：检查SDP协商是否成功，ICE候选是否交换完成</li>
              <li><strong>PeerConnection错误</strong>：确认浏览器支持WebRTC，检查STUN服务器配置</li>
            </ul>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { runStreamDiagnostics } from '@/utils/websocketStreamDiagnostics.js'

// 响应式数据
const config = reactive({
  roomId: '1756192783_9bf75d38',
  duration: 10 // 秒
})

const isRunning = ref(false)
const diagnosticsTime = ref('')
const diagnosticsReport = ref<any>(null)
const activeTab = ref('connection')

// 格式化大小
const formatSize = (bytes: number) => {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(2)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

// 获取诊断状态类型
const getDiagnosticsStatusType = () => {
  if (isRunning.value) {
    return 'warning'
  } else if (diagnosticsReport.value) {
    return 'success'
  }
  return 'info'
}

// 获取诊断状态文本
const getDiagnosticsStatusText = () => {
  if (isRunning.value) {
    return '诊断中'
  } else if (diagnosticsReport.value) {
    return '诊断完成'
  }
  return '未诊断'
}

// 获取连接状态标签
const getConnectionStatusTag = () => {
  const status = diagnosticsReport.value?.diagnostics?.connection?.status
  switch (status) {
    case 'connected': return 'success'
    case 'error': return 'danger'
    case 'timeout': return 'danger'
    default: return 'info'
  }
}

// 获取流状态标签
const getStreamStatusTag = () => {
  const status = diagnosticsReport.value?.diagnostics?.stream?.status
  switch (status) {
    case 'stream-received': return 'success'
    case 'stream-ready': return 'success'
    case 'no-stream': return 'danger'
    default: return 'warning'
  }
}

// 获取PeerConnection状态标签
const getPeerConnectionStatusTag = () => {
  const status = diagnosticsReport.value?.diagnostics?.peerConnection?.status
  switch (status) {
    case 'initialized': return 'success'
    case 'error': return 'danger'
    default: return 'info'
  }
}

// 运行诊断
const runDiagnostics = async () => {
  try {
    if (!config.roomId) {
      ElMessage.error('请输入房间ID')
      return
    }
    
    isRunning.value = true
    diagnosticsTime.value = new Date().toLocaleString()
    diagnosticsReport.value = null
    ElMessage.info('开始运行诊断...')
    
    // 运行诊断
    const report = await runStreamDiagnostics(config.roomId)
    
    if (report) {
      diagnosticsReport.value = report
      ElMessage.success('诊断完成')
    } else {
      ElMessage.error('诊断失败')
    }
  } catch (error: any) {
    ElMessage.error(`诊断失败: ${error.message}`)
  } finally {
    isRunning.value = false
  }
}

// 清空结果
const clearResults = () => {
  diagnosticsReport.value = null
  ElMessage.info('诊断结果已清空')
}
</script>

<style lang="scss" scoped>
.websocket-stream-diagnostics {
  padding: 20px;
  max-width: 1200px;
  margin: 0 auto;
  
  .diagnostics-header {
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
  
  .diagnostics-content {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 20px;
    
    .config-panel {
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
    
    .results-panel {
      grid-column: 1 / 3;
      
      .diagnostic-section {
        margin-bottom: 20px;
        
        h3 {
          margin: 0 0 16px 0;
          color: #1f2937;
        }
        
        .report-content {
          margin: 0;
          padding: 12px;
          background: #f9fafb;
          border-radius: 4px;
          font-size: 12px;
          max-height: 400px;
          overflow-y: auto;
          white-space: pre-wrap;
        }
      }
    }
    
    .instructions-panel {
      grid-column: 1 / 3;
      
      .instructions-info {
        h3 {
          margin: 0 0 12px 0;
          color: #1f2937;
        }
        
        ol, ul {
          margin: 0 0 16px 0;
          padding-left: 20px;
          
          li {
            margin-bottom: 8px;
          }
        }
      }
    }
  }
}

@media (max-width: 768px) {
  .websocket-stream-diagnostics {
    .diagnostics-content {
      grid-template-columns: 1fr;
      
      .config-panel,
      .results-panel,
      .instructions-panel {
        grid-column: 1;
      }
    }
  }
}
</style>