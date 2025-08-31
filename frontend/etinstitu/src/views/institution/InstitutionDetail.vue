<template>
  <div class="institution-detail-container">
    <!-- 页面加载状态 -->
    <div v-if="loading" class="loading-container">
      <el-icon><Loading /></el-icon>
      <span>加载机构信息中...</span>
    </div>
    
    <!-- 机构详情内容 -->
    <template v-else-if="institution">
      <!-- 机构头部信息 -->
      <div class="institution-header">
        <div class="header-content">
          <div class="institution-banner">
            <img 
              :src="institution.coverImage || '/placeholder-institution.jpg'"
              :alt="institution.name"
              class="banner-image"
            />
            <div class="banner-overlay">
              <div class="institution-info">
                <div class="info-left">
                  <h1 class="institution-name">{{ institution.name }}</h1>
                  <div class="institution-meta">
                    <span class="meta-item">
                      <i class="el-icon-star"></i>
                      <span class="rating">{{ institution.rating }}分</span>
                    </span>
                    <span class="meta-item">
                      <i class="el-icon-comment"></i>
                      <span>{{ institution.reviewCount || 0 }}条评价</span>
                    </span>
                    <span class="meta-item">
                      <i class="el-icon-s-order"></i>
                      <span>{{ institution.courseCount }}门课程</span>
                    </span>
                  </div>
                  <div class="institution-tags">
                    <span v-if="institution.isHot" class="tag hot">
                      <i class="el-icon-fire"></i>
                      热门
                    </span>
                    <span v-if="institution.isRecommended" class="tag recommended">
                      <i class="el-icon-thumb"></i>
                      推荐
                    </span>
                  </div>
                </div>
                <div class="info-right">
                  <div class="price-range">
                    课程价格: <strong>￥{{ institution.minPrice }} - ￥{{ institution.maxPrice }}</strong>
                  </div>
                  <div class="address-info">
                    <i class="el-icon-map-marker"></i>
                    <span>{{ institution.address }}</span>
                  </div>
                  <div class="distance-info" v-if="institution.distance">
                    <i class="el-icon-location"></i>
                    <span>距离{{ (institution.distance / 1000).toFixed(1) }}km</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
          
          <!-- 操作按钮区 -->
          <div class="action-buttons">
            <el-button 
              type="primary" 
              size="large" 
              class="primary-button"
              @click="handleMakeAppointment"
            >
              <i class="el-icon-calendar-check"></i>
              预约试听
            </el-button>
            <el-button 
              size="large" 
              @click="handleNavigation"
            >
              <i class="el-icon-map"></i>
              导航到这里
            </el-button>
            <el-button 
              size="large" 
              :class="{ 'is-saved': isSaved }"
              @click="handleSaveInstitution"
            >
              <i class="el-icon-collection-tag"></i>
              {{ isSaved ? '已收藏' : '收藏' }}
            </el-button>
          </div>
        </div>
      </div>
      
      <!-- 内容导航标签 -->
      <div class="content-tabs">
        <el-tabs v-model="activeTab" type="card" @tab-click="handleTabChange">
          <el-tab-pane label="机构介绍" name="introduction" />
          <el-tab-pane label="课程列表" name="courses" />
          <el-tab-pane label="学员评价" name="reviews" />
          <el-tab-pane label="机构环境" name="environment" />
          <el-tab-pane label="联系我们" name="contact" />
        </el-tabs>
      </div>
      
      <!-- 标签内容区域 -->
      <div class="tab-content">
        <!-- 机构介绍 -->
        <div v-if="activeTab === 'introduction'" class="introduction-section">
          <div class="section-content">
            <h2 class="section-title">机构简介</h2>
            <div class="institution-description">
              {{ institution.description }}
            </div>
            
            <h2 class="section-title">机构特色</h2>
            <div class="institution-features">
              <div class="feature-item" v-for="feature in institution.features" :key="feature.id">
                <i class="el-icon-check"></i>
                <span>{{ feature.name }}</span>
              </div>
            </div>
            
            <h2 class="section-title">师资力量</h2>
            <div class="teachers-list">
              <div class="teacher-card" v-for="teacher in institution.teachers" :key="teacher.id">
                <img 
                  :src="teacher.avatar || '/placeholder-teacher.jpg'"
                  :alt="teacher.name"
                  class="teacher-avatar"
                />
                <div class="teacher-info">
                  <h3 class="teacher-name">{{ teacher.name }}</h3>
                  <p class="teacher-title">{{ teacher.title }}</p>
                  <p class="teacher-bio">{{ teacher.bio }}</p>
                </div>
              </div>
            </div>
            
            <h2 class="section-title">教学优势</h2>
            <div class="advantages-list">
              <div class="advantage-item" v-for="advantage in institution.advantages" :key="advantage.id">
                <div class="advantage-icon">
                  <i :class="advantage.icon || 'el-icon-trophy'" />
                </div>
                <div class="advantage-content">
                  <h4>{{ advantage.title }}</h4>
                  <p>{{ advantage.description }}</p>
                </div>
              </div>
            </div>
          </div>
        </div>
        
        <!-- 课程列表 -->
        <div v-else-if="activeTab === 'courses'" class="courses-section">
          <div class="section-content">
            <div class="courses-filter">
              <el-select 
                v-model="courseCategoryFilter"
                placeholder="选择课程类别"
                clearable
                @change="handleCourseFilterChange"
              >
                <el-option 
                  v-for="category in courseCategories"
                  :key="category.value"
                  :label="category.label"
                  :value="category.value"
                />
              </el-select>
              <el-select 
                v-model="courseLevelFilter"
                placeholder="选择难度级别"
                clearable
                @change="handleCourseFilterChange"
              >
                <el-option label="入门" value="beginner" />
                <el-option label="初级" value="elementary" />
                <el-option label="中级" value="intermediate" />
                <el-option label="高级" value="advanced" />
              </el-select>
              <el-select 
                v-model="courseSortBy"
                placeholder="排序方式"
                @change="handleCourseFilterChange"
              >
                <el-option label="默认排序" value="default" />
                <el-option label="价格从低到高" value="price_asc" />
                <el-option label="价格从高到低" value="price_desc" />
                <el-option label="热门优先" value="popularity" />
              </el-select>
            </div>
            
            <div class="courses-grid">
              <div 
                v-for="course in filteredCourses"
                :key="course.id"
                class="course-card"
              >
                <router-link
                  :to="{ name: 'CourseDetail', params: { id: course.id } }"
                  class="course-link"
                >
                  <div class="course-image">
                    <img 
                      :src="course.coverImage || '/placeholder-course.jpg'"
                      :alt="course.name"
                      class="course-img"
                    />
                    <div class="course-price">
                      ￥{{ course.price }}
                    </div>
                  </div>
                  <div class="course-info">
                    <h3 class="course-name">{{ course.name }}</h3>
                    <div class="course-meta">
                      <span class="meta-item">
                        <i class="el-icon-time"></i>
                        <span>{{ course.duration }}课时</span>
                      </span>
                      <span class="meta-item">
                        <i class="el-icon-user"></i>
                        <span>{{ course.studentCount }}人已报名</span>
                      </span>
                    </div>
                    <p class="course-description">{{ truncateDescription(course.description) }}</p>
                    <div class="course-schedule">
                      <i class="el-icon-calendar"></i>
                      <span>最近开课: {{ formatDate(course.nextStartDate) }}</span>
                    </div>
                  </div>
                </router-link>
              </div>
            </div>
            
            <!-- 查看更多课程按钮 -->
            <div class="more-courses">
              <router-link 
                :to="{ name: 'InstitutionCourses', params: { id: institution.id } }"
                class="more-link"
              >
                查看全部课程
                <i class="el-icon-arrow-right"></i>
              </router-link>
            </div>
          </div>
        </div>
        
        <!-- 学员评价 -->
        <div v-else-if="activeTab === 'reviews'" class="reviews-section">
          <div class="section-content">
            <div class="reviews-summary">
              <div class="summary-stats">
                <div class="overall-rating">
                  <span class="rating-value">{{ institution.rating }}</span>
                  <span class="rating-label">综合评分</span>
                </div>
                <div class="rating-distribution">
                  <div class="rating-item" v-for="star in 5" :key="star">
                    <span class="star-label">{{ star }}星</span>
                    <div class="star-progress">
                      <el-progress 
                        :percentage="getStarPercentage(star)"
                        :stroke-width="8"
                        :color="starColor"
                        show-text="false"
                      />
                    </div>
                    <span class="star-percentage">{{ getStarPercentage(star) }}%</span>
                  </div>
                </div>
              </div>
            </div>
            
            <div class="reviews-list">
              <div 
                v-for="review in reviews"
                :key="review.id"
                class="review-item"
              >
                <div class="review-header">
                  <img 
                    :src="review.userAvatar || '/placeholder-user.jpg'"
                    :alt="review.userName"
                    class="user-avatar"
                  />
                  <div class="review-user-info">
                    <h4 class="user-name">{{ review.userName }}</h4>
                    <div class="review-meta">
                      <el-rate 
                        v-model="review.rating" 
                        disabled 
                        score-template="{{ value }}"
                        size="small"
                      />
                      <span class="review-date">{{ formatDate(review.createdAt) }}</span>
                    </div>
                  </div>
                </div>
                <div class="review-content">
                  <p class="review-text">{{ review.content }}</p>
                  <div class="review-images" v-if="review.images && review.images.length > 0">
                    <img 
                      v-for="(image, index) in review.images"
                      :key="index"
                      :src="image"
                      :alt="`评价图片${index + 1}`"
                      class="review-image"
                    />
                  </div>
                </div>
                <div class="review-courses" v-if="review.courseName">
                  <span class="course-label">学习课程:</span>
                  <span class="course-name">{{ review.courseName }}</span>
                </div>
              </div>
            </div>
            
            <!-- 查看更多评价按钮 -->
            <div class="more-reviews">
              <button @click="loadMoreReviews" class="more-button">
                加载更多评价
                <i class="el-icon-arrow-down"></i>
              </button>
            </div>
          </div>
        </div>
        
        <!-- 机构环境 -->
        <div v-else-if="activeTab === 'environment'" class="environment-section">
          <div class="section-content">
            <div class="environment-gallery">
              <div class="gallery-item" v-for="(image, index) in institution.environmentImages" :key="index">
                <img 
                  :src="image.url || `/environment-${index % 5 + 1}.jpg`"
                  :alt="image.description || `环境图片${index + 1}`"
                  class="environment-image"
                  @click="openImagePreview(index)"
                />
                <div class="image-description">
                  {{ image.description || `环境图片${index + 1}` }}
                </div>
              </div>
            </div>
          </div>
        </div>
        
        <!-- 联系我们 -->
        <div v-else-if="activeTab === 'contact'" class="contact-section">
          <div class="section-content">
            <div class="contact-info">
              <div class="contact-item">
                <div class="contact-icon">
                  <i class="el-icon-map-marker"></i>
                </div>
                <div class="contact-details">
                  <h4>地址</h4>
                  <p>{{ institution.address }}</p>
                  <div class="map-preview">
                    <!-- 地图预览 -->
                    <div class="map-placeholder">
                      地图加载中...
                    </div>
                    <button @click="handleNavigation" class="navigate-button">
                      <i class="el-icon-map"></i>
                      查看完整地图
                    </button>
                  </div>
                </div>
              </div>
              
              <div class="contact-item">
                <div class="contact-icon">
                  <i class="el-icon-phone"></i>
                </div>
                <div class="contact-details">
                  <h4>电话</h4>
                  <p>{{ institution.phone }}</p>
                  <button @click="handlePhoneCall" class="call-button">
                    <i class="el-icon-phone-outline"></i>
                    拨打电话
                  </button>
                </div>
              </div>
              
              <div class="contact-item">
                <div class="contact-icon">
                  <i class="el-icon-message"></i>
                </div>
                <div class="contact-details">
                  <h4>在线咨询</h4>
                  <p>工作时间: {{ institution.businessHours }}</p>
                  <button @click="handleOnlineConsultation" class="consult-button">
                    <i class="el-icon-chat-line-round"></i>
                    在线咨询
                  </button>
                </div>
              </div>
            </div>
            
            <div class="contact-form">
              <h3>预约咨询</h3>
              <el-form :model="contactForm" :rules="contactFormRules" ref="contactFormRef">
                <el-form-item label="姓名" prop="name">
                  <el-input v-model="contactForm.name" placeholder="请输入您的姓名" />
                </el-form-item>
                <el-form-item label="电话" prop="phone">
                  <el-input v-model="contactForm.phone" placeholder="请输入您的联系电话" />
                </el-form-item>
                <el-form-item label="咨询课程" prop="course">
                  <el-select v-model="contactForm.course" placeholder="请选择咨询课程">
                    <el-option 
                      v-for="course in institution.courses"
                      :key="course.id"
                      :label="course.name"
                      :value="course.name"
                    />
                  </el-select>
                </el-form-item>
                <el-form-item label="留言" prop="message">
                  <el-input v-model="contactForm.message" type="textarea" placeholder="请输入您的留言内容" />
                </el-form-item>
                <el-form-item>
                  <el-button type="primary" @click="handleSubmitContactForm">提交预约</el-button>
                </el-form-item>
              </el-form>
            </div>
          </div>
        </div>
      </div>
    </template>
    
    <!-- 加载失败或未找到机构 -->
    <div v-else class="error-container">
      <el-icon><Warning /></el-icon>
      <span>未找到该机构信息</span>
      <el-button type="primary" @click="handleGoBack">返回列表</el-button>
    </div>
    
    <!-- 图片预览对话框 -->
    <el-dialog 
      v-model="imagePreviewVisible"
      title="图片预览"
      width="80%"
      :before-close="handleCloseImagePreview"
    >
      <div class="image-preview-container">
        <img 
          v-if="currentPreviewImage"
          :src="currentPreviewImage"
          alt="预览图片"
          class="preview-image"
        />
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, FormInstance, FormRules } from 'element-plus'
import { Loading, Warning } from '@element-plus/icons-vue'
import type { Institution, Course, Review, ContactForm } from '@/types/institution'
import { fetchInstitutionDetail, submitContactForm } from '@/api/institution'

