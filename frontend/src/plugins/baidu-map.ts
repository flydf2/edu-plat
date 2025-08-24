import { BaiduMap } from 'vue-baidu-map-3x';

// 百度地图配置
export const baiduMapConfig = {
  // 百度地图API密钥
  ak: 'B6esKEVSr7xb4Xn3naMQgGc6aJsripWb',
  // 地图样式
  mapStyle: {
    style: 'midnight'
  },
  // 默认缩放级别
  defaultZoom: 15,
  // 默认中心点（北京）
  defaultCenter: {
    lng: 116.4074,
    lat: 39.9042
  }
};

// 百度地图插件安装函数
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

// 导出默认插件
export default {
  install: installBaiduMap
};
