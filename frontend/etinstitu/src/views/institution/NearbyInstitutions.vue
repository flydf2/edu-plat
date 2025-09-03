<template>
  <div class="nearby-institutions-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <i class="el-icon-location location-icon"></i>
          附近机构
        </h1>
        <p class="page-subtitle">
          探索您身边的优质教育资源，让学习更便捷
        </p>
      </div>
    </div>
    
    <!-- 位置选择和筛选区域 -->
    <div class="filter-section">
      <div class="location-selection">
        <div class="current-location">
          <span class="location-label">当前位置:</span>
          <el-button 
            :loading="gettingLocation" 
            type="primary" 
            @click="getCurrentLocation"
            class="location-button"
          >
            <i class="el-icon-location"></i>
            {{ currentLocationText || '获取位置' }}
          </el-button>
          <el-input
            v-model="customLocation"
            placeholder="手动输入位置"
            prefix-icon="el-icon-map-marker"
            size="small"
            class="custom-location-input"
            @keyup.enter="searchLocation"
          />
          <el-button 
            @click="searchLocation"
            size="small"
            class="search-location-button"
          >
            <i class="el-icon-search"></i>
          </el-button>
        </div>
        
        <div class="distance-filter">
          <span class="filter-label">搜索范围:</span>
          <el-slider 
            v-model="searchRadius"
            :min="1"
            :max="20"
            :step="1"
            show-stops
            @change="handleRadiusChange"
          />
          <span class="radius-value">{{ searchRadius }}公里</span>
        </div>
      </div>
      
      <div class="filter-options">
        <div class="category-filter">
          <span class="filter-label">机构类型:</span>
          <el-select 
            v-model="categoryFilter"
            placeholder="全部分类"
            clearable
            @change="handleFilterChange"
          >
            <el-option 
              v-for="category in categories"
              :key="category.value"
              :label="category.label"
              :value="category.value"
            />
          </el-select>
        </div>
        
        <div class="sort-options">
          <span class="filter-label">排序方式:</span>
          <el-radio-group v-model="sortBy">
            <el-radio-button label="distance">距离最近</el-radio-button>
            <el-radio-button label="rating">评分最高</el-radio-button>
            <el-radio-button label="course_count">课程最多</el-radio-button>
          </el-radio-group>
        </div>
      </div>
    </div>
    
    <!-- 地图和列表切换视图 -->
    <div class="view-switcher">
      <el-radio-group v-model="viewMode" size="small">
        <el-radio-button label="list">列表视图</el-radio-button>
        <el-radio-button label="map">地图视图</el-radio-button>
      </el-radio-group>
    </div>
    
    <!-- 机构列表视图 -->
    <div v-if="viewMode === 'list'" class="institutions-list">
      <div class="stats-summary">
        <span class="stats-text">
          共找到 <strong>{{ institutions.length }}</strong> 家机构，距离您 <strong>{{ currentLocationText || '未知位置' }}</strong> 周围 {{ searchRadius }} 公里内
        </span>
      </div>
      
      <div class="institutions-grid">
        <div 
          v-for="institution in institutions" 
          :key="institution.id"
          class="institution-card"
        >
          <router-link
            :to="{ name: 'InstitutionDetail', params: { id: institution.id } }"
            class="card-link"
          >
            <!-- 卡片头部：图片和距离信息 -->
            <div class="card-header">
              <div class="card-image">
                <img 
                  :src="institution.coverImage || '/placeholder-institution.jpg'"
                  :alt="institution.name"
                  class="institution-image"
                />
              </div>
              <div class="distance-badge">
                <i class="el-icon-location"></i>
                <span>{{ (institution.distance / 1000).toFixed(1) }}km</span>
              </div>
            </div>
            
            <!-- 卡片内容 -->
            <div class="card-content">
              <h3 class="institution-name">{{ institution.name }}</h3>
              
              <!-- 评分信息 -->
              <div class="rating-info">
                <el-rate 
                  v-model="institution.rating" 
                  disabled 
                  show-score 
                  text-color="#ff9942" 
                  score-template="{{ value }}"
                  size="small"
                />
              </div>
              
              <!-- 机构地址 -->
              <div class="institution-address">
                <i class="el-icon-map-marker"></i>
                <span>{{ institution.address }}</span>
              </div>
              
              <!-- 机构分类 -->
              <div class="institution-categories">
                <span 
                  v-for="category in institution.categories"
                  :key="category.id"
                  class="category-tag"
                >
                  {{ category.name }}
                </span>
              </div>
              
              <!-- 价格和课程信息 -->
              <div class="course-info">
                <span class="course-count">{{ institution.courseCount }}门课程</span>
                <span class="price-range">
                  ￥{{ institution.minPrice }}起
                </span>
              </div>
            </div>
          </router-link>
          
          <!-- 操作按钮 -->
          <div class="card-actions">
            <el-button 
              type="primary" 
              size="small" 
              @click="handleViewDetail(institution.id)"
            >
              查看详情
            </el-button>
            <el-button 
              size="small" 
              @click="handleNavigation(institution)"
            >
              <i class="el-icon-map"></i>
              导航
            </el-button>
          </div>
        </div>
      </div>
      
      <!-- 分页控件 -->
      <div class="pagination-area">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[12, 24, 36]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>
    
    <!-- 地图视图 -->
    <div v-else-if="viewMode === 'map'" class="map-view">
      <div class="map-container">
        <!-- 这里是地图容器，实际项目中需要集成地图API -->
        <div class="map-placeholder">
          <div class="map-loading" v-if="loadingMap">
            <el-icon><Loading /></el-icon>
            <span>加载地图中...</span>
          </div>
          <div class="map-content" v-else>
            <div class="map-marker" v-for="institution in institutions" :key="institution.id">
              <!-- 地图标记点，实际项目中需要使用地图API的标记 -->
              <div class="marker-tooltip">
                <div class="tooltip-header">
                  <h4>{{ institution.name }}</h4>
                  <span class="marker-distance">{{ (institution.distance / 1000).toFixed(1) }}km</span>
                </div>
                <div class="tooltip-content">
                  <p class="marker-rating">评分: {{ institution.rating }}分</p>
                  <p class="marker-courses">{{ institution.courseCount }}门课程</p>
                  <div class="marker-actions">
                    <button @click="handleViewDetail(institution.id)">详情</button>
                    <button @click="handleNavigation(institution)">导航</button>
                  </div>
                </div>
              </div>
            </div>
            <!-- 当前位置标记 -->
            <div v-if="currentLat && currentLng" class="current-position-marker">
              <i class="el-icon-location"></i>
              <span>我的位置</span>
            </div>
          </div>
        </div>
      </div>
      
      <!-- 地图下方的机构列表 -->
      <div class="map-bottom-list">
        <div class="list-header">
          <h3>附近机构列表</h3>
          <span class="list-count">{{ institutions.length }}家机构</span>
        </div>
        <div class="map-institutions-list">
          <div 
            v-for="institution in institutions.slice(0, 5)" 
            :key="institution.id"
            class="map-institution-item"
          >
            <div class="item-info">
              <h4 class="item-name">{{ institution.name }}</h4>
              <p class="item-distance">距离: {{ (institution.distance / 1000).toFixed(1) }}km</p>
              <p class="item-address">{{ institution.address }}</p>
            </div>
            <div class="item-actions">
              <el-button 
                size="small" 
                @click="handleViewDetail(institution.id)"
              >
                详情
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'
import type { Institution } from '@/types/api'
import { getNearbyInstitutions } from '@/api/institution'