const route = useRoute()
const router = useRouter()

// 机构数据
const loading = ref(true)
const institution = ref<Institution | null>(null)
const reviews = ref<Review[]>([])
const isSaved = ref(false)
const activeTab = ref('introduction')

// 课程筛选参数
const courseCategoryFilter = ref('')
const courseLevelFilter = ref('')
const courseSortBy = ref('default')

// 课程分类数据
const courseCategories = ref([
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

// 图片预览相关
const imagePreviewVisible = ref(false)
const currentPreviewImage = ref('')
const currentPreviewIndex = ref(0)

// 联系表单
const contactFormRef = ref<FormInstance>()
const contactForm = ref<ContactForm>({
  name: '',
  phone: '',
  course: '',
  message: ''
})

const contactFormRules = ref<FormRules>({
  name: [
    { required: true, message: '请输入您的姓名', trigger: 'blur' }
  ],
  phone: [
    { required: true, message: '请输入您的联系电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ],
  course: [
    { required: true, message: '请选择咨询课程', trigger: 'change' }
  ]
})

// 评分相关
const starColor = ref('#ff9942')

// 计算属性
const filteredCourses = computed(() => {
  if (!institution.value?.courses) return []
  
  let filtered = [...institution.value.courses]
  
  // 根据类别筛选
  if (courseCategoryFilter.value) {
    filtered = filtered.filter(course => 
      course.category?.value === courseCategoryFilter.value
    )
  }
  
  // 根据难度筛选
  if (courseLevelFilter.value) {
    filtered = filtered.filter(course => 
      course.level === courseLevelFilter.value
    )
  }
  
  // 排序
  switch (courseSortBy.value) {
    case 'price_asc':
      filtered.sort((a, b) => (a.price || 0) - (b.price || 0))
      break
    case 'price_desc':
      filtered.sort((a, b) => (b.price || 0) - (a.price || 0))
      break
    case 'popularity':
      filtered.sort((a, b) => (b.studentCount || 0) - (a.studentCount || 0))
      break
    default:
      // 默认排序
      break
  }
  
  return filtered
})

// 方法
const loadInstitutionDetail = async () => {
  const id = route.params.id
  if (!id) {
    loading.value = false
    ElMessage.error('机构ID无效')
    return
  }
  
  try {
    const response = await fetchInstitutionDetail(id as string)
    
    // 这里使用模拟数据填充
    if (!response.data) {
      institution.value = generateMockInstitutionDetail()
    } else {
      institution.value = response.data
    }
    
    // 加载评价数据
    loadReviews()
  } catch (error) {
    console.error('加载机构详情失败:', error)
    ElMessage.error('加载机构详情失败，请稍后重试')
    
    // 加载失败时使用模拟数据
    institution.value = generateMockInstitutionDetail()
    loadReviews()
  } finally {
    loading.value = false
  }
}

const loadReviews = () => {
  // 生成模拟评价数据
  reviews.value = generateMockReviews()
}

const handleTabChange = (tab: any) => {
  activeTab.value = tab.props.name
}

const handleCourseFilterChange = () => {
  // 重新加载筛选后的课程
}

const handleMakeAppointment = () => {
  activeTab.value = 'contact'
  ElMessage.success('请填写预约信息')
}

const handleNavigation = () => {
  if (!institution.value) return
  
  ElMessage.success(`正在打开到${institution.value.name}的导航`)
  console.log('导航到:', institution.value)
}

const handleSaveInstitution = () => {
  isSaved.value = !isSaved.value
  ElMessage.success(isSaved.value ? '已收藏该机构' : '已取消收藏')
}

const handlePhoneCall = () => {
  if (!institution.value?.phone) return
  
  ElMessage.success(`正在拨打 ${institution.value.phone}`)
  console.log('拨打电话:', institution.value.phone)
}

const handleOnlineConsultation = () => {
  ElMessage.success('正在连接在线客服...')
  console.log('在线咨询')
}

const handleSubmitContactForm = async () => {
  if (!contactFormRef.value) return
  
  try {
    await contactFormRef.value.validate()
    
    // 提交表单
    const response = await submitContactForm(contactForm.value)
    
    ElMessage.success('预约提交成功，我们会尽快联系您')
    contactFormRef.value.resetFields()
  } catch (error) {
    console.error('提交预约失败:', error)
    ElMessage.error('提交预约失败，请稍后重试')
  }
}

const handleGoBack = () => {
  router.back()
}

const openImagePreview = (index: number) => {
  if (!institution.value?.environmentImages || index >= institution.value.environmentImages.length) return
  
  currentPreviewIndex.value = index
  const image = institution.value.environmentImages[index]
  currentPreviewImage.value = image.url || `/environment-${index % 5 + 1}.jpg`
  imagePreviewVisible.value = true
}

const handleCloseImagePreview = () => {
  imagePreviewVisible.value = false
  currentPreviewImage.value = ''
}

const loadMoreReviews = () => {
  // 加载更多评价
  const moreReviews = generateMockReviews(5)
  reviews.value = [...reviews.value, ...moreReviews]
  ElMessage.success('已加载更多评价')
}

const truncateDescription = (description: string): string => {
  if (description.length <= 60) return description
  return description.substring(0, 60) + '...'
}

const formatDate = (dateString: string): string => {
  if (!dateString) return ''
  
  try {
    const date = new Date(dateString)
    return date.toLocaleDateString('zh-CN')
  } catch (error) {
    return dateString
  }
}

const getStarPercentage = (star: number): number => {
  // 模拟评分分布
  const distribution = {
    5: 60,
    4: 25,
    3: 10,
    2: 3,
    1: 2
  }
  
  return distribution[star as keyof typeof distribution] || 0
}

// 生成模拟机构详情数据
const generateMockInstitutionDetail = (): Institution => {
  const mockInstitution: Institution = {
    id: route.params.id || 1,
    name: '优学教育精品校区',
    description: '优学教育创立于2005年，是一家专注于K12教育的综合性培训机构。我们拥有一支高素质的教师团队，其中80%以上具有硕士及以上学历，教学经验丰富。我们采用个性化的教学方式，为每个学生量身定制学习计划，帮助学生提高学习成绩，培养学习兴趣和良好的学习习惯。多年来，我们已经帮助数万名学生实现了自己的升学梦想，受到了家长和学生的广泛好评。',
    address: '北京市海淀区中关村大街1号科技大厦A座5层',
    longitude: 116.397128,
    latitude: 39.916527,
    rating: 4.8,
    coverImage: '/institution-1.jpg',
    courseCount: 25,
    minPrice: 800,
    maxPrice: 8800,
    isHot: true,
    isRecommended: true,
    categories: [
      { id: 1, name: '小学教育' },
      { id: 2, name: '初中教育' },
      { id: 3, name: '高中教育' }
    ],
    features: [
      { id: 1, name: '名师授课' },
      { id: 2, name: '个性化定制' },
      { id: 3, name: '小班教学' },
      { id: 4, name: '免费试听' },
      { id: 5, name: '课后辅导' }
    ],
    teachers: [
      {
        id: 1,
        name: '张老师',
        title: '数学高级教师',
        bio: '北京大学数学博士，10年教学经验，曾获全国优秀教师称号，擅长数学思维训练和解题技巧指导。',
        avatar: '/teacher-1.jpg'
      },
      {
        id: 2,
        name: '李老师',
        title: '英语高级教师',
        bio: '北京外国语大学英语硕士，8年教学经验，专注于英语听力和口语教学，帮助学生快速提高英语应用能力。',
        avatar: '/teacher-2.jpg'
      },
      {
        id: 3,
        name: '王老师',
        title: '语文特级教师',
        bio: '师范大学中文系毕业，15年教学经验，对语文阅读理解和写作有深入研究，教学方法独特有效。',
        avatar: '/teacher-3.jpg'
      }
    ],
    advantages: [
      {
        id: 1,
        title: '专业师资',
        description: '80%以上教师具有硕士及以上学历，教学经验丰富',
        icon: 'el-icon-user-solid'
      },
      {
        id: 2,
        title: '个性化教学',
        description: '为每个学生量身定制学习计划，因材施教',
        icon: 'el-icon-edit-outline'
      },
      {
        id: 3,
        title: '完善的教学体系',
        description: '系统化的课程设置和科学的教学方法',
        icon: 'el-icon-s-order'
      },
      {
        id: 4,
        title: '良好的学习环境',
        description: '现代化的教学设施和舒适的学习环境',
        icon: 'el-icon-house'
      }
    ],
    courses: [
      {
        id: 1,
        name: '小学数学思维训练',
        description: '培养学生的数学思维能力和解题技巧，提高数学学习兴趣和成绩。',
        coverImage: '/course-1.jpg',
        price: 1200,
        duration: 20,
        studentCount: 156,
        category: { id: 1, name: '数学', value: 'math' },
        level: 'elementary',
        nextStartDate: '2023-09-15'
      },
      {
        id: 2,
        name: '初中英语提升班',
        description: '系统提升初中英语听说读写能力，重点突破语法和词汇难点。',
        coverImage: '/course-2.jpg',
        price: 1800,
        duration: 24,
        studentCount: 128,
        category: { id: 2, name: '英语', value: 'english' },
        level: 'intermediate',
        nextStartDate: '2023-09-10'
      },
      {
        id: 3,
        name: '高中物理冲刺班',
        description: '针对高中物理重点难点进行系统讲解和练习，帮助学生提高物理成绩。',
        coverImage: '/course-3.jpg',
        price: 2500,
        duration: 30,
        studentCount: 96,
        category: { id: 3, name: '物理', value: 'physics' },
        level: 'advanced',
        nextStartDate: '2023-09-20'
      },
      {
        id: 4,
        name: '小学语文阅读写作',
        description: '提高小学语文阅读理解能力和写作水平，培养文学素养。',
        coverImage: '/course-4.jpg',
        price: 1000,
        duration: 16,
        studentCount: 145,
        category: { id: 4, name: '语文', value: 'chinese' },
        level: 'beginner',
        nextStartDate: '2023-09-05'
      }
    ],
    environmentImages: [
      { id: 1, url: '/environment-1.jpg', description: '前台接待区' },
      { id: 2, url: '/environment-2.jpg', description: '教室环境' },
      { id: 3, url: '/environment-3.jpg', description: '自习室' },
      { id: 4, url: '/environment-4.jpg', description: '图书馆' },
      { id: 5, url: '/environment-5.jpg', description: '活动区' }
    ],
    phone: '010-12345678',
    businessHours: '周一至周五 9:00-21:00，周六至周日 8:00-22:00',
    reviewCount: 235
  }
  
  return mockInstitution
}

// 生成模拟评价数据
const generateMockReviews = (count = 5): Review[] => {
  const mockData: Review[] = []
  const mockNames = [
    '李同学', '王同学', '张同学', '刘同学', '陈同学',
    '杨同学', '黄同学', '赵同学', '吴同学', '周同学'
  ]
  
  const mockContents = [
    '老师非常专业，教学方法独特，我的数学成绩提高了很多。',
    '环境很好，学习氛围浓厚，老师很负责任，推荐给大家！',
    '课程内容丰富，老师讲解清晰，很有收获。',
    '在这里学习了三个月，成绩有了明显提升，感谢老师们的耐心教导。',
    '教学质量很高，老师很有耐心，孩子很喜欢这里的学习环境。',
    '课程安排合理，学习效果显著，值得推荐！',
    '老师很有经验，能够针对学生的问题进行针对性指导。',
    '学习氛围很好，同学们都很努力，老师也很负责。'
  ]
  
  for (let i = 0; i < count; i++) {
    // 随机生成4-5分的评价
    const rating = 4 + Math.random()
    
    mockData.push({
      id: i + 1,
      userId: i + 1,
      userName: mockNames[i % mockNames.length],
      userAvatar: `/user-${i % 5 + 1}.jpg`,
      rating: parseFloat(rating.toFixed(1)),
      content: mockContents[i % mockContents.length],
      images: Math.random() > 0.5 ? [`/review-${i % 3 + 1}.jpg`] : [],
      courseId: Math.floor(Math.random() * 4) + 1,
      courseName: `课程${Math.floor(Math.random() * 4) + 1}`,
      createdAt: new Date(Date.now() - Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString()
    })
  }
  
  // 按时间排序
  mockData.sort((a, b) => {
    return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime()
  })
  
  return mockData
}

// 生命周期
onMounted(() => {
  loadInstitutionDetail()
})
</script>

<style scoped lang="scss">
.institution-detail-container {
  background: #f0f2f5;
  min-height: 100vh;
}

.loading-container,
.error-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 50vh;
  gap: 16px;
  color: #666;
}

.loading-container i,
.error-container i {
  font-size: 48px;
}

.institution-header {
  background: #fff;
  margin-bottom: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.header-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.institution-banner {
  position: relative;
  height: 400px;
  overflow: hidden;
}

.banner-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.banner-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  background: linear-gradient(to top, rgba(0, 0, 0, 0.8), rgba(0, 0, 0, 0));
  padding: 40px 20px;
  color: white;
}

.institution-info {
  display: flex;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 20px;
}

.info-left {
  flex: 1;
  min-width: 300px;
}

.institution-name {
  font-size: 32px;
  font-weight: 700;
  margin: 0 0 16px 0;
}

.institution-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 16px;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
}

.meta-item .rating {
  font-weight: 600;
  color: #ffd700;
}

.institution-tags {
  display: flex;
  gap: 12px;
}

.tag {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 6px 12px;
  border-radius: 4px;
  font-size: 14px;
  font-weight: 500;
}

.tag.hot {
  background: rgba(255, 77, 79, 0.2);
  color: #ff4d4f;
}

.tag.recommended {
  background: rgba(82, 196, 26, 0.2);
  color: #52c41a;
}

.info-right {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 250px;
}

.price-range {
  font-size: 18px;
  font-weight: 600;
}

.price-range strong {
  color: #ff4d4f;
}

.address-info,
.distance-info {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
}

.action-buttons {
  display: flex;
  justify-content: center;
  gap: 16px;
  padding: 20px 0;
  flex-wrap: wrap;
}

.action-buttons .el-button {
  min-width: 140px;
}

.content-tabs {
  background: #fff;
  margin-bottom: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.content-tabs .el-tabs {
  max-width: 1200px;
  margin: 0 auto;
}

.tab-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px 20px;
}

.section-content {
  background: #fff;
  padding: 24px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.section-title {
  font-size: 20px;
  font-weight: 600;
  color: #333;
  margin: 0 0 20px 0;
  padding-bottom: 12px;
  border-bottom: 2px solid #f0f0f0;
}

/* 机构介绍部分 */
.introduction-section .institution-description {
  font-size: 16px;
  line-height: 1.8;
  color: #666;
  margin-bottom: 32px;
}

.institution-features {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
  margin-bottom: 32px;
}

.feature-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 20px;
  background: #f6ffed;
  border-radius: 8px;
  color: #52c41a;
  font-size: 14px;
  font-weight: 500;
  border: 1px solid #b7eb8f;
}

.teachers-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 24px;
  margin-bottom: 32px;
}

.teacher-card {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #fafafa;
  border-radius: 8px;
  transition: all 0.3s;
}

.teacher-card:hover {
  background: #fff;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.teacher-avatar {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  object-fit: cover;
  flex-shrink: 0;
}

.teacher-info {
  flex: 1;
}

.teacher-name {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0 0 8px 0;
}

.teacher-title {
  font-size: 14px;
  color: #1890ff;
  margin: 0 0 8px 0;
}

.teacher-bio {
  font-size: 14px;
  color: #666;
  line-height: 1.5;
  margin: 0;
}

.advantages-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 24px;
}

.advantage-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f0f9ff;
  border-radius: 8px;
  border: 1px solid #91d5ff;
}

