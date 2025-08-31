<template>
  <div class="course-list-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <h1>课程列表</h1>
        <p class="subtitle">发现适合您的优质课程</p>
      </div>
    </div>
    
    <!-- 面包屑导航 -->
    <el-breadcrumb separator-class="el-icon-arrow-right">
      <el-breadcrumb-item><router-link to="/">首页</router-link></el-breadcrumb-item>
      <el-breadcrumb-item>课程列表</el-breadcrumb-item>
    </el-breadcrumb>
    
    <!-- 搜索筛选区 -->
    <div class="search-filter-container">
      <!-- 搜索框 -->
      <div class="search-box">
        <el-input 
          v-model="searchQuery" 
          placeholder="搜索课程、机构或关键词..."
          prefix-icon="Search"
          clearable
          @keydown.enter="handleSearch"
        >
          <template #append>
            <el-button type="primary" @click="handleSearch">搜索</el-button>
          </template>
        </el-input>
      </div>
      
      <!-- 筛选条件 -->
      <div class="filter-options">
        <div class="filter-group">
          <span class="filter-label">课程类型：</span>
          <div class="filter-values">
            <el-tag 
              v-for="type in courseTypes" 
              :key="type.value"
              :type="selectedType === type.value ? 'primary' : ''"
              effect="plain"
              @click="selectType(type.value)"
            >
              {{ type.label }}
            </el-tag>
          </div>
        </div>
        
        <div class="filter-group">
          <span class="filter-label">学科分类：</span>
          <div class="filter-values">
            <el-tag 
              v-for="subject in subjects" 
              :key="subject.value"
              :type="selectedSubject === subject.value ? 'primary' : ''"
              effect="plain"
              @click="selectSubject(subject.value)"
            >
              {{ subject.label }}
            </el-tag>
          </div>
        </div>
        
        <div class="filter-group">
          <span class="filter-label">价格范围：</span>
          <div class="filter-values">
            <el-tag 
              v-for="price in priceRanges" 
              :key="price.value"
              :type="selectedPriceRange === price.value ? 'primary' : ''"
              effect="plain"
              @click="selectPriceRange(price.value)"
            >
              {{ price.label }}
            </el-tag>
          </div>
        </div>
        
        <div class="filter-group">
          <span class="filter-label">排序方式：</span>
          <div class="filter-values">
            <el-select 
              v-model="sortBy"
              placeholder="请选择排序方式"
              @change="handleSortChange"
            >
              <el-option label="默认排序" value="default" />
              <el-option label="价格从低到高" value="priceAsc" />
              <el-option label="价格从高到低" value="priceDesc" />
              <el-option label="评分最高" value="ratingDesc" />
              <el-option label="最新上线" value="newest" />
              <el-option label="销量最高" value="salesDesc" />
            </el-select>
          </div>
        </div>
      </div>
      
      <!-- 高级筛选折叠面板 -->
      <el-collapse class="advanced-filter" v-model="advancedFilterActive">
        <el-collapse-item title="高级筛选" name="1">
          <div class="advanced-filter-content">
            <div class="filter-row">
              <div class="filter-item">
                <span class="filter-label">机构名称：</span>
                <el-input 
                  v-model="advancedFilter.institutionName"
                  placeholder="请输入机构名称"
                  clearable
                  style="width: 200px;"
                />
              </div>
              
              <div class="filter-item">
                <span class="filter-label">课程难度：</span>
                <el-select 
                  v-model="advancedFilter.difficulty"
                  placeholder="请选择难度"
                  clearable
                  style="width: 150px;"
                >
                  <el-option label="入门级" value="beginner" />
                  <el-option label="中级" value="intermediate" />
                  <el-option label="高级" value="advanced" />
                </el-select>
              </div>
              
              <div class="filter-item">
                <span class="filter-label">授课方式：</span>
                <el-select 
                  v-model="advancedFilter.teachingMethod"
                  placeholder="请选择授课方式"
                  clearable
                  style="width: 150px;"
                >
                  <el-option label="面授" value="offline" />
                  <el-option label="在线" value="online" />
                  <el-option label="混合" value="hybrid" />
                </el-select>
              </div>
              
              <div class="filter-item">
                <span class="filter-label">课程时长：</span>
                <el-select 
                  v-model="advancedFilter.courseDuration"
                  placeholder="请选择课程时长"
                  clearable
                  style="width: 150px;"
                >
                  <el-option label="短期课程（<1个月）" value="short" />
                  <el-option label="中期课程（1-3个月）" value="medium" />
                  <el-option label="长期课程（>3个月）" value="long" />
                </el-select>
              </div>
            </div>
            
            <div class="filter-row">
              <div class="filter-item">
                <span class="filter-label">评分范围：</span>
                <el-input-number 
                  v-model="advancedFilter.minRating"
                  :min="0"
                  :max="5"
                  :step="0.5"
                  placeholder="最低评分"
                  style="width: 100px; margin-right: 10px;"
                />
                <span>-</span>
                <el-input-number 
                  v-model="advancedFilter.maxRating"
                  :min="0"
                  :max="5"
                  :step="0.5"
                  placeholder="最高评分"
                  style="width: 100px; margin-left: 10px;"
                />
              </div>
              
              <div class="filter-item">
                <span class="filter-label">特色标签：</span>
                <el-checkbox-group v-model="advancedFilter.featureTags">
                  <el-checkbox label="名师授课" />
                  <el-checkbox label="小班教学" />
                  <el-checkbox label="一对一辅导" />
                  <el-checkbox label="免费试听" />
                  <el-checkbox label="课后辅导" />
                  <el-checkbox label="随到随学" />
                </el-checkbox-group>
              </div>
            </div>
            
            <div class="filter-actions">
              <el-button @click="applyAdvancedFilter">应用筛选</el-button>
              <el-button @click="resetAdvancedFilter">重置</el-button>
            </div>
          </div>
        </el-collapse-item>
      </el-collapse>
    </div>
    
    <!-- 课程列表 -->
    <div class="course-grid" v-if="coursesData.length > 0">
      <div 
        v-for="course in coursesData" 
        :key="course.id"
        class="course-card"
      >
        <!-- 课程图片 -->
        <div class="course-image">
          <img :src="course.coverImage" alt="课程封面" class="cover-image">
          <div class="course-tags">
            <el-tag v-if="course.isHot" type="danger" size="small">热门</el-tag>
            <el-tag v-if="course.isRecommended" type="primary" size="small">推荐</el-tag>
          </div>
        </div>
        
        <!-- 课程信息 -->
        <div class="course-info">
          <!-- 课程标题 -->
          <h3 class="course-title">
            <router-link :to="{ name: 'CourseDetail', params: { id: course.id } }" @click="handleCourseClick(course.id)">
              {{ course.name }}
            </router-link>
          </h3>
          
          <!-- 机构信息 -->
          <div class="institution-info">
            <img :src="course.institutionLogo" alt="机构logo" class="institution-logo">
            <span class="institution-name">{{ course.institutionName }}</span>
          </div>
          
          <!-- 课程标签 -->
          <div class="course-meta">
            <el-tag 
              v-for="(tag, index) in course.tags.slice(0, 3)" 
              :key="index" 
              size="small"
              type="info"
              effect="plain"
            >
              {{ tag }}
            </el-tag>
            <span v-if="course.tags.length > 3" class="more-tags">+{{ course.tags.length - 3 }}</span>
          </div>
          
          <!-- 课程详情 -->
          <div class="course-details">
            <div class="detail-item">
              <el-icon class="detail-icon"><Clock /></el-icon>
              <span class="detail-text">{{ course.duration }}课时</span>
            </div>
            <div class="detail-item">
              <el-icon class="detail-icon"><User /></el-icon>
              <span class="detail-text">{{ course.studentCount }}人已报名</span>
            </div>
            <div class="detail-item">
              <el-icon class="detail-icon"><Location /></el-icon>
              <span class="detail-text">{{ course.location }}</span>
            </div>
          </div>
          
          <!-- 评分和价格 -->
          <div class="course-footer">
            <div class="course-rating">
              <el-rate v-model="course.rating" :max="5" :disabled="true" show-score score-template="{{ value }}" size="small" />
            </div>
            <div class="course-price">
              <span class="price-symbol">¥</span>
              <span class="price-value">{{ course.price }}</span>
              <span class="price-unit" v-if="course.priceUnit">/{{ course.priceUnit }}</span>
            </div>
          </div>
          
          <!-- 操作按钮 -->
          <div class="course-actions">
            <el-button 
              type="primary" 
              size="small" 
              @click="handleViewCourse(course.id)"
            >
              查看详情
            </el-button>
            <el-button 
              size="small" 
              @click="handleEnquiry(course.id)"
            >
              在线咨询
            </el-button>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 无数据提示 -->
    <div v-else class="no-data">
      <el-icon><Search /></el-icon>
      <p>暂无符合条件的课程</p>
      <el-button type="primary" @click="resetAllFilters">重置筛选条件</el-button>
    </div>
    
    <!-- 分页控件 -->
    <div v-if="coursesData.length > 0" class="pagination-container">
      <el-pagination 
        v-model:current-page="pagination.currentPage" 
        v-model:page-size="pagination.pageSize" 
        :page-sizes="[12, 24, 36, 48]"
        layout="total, sizes, prev, pager, next, jumper"
        :total="pagination.total"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
    
    <!-- 回到顶部按钮 -->
    <el-backtop :visible-height="300" :right="40" :bottom="40" />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search, Clock, User, Location } from '@element-plus/icons-vue'
