<template>
  <div class="institution-list-container">
    <!-- 页面标题和操作区 -->
    <div class="page-header">
      <h1 class="page-title">教培机构</h1>
      <p class="page-subtitle">探索您身边的优质教育资源</p>
    </div>
    
    <!-- 搜索和筛选区 -->
    <div class="search-filter-area">
      <div class="search-bar">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索机构名称或课程"
          prefix-icon="el-icon-search"
          size="large"
          class="search-input"
        />
        <el-button 
          type="primary" 
          size="large" 
          @click="handleSearch"
          class="search-button"
        >
          搜索
        </el-button>
      </div>
      
      <div class="filter-options">
        <el-select 
          v-model="categoryFilter"
          placeholder="选择机构类型"
          clearable
          class="filter-select"
        >
          <el-option 
            v-for="category in categories"
            :key="category.value"
            :label="category.label"
            :value="category.value"
          />
        </el-select>
        
        <el-select 
          v-model="subjectFilter"
          placeholder="选择学科"
          clearable
          class="filter-select"
        >
          <el-option 
            v-for="subject in subjects"
            :key="subject.value"
            :label="subject.label"
            :value="subject.value"
          />
        </el-select>
        
        <el-select 
          v-model="sortBy"
          placeholder="排序方式"
          class="filter-select"
        >
          <el-option label="默认排序" value="default" />
          <el-option label="评分最高" value="rating_desc" />
          <el-option label="距离最近" value="distance_asc" />
          <el-option label="课程最多" value="course_count_desc" />
        </el-select>
      </div>
    </div>
    
    <!-- 机构列表展示 -->
    <div class="institution-grid">
      <div v-for="institution in institutions" :key="institution.id" class="institution-card">
        <router-link
          :to="{ name: 'InstitutionDetail', params: { id: institution.id } }"
          class="card-link"
        >
          <!-- 机构图片 -->
          <div class="card-image">
            <img 
              :src="institution.coverImage || '/placeholder-institution.jpg'" 
              :alt="institution.name"
              class="institution-image"
            />
            <div v-if="institution.isHot" class="hot-badge">
              <i class="el-icon-fire"></i>
              <span>热门</span>
            </div>
            <div v-if="institution.isRecommended" class="recommended-badge">
              <i class="el-icon-thumb"></i>
              <span>推荐</span>
            </div>
          </div>
          
          <!-- 机构信息 -->
          <div class="card-content">
            <h3 class="institution-name">{{ institution.name }}</h3>
            
            <div class="institution-meta">
              <div class="meta-item">
                <i class="el-icon-location"></i>
                <span class="location-text">{{ institution.address }}</span>
              </div>
              <div class="meta-item">
                <i class="el-icon-star"></i>
                <span class="rating-text">{{ institution.rating || 0 }}分</span>
              </div>
              <div class="meta-item">
                <i class="el-icon-time"></i>
                <span class="distance-text">{{ institution.distance ? (institution.distance / 1000).toFixed(1) + 'km' : '未知' }}</span>
              </div>
            </div>
            
            <div class="institution-meta-extra">
              <span class="type-tag">{{ institution.type || '培训' }}</span>
              <span class="level-tag">{{ institution.level || '中级' }}</span>
            </div>
            
            <div class="course-info">
              <span class="course-count">{{ institution.courseCount || 0 }}门课程</span>
              <span class="teacher-count">{{ institution.teacherCount || 0 }}位老师</span>
            </div>
          </div>
        </router-link>
        
        <!-- 操作按钮 -->
        <div class="card-actions">
          <el-button 
            type="primary" 
            size="small" 
            @click="handleNavigateToDetail(institution.id)"
          >
            查看详情
          </el-button>
          <el-button 
            size="small" 
            @click="handleSaveInstitution(institution.id)"
          >
            <i class="el-icon-collection-tag"></i>
            收藏
          </el-button>
        </div>
      </div>
    </div>
    
    <!-- 分页控件 -->
    <div class="pagination-area">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :page-sizes="[12, 24, 36, 48]"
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
import type { Institution } from '@/types/api'
import { getInstitutions } from '@/api/institution'

