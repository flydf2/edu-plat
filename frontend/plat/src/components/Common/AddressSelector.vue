<template>
  <div class="address-selector">
    <!-- 地址输入 -->
    <div class="address-input-section">
      <el-input
        v-model="addressInput"
        placeholder="请输入详细地址"
        clearable
        @input="handleAddressInput"
        @change="handleAddressChange"
        @blur="handleAddressBlur"
      >
        <template #append>
          <el-button 
            type="primary" 
            @click="searchAddress"
            :loading="searching"
            :disabled="!addressInput.trim()"
          >
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
        </template>
      </el-input>
    </div>

    <!-- 定位按钮 -->
    <div class="location-section">
      <el-button 
        type="success" 
        @click="getCurrentLocation"
        :loading="locationLoading"
        :disabled="locationLoading"
      >
        <el-icon><Location /></el-icon>
        {{ locationLoading ? '定位中...' : '获取当前位置' }}
      </el-button>
      
      <el-button 
        type="info" 
        @click="openMapSelector"
        :disabled="locationLoading"
      >
        <el-icon><MapLocation /></el-icon>
        地图选择
      </el-button>
    </div>

    <!-- 坐标显示 -->
    <div v-if="coordinates.latitude && coordinates.longitude" class="coordinates-display">
      <div class="coordinate-item">
        <span class="coordinate-label">纬度:</span>
        <span class="coordinate-value">{{ coordinates.latitude.toFixed(6) }}</span>
      </div>
      <div class="coordinate-item">
        <span class="coordinate-label">经度:</span>
        <span class="coordinate-value">{{ coordinates.longitude.toFixed(6) }}</span>
      </div>
      <div class="coordinate-item">
        <span class="coordinate-label">地址:</span>
        <span class="coordinate-value">{{ selectedAddress }}</span>
      </div>
    </div>

    <!-- 地图选择器对话框 -->
    <el-dialog
      v-model="mapDialogVisible"
      title="地图选择位置"
      width="80%"
      :close-on-click-modal="false"
      :close-on-press-escape="false"
    >
      <div class="map-selector-container">
        <div class="map-search-bar">
          <el-input
            v-model="mapSearchAddress"
            placeholder="搜索地址"
            @keyup.enter="searchMapAddress"
          >
            <template #append>
              <el-button @click="searchMapAddress" :loading="mapSearching">
                <el-icon><Search /></el-icon>
              </el-button>
            </template>
          </el-input>
        </div>
        
        <div class="map-container">
          <div id="map-selector" class="map-selector"></div>
        </div>
        
        <div class="map-info">
          <p><strong>提示：</strong></p>
          <ul>
            <li>点击地图选择位置</li>
            <li>在搜索框中输入地址后点击搜索</li>
            <li>或直接使用当前已填入的地址</li>
          </ul>
          <div v-if="mapSelectedLocation" class="selected-location-info">
            <p><strong>选中位置：</strong></p>
            <p>地址：{{ mapSelectedLocation.address }}</p>
            <p>坐标：{{ mapSelectedLocation.latitude.toFixed(6) }}, {{ mapSelectedLocation.longitude.toFixed(6) }}</p>
          </div>
        </div>
      </div>
      
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="cancelMapSelection">取消</el-button>
          <el-button 
            type="primary" 
            @click="confirmMapSelection"
            :disabled="!mapSelectedLocation"
          >
            确认选择
          </el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch, onMounted, nextTick } from 'vue';
import { Search, Location, MapLocation } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';

// 定义组件属性
interface Props {
  modelValue: {
    address: string;
    latitude: number;
    longitude: number;
  };
  placeholder?: string;
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: '请输入详细地址'
});

// 定义事件
const emit = defineEmits<{
  'update:modelValue': [value: { address: string; latitude: number; longitude: number }];
}>();