import { getCourses } from '@/api/course'
import type { Course } from '@/types/course'

const router = useRouter()

// 搜索和筛选
const searchQuery = ref('')
const selectedType = ref('all')
const selectedSubject = ref('all')
const selectedPriceRange = ref('all')
const sortBy = ref('default')
const advancedFilterActive = ref([])

// 高级筛选
const advancedFilter = reactive({
  institutionName: '',
  difficulty: '',
  teachingMethod: '',
  courseDuration: '',
  minRating: 0,
  maxRating: 5,
  featureTags: [] as string[]
})

// 分页信息
const pagination = reactive({
  currentPage: 1,
  pageSize: 12,
  total: 0
})

// 课程数据
const coursesData = ref<Course[]>([])

// 课程类型
const courseTypes = [
  { label: '全部类型', value: 'all' },
  { label: '兴趣特长', value: 'hobby' },
  { label: '学历提升', value: 'education' },
  { label: '职业技能', value: 'skill' },
  { label: '语言培训', value: 'language' },
  { label: '考试认证', value: 'certification' },
  { label: '青少年教育', value: 'youth' }
]

// 学科分类
const subjects = [
  { label: '全部学科', value: 'all' },
  { label: '语文', value: 'chinese' },
  { label: '数学', value: 'math' },
  { label: '英语', value: 'english' },
  { label: '物理', value: 'physics' },
  { label: '化学', value: 'chemistry' },
  { label: '生物', value: 'biology' },
  { label: '历史', value: 'history' },
  { label: '地理', value: 'geography' },
  { label: '政治', value: 'politics' },
  { label: '编程', value: 'programming' },
  { label: '美术', value: 'art' },
  { label: '音乐', value: 'music' }
]

