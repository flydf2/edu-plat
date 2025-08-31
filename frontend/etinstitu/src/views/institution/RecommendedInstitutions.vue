<template>
  <div class="recommended-institutions-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <i class="el-icon-thumb recommended-icon"></i>
          推荐机构
        </h1>
        <p class="page-subtitle">
          为您精心挑选的优质教培机构，助您找到最适合的学习场所
        </p>
      </div>
    </div>
    
    <!-- 推荐理由和筛选区域 -->
    <div class="filter-section">
      <div class="recommendation-reasons">
        <div class="reason-item">
          <i class="el-icon-shield-check"></i>
          <span>严格筛选，品质保证</span>
        </div>
        <div class="reason-item">
          <i class="el-icon-medal"></i>
          <span>口碑良好，教学质量高</span>
        </div>
        <div class="reason-item">
          <i class="el-icon-star-off"></i>
          <span>学员评价优异</span>
        </div>
        <div class="reason-item">
          <i class="el-icon-s-order"></i>
          <span>课程丰富，选择多样</span>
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
            <el-radio-button label="default">默认排序</el-radio-button>
            <el-radio-button label="rating">评分最高</el-radio-button>
            <el-radio-button label="newest">最新推荐</el-radio-button>
          </el-radio-group>
        </div>
      </div>
    </div>
    
    <!-- 推荐机构列表 -->
    <div class="recommended-institutions-list">
      <!-- 机构列表网格 -->
      <div class="institutions-grid">
        <div 
          v-for="institution in institutions" 
          :key="institution.id"
          class="recommended-institution-card"
        >
          <router-link
            :to="{ name: 'InstitutionDetail', params: { id: institution.id } }"
            class="card-link"
          >
            <!-- 卡片头部：图片和推荐标签 -->
            <div class="card-header">
              <div class="card-image">
                <img 
                  :src="institution.coverImage || '/placeholder-institution.jpg'"
                  :alt="institution.name"
                  class="institution-image"
                />
              </div>
              <div class="card-badges">
                <div class="badge recommended">
                  <i class="el-icon-thumb"></i>
                  <span>官方推荐</span>
                </div>
                <div v-if="institution.isHot" class="badge hot">
                  <i class="el-icon-fire"></i>
                  <span>热门</span>
                </div>
              </div>
            </div>
            
            <!-- 卡片内容 -->
            <div class="card-content">
              <h3 class="institution-name">{{ institution.name }}</h3>
              
              <!-- 评分信息 -->
              <div class="rating-info">
                <div class="rating-stars">
                  <el-rate 
                    v-model="institution.rating" 
                    disabled 
                    show-score 
                    text-color="#ff9942" 
                    score-template="{{ value }}"
                  />
                </div>
                <div class="review-count">
                  ({{ institution.reviewCount || 0 }}条评价)
                </div>
              </div>
              
              <!-- 机构简介 -->
              <p class="institution-description">
                {{ truncateDescription(institution.description || '') }}
              </p>
              
              <!-- 机构特色 -->
              <div class="institution-features">
                <span 
                  v-for="feature in institution.features"
                  :key="feature.id"
                  class="feature-tag"
                >
                  {{ feature.name }}
                </span>
              </div>
              
              <!-- 价格和课程信息 -->
              <div class="institution-footer">
                <div class="price-info">
                  <span class="price-label">课程价格:</span>
                  <span class="price-range">
                    ￥{{ institution.minPrice }} - ￥{{ institution.maxPrice }}
                  </span>
                </div>
                <div class="course-count">
                  {{ institution.courseCount }}门课程
                </div>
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
              @click="handleSaveInstitution(institution.id)"
              :class="{ 'is-saved': isSaved(institution.id) }"
            >
              <i class="el-icon-collection-tag"></i>
              {{ isSaved(institution.id) ? '已收藏' : '收藏' }}
            </el-button>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 分页控件 -->
    <div class="pagination-area">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :page-sizes="[9, 18, 27]"
        layout="total, sizes, prev, pager, next, jumper"
        :total="total"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { Institution } from '@/types/institution'
import { fetchRecommendedInstitutions } from '@/api/institution'

const router = useRouter()

// 筛选和排序参数
const sortBy = ref('default')
const categoryFilter = ref('')