const router = useRouter()

// 地图和位置相关
const viewMode = ref<'list' | 'map'>('list')
const gettingLocation = ref(false)
const loadingMap = ref(false)
const currentLat = ref<number | null>(null)
const currentLng = ref<number | null>(null)
const currentLocationText = ref('')
const customLocation = ref('')
const searchRadius = ref(5) // 默认5公里

// 筛选和排序参数
const sortBy = ref('distance')
const categoryFilter = ref('')

// 分页参数
const currentPage = ref(1)
const pageSize = ref(12)
const total = ref(0)

// 机构数据
const institutions = ref<Institution[]>([])

// 机构分类数据
const categories = ref([
  { value: 'primary', label: '小学教育' },
  { value: 'middle', label: '初中教育' },
  { value: 'high', label: '高中教育' },
  { value: 'language', label: '语言培训' },
  { value: 'art', label: '艺术培训' },
  { value: 'sports', label: '体育培训' },
  { value: 'tech', label: '科技培训' },
  { value: 'vocational', label: '职业培训' }
])

// 方法
const getCurrentLocation = () => {
  gettingLocation.value = true
  
  // 模拟获取地理位置
  setTimeout(() => {
    // 这里模拟获取到北京的位置
    currentLat.value = 39.916527
    currentLng.value = 116.397128
    currentLocationText.value = '北京市海淀区'
    gettingLocation.value = false
    
    ElMessage.success('位置获取成功')
    loadNearbyInstitutions()
  }, 1500)
}

