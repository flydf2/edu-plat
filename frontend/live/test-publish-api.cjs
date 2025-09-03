/**
 * 简单的推流API测试脚本
 * 用于验证后端API是否正常工作
 */

const http = require('http')

// 配置
const HOST = 'localhost'
const PORT = 3001 // Vite开发服务器端口
const ROOM_ID = '10' // 使用存在的房间ID

// 测试用例
const testCases = [
  {
    name: '获取推流信息',
    method: 'GET',
    path: `/api/v1/live/publish/${ROOM_ID}/info`
  },
  {
    name: '获取推流状态',
    method: 'GET',
    path: `/api/v1/live/publish/${ROOM_ID}/status`
  },
  {
    name: '开始推流',
    method: 'POST',
    path: `/api/v1/live/publish/${ROOM_ID}/start`,
    body: {
      settings: {
        resolution: '1280x720',
        bitrate: 2000,
        frame_rate: 30,
        audio_bitrate: 128
      }
    }
  },
  {
    name: '停止推流',
    method: 'POST',
    path: `/api/v1/live/publish/${ROOM_ID}/stop`
  },
  {
    name: '设备测试',
    method: 'POST',
    path: `/api/v1/live/publish/${ROOM_ID}/device/test`,
    body: {
      device_type: 'camera',
      test_type: 'detection',
      test_duration: 5
    }
  }
]

// 发送HTTP请求
function sendRequest(options) {
  return new Promise((resolve, reject) => {
    const req = http.request(options, (res) => {
      let data = ''
      
      res.on('data', (chunk) => {
        data += chunk
      })
      
      res.on('end', () => {
        try {
          const jsonData = JSON.parse(data)
          resolve({
            statusCode: res.statusCode,
            headers: res.headers,
            data: jsonData
          })
        } catch (e) {
          resolve({
            statusCode: res.statusCode,
            headers: res.headers,
            data: data
          })
        }
      })
    })
    
    req.on('error', (e) => {
      reject(e)
    })
    
    if (options.body) {
      req.write(JSON.stringify(options.body))
    }
    
    req.end()
  })
}

// 运行单个测试
async function runTest(testCase) {
  console.log(`\n--- 测试: ${testCase.name} ---`)
  console.log(`${testCase.method} http://${HOST}:${PORT}${testCase.path}`)
  
  try {
    const options = {
      hostname: HOST,
      port: PORT,
      path: testCase.path,
      method: testCase.method,
      headers: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMTAiLCJ1c2VybmFtZSI6InRlYWNoZXJfMTIzIiwidXNlcl9kYXRhIjp7ImF2YXRhcl91cmwiOiIiLCJlbWFpbCI6InRlYWNoZXJfMTIzQDE2My5jb20iLCJwaG9uZSI6Iis4NjE3NjAwMTExMTEyIiwicm9sZSI6InRlYWNoZXIiLCJzdGF0dXMiOiJhY3RpdmUifSwidG9rZW5fdHlwZSI6ImFjY2VzcyIsImV4cCI6MTc1NjUyNzI0MSwibmJmIjoxNzU2MTY3MjQxLCJpYXQiOjE3NTYxNjcyNDF9.ENrD-37dhD_4xk-x7oIbAtP3lbUWmEZWH2d0F_cGP90'
      }
    }
    
    if (testCase.body) {
      options.headers['Content-Length'] = JSON.stringify(testCase.body).length
    }
    
    const result = await sendRequest({ ...options, body: testCase.body })
    
    console.log(`状态码: ${result.statusCode}`)
    console.log(`响应: ${JSON.stringify(result.data, null, 2)}`)
    
    return {
      name: testCase.name,
      success: result.statusCode >= 200 && result.statusCode < 300,
      statusCode: result.statusCode,
      data: result.data
    }
  } catch (error) {
    console.error(`错误: ${error.message}`)
    return {
      name: testCase.name,
      success: false,
      error: error.message
    }
  }
}

// 运行所有测试
async function runAllTests() {
  console.log('开始推流API测试...')
  console.log(`目标服务器: http://${HOST}:${PORT}`)
  console.log(`测试房间ID: ${ROOM_ID}`)
  
  const results = []
  
  for (const testCase of testCases) {
    const result = await runTest(testCase)
    results.push(result)
    
    // 在测试之间添加延迟
    await new Promise(resolve => setTimeout(resolve, 1000))
  }
  
  // 输出总结
  console.log('\n=== 测试总结 ===')
  let successCount = 0
  
  for (const result of results) {
    const status = result.success ? '✓' : '✗'
    console.log(`${status} ${result.name}: ${result.statusCode || '错误'}`)
    if (!result.success) {
      console.log(`   错误详情: ${result.error || JSON.stringify(result.data)}`)
    } else {
      successCount++
    }
  }
  
  console.log(`\n总计: ${successCount}/${results.length} 个测试通过`)
  
  if (successCount === results.length) {
    console.log('🎉 所有测试通过!')
  } else {
    console.log('❌ 部分测试失败')
  }
}

// 运行测试
runAllTests().catch(console.error)