// 价格范围
const priceRanges = [
  { label: '全部价格', value: 'all' },
  { label: '免费', value: 'free' },
  { label: '1-500元', value: '1-500' },
  { label: '500-1000元', value: '500-1000' },
  { label: '1000-3000元', value: '1000-3000' },
  { label: '3000-5000元', value: '3000-5000' },
  { label: '5000元以上', value: '5000+' }
]

// 加载课程列表
const loadCourses = async () => {
  try {
    // 构建查询参数
    const params = {
      search: searchQuery.value,
      type: selectedType.value === 'all' ? '' : selectedType.value,
      subject: selectedSubject.value === 'all' ? '' : selectedSubject.value,
      priceRange: selectedPriceRange.value === 'all' ? '' : selectedPriceRange.value,
      sortBy: sortBy.value,
      page: pagination.currentPage,
      pageSize: pagination.pageSize,
      ...advancedFilter
    }
    
    // 调用API获取数据
    const response = await getCourses(params)
    
    // 如果没有获取到数据，使用模拟数据
    if (!response?.data?.list) {
      // 生成模拟数据
      coursesData.value = generateMockCourses()
      pagination.total = coursesData.value.length
    } else {
      coursesData.value = response.data.list
      pagination.total = response.data.total
    }
  } catch (error) {
    console.error('加载课程列表失败:', error)
    ElMessage.error('加载课程列表失败，请稍后重试')
    
    // 加载失败时使用模拟数据
    coursesData.value = generateMockCourses()
    pagination.total = coursesData.value.length
  }
}