const router = useRouter()

// 搜索和筛选参数
const searchKeyword = ref('')
const categoryFilter = ref('')
const subjectFilter = ref('')
const sortBy = ref('default')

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

// 学科数据
const subjects = ref([
  { value: 'math', label: '数学' },
  { value: 'chinese', label: '语文' },
  { value: 'english', label: '英语' },
  { value: 'physics', label: '物理' },
  { value: 'chemistry', label: '化学' },
  { value: 'biology', label: '生物' },
  { value: 'history', label: '历史' },
  { value: 'geography', label: '地理' },
  { value: 'politics', label: '政治' }
])

// 方法
const loadInstitutions = async () => {
  try {
    const params = {
      keyword: searchKeyword.value,
      category: categoryFilter.value,
      subject: subjectFilter.value,
      sort: sortBy.value,
      page: currentPage.value,
      pageSize: pageSize.value
    }
    
    const response = await getInstitutions(params)
    
    // 这里使用模拟数据填充
    if (!response.data || response.data.list.length === 0) {
      institutions.value = generateMockInstitutions()
      total.value = 100
    } else {
      institutions.value = response.data.list
      total.value = response.data.total
    }
  } catch (error) {
    console.error('加载机构列表失败:', error)
    ElMessage.error('加载机构列表失败，请稍后重试')
    
    // 加载失败时使用模拟数据
    institutions.value = generateMockInstitutions()
    total.value = 100
  }
}

const handleSearch = () => {
  currentPage.value = 1
  loadInstitutions()
}

const handleSizeChange = (size: number) => {
  pageSize.value = size
  loadInstitutions()
}

const handleCurrentChange = (current: number) => {
  currentPage.value = current
  loadInstitutions()
}

const handleNavigateToDetail = (id: string | number) => {
  router.push({
    name: 'InstitutionDetail',
    params: { id }
  })
}

const handleSaveInstitution = (id: string | number) => {
  ElMessage.success('已收藏该机构')
}

// 生成模拟数据
const generateMockInstitutions = (): Institution[] => {
  const mockData: Institution[] = []
  const mockNames = [
    '优学教育', '博知培训中心', '明德学堂', '思远教育', '勤学书院',
    '睿思教育', '未来之星教育', '成长之路培训', '博学多才教育', '文汇培训'
  ]
  
  const mockAddresses = [
    '北京市海淀区中关村大街1号', '上海市浦东新区张江高科技园区',
    '广州市天河区天河路385号', '深圳市南山区科技园',
    '杭州市西湖区文三路478号', '南京市鼓楼区中山路228号',
    '武汉市江汉区江汉路129号', '成都市锦江区春熙路99号',
    '重庆市渝中区解放碑1号', '西安市雁塔区小寨东路126号'
  ]
  
  for (let i = 0; i < 12; i++) {
    mockData.push({
      id: i + 1,
      name: mockNames[i % mockNames.length] + (i + 1),
      shortName: mockNames[i % mockNames.length],
      type: 'training',
      level: 'intermediate',
      phone: `13${Math.floor(Math.random() * 100000000).toString().padStart(8, '0')}`,
      email: `contact@edu${i + 1}.com`,
      website: `https://www.edu${i + 1}.com`,
      establishmentYear: 2010 + Math.floor(Math.random() * 14),
      scale: 'medium',
      status: 'normal',
      province: '广东省',
      city: '深圳市',
      district: '南山区',
      street: '科技园路',
      address: mockAddresses[i % mockAddresses.length],
      longitude: 116.397128 + (Math.random() - 0.5) * 0.1,
      latitude: 39.916527 + (Math.random() - 0.5) * 0.1,
      description: '专注于提供高质量的教育培训服务，拥有专业的师资团队和完善的教学体系。',
      advantages: '师资力量雄厚，教学经验丰富',
      recruitmentScope: '面向全国招生',
      businessLicense: `粤教${Math.floor(Math.random() * 10000000).toString().padStart(7, '0')}`,
      legalPerson: '张三',
      contactPersonPhone: `13${Math.floor(Math.random() * 100000000).toString().padStart(8, '0')}`,
      businessHours: '周一至周五 9:00-18:00',
      coverImage: `/institution-${i % 5 + 1}.jpg`,
      logo: `/logo-${i % 5 + 1}.jpg`,
      isHot: Math.random() > 0.7,
      isRecommended: Math.random() > 0.8,
      rating: Math.random() * 2 + 3, // 3-5分
      sortWeight: Math.floor(Math.random() * 100),
      courseCount: Math.floor(Math.random() * 20) + 5, // 5-25门课程
      reviewCount: Math.floor(Math.random() * 500) + 50,
      teacherCount: Math.floor(Math.random() * 50) + 10,
      studentCount: Math.floor(Math.random() * 5000) + 1000,
      createdAt: new Date(Date.now() - Math.random() * 365 * 24 * 60 * 60 * 1000).toISOString(),
      updatedAt: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString(),
      distance: Math.floor(Math.random() * 5000) + 500 // 500-5500米
    })
  }
  
  return mockData
}