// 响应式数据
const addressInput = ref('');
const searching = ref(false);
const locationLoading = ref(false);
const mapDialogVisible = ref(false);
const mapSearchAddress = ref('');
const mapSearching = ref(false);
const mapSelectedLocation = ref<{
  address: string;
  latitude: number;
  longitude: number;
} | null>(null);

// 坐标数据
const coordinates = reactive({
  latitude: 0,
  longitude: 0
});

// 选中的地址
const selectedAddress = ref('');

// 百度地图相关
let mapInstance: any = null;
let geocoder: any = null;
let marker: any = null;

// 监听props变化
watch(() => props.modelValue, (newVal) => {
  if (newVal) {
    coordinates.latitude = newVal.latitude || 0;
    coordinates.longitude = newVal.longitude || 0;
    selectedAddress.value = newVal.address || '';
    addressInput.value = newVal.address || '';
  }
}, { immediate: true, deep: true });

// 处理地址输入
const handleAddressInput = (value: string) => {
  selectedAddress.value = value;
  emitUpdate();
};

// 处理地址失焦
const handleAddressBlur = () => {
  if (addressInput.value.trim()) {
    selectedAddress.value = addressInput.value.trim();
    emitUpdate();
  }
};

// 处理地址变化
const handleAddressChange = (value: string) => {
  selectedAddress.value = value;
  addressInput.value = value;
  emitUpdate();
};

// 搜索地址
const searchAddress = async () => {
  if (!addressInput.value.trim()) {
    ElMessage.warning('请输入地址');
    return;
  }

  searching.value = true;
  try {
    // 检查百度地图API是否已加载
    if (!(window as any).BMap) {
      await loadBaiduMapAPI();
    }
    
    // 创建地理编码器
    const geocoder = new (window as any).BMap.Geocoder();
    
    // 调用百度地图API进行地理编码
    geocoder.getPoint(addressInput.value.trim(), (point: any) => {
      searching.value = false;
      
      if (point) {
        // 获取地址详细信息
        geocoder.getLocation(point, (result: any) => {
          if (result) {
            const address = result.address;
            const latitude = point.lat;
            const longitude = point.lng;
            
            updateCoordinates(address, latitude, longitude);
            ElMessage.success('地址搜索完成');
          } else {
            // 如果无法获取详细地址，使用搜索的地址
            updateCoordinates(addressInput.value.trim(), point.lat, point.lng);
            ElMessage.success('地址搜索完成');
          }
        });
      } else {
        ElMessage.warning('未找到该地址，请检查地址是否正确');
      }
    }, '中国');
    
  } catch (error) {
    searching.value = false;
    ElMessage.error('地址搜索失败，请重试');
    console.error('地址搜索错误:', error);
  }
};

// 获取当前位置
const getCurrentLocation = async () => {
  locationLoading.value = true;
  try {
    const position = await new Promise<GeolocationPosition>((resolve, reject) => {
      navigator.geolocation.getCurrentPosition(resolve, reject, {
        timeout: 10000,
        maximumAge: 0,
        enableHighAccuracy: true
      });
    });

    const { latitude, longitude } = position.coords;
    
    // 通过坐标获取地址（实际项目中应该调用百度地图API）
    const address = await getAddressFromCoordinates(latitude, longitude);
    
    updateCoordinates(address, latitude, longitude);
    ElMessage.success('已获取当前位置');
  } catch (error) {
    console.error('获取位置失败:', error);
    if (error instanceof GeolocationPositionError) {
      switch (error.code) {
        case error.PERMISSION_DENIED:
          ElMessage.error('定位权限被拒绝，请在浏览器设置中允许定位');
          break;
        case error.POSITION_UNAVAILABLE:
          ElMessage.error('位置信息不可用');
          break;
        case error.TIMEOUT:
          ElMessage.error('定位超时，请重试');
          break;
        default:
          ElMessage.error('获取位置失败，请检查定位权限');
      }
    } else {
      ElMessage.error('获取位置失败，请重试');
    }
  } finally {
    locationLoading.value = false;
  }
};