// 生成模拟课程数据
const generateMockCourses = (): Course[] => {
  const courseNames = [
    '新概念英语进阶课程',
    '初中数学强化训练',
    '高中物理竞赛辅导',
    '素描基础入门班',
    'Python编程从入门到精通',
    '钢琴演奏技巧提升',
    '雅思考试冲刺班',
    '高考语文作文专项训练',
    '商务英语口语实战',
    '国画山水技法精讲',
    '数据结构与算法分析',
    '少儿舞蹈启蒙课程',
    '日语N2考试备考班',
    '大学英语四六级冲刺',
    '化学实验技能培训',
    '足球战术与技巧训练',
    '围棋入门与提高',
    '财务会计基础课程',
    '网页设计与开发实战',
    '演讲与口才提升'
  ]
  
  const institutions = [
    '优学教育',
    '博学教育',
    '新东方',
    '学而思',
    '作业帮',
    '猿辅导',
    '好未来',
    '高思教育',
    '精锐教育',
    '学大教育'
  ]
  
  const subjects = ['语文', '数学', '英语', '物理', '化学', '生物', '历史', '地理', '政治', '编程', '美术', '音乐']
  const durations = ['24', '32', '48', '60', '72']
  const locations = ['北京市海淀区', '上海市浦东新区', '广州市天河区', '深圳市南山区', '杭州市西湖区', '成都市锦江区']
  const tags = ['名师授课', '小班教学', '一对一辅导', '免费试听', '课后辅导', '随到随学', '线上课程', '线下课程', '分期付款', '零基础入门']
  
  const mockData: Course[] = []
  
  for (let i = 1; i <= 100; i++) {
    const name = courseNames[Math.floor(Math.random() * courseNames.length)]
    const institutionName = institutions[Math.floor(Math.random() * institutions.length)]
    const subject = subjects[Math.floor(Math.random() * subjects.length)]
    const duration = durations[Math.floor(Math.random() * durations.length)]
    const location = locations[Math.floor(Math.random() * locations.length)]
    const price = Math.floor(Math.random() * 9900) + 100
    const rating = Math.round((3.5 + Math.random() * 1.5) * 10) / 10
    const studentCount = Math.floor(Math.random() * 500) + 10
    const isHot = Math.random() > 0.7
    const isRecommended = Math.random() > 0.8
    
    // 随机生成2-5个标签
    const courseTags: string[] = []
    const tagsCount = Math.floor(Math.random() * 4) + 2
    const shuffledTags = [...tags].sort(() => 0.5 - Math.random())
    for (let j = 0; j < tagsCount; j++) {
      courseTags.push(shuffledTags[j])
    }
    
    mockData.push({
      id: i,
      name: name,
      description: `${name}是一门专注于${subject}学习的优质课程，由${institutionName}的资深教师团队精心打造。课程内容丰富，教学方法科学，适合${['零基础入门', '有一定基础想要提升', '冲刺考试', '兴趣爱好者'][Math.floor(Math.random() * 4)]}的学员学习。`,
      coverImage: `/course-${i}.jpg`,
      price: price,
      priceUnit: '课时',
      originalPrice: Math.floor(price * 1.2),
      institutionId: Math.floor(Math.random() * 10) + 1,
      institutionName: institutionName,
      institutionLogo: `/institution-logo-${Math.floor(Math.random() * 10) + 1}.jpg`,
      subject: subject,
      type: ['hobby', 'education', 'skill', 'language', 'certification', 'youth'][Math.floor(Math.random() * 6)],
      duration: duration,
      difficulty: ['beginner', 'intermediate', 'advanced'][Math.floor(Math.random() * 3)],
      teachingMethod: ['offline', 'online', 'hybrid'][Math.floor(Math.random() * 3)],
      location: location,
      startDate: new Date(Date.now() + Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
      endDate: new Date(Date.now() + Math.random() * 90 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
      schedule: '每周六、周日 9:00-11:30',
      totalHours: parseInt(duration) * 1.5,
      studentCount: studentCount,
      maxStudents: Math.floor(Math.random() * 50) + 20,
      teacherIds: [Math.floor(Math.random() * 50) + 1],
      tags: courseTags,
      rating: rating,
      reviewCount: Math.floor(Math.random() * 200) + 10,
      isHot: isHot,
      isRecommended: isRecommended,
      status: 'published',
      createdAt: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString(),
      updatedAt: new Date(Date.now() - Math.random() * 7 * 24 * 60 * 60 * 1000).toISOString(),
      syllabus: '课程大纲：1. 基础知识讲解 2. 实战演练 3. 复习巩固 4. 模拟考试 5. 总结提升',
      materials: ['教材一本', '练习册一本', '学习资料电子版'],
      refundPolicy: '开课前可全额退款，开课后可退还剩余课时费用',
      discountRules: '新生报名立减100元，老学员介绍新学员各减200元'
    })
  }
  
  return mockData
}

// 搜索
const handleSearch = () => {
  pagination.currentPage = 1
  loadCourses()
}

// 选择课程类型
const selectType = (type: string) => {
  selectedType.value = type
  pagination.currentPage = 1
  loadCourses()
}

// 选择学科分类
const selectSubject = (subject: string) => {
  selectedSubject.value = subject
  pagination.currentPage = 1
  loadCourses()
}

// 选择价格范围
const selectPriceRange = (range: string) => {
  selectedPriceRange.value = range
  pagination.currentPage = 1
  loadCourses()
}

// 排序方式变化
const handleSortChange = () => {
  pagination.currentPage = 1
  loadCourses()
}

// 应用高级筛选
const applyAdvancedFilter = () => {
  pagination.currentPage = 1
  loadCourses()
  
  // 关闭高级筛选面板
  advancedFilterActive.value = []
}

// 重置高级筛选
const resetAdvancedFilter = () => {
  advancedFilter.institutionName = ''
  advancedFilter.difficulty = ''
  advancedFilter.teachingMethod = ''
  advancedFilter.courseDuration = ''
  advancedFilter.minRating = 0
  advancedFilter.maxRating = 5
  advancedFilter.featureTags = []
}

// 重置所有筛选条件
const resetAllFilters = () => {
  searchQuery.value = ''
  selectedType.value = 'all'
  selectedSubject.value = 'all'
  selectedPriceRange.value = 'all'
  sortBy.value = 'default'
  resetAdvancedFilter()
  pagination.currentPage = 1
  loadCourses()
}

// 查看课程详情
const handleViewCourse = (id: number) => {
  router.push({ name: 'CourseDetail', params: { id } })
}

// 课程点击
const handleCourseClick = (id: number) => {
  // 可以在这里添加统计代码或其他逻辑
}

// 在线咨询
const handleEnquiry = (id: number) => {
  ElMessage.success('正在连接客服，请稍候...')
  // 实际项目中需要实现在线咨询功能
}

// 分页大小变化
const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  loadCourses()
}

// 当前页变化
const handleCurrentChange = (current: number) => {
  pagination.currentPage = current
  loadCourses()
}

// 生命周期
onMounted(() => {
  loadCourses()
})
</script>

<style scoped lang="scss">
.course-list-container {
  background: #f0f2f5;
  min-height: 100vh;
  padding: 20px;
}

.page-header {
  background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
  color: white;
  padding: 40px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.header-content {
  max-width: 800px;
}

.header-content h1 {
  font-size: 32px;
  font-weight: 600;
  margin: 0 0 8px 0;
}

.subtitle {
  font-size: 16px;
  opacity: 0.9;
  margin: 0;
}

.el-breadcrumb {
  background: #fff;
  padding: 12px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.search-filter-container {
  background: #fff;
  padding: 20px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.search-box {
  margin-bottom: 20px;
}

.search-box .el-input {
  max-width: 600px;
}

.filter-options {
  margin-bottom: 20px;
}

.filter-group {
  margin-bottom: 16px;
}

.filter-label {
  display: inline-block;
  width: 100px;
  font-weight: 500;
  color: #666;
}

.filter-values {
  display: inline-block;
  vertical-align: middle;
}

.filter-values .el-tag {
  margin-right: 8px;
  margin-bottom: 8px;
  cursor: pointer;
}

.filter-values .el-select {
  width: 150px;
}

.advanced-filter-content {
  padding: 16px 0;
}

.filter-row {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 16px;
}

.filter-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.filter-item .filter-label {
  width: 100px;
}

.filter-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding-top: 16px;
  border-top: 1px solid #f0f0f0;
}

.course-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 20px;
  margin-bottom: 20px;
}

.course-card {
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  transition: all 0.3s ease;
}

.course-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.12);
}

