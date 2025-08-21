<template>
  <div class="iframe-demo-page">
    <div class="demo-header">
      <h1>iframe简单布局演示</h1>
      <p>这个页面演示了如何使用URL参数来切换简单布局，适用于iframe嵌入场景。</p>
    </div>

    <div class="demo-controls">
      <div class="url-examples">
        <h3>URL示例</h3>
        <div class="url-item">
          <strong>普通布局:</strong>
          <code>{{ baseUrl }}/workflow/browse</code>
          <el-button size="small" @click="openInNewTab('/workflow/browse')">打开</el-button>
        </div>
        <div class="url-item">
          <strong>简单布局:</strong>
          <code>{{ baseUrl }}/workflow/browse?iframe=Simple</code>
          <el-button size="small" type="primary" @click="openInNewTab('/workflow/browse?iframe=Simple')">打开</el-button>
        </div>
      </div>

      <div class="layout-switch">
        <h3>当前页面布局切换</h3>
        <el-radio-group v-model="currentLayout" @change="switchLayout">
          <el-radio-button label="normal">普通布局</el-radio-button>
          <el-radio-button label="simple">简单布局</el-radio-button>
        </el-radio-group>
      </div>
    </div>

    <div class="iframe-examples">
      <h3>iframe嵌入演示</h3>
      
      <div class="iframe-container">
        <h4>工作流步骤页面</h4>
        <div class="iframe-wrapper">
          <iframe 
            :src="iframeUrl" 
            frameborder="0"
            class="demo-iframe"
            @load="handleIframeLoad"
          ></iframe>
        </div>
        <div class="iframe-controls">
          <el-select v-model="selectedStep" @change="updateIframeUrl" placeholder="选择步骤">
            <el-option
              v-for="step in workflowSteps"
              :key="step.name"
              :label="step.title"
              :value="step.name"
            />
          </el-select>
          <el-button @click="refreshIframe">刷新iframe</el-button>
        </div>
      </div>

      <div class="iframe-code">
        <h4>嵌入代码</h4>
        <el-input
          v-model="embedCode"
          type="textarea"
          :rows="4"
          readonly
          placeholder="iframe嵌入代码"
        />
        <el-button @click="copyEmbedCode" style="margin-top: 10px;">复制代码</el-button>
      </div>
    </div>

    <div class="feature-list">
      <h3>功能特点</h3>
      <ul>
        <li><strong>动态布局切换:</strong> 通过URL参数 <code>iframe=Simple</code> 自动切换到简单布局</li>
        <li><strong>无头无脚设计:</strong> 移除头部导航和底部信息，专注于内容展示</li>
        <li><strong>响应式适配:</strong> 自动适配不同屏幕尺寸和iframe大小</li>
        <li><strong>参数保持:</strong> 在页面跳转时自动保持iframe参数</li>
        <li><strong>工具函数支持:</strong> 提供丰富的iframe检测和通信工具</li>
        <li><strong>零路由重复:</strong> 无需为iframe单独配置路由，所有页面都支持</li>
      </ul>
    </div>

    <div class="usage-guide">
      <h3>使用指南</h3>
      
      <div class="guide-section">
        <h4>1. 基础使用</h4>
        <pre><code># 在任何页面URL后添加参数
https://yoursite.com/任意页面?iframe=Simple</code></pre>
      </div>

      <div class="guide-section">
        <h4>2. iframe嵌入</h4>
        <pre><code>&lt;iframe 
  src="https://yoursite.com/workflow/browse?iframe=Simple"
  frameborder="0"
  style="width: 100%; height: 500px;"
&gt;&lt;/iframe&gt;</code></pre>
      </div>

      <div class="guide-section">
        <h4>3. 编程方式</h4>
        <pre><code>import { addIframeParam, useIframeMode } from '@/utils/iframe'

// 添加iframe参数
const iframeUrl = addIframeParam('/workflow/browse')

// 检测iframe模式
const { isIframeMode } = useIframeMode()</code></pre>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'

const router = useRouter()
const route = useRoute()

// 基础URL
const baseUrl = computed(() => window.location.origin)

// 当前布局模式
const currentLayout = ref(route.query.iframe === 'Simple' ? 'simple' : 'normal')

// 工作流步骤
const workflowSteps = [
  { name: 'browse', title: '浏览任务' },
  { name: 'filter', title: '筛选匹配' },
  { name: 'detail', title: '查看详情' },
  { name: 'apply', title: '提交申请' },
  { name: 'waiting', title: '等待回复' },
  { name: 'confirm', title: '确认合作' },
  { name: 'working', title: '开始工作' },
  { name: 'evaluation', title: '完成评价' }
]

// 选中的步骤
const selectedStep = ref('browse')

// iframe URL
const iframeUrl = ref('')