// 通过坐标获取地址
const getAddressFromCoordinates = async (lat: number, lng: number): Promise<string> => {
  try {
    // 检查百度地图API是否已加载
    if (!(window as any).BMap) {
      await loadBaiduMapAPI();
    }
    
    // 创建地理编码器
    const geocoder = new (window as any).BMap.Geocoder();
    
    // 通过坐标获取地址
    return new Promise((resolve) => {
      const point = new (window as any).BMap.Point(lng, lat);
      geocoder.getLocation(point, (result: any) => {
        if (result && result.address) {
          resolve(result.address);
        } else {
          // 如果无法获取地址，返回坐标信息
          resolve(`坐标位置 (${lat.toFixed(6)}, ${lng.toFixed(6)})`);
        }
      });
    });
  } catch (error) {
    console.error('获取地址失败:', error);
    // 如果API调用失败，返回坐标信息
    return `坐标位置 (${lat.toFixed(6)}, ${lng.toFixed(6)})`;
  }
};

// 打开地图选择器
const openMapSelector = () => {
  mapDialogVisible.value = true;
  nextTick(() => {
    initMapSelector();
    // 自动填入当前地址到搜索框
    if (selectedAddress.value) {
      mapSearchAddress.value = selectedAddress.value;
      // 自动搜索当前地址
      setTimeout(() => {
        searchMapAddress();
      }, 500);
    }
  });
};

// 初始化地图选择器
const initMapSelector = () => {
  // 检查百度地图API是否已加载
  if (!(window as any).BMap) {
    loadBaiduMapAPI().then(() => {
      createMapSelector();
    });
  } else {
    createMapSelector();
  }
};

// 加载百度地图API
const loadBaiduMapAPI = (): Promise<void> => {
  return new Promise((resolve, reject) => {
    if ((window as any).BMap) {
      resolve();
      return;
    }

    const script = document.createElement('script');
    script.src = `//api.map.baidu.com/api?v=3.0&ak=B6esKEVSr7xb4Xn3naMQgGc6aJsripWb&callback=initMapSelectorCallback`;
    script.async = true;
    
    (window as any).initMapSelectorCallback = () => {
      resolve();
    };
    
    script.onerror = reject;
    document.head.appendChild(script);
  });
};

// 创建地图选择器
const createMapSelector = () => {
  const mapContainer = document.getElementById('map-selector');
  if (!mapContainer) return;

  // 创建地图实例
  mapInstance = new (window as any).BMap.Map('map-selector');
  
  // 设置默认中心点（北京）
  const center = new (window as any).BMap.Point(116.4074, 39.9042);
  mapInstance.centerAndZoom(center, 12);
  mapInstance.enableScrollWheelZoom(true);
  
  // 添加控件
  mapInstance.addControl(new (window as any).BMap.NavigationControl());
  mapInstance.addControl(new (window as any).BMap.ScaleControl());
  
  // 创建地理编码器
  geocoder = new (window as any).BMap.Geocoder();
  
  // 点击地图事件
  mapInstance.addEventListener('click', (e: any) => {
    const point = e.point;
    updateMapMarker(point);
    
    // 通过坐标获取地址
    geocoder.getLocation(point, (result: any) => {
      if (result) {
        mapSelectedLocation.value = {
          address: result.address,
          latitude: point.lat,
          longitude: point.lng
        };
      }
    });
  });
  
  // 如果有初始坐标，设置标记
  if (coordinates.latitude && coordinates.longitude) {
    const point = new (window as any).BMap.Point(coordinates.longitude, coordinates.latitude);
    updateMapMarker(point);
    mapInstance.centerAndZoom(point, 15);
  }
};

// 更新地图标记
const updateMapMarker = (point: any) => {
  if (marker) {
    mapInstance.removeOverlay(marker);
  }
  
  marker = new (window as any).BMap.Marker(point);
  mapInstance.addOverlay(marker);
  mapInstance.panTo(point);
};