.advantage-icon {
  font-size: 24px;
  color: #1890ff;
  flex-shrink: 0;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: white;
  border-radius: 50%;
}

.advantage-content h4 {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 8px 0;
}

.advantage-content p {
  font-size: 14px;
  color: #666;
  line-height: 1.5;
  margin: 0;
}

/* 课程列表部分 */
.courses-filter {
  display: flex;
  gap: 16px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.courses-filter .el-select {
  width: 180px;
}

.courses-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 24px;
  margin-bottom: 24px;
}

.course-card {
  background: #fafafa;
  border-radius: 8px;
  overflow: hidden;
  transition: all 0.3s;
}

.course-card:hover {
  background: #fff;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
  transform: translateY(-4px);
}

.course-link {
  display: block;
  height: 100%;
}

.course-image {
  position: relative;
  height: 180px;
  overflow: hidden;
}

.course-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.5s;
}

.course-card:hover .course-img {
  transform: scale(1.05);
}

.course-price {
  position: absolute;
  bottom: 12px;
  right: 12px;
  background: #ff4d4f;
  color: white;
  padding: 6px 12px;
  border-radius: 4px;
  font-size: 16px;
  font-weight: 600;
}

.course-info {
  padding: 16px;
}

.course-name {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0 0 12px 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.course-meta {
  display: flex;
  gap: 16px;
  margin-bottom: 12px;
}

.course-meta .meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: #666;
}

