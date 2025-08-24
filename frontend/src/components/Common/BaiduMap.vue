<template>
  <div class="baidu-map-container">
    <div class="map-wrapper">
      <!-- 地图容器 - 始终存在 -->
      <div id="baidu-map" class="map" style="display: block;"></div>
      
      <!-- 地图加载状态 - 覆盖在地图容器上 -->
      <div v-if="!mapLoaded && !mapError" class="map-loading">
        <p>正在加载百度地图...</p>
        <el-button @click="loadBaiduMap" type="primary" size="small">重新加载</el-button>
      </div>
      
      <!-- 错误状态 - 覆盖在地图容器上 -->
      <div v-if="mapError" class="map-error">
        <p>{{ mapError }}</p>
        <el-button @click="loadBaiduMap" type="primary" size="small">重试</el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, nextTick } from 'vue';
import type { Task } from '@/api/task';
import { ElMessage } from 'element-plus';

// 定义组件属性
interface Props {
  task: Task;
  height?: string;
  showInfoWindow?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  height: '400px',
  showInfoWindow: false
});

// 地图状态
const mapLoaded = ref(false);
const mapError = ref('');
const mapInstance = ref<any>(null);

// 百度地图API密钥
const BAIDU_MAP_AK = 'B6esKEVSr7xb4Xn3naMQgGc6aJsripWb';

// 加载百度地图API
const loadBaiduMap = () => {
  mapError.value = '';
  mapLoaded.value = false;
  
  try {
    // 检查是否已经加载
    if ((window as any).BMap) {
      initMap();
      return;
    }
    
    // 创建script标签加载API
    const script = document.createElement('script');
    script.src = `//api.map.baidu.com/api?v=3.0&ak=${BAIDU_MAP_AK}&callback=initBaiduMap`;
    script.async = true;
    
    // 设置加载错误处理
    script.onerror = () => {
      mapError.value = '百度地图API加载失败，请检查网络连接';
    };
    
    // 设置全局回调函数
    (window as any).initBaiduMap = () => {
      nextTick(() => {
        initMap();
      });
    };
    
    // 添加到页面
    document.head.appendChild(script);
    
    // 设置超时处理
    setTimeout(() => {
      if (!(window as any).BMap) {
        mapError.value = '百度地图API加载超时，请重试';
      }
    }, 10000);
    
  } catch (error) {
    mapError.value = '加载百度地图时发生错误: ' + (error as Error).message;
  }
};

// 初始化地图
const initMap = () => {
  try {
    if (!(window as any).BMap) {
      mapError.value = '百度地图API未加载';
      return;
    }
    
    // 等待DOM更新完成
    nextTick(() => {
      // 获取地图容器
      const mapContainer = document.getElementById('baidu-map');
      if (!mapContainer) {
        setTimeout(() => {
          initMap();
        }, 100);
        return;
      }
      
      // 确保容器有正确的尺寸
      if (mapContainer.offsetHeight === 0 || mapContainer.offsetWidth === 0) {
        setTimeout(() => {
          initMap();
        }, 200);
        return;
      }
      
      // 计算地图中心点
      const center = props.task?.location?.latitude && props.task?.location?.longitude
        ? { lng: props.task.location.longitude, lat: props.task.location.latitude }
        : { lng: 116.4074, lat: 39.9042 }; // 默认北京坐标
      
      // 创建地图实例
      const map = new (window as any).BMap.Map('baidu-map');
      
      // 设置地图样式
      // map.setMapStyle({
      //   style: 'midnight'
      // });
      
      // 设置中心点和缩放级别
      map.centerAndZoom(new (window as any).BMap.Point(center.lng, center.lat), 15);
      
      // 启用滚轮缩放
      map.enableScrollWheelZoom(true);
      
      // 添加缩放控件
      map.addControl(new (window as any).BMap.NavigationControl());
      map.addControl(new (window as any).BMap.ScaleControl());
      
      // 添加定位控件
      // map.addControl(new (window as any).BMap.LocationControl({
      //   showAddressBar: true,
      //   enableAutoLocation: true
      // }));
      
      // 如果有任务位置，添加标记
      if (props.task?.location?.latitude && props.task?.location?.longitude) {
        const point = new (window as any).BMap.Point(
          props.task.location.longitude,
          props.task.location.latitude
        );
        
        // 创建标记
        const marker = new (window as any).BMap.Marker(point);
        map.addOverlay(marker);
        
        // 创建信息窗口
        const infoWindow = new (window as any).BMap.InfoWindow(createInfoWindowContent(), {
          width: 300,
          height: 200,
          title: props.task.title || '任务位置'
        });
        
        // 点击标记显示信息窗口
        marker.addEventListener('click', () => {
          map.openInfoWindow(infoWindow, point);
        });
        
        // 如果设置了自动显示信息窗口，则显示
        if (props.showInfoWindow) {
          setTimeout(() => {
            map.openInfoWindow(infoWindow, point);
          }, 1000);
        }
      }
      
      mapInstance.value = map;
      mapLoaded.value = true;
      
      // 强制重绘地图
      setTimeout(() => {
        map.reset();
      }, 100);
      
    });
    
  } catch (error) {
    mapError.value = '地图初始化失败: ' + (error as Error).message;
    console.error('地图初始化失败:', error);
  }
};

