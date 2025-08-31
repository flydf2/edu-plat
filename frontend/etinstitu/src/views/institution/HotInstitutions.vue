<template>
  <div class="hot-institutions-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <i class="el-icon-fire hot-icon"></i>
          热门机构
        </h1>
        <p class="page-subtitle">
          发现最受欢迎的教培机构，助您找到优质的教育资源
        </p>
      </div>
    </div>
    
    <!-- 排序和筛选区域 -->
    <div class="filter-section">
      <div class="filter-options">
        <div class="sort-options">
          <span class="filter-label">排序方式:</span>
          <el-radio-group v-model="sortBy">
            <el-radio-button label="popularity">人气优先</el-radio-button>
            <el-radio-button label="rating">评分最高</el-radio-button>
            <el-radio-button label="course_count">课程最多</el-radio-button>
          </el-radio-group>
        </div>
        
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
      </div>
    </div>
    
    <!-- 热门机构榜单 -->
    <div class="hot-institutions-list">
      <!-- 头部统计信息 -->
      <div class="stats-header">
        <div class="stat-item">
          <span class="stat-number">{{ institutions.length }}</span>
          <span class="stat-label">热门机构</span>
        </div>
        <div class="stat-item">
          <span class="stat-number">{{ totalCourses }}</span>
          <span class="stat-label">热门课程</span>
        </div>
        <div class="stat-item">
          <span class="stat-number">{{ averageRating.toFixed(1) }}</span>
          <span class="stat-label">平均评分</span>
        </div>
      </div>
      
      <!-- 机构列表 -->
      <div class="institutions-grid">
        <div 
          v-for="(institution, index) in institutions" 
          :key="institution.id"
          class="hot-institution-card"
        >
          <div class="card-rank">
            <span 
              :class="{
                'rank-first': index === 0,
                'rank-second': index === 1,
                'rank-third': index === 2,
                'rank-normal': index >= 3
              }"
            >
              {{ index + 1 }}
            </span>
          </div>
          
          <router-link
            :to="{ name: 'InstitutionDetail', params: { id: institution.id } }"
            class="card-content"
          >
            <div class="card-media">
              <img 
                :src="institution.coverImage || '/placeholder-institution.jpg'"
                :alt="institution.name"
                class="institution-image"
              />
            </div>
            
            <div class="card-info">
              <div class="institution-header">
                <h3 class="institution-name">{{ institution.name }}</h3>
                <div class="popularity-score">
                  <i class="el-icon-fire"></i>
                  <span>{{ institution.popularityScore }}</span>
                </div>
              </div>
              
              <div class="institution-meta">
                <div class="meta-item">
                  <i class="el-icon-star rating-icon"></i>
                  <span class="rating-text">{{ institution.rating }}分</span>
                </div>
                <div class="meta-item">
                  <i class="el-icon-location"></i>
                  <span class="location-text">{{ institution.address }}</span>
                </div>
                <div class="meta-item">
                  <i class="el-icon-s-order"></i>
                  <span class="course-count">{{ institution.courseCount }}门课程</span>
                </div>
              </div>
              
              <div class="institution-categories">
                <span 
                  v-for="category in institution.categories"
                  :key="category.id"
                  class="category-tag"
                >
                  {{ category.name }}
                </span>
              </div>
              
              <div class="price-info">
                <span class="price-label">课程价格:</span>
                <span class="price-range">
                  ￥{{ institution.minPrice }} - ￥{{ institution.maxPrice }}
                </span>
              </div>
            </div>
          </router-link>
          
          <div class="card-badges">
            <div class="badge hot">
              <i class="el-icon-fire"></i>
              <span>热门</span>
            </div>
            <div v-if="institution.isRecommended" class="badge recommended">
              <i class="el-icon-thumb"></i>
              <span>推荐</span>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 分页控件 -->
    <div class="pagination-area">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :page-sizes="[10, 20, 30]"
        layout="total, sizes, prev, pager, next, jumper"
        :total="total"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { Institution } from '@/types/institution'
import { fetchHotInstitutions } from '@/api/institution'

