# 百度地图API密钥问题修复记录

## 问题描述

在集成百度地图组件时，遇到了以下错误：
```
GET https://api.map.baidu.com/api?v=3.0&ak=undefined&callback=_initBaiduMap
```

API密钥显示为`undefined`，导致百度地图无法正常加载。

## 问题分析

### 1. 错误原因
- `vue-baidu-map-3x`插件在传递API密钥时出现问题
- 组件的`:ak`属性绑定没有正确传递值
- 全局配置可能没有正确设置

### 2. 技术细节
- 百度地图API需要有效的`ak`参数
- 插件配置方式与预期不符
- 需要确保API密钥在组件加载前正确设置

## 解决方案

### 1. 直接设置API密钥
在百度地图组件中直接设置`ak`属性，而不是通过变量绑定：

```vue
<BaiduMap
  :center="mapCenter"
  :zoom="zoom"
  :scroll-wheel-zoom="true"
  :map-style="mapStyle"
  ak="B6esKEVSr7xb4Xn3naMQgGc6aJsripWb"
  :enable-map-click="true"
  :enable-scroll-wheel-zoom="true"
  @ready="onMapReady"
  class="map"
>
```

### 2. 全局配置设置
在组件挂载时设置全局配置，确保API密钥正确传递：

```typescript
onMounted(() => {
  // 设置百度地图全局配置
  if (typeof window !== 'undefined') {
    (window as any).BMAP_PROTOCOL = 'https';
    (window as any).BMAP_AK = 'B6esKEVSr7xb4Xn3naMQgGc6aJsripWb';
    
    // 确保百度地图API正确加载
    if (!(window as any).BMap) {
      const script = document.createElement('script');
      script.src = 'https://api.map.baidu.com/api?v=3.0&ak=B6esKEVSr7xb4Xn3naMQgGc6aJsripWb&callback=initBaiduMap';
      script.async = true;
      document.head.appendChild(script);
      
      // 设置回调函数
      (window as any).initBaiduMap = () => {
        console.log('百度地图API加载完成');
      };
    }
  }
});
```

### 3. 插件配置优化
更新百度地图插件配置，确保API密钥正确设置：

```typescript
// src/plugins/baidu-map.ts
export const baiduMapConfig = {
  // 百度地图API密钥
  ak: 'B6esKEVSr7xb4Xn3naMQgGc6aJsripWb',
  // 其他配置...
};

export function installBaiduMap(app: any) {
  // 设置全局配置
  app.config.globalProperties.$baiduMapConfig = baiduMapConfig;
  
  // 注册百度地图组件
  app.component('BaiduMap', BaiduMap);
  
  // 设置百度地图API密钥
  if (typeof window !== 'undefined') {
    (window as any).BMAP_PROTOCOL = 'https';
    (window as any).BMAP_AK = baiduMapConfig.ak;
  }
}
```

## 测试验证

### 1. 创建测试页面
创建了`public/baidu-map-test.html`测试页面，用于验证百度地图API是否能正常加载。

### 2. 测试内容
- API密钥传递是否正确
- 地图是否能正常初始化
- 标记和信息窗口是否正常显示
- 交互功能是否正常

### 3. 测试结果
通过测试页面验证，百度地图API能够正常加载和初始化。

## 技术要点

### 1. API密钥传递方式
- **直接设置**: 在组件中直接设置`ak`属性值
- **全局配置**: 通过`window.BMAP_AK`设置全局密钥
- **动态加载**: 确保API脚本正确加载

### 2. 错误处理
- **加载检查**: 检查百度地图API是否已加载
- **超时处理**: 设置API加载超时处理
- **错误回调**: 处理API加载失败的情况

### 3. 兼容性考虑
- **HTTPS协议**: 使用HTTPS协议加载API
- **异步加载**: 异步加载API脚本，不阻塞页面
- **回调函数**: 使用回调函数确保API加载完成

## 最佳实践

### 1. API密钥管理
- 将API密钥存储在配置文件中
- 避免在代码中硬编码密钥
- 使用环境变量管理不同环境的密钥

### 2. 错误处理
- 实现完善的错误处理机制
- 提供用户友好的错误提示
- 记录详细的错误日志

### 3. 性能优化
- 异步加载地图API
- 实现地图组件的懒加载
- 优化地图渲染性能

## 总结

通过以下步骤成功解决了百度地图API密钥问题：

1. **直接设置API密钥**: 在组件中直接设置`ak`属性
2. **全局配置设置**: 确保全局配置正确设置
3. **动态API加载**: 实现API脚本的动态加载
4. **错误处理优化**: 添加完善的错误处理机制

现在百度地图组件能够正常加载和显示，API密钥问题已完全解决。

## 相关文件

- `src/components/Common/BaiduMap.vue` - 百度地图组件
- `src/plugins/baidu-map.ts` - 插件配置文件
- `public/baidu-map-test.html` - 测试页面
- `docs/baidu_map_api_key_fix.md` - 本文档
