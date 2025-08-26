<template>
  <div class="api-test">
    <div class="test-header">
      <h1>🔧 API 测试面板</h1>
      <p>测试 live-service 后端 API 连接</p>
    </div>

    <div class="test-sections">
      <!-- 连接测试 -->
      <div class="test-section">
        <h3>连接测试</h3>
        <el-button type="primary" @click="testConnection" :loading="testing.connection">
          测试后端连接
        </el-button>
        <div v-if="results.connection" class="test-result">
          <el-alert 
            :type="results.connection.success ? 'success' : 'error'" 
            :title="results.connection.message"
            show-icon
            :closable="false"
          />
        </div>
      </div>

      <!-- 直播间API测试 -->
      <div class="test-section">
        <h3>直播间 API</h3>
        <div class="test-buttons">
          <el-button @click="testGetLiveRooms" :loading="testing.rooms">
            获取直播间列表
          </el-button>
          <el-button @click="testCreateRoom" :loading="testing.createRoom">
            创建测试直播间
          </el-button>
          <el-button v-if="testRoomId" @click="testGetRoomDetail" :loading="testing.roomDetail">
            获取直播间详情
          </el-button>
        </div>
        <div v-if="results.rooms" class="test-result">
          <el-alert 
            :type="results.rooms.success ? 'success' : 'error'" 
            :title="results.rooms.message"
            show-icon
            :closable="false"
          />
          <div v-if="results.rooms.data" class="result-data">
            <pre>{{ JSON.stringify(results.rooms.data, null, 2) }}</pre>
          </div>
        </div>
      </div>

      <!-- 观众API测试 -->
      <div class="test-section">
        <h3>观众 API</h3>
        <div class="test-buttons">
          <el-input v-model="testRoomId" placeholder="输入直播间ID" style="width: 200px; margin-right: 10px;" />
          <el-button @click="testJoinRoom" :loading="testing.joinRoom" :disabled="!testRoomId">
            加入直播间
          </el-button>
          <el-button @click="testLeaveRoom" :loading="testing.leaveRoom" :disabled="!testRoomId">
            离开直播间
          </el-button>
        </div>
        <div v-if="results.viewer" class="test-result">
          <el-alert 
            :type="results.viewer.success ? 'success' : 'error'" 
            :title="results.viewer.message"
            show-icon
            :closable="false"
          />
        </div>
      </div>

      <!-- 认证API测试 -->
      <div class="test-section">
        <h3>认证 API</h3>
        <div class="test-buttons">
          <el-button @click="testGetCaptcha" :loading="testing.getCaptcha">
            获取验证码
          </el-button>
          <el-button @click="testValidateToken" :loading="testing.validateToken">
            验证Token
          </el-button>
        </div>
        <div v-if="results.auth" class="test-result">
          <el-alert 
            :type="results.auth.success ? 'success' : 'error'" 
            :title="results.auth.message"
            show-icon
            :closable="false"
          />
          <div v-if="results.auth.data" class="result-data">
            <pre>{{ JSON.stringify(results.auth.data, null, 2) }}</pre>
          </div>
        </div>
      </div>

      <!-- 聊天API测试 -->
      <div class="test-section">
        <h3>聊天 API</h3>
        <div class="test-buttons">
          <el-input v-model="testMessage" placeholder="输入测试消息" style="width: 200px; margin-right: 10px;" />
          <el-button @click="testSendMessage" :loading="testing.sendMessage" :disabled="!testRoomId || !testMessage">
            发送消息
          </el-button>
          <el-button @click="testGetChats" :loading="testing.getChats" :disabled="!testRoomId">
            获取聊天记录
          </el-button>
        </div>
        <div v-if="results.chat" class="test-result">
          <el-alert 
            :type="results.chat.success ? 'success' : 'error'" 
            :title="results.chat.message"
            show-icon
            :closable="false"
          />
        </div>
      </div>
    </div>

    <!-- 测试结果汇总 -->
    <div class="test-summary">
      <h3>测试结果汇总</h3>
      <el-descriptions border>
        <el-descriptions-item label="后端连接">
          <el-tag :type="getTestStatus('connection')">
            {{ getTestStatusText('connection') }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="直播间API">
          <el-tag :type="getTestStatus('rooms')">
            {{ getTestStatusText('rooms') }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="观众API">
          <el-tag :type="getTestStatus('viewer')">
            {{ getTestStatusText('viewer') }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="聊天API">
          <el-tag :type="getTestStatus('chat')">
            {{ getTestStatusText('chat') }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="认证API">
          <el-tag :type="getTestStatus('auth')">
            {{ getTestStatusText('auth') }}
          </el-tag>
        </el-descriptions-item>
      </el-descriptions>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { liveAPI, viewerAPI, chatAPI } from '@/api/live'
import { authAPI } from '@/api/auth'
import axios from 'axios'

// 测试状态
const testing = reactive({
  connection: false,
  rooms: false,
  createRoom: false,
  roomDetail: false,
  joinRoom: false,
  leaveRoom: false,
  sendMessage: false,
  getChats: false,
  getCaptcha: false,
  validateToken: false
})

// 测试结果
const results = reactive<Record<string, any>>({
  connection: null,
  rooms: null,
  viewer: null,
  chat: null,
  auth: null
})

// 测试数据
const testRoomId = ref('')
const testMessage = ref('这是一条测试消息')

// 测试后端连接
const testConnection = async () => {
  testing.connection = true
  try {
    // 测试直播服务连接
    const liveResponse = await axios.get('http://localhost:8098/health', { timeout: 5000 })
    
    // 尝试测试用户服务连接
    let userResponse = null
    try {
      userResponse = await axios.get('http://localhost:8080/api/v1/health', { timeout: 5000 })
    } catch (userError) {
      console.warn('用户服务连接失败:', userError)
    }
    
    results.connection = {
      success: true,
      message: `后端连接成功 - 直播服务: ✓ 用户服务: ${userResponse ? '✓' : '✗'}`,
      data: {
        liveService: liveResponse.data,
        userService: userResponse?.data || '未连接'
      }
    }
    ElMessage.success('直播服务连接成功')
  } catch (error: any) {
    results.connection = {
      success: false,
      message: `连接失败: ${error.message}`,
      error: error
    }
    ElMessage.error('后端连接测试失败')
  } finally {
    testing.connection = false
  }
}

// 测试获取直播间列表
const testGetLiveRooms = async () => {
  testing.rooms = true
  try {
    const response = await liveAPI.getLiveRooms({ page: 1, page_size: 10 })
    results.rooms = {
      success: true,
      message: '获取直播间列表成功',
      data: response.data
    }
    ElMessage.success('获取直播间列表成功')
  } catch (error: any) {
    results.rooms = {
      success: false,
      message: `获取直播间列表失败: ${error.message}`,
      error: error
    }
    ElMessage.error('获取直播间列表失败')
  } finally {
    testing.rooms = false
  }
}

// 测试创建直播间
const testCreateRoom = async () => {
  testing.createRoom = true
  try {
    const response = await liveAPI.createLiveRoom({
      title: `测试直播间 ${Date.now()}`,
      description: '这是一个API测试创建的直播间',
      category: '测试',
      tags: '测试,API'
    })
    
    testRoomId.value = response.data?.room_id || ''
    
    results.rooms = {
      success: true,
      message: '创建直播间成功',
      data: response.data
    }
    ElMessage.success(`创建直播间成功，房间ID: ${testRoomId.value}`)
  } catch (error: any) {
    results.rooms = {
      success: false,
      message: `创建直播间失败: ${error.message}`,
      error: error
    }
    ElMessage.error('创建直播间失败')
  } finally {
    testing.createRoom = false
  }
}

// 测试获取直播间详情
const testGetRoomDetail = async () => {
  testing.roomDetail = true
  try {
    const response = await liveAPI.getLiveRoomDetail(testRoomId.value)
    results.rooms = {
      success: true,
      message: '获取直播间详情成功',
      data: response.data
    }
    ElMessage.success('获取直播间详情成功')
  } catch (error: any) {
    results.rooms = {
      success: false,
      message: `获取直播间详情失败: ${error.message}`,
      error: error
    }
    ElMessage.error('获取直播间详情失败')
  } finally {
    testing.roomDetail = false
  }
}

// 测试加入直播间
const testJoinRoom = async () => {
  testing.joinRoom = true
  try {
    const response = await viewerAPI.joinRoom(testRoomId.value, { platform: 'web' })
    results.viewer = {
      success: true,
      message: '加入直播间成功',
      data: response.data
    }
    ElMessage.success('加入直播间成功')
  } catch (error: any) {
    results.viewer = {
      success: false,
      message: `加入直播间失败: ${error.message}`,
      error: error
    }
    ElMessage.error('加入直播间失败')
  } finally {
    testing.joinRoom = false
  }
}

// 测试离开直播间
const testLeaveRoom = async () => {
  testing.leaveRoom = true
  try {
    const response = await viewerAPI.leaveRoom(testRoomId.value)
    results.viewer = {
      success: true,
      message: '离开直播间成功',
      data: response.data
    }
    ElMessage.success('离开直播间成功')
  } catch (error: any) {
    results.viewer = {
      success: false,
      message: `离开直播间失败: ${error.message}`,
      error: error
    }
    ElMessage.error('离开直播间失败')
  } finally {
    testing.leaveRoom = false
  }
}

// 测试发送消息
const testSendMessage = async () => {
  testing.sendMessage = true
  try {
    const response = await chatAPI.sendMessage(testRoomId.value, { message: testMessage.value })
    results.chat = {
      success: true,
      message: '发送消息成功',
      data: response.data
    }
    ElMessage.success('发送消息成功')
  } catch (error: any) {
    results.chat = {
      success: false,
      message: `发送消息失败: ${error.message}`,
      error: error
    }
    ElMessage.error('发送消息失败')
  } finally {
    testing.sendMessage = false
  }
}

// 测试获取聊天记录
const testGetChats = async () => {
  testing.getChats = true
  try {
    const response = await chatAPI.getRoomChats(testRoomId.value, { page: 1, page_size: 10 })
    results.chat = {
      success: true,
      message: '获取聊天记录成功',
      data: response.data
    }
    ElMessage.success('获取聊天记录成功')
  } catch (error: any) {
    results.chat = {
      success: false,
      message: `获取聊天记录失败: ${error.message}`,
      error: error
    }
    ElMessage.error('获取聊天记录失败')
  } finally {
    testing.getChats = false
  }
}

// 测试获取验证码
const testGetCaptcha = async () => {
  testing.getCaptcha = true
  try {
    const response = await authAPI.getCaptcha()
    results.auth = {
      success: true,
      message: '获取验证码成功',
      data: response.data
    }
    ElMessage.success('获取验证码成功')
  } catch (error: any) {
    results.auth = {
      success: false,
      message: `获取验证码失败: ${error.message}`,
      error: error
    }
    ElMessage.error('获取验证码失败')
  } finally {
    testing.getCaptcha = false
  }
}

// 测试验证Token
const testValidateToken = async () => {
  testing.validateToken = true
  try {
    const response = await authAPI.validateToken()
    results.auth = {
      success: true,
      message: 'Token验证成功',
      data: response.data
    }
    ElMessage.success('Token验证成功')
  } catch (error: any) {
    results.auth = {
      success: false,
      message: `Token验证失败: ${error.message}`,
      error: error
    }
    ElMessage.error('Token验证失败')
  } finally {
    testing.validateToken = false
  }
}

// 获取测试状态
const getTestStatus = (type: string) => {
  const result = results[type]
  if (!result) return 'info'
  return result.success ? 'success' : 'danger'
}

// 获取测试状态文本
const getTestStatusText = (type: string) => {
  const result = results[type]
  if (!result) return '未测试'
  return result.success ? '通过' : '失败'
}
</script>

<style lang="scss" scoped>
.api-test {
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
      font-size: 16px;
    }
  }

  .test-sections {
    display: grid;
    gap: 24px;
    margin-bottom: 30px;

    .test-section {
      background: white;
      border: 1px solid #e5e7eb;
      border-radius: 8px;
      padding: 20px;

      h3 {
        margin: 0 0 16px;
        color: #1f2937;
        font-size: 18px;
      }

      .test-buttons {
        display: flex;
        flex-wrap: wrap;
        gap: 12px;
        margin-bottom: 16px;
      }

      .test-result {
        margin-top: 16px;

        .result-data {
          margin-top: 12px;
          background: #f9fafb;
          border: 1px solid #e5e7eb;
          border-radius: 6px;
          padding: 12px;
          max-height: 300px;
          overflow-y: auto;

          pre {
            margin: 0;
            font-size: 12px;
            color: #374151;
            white-space: pre-wrap;
            word-break: break-all;
          }
        }
      }
    }
  }

  .test-summary {
    background: white;
    border: 1px solid #e5e7eb;
    border-radius: 8px;
    padding: 20px;

    h3 {
      margin: 0 0 16px;
      color: #1f2937;
      font-size: 18px;
    }
  }
}
</style>