.course-description {
  font-size: 14px;
  color: #666;
  line-height: 1.5;
  margin-bottom: 12px;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.course-schedule {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: #1890ff;
}

.more-courses {
  text-align: center;
  margin-top: 24px;
}

.more-link {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 10px 24px;
  background: #f0f2f5;
  color: #1890ff;
  border-radius: 4px;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s;
}

.more-link:hover {
  background: #e6f7ff;
}

/* 学员评价部分 */
.reviews-summary {
  margin-bottom: 32px;
}

.summary-stats {
  display: flex;
  gap: 40px;
  align-items: flex-start;
}

.overall-rating {
  text-align: center;
}

.rating-value {
  display: block;
  font-size: 48px;
  font-weight: 700;
  color: #ff9942;
  margin-bottom: 8px;
}

.rating-label {
  font-size: 14px;
  color: #666;
}

.rating-distribution {
  flex: 1;
}

.rating-item {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.star-label {
  width: 40px;
  font-size: 14px;
  color: #666;
  text-align: right;
}

.star-progress {
  flex: 1;
}

.star-percentage {
  width: 40px;
  font-size: 14px;
  color: #666;
}

.reviews-list {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.review-item {
  padding: 24px;
  background: #fafafa;
  border-radius: 8px;
}

.review-header {
  display: flex;
  gap: 16px;
  margin-bottom: 16px;
}

.user-avatar {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  object-fit: cover;
  flex-shrink: 0;
}

.review-user-info {
  flex: 1;
}

.user-name {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 8px 0;
}

.review-meta {
  display: flex;
  align-items: center;
  gap: 12px;
}

.review-date {
  font-size: 13px;
  color: #999;
}

.review-content {
  margin-bottom: 16px;
}

.review-text {
  font-size: 15px;
  line-height: 1.6;
  color: #666;
  margin: 0 0 12px 0;
}

.review-images {
  display: flex;
  gap: 12px;
}

.review-image {
  width: 120px;
  height: 120px;
  object-fit: cover;
  border-radius: 4px;
  cursor: pointer;
  transition: transform 0.3s;
}

.review-image:hover {
  transform: scale(1.05);
}

.review-courses {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: #666;
}

.course-label {
  color: #999;
}

.course-name {
  color: #1890ff;
  font-weight: 500;
}

.more-reviews {
  text-align: center;
  margin-top: 24px;
}

.more-button {
  padding: 10px 24px;
  background: #f0f2f5;
  color: #666;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s;
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.more-button:hover {
  background: #e8e8e8;
  color: #333;
}

/* 机构环境部分 */
.environment-gallery {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 16px;
}

.gallery-item {
  cursor: pointer;
  transition: all 0.3s;
}

.gallery-item:hover {
  transform: translateY(-4px);
}

.environment-image {
  width: 100%;
  height: 180px;
  object-fit: cover;
  border-radius: 8px;
  margin-bottom: 8px;
  transition: transform 0.5s;
}

.gallery-item:hover .environment-image {
  transform: scale(1.05);
}

.image-description {
  font-size: 14px;
  color: #666;
  text-align: center;
}

/* 联系我们部分 */
.contact-info {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 24px;
  margin-bottom: 32px;
}

.contact-item {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #fafafa;
  border-radius: 8px;
}

.contact-icon {
  font-size: 24px;
  color: #1890ff;
  flex-shrink: 0;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: white;
  border-radius: 50%;
}

.contact-details h4 {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin: 0 0 8px 0;
}

.contact-details p {
  font-size: 14px;
  color: #666;
  margin: 0 0 12px 0;
}

.map-preview {
  position: relative;
  height: 150px;
  background: #f0f2f5;
  border-radius: 4px;
  overflow: hidden;
}

.map-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #999;
  font-size: 14px;
}

.navigate-button,
.call-button,
.consult-button {
  padding: 6px 16px;
  background: #1890ff;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.3s;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.navigate-button:hover,
.call-button:hover,
.consult-button:hover {
  background: #40a9ff;
}

.contact-form {
  padding: 24px;
  background: #fafafa;
  border-radius: 8px;
}

.contact-form h3 {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0 0 24px 0;
}

.contact-form .el-form-item {
  margin-bottom: 20px;
}

/* 图片预览对话框 */
.image-preview-container {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.preview-image {
  max-width: 100%;
  max-height: 70vh;
  object-fit: contain;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .institution-banner {
    height: 300px;
  }
  
  .institution-name {
    font-size: 28px;
  }
  
  .teachers-list,
  .advantages-list,
  .contact-info {
    grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  }
  
  .courses-grid {
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  }
}

@media (max-width: 768px) {
  .header-content,
  .tab-content {
    padding: 0 10px;
  }
  
  .institution-banner {
    height: 200px;
  }
  
  .banner-overlay {
    padding: 20px 10px;
  }
  
  .institution-info {
    flex-direction: column;
  }
  
  .institution-name {
    font-size: 24px;
  }
  
  .institution-meta {
    gap: 12px;
  }
  
  .action-buttons {
    flex-direction: column;
    align-items: stretch;
  }
  
  .action-buttons .el-button {
    width: 100%;
  }
  
  .section-content {
    padding: 16px;
  }
  
  .summary-stats {
    flex-direction: column;
    gap: 24px;
  }
  
  .courses-filter {
    flex-direction: column;
    gap: 12px;
  }
  
  .courses-filter .el-select {
    width: 100%;
  }
  
  .courses-grid,
  .teachers-list,
  .advantages-list,
  .contact-info,
  .environment-gallery {
    grid-template-columns: 1fr;
  }
  
  .review-header {
    flex-direction: column;
    gap: 12px;
  }
  
  .user-avatar {
    width: 40px;
    height: 40px;
  }
  
  .review-images {
    flex-wrap: wrap;
  }
  
  .review-image {
    width: 100px;
    height: 100px;
  }
  
  .contact-item {
    flex-direction: column;
    align-items: center;
    text-align: center;
  }
}
</style>