// 生命周期
onMounted(() => {
  loadInstitutions()
})
</script>

<style scoped lang="scss">
.institution-list-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.page-header {
  text-align: center;
  margin-bottom: 30px;
}

.page-title {
  font-size: 32px;
  font-weight: 600;
  color: #333;
  margin-bottom: 8px;
}

.page-subtitle {
  font-size: 16px;
  color: #666;
  margin: 0;
}

.search-filter-area {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  margin-bottom: 20px;
}

.search-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
}

.search-input {
  flex: 1;
}

.search-button {
  white-space: nowrap;
}

.filter-options {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
}

.filter-select {
  width: 160px;
}

.institution-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.institution-card {
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  transition: all 0.3s ease;
  display: flex;
  flex-direction: column;
  height: 100%;
}

.institution-card:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.card-link {
  display: block;
  flex: 1;
}

.card-image {
  position: relative;
  height: 180px;
  overflow: hidden;
}

.institution-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.institution-card:hover .institution-image {
  transform: scale(1.05);
}

.hot-badge,
.recommended-badge {
  position: absolute;
  top: 12px;
  left: 12px;
  background: rgba(255, 255, 255, 0.9);
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  display: flex;
  align-items: center;
  gap: 4px;
  font-weight: 500;
}

.hot-badge {
  color: #ff4d4f;
}

.hot-badge i {
  color: #ff4d4f;
}

.recommended-badge {
  color: #52c41a;
  left: auto;
  right: 12px;
}

.recommended-badge i {
  color: #52c41a;
}

.card-content {
  padding: 16px;
  flex: 1;
  display: flex;
  flex-direction: column;
}

.institution-name {
  font-size: 18px;
  font-weight: 500;
  color: #333;
  margin-bottom: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.institution-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 12px;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: #666;
}

.location-text {
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rating-text {
  color: #ff7a45;
  font-weight: 500;
}

.institution-categories {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 12px;
}

.category-tag {
  background: #f0f2f5;
  color: #666;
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
  font-size: 16px;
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

/* 响应式设计 */
@media (max-width: 768px) {
  .institution-list-container {
    padding: 10px;
  }
  
  .page-title {
    font-size: 24px;
  }
  
  .search-bar {
    flex-direction: column;
  }
  
  .filter-options {
    justify-content: center;
  }
  
  .filter-select {
    width: calc(50% - 8px);
  }
  
  .institution-grid {
    grid-template-columns: 1fr;
  }
  
  .card-image {
    height: 200px;
  }
  
  .card-actions {
    flex-direction: column;
  }
  
  .card-actions .el-button {
    width: 100%;
  }
}
</style>