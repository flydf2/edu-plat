<template>
  <div class="api-debug">
    <div class="debug-container">
      <h1>API 调试工具</h1>
      
      <div class="debug-section">
        <h2>环境信息</h2>
        <div class="info-grid">
          <div class="info-item">
            <label>开发模式:</label>
            <span>{{ isDev ? '是' : '否' }}</span>
          </div>
          <div class="info-item">
            <label>使用真实API:</label>
            <span>{{ useRealApi ? '是' : '否' }}</span>
          </div>
          <div class="info-item">
            <label>isDevelopmentMode():</label>
            <span>{{ isDevelopmentMode() ? '是' : '否' }}</span>
          </div>
          <div class="info-item">
            <label>当前用户ID:</label>
            <span>{{ authStore.user?.id }} (类型: {{ typeof authStore.user?.id }})</span>
          </div>
        </div>
      </div>

      <div class="debug-section">
        <h2>直播间详情测试</h2>
        <div class="test-controls">
          <el-input 
            v-model="testRoomId" 
            placeholder="输入房间ID" 
            style="width: 300px"
          />
          <el-button 
            @click="testGetRoomDetail" 
            :loading="loading"
            type="primary"
          >
            获取详情
          </el-button>
        </div>
        
        <div v-if="apiResponse" class="response-section">
          <h3>API 原始响应:</h3>
          <pre class="code-block">{{ JSON.stringify(apiResponse, null, 2) }}</pre>
        </div>
        
        <div v-if="extractedData" class="response-section">
          <h3>提取的数据 (response.data.data):</h3>
          <pre class="code-block">{{ JSON.stringify(extractedData, null, 2) }}</pre>
        </div>
        
        <div v-if="errorInfo" class="error-section">
          <h3>错误信息:</h3>
          <pre class="error-block">{{ errorInfo }}</pre>
        </div>
      </div>

      <div class="debug-section">
        <h2>类型转换测试</h2>
        <div class="type-test">
          <div class="test-item">
            <label>房间 user_id:</label>
            <span>{{ extractedData?.user_id }} (类型: {{ typeof extractedData?.user_id }})</span>
          </div>
          <div class="test-item">
            <label>当前用户 ID:</label>
            <span>{{ authStore.user?.id }} (类型: {{ typeof authStore.user?.id }})</span>
          </div>
          <div class="test-item">
            <label>直接比较结果:</label>
            <span>{{ extractedData?.user_id === authStore.user?.id ? '相等' : '不相等' }}</span>
          </div>
          <div class="test-item">
            <label>类型转换后比较:</label>
            <span>{{ normalizedComparison ? '相等' : '不相等' }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useAuthStore } from '@/store/modules/auth'
import { liveAPI } from '@/api/live'
import { isDevelopmentMode } from '@/config/app'
import { ElMessage } from 'element-plus'

const authStore = useAuthStore()

// 状态
const loading = ref(false)
const testRoomId = ref('1756170873_a398c1e0')
const apiResponse = ref<any>(null)
const extractedData = ref<any>(null)
const errorInfo = ref('')

// 环境信息
const isDev = import.meta.env.DEV
const useRealApi = import.meta.env.VITE_USE_REAL_API === 'true'

// 类型转换比较结果
const normalizedComparison = computed(() => {
  if (!extractedData.value || !authStore.user) return false
  
  const currentUserId = authStore.user.id
  const roomUserId = extractedData.value.user_id
  
  const normalizedCurrentUserId = typeof currentUserId === 'string' ? parseInt(currentUserId) : currentUserId
  const normalizedRoomUserId = typeof roomUserId === 'string' ? parseInt(roomUserId) : roomUserId
  
  return normalizedRoomUserId === normalizedCurrentUserId
})

// 测试获取房间详情
const testGetRoomDetail = async () => {
  if (!testRoomId.value) {
    ElMessage.warning('请输入房间ID')
    return
  }

  loading.value = true
  apiResponse.value = null
  extractedData.value = null
  errorInfo.value = ''

  try {
    console.log('开始测试API调用...')
    console.log('房间ID:', testRoomId.value)
    console.log('isDevelopmentMode():', isDevelopmentMode())
    
    const response = await liveAPI.getLiveRoomDetail(testRoomId.value)
    console.log('API响应:', response)
    
    // 根据真实API响应结构，直接访问响应数据
    apiResponse.value = { data: response }
    extractedData.value = response
    
    console.log('提取的数据:', extractedData.value)
    
    ElMessage.success('API调用成功')
  } catch (error: any) {
    console.error('API调用失败:', error)
    errorInfo.value = error.message || error.toString()
    ElMessage.error('API调用失败')
  } finally {
    loading.value = false
  }
}
</script>

<style lang="scss" scoped>
.api-debug {
  min-height: calc(100vh - 60px);
  padding: 20px;
  background: #f5f7fa;

  .debug-container {
    max-width: 1200px;
    margin: 0 auto;
    background: white;
    border-radius: 8px;
    padding: 30px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);

    h1 {
      color: #1f2937;
      margin-bottom: 30px;
      text-align: center;
    }

    h2 {
      color: #374151;
      margin-bottom: 20px;
      padding-bottom: 10px;
      border-bottom: 2px solid #e5e7eb;
    }

    h3 {
      color: #4b5563;
      margin: 20px 0 10px;
    }

    .debug-section {
      margin-bottom: 40px;

      .info-grid {
        display: grid;
        grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
        gap: 15px;

        .info-item {
          display: flex;
          padding: 10px;
          background: #f9fafb;
          border-radius: 4px;
          border-left: 4px solid #3b82f6;

          label {
            font-weight: 600;
            margin-right: 10px;
            color: #374151;
          }

          span {
            color: #6b7280;
          }
        }
      }

      .test-controls {
        display: flex;
        gap: 15px;
        align-items: center;
        margin-bottom: 20px;
      }

      .response-section {
        margin-top: 20px;

        .code-block {
          background: #f3f4f6;
          border: 1px solid #d1d5db;
          border-radius: 4px;
          padding: 15px;
          font-family: 'Courier New', monospace;
          font-size: 12px;
          overflow-x: auto;
          white-space: pre-wrap;
          max-height: 400px;
          overflow-y: auto;
        }
      }

      .error-section {
        margin-top: 20px;

        .error-block {
          background: #fef2f2;
          border: 1px solid #fecaca;
          border-radius: 4px;
          padding: 15px;
          font-family: 'Courier New', monospace;
          font-size: 12px;
          color: #dc2626;
          white-space: pre-wrap;
        }
      }

      .type-test {
        .test-item {
          display: flex;
          padding: 10px;
          margin-bottom: 10px;
          background: #f9fafb;
          border-radius: 4px;

          label {
            font-weight: 600;
            margin-right: 10px;
            min-width: 150px;
            color: #374151;
          }

          span {
            color: #6b7280;
          }
        }
      }
    }
  }
}
</style>