// 创建信息窗口内容
const createInfoWindowContent = () => {
  const task = props.task;
  return `
    <div style="padding: 10px;">
      <div style="margin-bottom: 10px;">
        <strong>${task.title || '任务标题'}</strong>
        <span style="margin-left: 10px; padding: 2px 6px; background: #1890ff; color: white; border-radius: 3px; font-size: 12px;">
          ${getStatusText(task.status)}
        </span>
      </div>
      <div style="font-size: 14px; line-height: 1.6; margin-bottom: 15px;">
        <div><strong>老师：</strong>${task.user?.nickname || task.user?.username || '未知'} | <strong>费用：</strong>${formatPrice(task.price)}</div>
        <div><strong>年级：</strong>${formatGrade(task.grade)} | <strong>学生：</strong>${task.student_count || 0}人</div>
        <div><strong>地址：</strong>${task.location?.address || '暂无地址'}</div>
      </div>
        <div style="text-align: center; padding-top: 10px; border-top: 1px solid #e4e7ed;">
          <button 
            onclick="window.openNavigation('${task.location.latitude}', '${task.location.longitude}', '${task.location.address || task.title}')"
            title="点击打开百度地图导航"
          >
            🗺️ 查询导航
          </button>
          <div style="margin-top: 8px; font-size: 12px; color: #999;">
            支持驾车、步行、公交导航
          </div>
        </div>
    </div>
  `;
};

// 获取状态文本
const getStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    active: '招募中',
    in_progress: '进行中',
    completed: '已完成',
    paused: '已暂停',
    cancelled: '已取消'
  };
  return statusMap[status] || status;
};

// 格式化年级
const formatGrade = (grade: string) => {
  const gradeMap: Record<string, string> = {
    grade1: '小学一年级',
    grade2: '小学二年级',
    grade3: '小学三年级',
    grade4: '小学四年级',
    grade5: '小学五年级',
    grade6: '小学六年级',
    grade7: '初中一年级',
    grade8: '初中二年级',
    grade9: '初中三年级',
    grade10: '高中一年级',
    grade11: '高中二年级',
    grade12: '高中三年级',
    university: '大学及以上',
    adult: '成人教育'
  };
  return gradeMap[grade] || grade;
};

// 格式化价格
const formatPrice = (price: any) => {
  if (!price) return '暂无';
  const unitMap: Record<string, string> = {
    per_hour: '元/小时',
    per_session: '元/次',
    total: '元/课程'
  };
  return `${price.amount}${unitMap[price.unit] || '元'}`;
};

