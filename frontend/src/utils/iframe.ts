import { useRoute } from 'vue-router'
import { computed } from 'vue'

/**
 * 检测当前页面是否在iframe模式下运行
 * @returns {boolean} 是否为iframe模式
 */
export function useIframeMode() {
  const route = useRoute()
  
  const isIframeMode = computed(() => {
    return route.query.iframe === 'Simple'
  })
  
  const isInIframe = computed(() => {
    return window !== window.top
  })
  
  return {
    isIframeMode,
    isInIframe,
    iframeParam: computed(() => route.query.iframe)
  }
}

/**
 * 为URL添加iframe参数
 * @param {string} url - 原始URL
 * @param {boolean} addIframe - 是否添加iframe参数
 * @returns {string} 处理后的URL
 */
export function addIframeParam(url: string, addIframe: boolean = true): string {
  if (!addIframe) return url
  
  const separator = url.includes('?') ? '&' : '?'
  return `${url}${separator}iframe=Simple`
}

/**
 * 为当前页面的所有链接添加iframe参数（如果当前页面在iframe模式）
 * @param {string} url - 原始URL
 * @returns {string} 处理后的URL
 */
export function preserveIframeParam(url: string): string {
  const route = useRoute()
  const isCurrentlyInIframeMode = route.query.iframe === 'Simple'
  
  return addIframeParam(url, isCurrentlyInIframeMode)
}

/**
 * 检测浏览器支持的iframe特性
 */
export function getIframeCapabilities() {
  return {
    sandboxSupport: 'sandbox' in document.createElement('iframe'),
    seamlessSupport: 'seamless' in document.createElement('iframe'),
    allowFullscreenSupport: 'allowFullscreen' in document.createElement('iframe')
  }
}

/**
 * iframe通信工具
 */
export class IframeMessenger {
  private targetOrigin: string
  private messageHandlers: Map<string, Function[]> = new Map()
  
  constructor(targetOrigin: string = '*') {
    this.targetOrigin = targetOrigin
    this.setupMessageListener()
  }
  
  private setupMessageListener() {
    window.addEventListener('message', (event) => {
      if (this.targetOrigin !== '*' && event.origin !== this.targetOrigin) {
        return
      }
      
      const { type, data } = event.data
      const handlers = this.messageHandlers.get(type)
      
      if (handlers) {
        handlers.forEach(handler => handler(data, event))
      }
    })
  }
  
  /**
   * 发送消息到父窗口
   */
  postToParent(type: string, data: any) {
    if (window.parent && window.parent !== window) {
      window.parent.postMessage({ type, data }, this.targetOrigin)
    }
  }
  
  /**
   * 发送消息到iframe
   */
  postToIframe(iframe: HTMLIFrameElement, type: string, data: any) {
    if (iframe.contentWindow) {
      iframe.contentWindow.postMessage({ type, data }, this.targetOrigin)
    }
  }
  
  /**
   * 监听特定类型的消息
   */
  on(type: string, handler: Function) {
    if (!this.messageHandlers.has(type)) {
      this.messageHandlers.set(type, [])
    }
    this.messageHandlers.get(type)!.push(handler)
  }
  
  /**
   * 移除消息监听器
   */
  off(type: string, handler?: Function) {
    if (!handler) {
      this.messageHandlers.delete(type)
    } else {
      const handlers = this.messageHandlers.get(type)
      if (handlers) {
        const index = handlers.indexOf(handler)
        if (index > -1) {
          handlers.splice(index, 1)
        }
      }
    }
  }
}