.course-image {
  position: relative;
  height: 180px;
  overflow: hidden;
}

.cover-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.course-card:hover .cover-image {
  transform: scale(1.05);
}

.course-tags {
  position: absolute;
  top: 8px;
  left: 8px;
  z-index: 1;
}

.course-tags .el-tag {
  margin-right: 4px;
}

.course-info {
  padding: 16px;
}

.course-title {
  font-size: 16px;
  font-weight: 600;
  margin: 0 0 12px 0;
  line-height: 1.4;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.course-title a {
  color: #333;
  text-decoration: none;
  transition: color 0.3s ease;
}

.course-title a:hover {
  color: #1890ff;
}

.institution-info {
  display: flex;
  align-items: center;
  margin-bottom: 12px;
}

.institution-logo {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  margin-right: 8px;
}

.institution-name {
  font-size: 14px;
  color: #666;
}

.course-meta {
  margin-bottom: 12px;
}

.course-meta .el-tag {
  margin-right: 6px;
  margin-bottom: 6px;
}

.more-tags {
  font-size: 12px;
  color: #999;
}

.course-details {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 12px;
}

.detail-item {
  display: flex;
  align-items: center;
  font-size: 12px;
  color: #666;
}

.detail-icon {
  font-size: 12px;
  margin-right: 4px;
}

.course-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.course-rating {
  display: flex;
  align-items: center;
}

.course-price {
  font-size: 18px;
  font-weight: 600;
  color: #f56c6c;
}

.price-symbol {
  font-size: 14px;
}

.price-unit {
  font-size: 12px;
  font-weight: normal;
  color: #999;
}

.course-actions {
  display: flex;
  gap: 8px;
}

.course-actions .el-button {
  flex: 1;
}

.no-data {
  background: #fff;
  padding: 40px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  text-align: center;
}

.no-data i {
  font-size: 48px;
  color: #999;
  margin-bottom: 16px;
}

.no-data p {
  color: #666;
  margin-bottom: 16px;
}

.pagination-container {
  background: #fff;
  padding: 20px 24px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  display: flex;
  justify-content: flex-end;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .course-grid {
    grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  }
}

@media (max-width: 768px) {
  .course-list-container {
    padding: 10px;
  }
  
  .page-header {
    padding: 30px 16px;
  }
  
  .header-content h1 {
    font-size: 24px;
  }
  
  .subtitle {
    font-size: 14px;
  }
  
  .el-breadcrumb {
    padding: 12px 16px;
    overflow-x: auto;
    white-space: nowrap;
  }
  
  .search-filter-container,
  .pagination-container,
  .no-data {
    padding: 16px;
  }
  
  .search-box .el-input {
    max-width: 100%;
  }
  
  .filter-label {
    width: 80px;
  }
  
  .filter-values .el-select {
    width: 120px;
  }
  
  .filter-row {
    flex-direction: column;
    gap: 12px;
  }
  
  .filter-item .filter-label {
    width: 80px;
  }
  
  .course-grid {
    grid-template-columns: 1fr;
  }
  
  .course-image {
    height: 200px;
  }
  
  .course-actions {
    flex-direction: column;
  }
  
  .pagination-container {
    justify-content: center;
  }
}
</style>