// 打开百度地图导航
const openBaiduMapNavigation = (latitude: number, longitude: number, title: string) => {
  try {
    var origin = encodeURIComponent("我的位置");
    // 构建百度地图导航URL（驾车模式）
    const drivingUrl = `https://api.map.baidu.com/direction?origin=${origin}&destination=${encodeURIComponent(title)}&mode=driving&region=中国&output=html&src=webapp.baidu.openAPIdemo`;
    
    // 构建百度地图导航URL（步行模式）
    const walkingUrl = `https://api.map.baidu.com/direction?origin=${origin}&destination=${encodeURIComponent(title)}&mode=walking&region=中国&output=html&src=webapp.baidu.openAPIdemo`;
    
    // 构建百度地图导航URL（公交模式）
    const transitUrl = `https://api.map.baidu.com/direction?origin=${origin}&destination=${encodeURIComponent(title)}&mode=transit&region=中国&output=html&src=webapp.baidu.openAPIdemo`;
    
    // 显示导航选项
    ElMessage({
      message: '选择导航方式',
      type: 'info',
      duration: 3000,
      showClose: true
    });
    
    // 在新窗口中打开驾车导航（默认）
    window.open(transitUrl, '_blank');
    
    // 延迟打开其他导航选项
    setTimeout(() => {
      if (confirm('是否同时打开步行和公交导航？')) {
        window.open(walkingUrl, '_blank');
        setTimeout(() => {
          window.open(drivingUrl, '_blank');
        }, 500);
      }
    }, 1000);
    
  } catch (error) {
    console.error('打开导航失败:', error);
    ElMessage.error('打开导航失败，请手动复制坐标到地图应用');
  }
};

// 监听任务变化
watch(() => props.task, (newTask, oldTask) => {
  // 检查任务数据是否完整
  const hasLocationData = newTask && 
    newTask.location && 
    newTask.location.latitude && 
    newTask.location.longitude;
  
  if (hasLocationData) {
    if (mapLoaded.value && mapInstance.value) {
      // 如果地图已加载，重新初始化
      nextTick(() => {
        initMap();
      });
    } else {
      // 如果地图未加载，开始加载
      setTimeout(() => {
        loadBaiduMap();
      }, 100);
    }
  } else {
    // 即使数据不完整，也尝试加载地图API，以便后续数据更新时使用
    if (!mapLoaded.value && !(window as any).BMap) {
      setTimeout(() => {
        loadBaiduMap();
      }, 100);
    }
  }
}, { deep: true, immediate: true });

// 组件挂载后加载地图
onMounted(() => {
  // 延迟加载，确保DOM完全渲染
  setTimeout(() => {
    // 即使任务数据不完整，也先尝试加载地图API
    loadBaiduMap();
  }, 200);
  
  // 设置全局导航函数
  (window as any).openNavigation = (latitude: string, longitude: string, title: string) => {
    openBaiduMapNavigation(parseFloat(latitude), parseFloat(longitude), title);
  };
});
</script>

<style scoped>
.baidu-map-container {
  width: 100%;
  height: 100%;
}

.map-wrapper {
  width: 100%;
  height: v-bind(height);
  min-height: 300px;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  position: relative;
  display: flex;
  flex-direction: column;
}

.map-loading,
.map-error {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  background-color: rgba(245, 245, 245, 0.95);
  color: #666;
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 10;
}

.map-loading p,
.map-error p {
  margin-bottom: 15px;
  text-align: center;
}

.map-error {
  background-color: rgba(255, 242, 240, 0.95);
  color: #cf1322;
}

.map {
  width: 100%;
  height: 100%;
  min-height: 300px;
  min-width: 300px;
  background-color: #f0f0f0;
  border: 1px solid #ddd;
  position: relative;
  overflow: hidden;
}

/* 百度地图样式覆盖 */
:deep(.BMap_bubble_title) {
  display: none;
}

:deep(.BMap_bubble_content) {
  padding: 16px !important;
}

:deep(.BMap_bubble_close) {
  top: 8px !important;
  right: 8px !important;
}
</style>