// 搜索地图地址
const searchMapAddress = () => {
  if (!mapSearchAddress.value.trim() || !geocoder) return;
  
  mapSearching.value = true;
  geocoder.getPoint(mapSearchAddress.value, (point: any) => {
    mapSearching.value = false;
    
    if (point) {
      updateMapMarker(point);
      mapInstance.centerAndZoom(point, 15);
      
      // 获取地址信息
      geocoder.getLocation(point, (result: any) => {
        if (result) {
          mapSelectedLocation.value = {
            address: result.address,
            latitude: point.lat,
            longitude: point.lng
          };
          
          // 显示成功消息
          ElMessage.success(`已找到地址：${result.address}`);
        } else {
          // 如果无法获取详细地址，使用搜索的地址
          mapSelectedLocation.value = {
            address: mapSearchAddress.value.trim(),
            latitude: point.lat,
            longitude: point.lng
          };
          ElMessage.success(`已找到位置，坐标：${point.lat.toFixed(6)}, ${point.lng.toFixed(6)}`);
        }
      });
    } else {
      ElMessage.warning('未找到该地址，请检查地址是否正确');
    }
  }, '中国');
};

// 确认地图选择
const confirmMapSelection = () => {
  if (mapSelectedLocation.value) {
    updateCoordinates(
      mapSelectedLocation.value.address,
      mapSelectedLocation.value.latitude,
      mapSelectedLocation.value.longitude
    );
    mapDialogVisible.value = false;
    ElMessage.success('位置选择完成');
  }
};

// 取消地图选择
const cancelMapSelection = () => {
  mapDialogVisible.value = false;
  mapSelectedLocation.value = null;
};

// 更新坐标
const updateCoordinates = (address: string, lat: number, lng: number) => {
  coordinates.latitude = lat;
  coordinates.longitude = lng;
  selectedAddress.value = address;
  addressInput.value = address;
  emitUpdate();
};

// 发送更新事件
const emitUpdate = () => {
  emit('update:modelValue', {
    address: selectedAddress.value,
    latitude: coordinates.latitude,
    longitude: coordinates.longitude
  });
};

// 组件卸载时清理
onMounted(() => {
  // 初始化时同步数据
  if (props.modelValue) {
    coordinates.latitude = props.modelValue.latitude || 0;
    coordinates.longitude = props.modelValue.longitude || 0;
    selectedAddress.value = props.modelValue.address || '';
    addressInput.value = props.modelValue.address || '';
  }
});
</script>

<style scoped>
.address-selector {
  width: 100%;
}

.address-input-section {
  margin-bottom: 15px;
}

.location-section {
  display: flex;
  gap: 10px;
  margin-bottom: 15px;
}

.coordinates-display {
  background-color: #f5f7fa;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  padding: 15px;
  margin-top: 15px;
}

.coordinate-item {
  display: flex;
  margin-bottom: 8px;
}

.coordinate-item:last-child {
  margin-bottom: 0;
}

.coordinate-label {
  font-weight: 600;
  color: #606266;
  width: 60px;
  flex-shrink: 0;
}

.coordinate-value {
  color: #303133;
  font-family: 'Courier New', monospace;
}

.map-selector-container {
  height: 500px;
}

.map-search-bar {
  margin-bottom: 15px;
}

.map-container {
  height: 400px;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  overflow: hidden;
  margin-bottom: 15px;
}

.map-selector {
  width: 100%;
  height: 100%;
}

.map-info {
  background-color: #f5f7fa;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  padding: 15px;
}

.map-info p {
  margin: 5px 0;
}

.map-info ul {
  margin: 10px 0;
  padding-left: 20px;
}

.map-info li {
  margin: 5px 0;
  color: #606266;
}

.selected-location-info {
  margin-top: 10px;
  padding: 10px;
  background-color: #e1f3d8;
  border: 1px solid #b3d8a4;
  border-radius: 4px;
}

.dialog-footer {
  text-align: right;
}
</style>