// 筛选和排序参数
const sortBy = ref('popularity')
const categoryFilter = ref('')

// 分页参数
const currentPage = ref(1)
const pageSize = ref(10)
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

// 计算属性
const totalCourses = computed(() => {
  return institutions.value.reduce((sum, inst) => sum + (inst.courseCount || 0), 0)
})

const averageRating = computed(() => {
  if (institutions.value.length === 0) return 0
  const total = institutions.value.reduce((sum, inst) => sum + (inst.rating || 0), 0)
  return total / institutions.value.length
})

// 方法
const loadHotInstitutions = async () => {
  try {
    const params = {
      category: categoryFilter.value,
      sort: sortBy.value,
      page: currentPage.value,
      pageSize: pageSize.value
    }
    
    const response = await fetchHotInstitutions(params)
    
    // 这里使用模拟数据填充
    if (!response.data || response.data.length === 0) {
      institutions.value = generateMockHotInstitutions()
      total.value = 50
    } else {
      institutions.value = response.data
      total.value = response.total
    }
  } catch (error) {
    console.error('加载热门机构失败:', error)
    ElMessage.error('加载热门机构失败，请稍后重试')
    
    // 加载失败时使用模拟数据
    institutions.value = generateMockHotInstitutions()
    total.value = 50
  }
}

const handleFilterChange = () => {
  currentPage.value = 1
  loadHotInstitutions()
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  loadHotInstitutions()
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  loadHotInstitutions()
}

// 生成模拟热门机构数据
const generateMockHotInstitutions = (): Institution[] => {
  const mockData: Institution[] = []
  const mockNames = [
    '优学教育', '博知培训中心', '明德学堂', '思远教育', '勤学书院',
    '睿思教育', '未来之星教育', '成长之路培训', '博学多才教育', '文汇培训',
    '精英教育', '智慧树教育', '阳光教育', '新星培训', '领航教育'
  ]
  
  const mockAddresses = [
    '北京市海淀区中关村大街1号', '上海市浦东新区张江高科技园区',
    '广州市天河区天河路385号', '深圳市南山区科技园',
    '杭州市西湖区文三路478号', '南京市鼓楼区中山路228号',
    '武汉市江汉区江汉路129号', '成都市锦江区春熙路99号',
    '重庆市渝中区解放碑1号', '西安市雁塔区小寨东路126号'
  ]
  
  for (let i = 0; i < 10; i++) {
    mockData.push({
      id: i + 1,
      name: mockNames[i % mockNames.length] + '热门校区',
      description: '专注于提供高质量的教育培训服务，拥有专业的师资团队和完善的教学体系。',
      address: mockAddresses[i % mockAddresses.length],
      longitude: 116.397128 + (Math.random() - 0.5) * 0.1,
      latitude: 39.916527 + (Math.random() - 0.5) * 0.1,
      rating: 4.0 + Math.random() * 1.0, // 4-5分
      coverImage: `/institution-${i % 5 + 1}.jpg`,
      courseCount: Math.floor(Math.random() * 30) + 15, // 15-45门课程
      minPrice: Math.floor(Math.random() * 1000) + 800, // 800-1800元
      maxPrice: Math.floor(Math.random() * 6000) + 2000, // 2000-8000元
      isHot: true,
      isRecommended: Math.random() > 0.6,
      categories: [
        { id: 1, name: '小学教育' },
        { id: 2, name: '初中教育' }
      ],
      popularityScore: Math.floor(Math.random() * 5000) + 5000 // 5000-10000分
    })
  }
  
  // 按人气分数排序
  mockData.sort((a, b) => {
    const scoreA = a.popularityScore || 0
    const scoreB = b.popularityScore || 0
    return scoreB - scoreA
  })
  
  return mockData
}

// 监听排序方式变化
const unwatchSortBy = ref(() => {})

onMounted(() => {
  loadHotInstitutions()
  
  // 监听排序方式变化
  unwatchSortBy.value = () => {
    currentPage.value = 1
    loadHotInstitutions()
  }
})
</script>