// 分页参数
const currentPage = ref(1)
const pageSize = ref(9)
const total = ref(0)

// 机构数据
const institutions = ref<Institution[]>([])

// 收藏的机构ID列表
const savedInstitutionIds = ref<Set<string | number>>(new Set())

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
const loadRecommendedInstitutions = async () => {
  try {
    const params = {
      category: categoryFilter.value,
      sort: sortBy.value,
      page: currentPage.value,
      pageSize: pageSize.value
    }
    
    const response = await fetchRecommendedInstitutions(params)
    
    // 这里使用模拟数据填充
    if (!response.data || response.data.length === 0) {
      institutions.value = generateMockRecommendedInstitutions()
      total.value = 45
    } else {
      institutions.value = response.data
      total.value = response.total
    }
  } catch (error) {
    console.error('加载推荐机构失败:', error)
    ElMessage.error('加载推荐机构失败，请稍后重试')
    
    // 加载失败时使用模拟数据
    institutions.value = generateMockRecommendedInstitutions()
    total.value = 45
  }
}

const handleFilterChange = () => {
  currentPage.value = 1
  loadRecommendedInstitutions()
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  loadRecommendedInstitutions()
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  loadRecommendedInstitutions()
}

const handleViewDetail = (id: string | number) => {
  router.push({
    name: 'InstitutionDetail',
    params: { id }
  })
}

const handleSaveInstitution = (id: string | number) => {
  if (savedInstitutionIds.value.has(id)) {
    savedInstitutionIds.value.delete(id)
    ElMessage.success('已取消收藏')
  } else {
    savedInstitutionIds.value.add(id)
    ElMessage.success('已收藏该机构')
  }
}

const isSaved = (id: string | number): boolean => {
  return savedInstitutionIds.value.has(id)
}

const truncateDescription = (description: string): string => {
  if (description.length <= 60) return description
  return description.substring(0, 60) + '...'
}

// 生成模拟推荐机构数据
const generateMockRecommendedInstitutions = (): Institution[] => {
  const mockData: Institution[] = []
  const mockNames = [
    '优学教育', '博知培训中心', '明德学堂', '思远教育', '勤学书院',
    '睿思教育', '未来之星教育', '成长之路培训', '博学多才教育', '文汇培训',
    '精英教育', '智慧树教育', '阳光教育', '新星培训', '领航教育',
    '状元教育', '学霸培训', '翰林教育', '学知堂', '知识海洋'
  ]
  
  const mockAddresses = [
    '北京市海淀区中关村大街1号', '上海市浦东新区张江高科技园区',
    '广州市天河区天河路385号', '深圳市南山区科技园',
    '杭州市西湖区文三路478号', '南京市鼓楼区中山路228号',
    '武汉市江汉区江汉路129号', '成都市锦江区春熙路99号',
    '重庆市渝中区解放碑1号', '西安市雁塔区小寨东路126号'
  ]
  
  const mockFeatures = [
    { id: 1, name: '名师授课' },
    { id: 2, name: '小班教学' },
    { id: 3, name: '一对一辅导' },
    { id: 4, name: '课后辅导' },
    { id: 5, name: '个性化定制' },
    { id: 6, name: '免费试听' },
    { id: 7, name: '优惠套餐' },
    { id: 8, name: '随到随学' }
  ]
  
  for (let i = 0; i < 9; i++) {
    // 随机选择2-4个特色
    const selectedFeatures = []
    const featureCount = Math.floor(Math.random() * 3) + 2
    const usedFeatureIds = new Set<number>()
    
    while (selectedFeatures.length < featureCount) {
      const randomIndex = Math.floor(Math.random() * mockFeatures.length)
      const feature = mockFeatures[randomIndex]
      if (!usedFeatureIds.has(feature.id)) {
        selectedFeatures.push(feature)
        usedFeatureIds.add(feature.id)
      }
    }
    
    mockData.push({
      id: i + 1,
      name: mockNames[i % mockNames.length] + '精品校区',
      description: '专注于提供高质量的教育培训服务，拥有专业的师资团队和完善的教学体系。我们致力于培养学生的综合能力，提高学习成绩，帮助学生实现自己的学习目标。',
      address: mockAddresses[i % mockAddresses.length],
      longitude: 116.397128 + (Math.random() - 0.5) * 0.1,
      latitude: 39.916527 + (Math.random() - 0.5) * 0.1,
      rating: 4.5 + Math.random() * 0.5, // 4.5-5分
      coverImage: `/institution-${i % 5 + 1}.jpg`,
      courseCount: Math.floor(Math.random() * 20) + 10, // 10-30门课程
      minPrice: Math.floor(Math.random() * 1000) + 1000, // 1000-2000元
      maxPrice: Math.floor(Math.random() * 8000) + 3000, // 3000-11000元
      isHot: Math.random() > 0.5,
      isRecommended: true,
      categories: [
        { id: 1, name: '小学教育' },
        { id: 2, name: '初中教育' }
      ],
      features: selectedFeatures,
      reviewCount: Math.floor(Math.random() * 500) + 100 // 100-600条评价
    })
  }
  
  return mockData
}