// 嵌入代码
const embedCode = computed(() => {
  return `<iframe 
  src="${iframeUrl.value}"
  frameborder="0"
  style="width: 100%; height: 600px; border: 1px solid #ddd; border-radius: 4px;"
></iframe>`
})

// 更新iframe URL
const updateIframeUrl = () => {
  iframeUrl.value = `${baseUrl.value}/workflow/${selectedStep.value}?iframe=Simple`
}

// 切换布局
const switchLayout = (layout) => {
  if (layout === 'simple') {
    router.push({ query: { ...route.query, iframe: 'Simple' } })
  } else {
    const newQuery = { ...route.query }
    delete newQuery.iframe
    router.push({ query: newQuery })
  }
}

// 在新标签页打开
const openInNewTab = (url) => {
  window.open(url, '_blank')
}

// 刷新iframe
const refreshIframe = () => {
  const iframe = document.querySelector('.demo-iframe')
  if (iframe) {
    iframe.src = iframe.src
  }
}

// 复制嵌入代码
const copyEmbedCode = async () => {
  try {
    await navigator.clipboard.writeText(embedCode.value)
    ElMessage.success('嵌入代码已复制到剪贴板')
  } catch (error) {
    console.error('复制失败:', error)
    ElMessage.error('复制失败，请手动复制')
  }
}

// 处理iframe加载
const handleIframeLoad = () => {
  console.log('iframe加载完成')
}

// 组件挂载时初始化
onMounted(() => {
  updateIframeUrl()
})
</script>

<style lang="scss" scoped>
.iframe-demo-page {
  max-width: 1200px;
  margin: 0 auto;
  padding: 40px 20px;
}

.demo-header {
  text-align: center;
  margin-bottom: 40px;
  
  h1 {
    color: #333;
    margin-bottom: 10px;
  }
  
  p {
    color: #666;
    font-size: 16px;
  }
}

.demo-controls {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 30px;
  margin-bottom: 40px;
  
  .url-examples {
    background: #f8f9fa;
    padding: 20px;
    border-radius: 8px;
    
    h3 {
      margin-bottom: 15px;
      color: #333;
    }
    
    .url-item {
      margin-bottom: 15px;
      
      strong {
        display: block;
        margin-bottom: 5px;
        color: #333;
      }
      
      code {
        background: #e9ecef;
        padding: 4px 8px;
        border-radius: 4px;
        font-family: 'Courier New', monospace;
        font-size: 12px;
        margin-right: 10px;
        word-break: break-all;
      }
    }
  }
  
  .layout-switch {
    background: #f8f9fa;
    padding: 20px;
    border-radius: 8px;
    
    h3 {
      margin-bottom: 15px;
      color: #333;
    }
  }
}

.iframe-examples {
  margin-bottom: 40px;
  
  h3 {
    margin-bottom: 20px;
    color: #333;
  }
  
  .iframe-container {
    margin-bottom: 30px;
    
    h4 {
      margin-bottom: 15px;
      color: #555;
    }
    
    .iframe-wrapper {
      border: 1px solid #ddd;
      border-radius: 8px;
      overflow: hidden;
      margin-bottom: 15px;
      
      .demo-iframe {
        width: 100%;
        height: 500px;
        display: block;
      }
    }
    
    .iframe-controls {
      display: flex;
      gap: 10px;
      align-items: center;
    }
  }
  
  .iframe-code {
    h4 {
      margin-bottom: 15px;
      color: #555;
    }
  }
}

.feature-list {
  margin-bottom: 40px;
  
  h3 {
    margin-bottom: 20px;
    color: #333;
  }
  
  ul {
    list-style: none;
    padding: 0;
    
    li {
      padding: 10px 0;
      border-bottom: 1px solid #eee;
      
      &:last-child {
        border-bottom: none;
      }
      
      strong {
        color: #409eff;
      }
      
      code {
        background: #f1f2f3;
        padding: 2px 6px;
        border-radius: 3px;
        font-family: 'Courier New', monospace;
        font-size: 12px;
      }
    }
  }
}

.usage-guide {
  h3 {
    margin-bottom: 20px;
    color: #333;
  }
  
  .guide-section {
    margin-bottom: 25px;
    
    h4 {
      margin-bottom: 10px;
      color: #555;
    }
    
    pre {
      background: #f8f9fa;
      border: 1px solid #e9ecef;
      border-radius: 4px;
      padding: 15px;
      margin: 0;
      overflow-x: auto;
      
      code {
        font-family: 'Courier New', monospace;
        font-size: 13px;
        color: #333;
      }
    }
  }
}

/* 响应式设计 */
@media (max-width: 768px) {
  .demo-controls {
    grid-template-columns: 1fr;
    gap: 20px;
  }
  
  .iframe-controls {
    flex-direction: column;
    align-items: stretch;
    
    .el-select {
      margin-bottom: 10px;
    }
  }
}
</style>