<style scoped lang="scss">
.hot-institutions-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  background: linear-gradient(135deg, #ff7a45 0%, #ff4d4f 100%);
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

.hot-icon {
  font-size: 40px;
  animation: burn 2s infinite alternate;
}

@keyframes burn {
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

.filter-options {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px;
}

.sort-options,
.category-filter {
  display: flex;
  align-items: center;
  gap: 12px;
}

.filter-label {
  font-size: 14px;
  color: #666;
  font-weight: 500;
}

.hot-institutions-list {
  background: #fff;
  padding: 24px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  margin-bottom: 24px;
}

.stats-header {
  display: flex;
  justify-content: space-around;
  margin-bottom: 24px;
  padding-bottom: 24px;
  border-bottom: 1px solid #f0f0f0;
}

.stat-item {
  text-align: center;
}

.stat-number {
  display: block;
  font-size: 32px;
  font-weight: 700;
  color: #ff4d4f;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.institutions-grid {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.hot-institution-card {
  display: flex;
  align-items: center;
  background: #fafafa;
  border-radius: 8px;
  overflow: hidden;
  transition: all 0.3s ease;
  position: relative;
}

.hot-institution-card:hover {
  background: #fff;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
  transform: translateX(4px);
}

.card-rank {
  width: 60px;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  font-weight: 700;
  font-size: 24px;
}

.rank-first {
  color: #ffd700;
  background: linear-gradient(135deg, #fff8dc 0%, #fff 100%);
}

.rank-second {
  color: #c0c0c0;
  background: linear-gradient(135deg, #f5f5f5 0%, #fff 100%);
}

.rank-third {
  color: #cd7f32;
  background: linear-gradient(135deg, #fdf5e6 0%, #fff 100%);
}

.rank-normal {
  color: #666;
  background: linear-gradient(135deg, #fafafa 0%, #fff 100%);
}

.card-content {
  flex: 1;
  display: flex;
  padding: 16px;
  color: inherit;
  text-decoration: none;
}

.card-media {
  width: 120px;
  height: 120px;
  flex-shrink: 0;
  margin-right: 16px;
  border-radius: 6px;
  overflow: hidden;
}

.institution-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.card-info {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.institution-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.institution-name {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.popularity-score {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
  color: #ff4d4f;
  font-weight: 600;
  margin-left: 12px;
}

.popularity-score i {
  font-size: 16px;
}

.institution-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  margin-bottom: 8px;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: #666;
}

.rating-icon {
  color: #ff7a45;
}

.rating-text {
  color: #ff7a45;
  font-weight: 500;
}

.location-text {
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.institution-categories {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 8px;
}

.category-tag {
  background: #fff;
  color: #666;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 12px;
  border: 1px solid #e8e8e8;
}

.price-info {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: auto;
}

.price-label {
  font-size: 14px;
  color: #666;
}

.price-range {
  font-size: 14px;
  font-weight: 600;
  color: #ff4d4f;
}

.card-badges {
  position: absolute;
  top: 12px;
  right: 12px;
  display: flex;
  gap: 8px;
}

.badge {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
  background: rgba(255, 255, 255, 0.9);
}

.badge.hot {
  color: #ff4d4f;
}

.badge.recommended {
  color: #52c41a;
}

.badge i {
  font-size: 12px;
}

.pagination-area {
  display: flex;
  justify-content: center;
  margin-top: 30px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .hot-institutions-container {
    padding: 10px;
  }
  
  .page-title {
    font-size: 28px;
  }
  
  .filter-options {
    flex-direction: column;
    align-items: stretch;
  }
  
  .sort-options,
  .category-filter {
    justify-content: center;
  }
  
  .hot-institution-card {
    flex-direction: column;
    align-items: stretch;
  }
  
  .card-rank {
    width: 100%;
    height: 40px;
  }
  
  .card-content {
    flex-direction: column;
  }
  
  .card-media {
    width: 100%;
    height: 180px;
    margin-right: 0;
    margin-bottom: 16px;
  }
  
  .stats-header {
    flex-direction: column;
    gap: 16px;
  }
  
  .stat-number {
    font-size: 28px;
  }
}
</style>