const searchLocation = () => {
  if (!customLocation.value.trim()) {
    ElMessage.warning('请输入位置信息')
    return
  }
  
  gettingLocation.value = true
  
  // 模拟搜索位置
  setTimeout(() => {
    currentLocationText.value = customLocation.value.trim()
    
    // 模拟根据位置名称获取经纬度（这里使用固定值）
    currentLat.value = 39.916527 + (Math.random() - 0.5) * 0.1
    currentLng.value = 116.397128 + (Math.random() - 0.5) * 0.1
    
    gettingLocation.value = false
    ElMessage.success('位置搜索成功')
    loadNearbyInstitutions()
  }, 1000)
}

const loadNearbyInstitutions = async () => {
  if (!currentLat.value || !currentLng.value) {
    ElMessage.warning('请先获取您的位置')
    return
  }
  
  try {
    const params = {
      lat: currentLat.value,
      lng: currentLng.value,
      radius: searchRadius.value,
      category: categoryFilter.value,
      sort: sortBy.value,
      page: currentPage.value,
      pageSize: pageSize.value
    }
    
    const response = await getNearbyInstitutions(params.latitude, params.longitude, params.radius)
    
    // 这里使用模拟数据填充
    if (!response.data || response.data.length === 0) {
      institutions.value = generateMockNearbyInstitutions()
      total.value = 36
    } else {
      institutions.value = response.data
      total.value = response.total
    }
  } catch (error) {
    console.error('加载附近机构失败:', error)
    ElMessage.error('加载附近机构失败，请稍后重试')
    
    // 加载失败时使用模拟数据
    institutions.value = generateMockNearbyInstitutions()
    total.value = 36
  }
}

const handleRadiusChange = () => {
  currentPage.value = 1
  loadNearbyInstitutions()
}

const handleFilterChange = () => {
  currentPage.value = 1
  loadNearbyInstitutions()
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  loadNearbyInstitutions()
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  loadNearbyInstitutions()
}

const handleViewDetail = (id: string | number) => {
  router.push({
    name: 'InstitutionDetail',
    params: { id }
  })
}

const handleNavigation = (institution: Institution) => {
  // 实际项目中应该调用地图导航API
  ElMessage.success(`正在打开到${institution.name}的导航`)
  console.log('导航到:', institution)
}