// 生命周期
onMounted(() => {
  loadRecommendedInstitutions()
})
</script>

<style scoped lang="scss">
.recommended-institutions-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  background: linear-gradient(135deg, #52c41a 0%, #73d13d 100%);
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

.recommended-icon {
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

.recommendation-reasons {
  display: flex;
  justify-content: space-around;
  flex-wrap: wrap;
  gap: 16px;
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.reason-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: #333;
  padding: 8px 16px;
  background: #f6ffed;
  border-radius: 20px;
  border: 1px solid #b7eb8f;
}

.reason-item i {
  color: #52c41a;
  font-size: 16px;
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

.filter-label {
  font-size: 14px;
  color: #666;
  font-weight: 500;
}

.recommended-institutions-list {
  background: #fff;
  padding: 24px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  margin-bottom: 24px;
}

.institutions-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
  gap: 24px;
}

.recommended-institution-card {
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  transition: all 0.3s ease;
  display: flex;
  flex-direction: column;
}

.recommended-institution-card:hover {
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.1);
  transform: translateY(-4px);
}

.card-link {
  display: block;
  flex: 1;
}

.card-header {
  position: relative;
  height: 200px;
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

.recommended-institution-card:hover .institution-image {
  transform: scale(1.05);
}

.card-badges {
  position: absolute;
  top: 12px;
  left: 12px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.badge {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 6px 12px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 600;
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(2px);
}

.badge.recommended {
  color: #52c41a;
  border: 1px solid #52c41a;
}

.badge.hot {
  color: #ff4d4f;
  border: 1px solid #ff4d4f;
}

.badge i {
  font-size: 12px;
}

.card-content {
  padding: 20px;
  display: flex;
  flex-direction: column;
  flex: 1;
}

.institution-name {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0 0 12px 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rating-info {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.rating-stars {
  flex: 1;
}

.review-count {
  font-size: 13px;
  color: #666;
}

.institution-description {
  font-size: 14px;
  color: #666;
  line-height: 1.5;
  margin-bottom: 16px;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.institution-features {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 16px;
}

.feature-tag {
  background: #f6ffed;
  color: #52c41a;
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 12px;
  border: 1px solid #b7eb8f;
}

.institution-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: auto;
  padding-top: 16px;
  border-top: 1px solid #f0f0f0;
}

.price-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.price-label {
  font-size: 14px;
  color: #666;
}

.price-range {
  font-size: 14px;
  font-weight: 600;
  color: #52c41a;
}

.course-count {
  font-size: 14px;
  color: #666;
}

.card-actions {
  padding: 0 20px 20px;
  display: flex;
  gap: 12px;
}

.card-actions .el-button {
  flex: 1;
}

.card-actions .el-button.is-saved {
  background-color: #f0f2f5;
  border-color: #d9d9d9;
  color: #666;
}

.pagination-area {
  display: flex;
  justify-content: center;
  margin-top: 30px;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .institutions-grid {
    grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
    gap: 20px;
  }
}

@media (max-width: 768px) {
  .recommended-institutions-container {
    padding: 10px;
  }
  
  .page-title {
    font-size: 28px;
  }
  
  .recommendation-reasons {
    flex-direction: column;
    gap: 8px;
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
  
  .card-header {
    height: 180px;
  }
  
  .card-actions {
    flex-direction: column;
  }
}
</style>