// 生成模拟附近机构数据
const generateMockNearbyInstitutions = (): Institution[] => {
  const mockData: Institution[] = []
  const mockNames = [
    '优学教育', '博知培训中心', '明德学堂', '思远教育', '勤学书院',
    '睿思教育', '未来之星教育', '成长之路培训', '博学多才教育', '文汇培训',
    '精英教育', '智慧树教育', '阳光教育', '新星培训', '领航教育'
  ]
  
  // 模拟当前位置（北京）
  const centerLat = currentLat.value || 39.916527
  const centerLng = currentLng.value || 116.397128
  
  // 根据半径生成随机位置
  for (let i = 0; i < 12; i++) {
    // 生成指定半径内的随机位置
    const radiusInDegrees = searchRadius.value / 111.32 // 1度约等于111.32公里
    const randomRadius = Math.random() * radiusInDegrees
    const randomAngle = Math.random() * 2 * Math.PI
    
    const lat = centerLat + randomRadius * Math.cos(randomAngle)
    const lng = centerLng + randomRadius * Math.sin(randomAngle)
    
    // 计算距离（米）
    const distance = Math.floor(Math.random() * (searchRadius.value * 1000))
    
    mockData.push({
      id: i + 1,
      name: mockNames[i % mockNames.length] + '分校',
      description: '专注于提供高质量的教育培训服务，拥有专业的师资团队和完善的教学体系。',
      address: `北京市海淀区${mockNames[i % mockNames.length]}路${i + 100}号`,
      longitude: lng,
      latitude: lat,
      rating: 3.5 + Math.random() * 1.5, // 3.5-5分
      coverImage: `/institution-${i % 5 + 1}.jpg`,
      courseCount: Math.floor(Math.random() * 20) + 5, // 5-25门课程
      minPrice: Math.floor(Math.random() * 1000) + 500, // 500-1500元
      maxPrice: Math.floor(Math.random() * 5000) + 1000, // 1000-6000元
      isHot: Math.random() > 0.7,
      isRecommended: Math.random() > 0.8,
      categories: [
        { id: 1, name: '小学教育' },
        { id: 2, name: '初中教育' }
      ],
      distance: distance
    })
  }
  
  // 按距离排序
  if (sortBy.value === 'distance') {
    mockData.sort((a, b) => {
      const distanceA = a.distance || 0
      const distanceB = b.distance || 0
      return distanceA - distanceB
    })
  }
  
  return mockData
}

// 生命周期
onMounted(() => {
  // 尝试自动获取位置
  getCurrentLocation()
})
</script>

<style scoped lang="scss">
.nearby-institutions-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  background: linear-gradient(135deg, #1890ff 0%, #40a9ff 100%);
  color: white;
  padding: 40px 0;
  text-align: center;
  border-radius: 12px;
  margin-bottom: 30px;
}

.header-content {
  max-width: 800px;
  margin: 0 auto;
}

.page-title {
  font-size: 36px;
  font-weight: 700;
  margin-bottom: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
}

.location-icon {
  font-size: 40px;
  animation: pulse 2s infinite alternate;
}

@keyframes pulse {
  from { opacity: 0.8; }
  to { opacity: 1; transform: scale(1.05); }
}

.page-subtitle {
  font-size: 16px;
  opacity: 0.9;
  margin: 0;
}

.filter-section {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  margin-bottom: 24px;
}

.location-selection {
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.current-location {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.location-label,
.filter-label {
  font-size: 14px;
  color: #666;
  font-weight: 500;
  white-space: nowrap;
}

.location-button {
  white-space: nowrap;
}

.custom-location-input {
  flex: 1;
  min-width: 200px;
}

.search-location-button {
  white-space: nowrap;
}

.distance-filter {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.distance-filter .el-slider {
  flex: 1;
  min-width: 200px;
}

.radius-value {
  font-size: 14px;
  font-weight: 600;
  color: #1890ff;
  white-space: nowrap;
}

.filter-options {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px;
}

.category-filter,
.sort-options {
  display: flex;
  align-items: center;
  gap: 12px;
}

.view-switcher {
  background: #fff;
  padding: 12px 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  margin-bottom: 24px;
  display: flex;
  justify-content: flex-end;
}

/* 列表视图样式 */
.institutions-list {
  background: #fff;
  padding: 24px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  margin-bottom: 24px;
}

.stats-summary {
  text-align: center;
  margin-bottom: 24px;
  padding-bottom: 24px;
  border-bottom: 1px solid #f0f0f0;
}

.stats-text {
  font-size: 16px;
  color: #666;
}

.stats-text strong {
  color: #1890ff;
}

.institutions-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
  gap: 24px;
  margin-bottom: 24px;
}

.institution-card {
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  transition: all 0.3s ease;
  display: flex;
  flex-direction: column;
}

.institution-card:hover {
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.1);
  transform: translateY(-4px);
}

.card-link {
  display: block;
  flex: 1;
}

.card-header {
  position: relative;
  height: 180px;
  overflow: hidden;
}

.card-image {
  width: 100%;
  height: 100%;
}

.institution-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.5s ease;
}

.institution-card:hover .institution-image {
  transform: scale(1.05);
}

.distance-badge {
  position: absolute;
  top: 12px;
  right: 12px;
  background: rgba(255, 255, 255, 0.9);
  padding: 6px 12px;
  border-radius: 16px;
  font-size: 13px;
  font-weight: 600;
  color: #1890ff;
  display: flex;
  align-items: center;
  gap: 4px;
}

.card-content {
  padding: 16px;
  display: flex;
  flex-direction: column;
  flex: 1;
}

.institution-name {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0 0 8px 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rating-info {
  margin-bottom: 8px;
}

.institution-address {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: #666;
  margin-bottom: 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.institution-categories {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 12px;
}

.category-tag {
  background: #e6f7ff;
  color: #1890ff;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
}

.course-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: auto;
  padding-top: 12px;
  border-top: 1px solid #f0f0f0;
}

.course-count {
  font-size: 14px;
  color: #666;
}

.price-range {
  font-size: 14px;
  font-weight: 600;
  color: #ff4d4f;
}

.card-actions {
  padding: 0 16px 16px;
  display: flex;
  gap: 8px;
}

.pagination-area {
  display: flex;
  justify-content: center;
  margin-top: 30px;
}

/* 地图视图样式 */
.map-view {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  overflow: hidden;
}

.map-container {
  height: 500px;
  background: #f5f5f5;
  position: relative;
}

.map-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}

.map-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  color: #666;
}

.map-content {
  width: 100%;
  height: 100%;
  position: relative;
}

.map-marker {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  /* 实际项目中会根据经纬度计算位置 */
}

.marker-tooltip {
  background: white;
  padding: 12px;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  min-width: 200px;
}

.tooltip-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.tooltip-header h4 {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: #333;
}

.marker-distance {
  font-size: 12px;
  color: #1890ff;
  font-weight: 600;
}

.tooltip-content {
  margin-bottom: 8px;
}

.marker-rating,
.marker-courses {
  margin: 4px 0;
  font-size: 13px;
  color: #666;
}

.marker-actions {
  display: flex;
  gap: 8px;
}

.marker-actions button {
  flex: 1;
  padding: 4px 8px;
  border: 1px solid #d9d9d9;
  background: white;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
  transition: all 0.3s;
}

.marker-actions button:hover {
  color: #1890ff;
  border-color: #1890ff;
}

.current-position-marker {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  display: flex;
  flex-direction: column;
  align-items: center;
  color: #1890ff;
  font-weight: 600;
}

.current-position-marker i {
  font-size: 32px;
  animation: pulse 1.5s infinite alternate;
}

.map-bottom-list {
  max-height: 300px;
  overflow-y: auto;
  border-top: 1px solid #f0f0f0;
}

.list-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #f0f0f0;
  background: #fafafa;
}

.list-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #333;
}

.list-count {
  font-size: 14px;
  color: #666;
}

.map-institutions-list {
  padding: 8px 0;
}

.map-institution-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #f0f0f0;
  transition: background-color 0.3s;
}

.map-institution-item:hover {
  background-color: #f5f5f5;
}

.map-institution-item:last-child {
  border-bottom: none;
}

.item-info {
  flex: 1;
}

.item-name {
  margin: 0 0 4px 0;
  font-size: 15px;
  font-weight: 500;
  color: #333;
}

.item-distance {
  margin: 0 0 4px 0;
  font-size: 13px;
  color: #1890ff;
  font-weight: 500;
}

.item-address {
  margin: 0;
  font-size: 13px;
  color: #666;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-actions {
  margin-left: 16px;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .institutions-grid {
    grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
    gap: 20px;
  }
}

@media (max-width: 768px) {
  .nearby-institutions-container {
    padding: 10px;
  }
  
  .page-title {
    font-size: 28px;
  }
  
  .current-location {
    flex-direction: column;
    align-items: stretch;
  }
  
  .filter-options {
    flex-direction: column;
    align-items: stretch;
  }
  
  .category-filter,
  .sort-options {
    justify-content: center;
  }
  
  .institutions-grid {
    grid-template-columns: 1fr;
  }
  
  .card-actions {
    flex-direction: column;
  }
  
  .map-container {
    height: 300px;
  }
  
  .map-bottom-list {
    max-height: 200px;
  }
  
  .map-institution-item {
    flex-direction: column;
    align-items: stretch;
    gap: 12px;
  }
  
  .item-actions {
    margin-left: 0;
    justify-content: flex-end;
  }
}
</style>