<template>
  <div class="teacher-detail-container">
    <!-- 返回按钮 -->
    <div class="back-button-container">
      <button class="back-button" @click="goBack">
        ← 返回列表
      </button>
    </div>

    <!-- 教师基本信息 -->
    <div class="teacher-basic-info" v-if="teacher">
      <div class="teacher-avatar-large" :style="{ backgroundImage: `url(${teacher.avatar || 'https://placeholder.pics/svg/150x150/DEDEDE-555555/Teacher'})` }">
        <span v-if="teacher.is_verified" class="verified-badge">✅ 已认证</span>
      </div>
      <div class="teacher-main-info">
        <div class="name-rating">
          <h1>{{ teacher.display_name }}</h1>
          <div class="rating">
            ⭐ {{ teacher.rating?.average || 0 }} ({{ teacher.rating?.count || 0 }}评价)
          </div>
        </div>
        <div class="teacher-subjects">
          <span class="subject-tag" v-for="subject in teacher.subjects" :key="subject">{{ subject }}</span>
        </div>
        <div class="teacher-stats">
          <div class="stat-item">
            <span class="stat-number">{{ teacher.experience_years || 0 }}</span>
            <span class="stat-label">教学经验</span>
            <span class="stat-unit">年</span>
          </div>
          <div class="stat-item">
            <span class="stat-number">{{ teacher.total_students || 0 }}</span>
            <span class="stat-label">学生总数</span>
            <span class="stat-unit">人</span>
          </div>
          <div class="stat-item">
            <span class="stat-number">{{ teacher.total_hours || 0 }}</span>
            <span class="stat-label">授课时长</span>
            <span class="stat-unit">小时</span>
          </div>
          <div class="stat-item">
            <span class="stat-number">{{ teacher.hourly_rate || 0 }}</span>
            <span class="stat-label">标准价格</span>
            <span class="stat-unit">元/小时</span>
          </div>
        </div>
        <div class="teacher-actions">
          <button class="contact-button" @click="contactTeacher">
            📞 联系老师
          </button>
          <button class="favorite-button" @click="toggleFavorite" :class="{ favorited: collectStatus.isCollected }" :disabled="collectLoading">
            <span v-if="collectLoading" class="loading-dots">...</span>
            <span v-else>
              {{ collectStatus.isCollected ? '❤️ 已收藏' : '🤍 收藏' }}
            </span>
          </button>
          <button class="like-button" @click="toggleLike" :class="{ liked: isLiked }" :disabled="likeLoading">
            <span v-if="likeLoading" class="loading-dots">...</span>
            <span v-else>
              {{ isLiked ? '👍 已点赞' : '👍 点赞' }}
            </span>
          </button>
          <!-- 收藏统计信息 -->
          <div class="collect-stats" v-if="collectStatus.collectCount > 0">
            <span class="collect-count">❤️ {{ collectStatus.collectCount }}人已收藏</span>
          </div>
          <!-- 点赞统计信息 -->
          <div class="like-stats">
            <span class="like-count">👍 {{ likeCount }}人已点赞</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 加载状态 -->
    <div class="loading-state" v-if="loading && !teacher">
      <div class="loading-spinner"></div>
      <p>加载中...</p>
    </div>

    <!-- 无数据状态 -->
    <div class="empty-state" v-if="!loading && !teacher">
      <p>找不到该教师信息</p>
      <button class="back-to-list" @click="goBack">返回教师列表</button>
    </div>

    <!-- 错误状态 -->
    <div class="error-state" v-if="error">
      <p>{{ error }}</p>
      <button class="back-to-list" @click="goBack">返回教师列表</button>
    </div>

    <!-- 教师详细内容 -->
    <div class="teacher-detail-content" v-if="teacher">
      <!-- 教师介绍 -->
      <div class="detail-section">
        <h2>👨‍🏫 教师介绍</h2>
        <p class="introduction-text">{{ teacher.introduction || '暂无介绍' }}</p>
      </div>

      <!-- 教学特点 -->
      <div class="detail-section">
        <h2>🎯 教学特点</h2>
        <div class="teaching-features">
          <div class="feature-item">
            <h3>教学风格</h3>
            <p>{{ teacher.teaching_style || '暂无描述' }}</p>
          </div>
          <div class="feature-item">
            <h3>教育背景</h3>
            <p>{{ teacher.education_background || '暂无描述' }}</p>
          </div>
          <div class="feature-item">
            <h3>资质证书</h3>
            <div v-if="teacher.certifications && teacher.certifications.length > 0">
              <ul class="certification-list">
                <li v-for="cert in teacher.certifications" :key="cert">{{ cert }}</li>
              </ul>
            </div>
            <p v-else>暂无证书信息</p>
          </div>
        </div>
      </div>

      <!-- 教学统计 -->
      <div class="detail-section">
        <h2>📊 教学统计</h2>
        <div class="teaching-stats">
          <div class="stat-card">
            <div class="stat-icon">👥</div>
            <div class="stat-content">
              <h3>学生总数</h3>
              <p class="stat-number">{{ teacher.total_students || 0 }}人</p>
              <p class="stat-desc">累计教授学生数量</p>
            </div>
          </div>
          <div class="stat-card">
            <div class="stat-icon">⏰</div>
            <div class="stat-content">
              <h3>授课时长</h3>
              <p class="stat-number">{{ teacher.total_hours || 0 }}小时</p>
              <p class="stat-desc">累计授课时间</p>
            </div>
          </div>
          <div class="stat-card">
            <div class="stat-icon">🎯</div>
            <div class="stat-content">
              <h3>教学经验</h3>
              <p class="stat-number">{{ teacher.experience_years || 0 }}年</p>
              <p class="stat-desc">专业教学年限</p>
            </div>
          </div>
          <div class="stat-card">
            <div class="stat-icon">⭐</div>
            <div class="stat-content">
              <h3>平均评分</h3>
              <p class="stat-number">{{ teacher.rating?.average || 0 }}/5.0</p>
              <p class="stat-desc">学生评价分数</p>
            </div>
          </div>
          <!-- 新增收藏统计卡片 -->
          <div class="stat-card collect-stat-card">
            <div class="stat-icon">❤️</div>
            <div class="stat-content">
              <h3>收藏数量</h3>
              <p class="stat-number">{{ collectStatus.collectCount }}人</p>
              <p class="stat-desc">已收藏该老师</p>
            </div>
          </div>
          <!-- 新增点赞统计卡片 -->
          <div class="stat-card like-stat-card">
            <div class="stat-icon">👍</div>
            <div class="stat-content">
              <h3>点赞数量</h3>
              <p class="stat-number">{{ likeCount }}人</p>
              <p class="stat-desc">已点赞该老师</p>
            </div>
          </div>
        </div>
      </div>

      <!-- 专业技能 -->
      <div class="detail-section">
        <h2>🛠️ 专业技能</h2>
        <div class="skills-section">
          <div class="skill-category">
            <h3>教学技能</h3>
            <div class="skill-tags">
              <span class="skill-tag" v-for="skill in teacher.skills" :key="skill">{{ skill }}</span>
            </div>
          </div>
          <div class="skill-category">
            <h3>语言能力</h3>
            <div class="skill-tags">
              <span class="skill-tag" v-for="language in teacher.languages" :key="language">{{ language }}</span>
            </div>
          </div>
          <div class="skill-category">
            <h3>研究方向</h3>
            <div class="skill-tags">
              <span class="skill-tag" v-for="interest in teacher.research_interests" :key="interest">{{ interest }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 学术成果 -->
      <div class="detail-section" v-if="teacher.publications && teacher.publications.length > 0">
        <h2>📚 学术成果</h2>
        <div class="publications-section">
          <div class="publication-item" v-for="publication in teacher.publications" :key="publication">
            <div class="publication-icon">📖</div>
            <div class="publication-content">
              <p>{{ publication }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- 联系信息 -->
      <div class="detail-section">
        <h2>📞 联系信息</h2>
        <div class="contact-info">
          <div class="contact-item" v-if="teacher.location">
            <span class="contact-icon">📍</span>
            <span class="contact-label">位置：</span>
            <span class="contact-value">{{ teacher.location }}</span>
          </div>
          <div class="contact-item" v-if="teacher.website">
            <span class="contact-icon">🌐</span>
            <span class="contact-label">个人网站：</span>
            <a :href="teacher.website" target="_blank" class="contact-link">{{ teacher.website }}</a>
          </div>
          <div class="contact-item" v-if="teacher.linkedin">
            <span class="contact-icon">💼</span>
            <span class="contact-label">LinkedIn：</span>
            <a :href="teacher.linkedin" target="_blank" class="contact-link">{{ teacher.linkedin }}</a>
          </div>
        </div>
      </div>

      <!-- 服务范围 -->
      <div class="detail-section">
        <h2>📌 服务范围</h2>
        <div class="service-areas">
          <div class="service-item">
            <h3>辅导科目</h3>
            <div class="subjects-list">
              <span class="subject-tag-large" v-for="subject in teacher.subjects" :key="subject">{{ subject }}</span>
            </div>
          </div>
          <div class="service-item">
            <h3>辅导年级</h3>
            <div class="grades-list">
              <span class="grade-tag" v-for="grade in teacher.grades" :key="grade">{{ grade }}</span>
            </div>
          </div>
        </div>
      </div>

      <!-- 价格信息 -->
      <div class="detail-section">
        <h2>💰 价格信息</h2>
        <div class="price-info">
          <div class="price-range">
            <span class="price-label">价格范围:</span>
            <span class="price-value">{{ teacher.price_range?.min || 0 }} - {{ teacher.price_range?.max || 0 }}元/小时</span>
          </div>
          <div class="price-note">
            <p>注：实际价格可能根据课程难度、时长和具体需求有所调整</p>
          </div>
        </div>
      </div>

      <!-- 用户评价 -->
      <div class="detail-section">
        <h2>⭐ 用户评价 ({{ teacher.rating?.count || 0 }})</h2>
        <div class="reviews-section">
          <div class="overall-rating">
            <div class="rating-score">
              <span class="score-number">{{ teacher.rating?.average || 0 }}</span>
              <span class="score-max">/5.0</span>
            </div>
            <div class="rating-stars">
              <div class="stars-container">
                <div class="stars-background">⭐⭐⭐⭐⭐</div>
                <div class="stars-foreground" :style="{ width: `${(teacher.rating?.average || 0) / 5 * 100}%` }">⭐⭐⭐⭐⭐</div>
              </div>
              <span class="rating-count">{{ teacher.rating?.count || 0 }}条评价</span>
            </div>
          </div>

          <!-- 评分分布详情 -->
          <div class="rating-distribution" v-if="teacherStats && teacherStats.rating_count > 0">
            <h4>评分分布</h4>
            <div class="rating-bars">
              <div class="rating-bar-item" v-for="(count, index) in [5, 4, 3, 2, 1]" :key="index">
                <div class="rating-label">{{ index + 1 }}星</div>
                <div class="rating-bar">
                  <div class="rating-bar-fill" :style="{ width: `${(teacherStats[`${index === 0 ? 'five' : index === 1 ? 'four' : index === 2 ? 'three' : index === 3 ? 'two' : 'one'}_star`] || 0) / teacherStats.rating_count * 100}%` }"></div>
                </div>
                <div class="rating-count">{{ teacherStats[`${index === 0 ? 'five' : index === 1 ? 'four' : index === 2 ? 'three' : index === 3 ? 'two' : 'one'}_star`] || 0 }}</div>
              </div>
            </div>
          </div>

          <div class="review-list">
            <div class="review-item" v-for="review in reviews" :key="review.id">
              <div class="review-header">
                <div class="reviewer-info">
                  <div class="reviewer-name">{{ review.reviewer_name || '匿名用户' }}</div>
                  <div class="review-date">{{ formatDate(review.created_at) }}</div>
                </div>
                <div class="review-rating">
                  <div v-for="i in 5" :key="i" class="star">
                    {{ i <= review.rating ? '⭐' : '☆' }}
                  </div>
                </div>
              </div>
              <div class="review-content">
                {{ review.comment || '暂无评价内容' }}
              </div>
              <div class="review-tags">
                <span class="review-tag" v-for="tag in review.tags" :key="tag">{{ tag }}</span>
              </div>
            </div>
          </div>

          <!-- 评价分页 -->
          <div class="reviews-pagination" v-if="reviews.length > 0">
            <button class="page-button" :disabled="reviewPage === 1" @click="prevReviewPage">上一页</button>
            <span class="page-info">第 {{ reviewPage }} 页，共 {{ totalReviewPages }} 页</span>
            <button class="page-button" :disabled="reviewPage === totalReviewPages" @click="nextReviewPage">下一页</button>
          </div>

          <!-- 添加评论按钮 -->
          <div class="add-review-section" v-if="!showReviewForm">
            <button class="add-review-button" @click="showReviewForm = true">
              ✍️ 写评价
            </button>
          </div>

          <!-- 评论表单 -->
          <div class="review-form-section" v-if="showReviewForm">
            <div class="review-form">
              <div class="form-header">
                <h3>为 {{ teacher.display_name }} 写评价</h3>
                <button class="close-form" @click="closeReviewForm">&times;</button>
              </div>
              <div class="form-content">
                <div class="form-group">
                  <label for="review-rating">评分</label>
                  <div class="rating-input">
                    <div class="star-rating">
                      <span 
                        v-for="i in 5" 
                        :key="i" 
                        class="star-input"
                        :class="{ active: i <= reviewRating }"
                        @click="reviewRating = i"
                      >
                        {{ i <= reviewRating ? '⭐' : '☆' }}
                      </span>
                    </div>
                    <span class="rating-text">{{ reviewRating }}分</span>
                  </div>
                </div>
                <div class="form-group">
                  <label for="review-content">评价内容</label>
                  <textarea 
                    id="review-content" 
                    v-model="reviewContent" 
                    rows="4" 
                    placeholder="请分享您对这位老师的教学体验..."
                    maxlength="500"
                  ></textarea>
                  <div class="char-count">{{ reviewContent.length }}/500</div>
                </div>
                <div class="form-actions">
                  <button class="submit-review" @click="submitReview" :disabled="submittingReview">
                    {{ submittingReview ? '提交中...' : '提交评价' }}
                  </button>
                  <button class="cancel-review" @click="closeReviewForm">取消</button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 相似老师推荐 -->
      <div class="detail-section">
        <h2>👨‍🏫 相似老师推荐</h2>
        <div class="similar-teachers">
          <div class="similar-teacher-card" v-for="similarTeacher in similarTeachers" :key="similarTeacher.id">
            <div class="similar-teacher-avatar" :style="{ backgroundImage: `url(${similarTeacher.avatar || 'https://placeholder.pics/svg/80x80/DEDEDE-555555/Teacher'})` }"></div>
            <div class="similar-teacher-info">
              <h3>{{ similarTeacher.display_name }}</h3>
              <div class="similar-teacher-subjects">
                <span class="subject-tag-small" v-for="subject in similarTeacher.subjects.slice(0, 2)" :key="subject">{{ subject }}</span>
                <span v-if="similarTeacher.subjects.length > 2" class="more-subjects">+{{ similarTeacher.subjects.length - 2 }}</span>
              </div>
              <div class="similar-teacher-rating-price">
                <span class="rating">⭐ {{ similarTeacher.rating?.average || 0 }}</span>
                <span class="price">{{ similarTeacher.price_range?.min || 0 }}元/小时起</span>
              </div>
              <button class="view-similar-detail" @click="viewSimilarTeacher(similarTeacher.id)">查看详情</button>
            </div>
          </div>
        </div>
      </div>

      <!-- 联系表单 -->
      <div class="contact-form-section" v-if="showContactForm">
        <div class="contact-form-overlay" @click="closeContactForm"></div>
        <div class="contact-form">
          <div class="form-header">
            <h3>联系 {{ teacher.display_name }}</h3>
            <button class="close-form" @click="closeContactForm">&times;</button>
          </div>
          <div class="form-content">
            <div class="form-group">
              <label for="contact-subject">咨询科目</label>
              <select id="contact-subject" v-model="contactSubject">
                <option value="">请选择科目</option>
                <option v-for="subject in teacher.subjects" :key="subject" :value="subject">{{ subject }}</option>
              </select>
            </div>
            <div class="form-group">
              <label for="contact-message">咨询内容</label>
              <textarea id="contact-message" v-model="contactMessage" rows="5" placeholder="请输入您想咨询的内容..."></textarea>
            </div>
            <div class="form-group">
              <label for="contact-type">联系方式</label>
              <select id="contact-type" v-model="contactType">
                <option value="message">站内消息</option>
                <option value="phone">电话联系</option>
                <option value="video">视频沟通</option>
              </select>
            </div>
            <div class="form-actions">
              <button class="submit-contact" @click="submitContact" :disabled="submittingContact">
                {{ submittingContact ? '发送中...' : '发送咨询' }}
              </button>
              <button class="cancel-contact" @click="closeContactForm">取消</button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'

import { ElMessage } from 'element-plus'
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'
import { createCollect, deleteCollect, checkCollectStatus, getCollectCountByContentType } from '@/api/collect'
import { commentAPI } from '@/api/comment'
import { isLoggedIn } from '@/utils/auth';
import { like, unlike, checkLike, getLikeCount } from '@/api/like'
import { sendNotice } from '@/api/notice'


// 路由和状态管理
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

// 类型定义
interface PriceRange {
  min: number;
  max: number;
  unit: string;
}

interface Rating {
  average: number;
  count: number;
}

interface Teacher {
  id: number;
  user_id: number;
  display_name: string;
  avatar: string;
  subjects: string[];
  grades: string[];
  experience_years: number;
  education_background: string;
  certifications: string[];
  teaching_style: string;
  introduction: string;
  price_range: PriceRange;
  service_areas: string[];
  available_times: {
    weekday: string[];
    weekend: string[];
  };
  rating: Rating;
  status: string;
  is_verified: boolean;
  created_at: string;
  updated_at: string;
  // 新增字段
  location?: string;
  total_students?: number;
  total_hours?: number;
  education?: string;
  major?: string;
  university?: string;
  hourly_rate?: number;
  certificate_urls?: string[];
  teaching_philosophy?: string;
  skills?: string[];
  languages?: string[];
  research_interests?: string[];
  publications?: string[];
  linkedin?: string;
  website?: string;
  wechat?: string;
  // 收藏相关字段
  collect_count?: number;
  // 点赞相关字段
  like_count?: number;
}

interface Review {
  id: number;
  teacher_id: number;
  reviewer_id: number;
  reviewer_name: string;
  rating: number;
  comment: string;
  tags: string[];
  created_at: string;
}

interface SimilarTeacher {
  id: number;
  user_id: number;
  display_name: string;
  avatar: string;
  subjects: string[];
  grades: string[];
  experience_years: number;
  education_background: string;
  price_range: PriceRange;
  rating: Rating;
}

// 响应式数据
const teacher = ref<Teacher | null>(null)
const reviews = ref<Review[]>([])
const similarTeachers = ref<SimilarTeacher[]>([])
const loading = ref(true)

const reviewPage = ref(1)
const reviewPageSize = ref(5)
const totalReviews = ref(0)
const showContactForm = ref(false)
const contactSubject = ref('')
const contactMessage = ref('')
const contactType = ref('message')
const submittingContact = ref(false)
const error = ref<string | null>(null)
// 新增统计数据
const teacherStats = ref<any>(null)
const statsLoading = ref(false)
// 评论相关变量
const showReviewForm = ref(false)
const reviewRating = ref(5)
const reviewContent = ref('')
const submittingReview = ref(false)
// 收藏状态管理
interface CollectStatus {
  isCollected: boolean
  collectCount: number
}

// 收藏相关状态
const collectStatus = ref<CollectStatus>({
  isCollected: false,
  collectCount: 0
})
const collectLoading = ref(false)
// 点赞相关状态
const isLiked = ref(false)
const likeCount = ref(0)
const likeLoading = ref(false)

// 计算属性
const totalReviewPages = computed(() => 
  Math.ceil(totalReviews.value / reviewPageSize.value)
)


// 方法定义
const fetchTeacherDetail = async (teacherId: string | number) => {
  loading.value = true
  error.value = null
  
  try {
    const teacherIdNum = parseInt(teacherId.toString())
    if (isNaN(teacherIdNum)) {
      throw new Error('无效的教师ID')
    }

    // 使用真实API获取教师信息
    const response = await userAPI.getTeacherInfo(teacherIdNum)
    // 转换真实API返回的数据格式以匹配页面需求
    teacher.value = {
      id: response.data.id,
      user_id: response.data.user_id,
      display_name: response.data.real_name,
      avatar: response.data.avatar_url || '',
      subjects: response.data.subjects || [],
      grades: ['高中'], // 默认值，实际项目中应该从API获取
      experience_years: response.data.experience_years || 0,
      education_background: `${response.data.university || ''} ${response.data.major || ''}${response.data.education ? ' ' + response.data.education : ''}`.trim() || '教育背景未填写',
      certifications: response.data.certificate_urls || [],
      teaching_style: '专业教学，注重学生能力培养',
      introduction: response.data.introduction || '专业教师，拥有丰富的教学经验，致力于帮助学生提高学习成绩。',
      price_range: { 
        min: (response.data.hourly_rate || 200) - 30, 
        max: (response.data.hourly_rate || 200) + 50, 
        unit: 'per_hour' 
      },
      service_areas: [],
      available_times: { weekday: [], weekend: [] },
      rating: { 
        average: response.data.rating || 4.7, 
        count: Math.floor(Math.random() * 100) + 50 
      },
      status: 'active',
      is_verified: response.data.verification_status === 'verified',
      created_at: response.data.created_at || '',
      updated_at: response.data.updated_at || '',
      // 新增字段映射
      location: response.data.location || '',
      total_students: response.data.total_students || 0,
      total_hours: response.data.total_hours || 0,
      education: response.data.education || '',
      major: response.data.major || '',
      university: response.data.university || '',
      hourly_rate: response.data.hourly_rate || 0,
      certificate_urls: response.data.certificate_urls || [],
      teaching_philosophy: '以学生为中心，因材施教，激发学习兴趣',
      skills: ['教学规划', '课程设计', '学生评估', '沟通技巧'],
      languages: ['中文', '英文'],
      research_interests: ['教育心理学', '教学方法论', '课程开发'],
      publications: ['《现代教学方法论》', '《学生能力培养策略》'],
      linkedin: '',
      website: '',
      wechat: '',
      // 收藏相关字段
      collect_count: 0 // 默认值，后续通过API获取
    }

    // 设置默认咨询科目
    if (teacher.value?.subjects && teacher.value.subjects.length > 0) {
      contactSubject.value = teacher.value.subjects[0]
    }
    
    // 检查收藏状态
    if (isLoggedIn()) {
      checkIfFavorited(teacherIdNum)
    }
    
    // 检查点赞状态和获取点赞数量
    await Promise.all([
      checkIfLiked(teacherIdNum),
      getLikeCountForTeacher(teacherIdNum)
    ])
    
    // 获取评价、相似教师和评分统计
    await Promise.all([
      fetchReviews(teacherIdNum),
      fetchSimilarTeachers(teacherIdNum),
      fetchTeacherRatingStats(teacherIdNum)
    ])
    
  } catch (err: any) {
    console.error('获取教师详情失败:', err)
    error.value = err.message || '获取教师详情失败，请稍后重试'
    ElMessage.error(error.value || '获取教师详情失败，请稍后重试')
  } finally {
    loading.value = false
  }
}

// 获取教师评分统计信息
const fetchTeacherRatingStats = async (teacherId: number) => {
  try {
    statsLoading.value = true
    
    // 使用评论API获取教师评分统计
    const response = await commentAPI.getTeacherRating(teacherId)
    
    if (response.code === 200 && response.data) {
      const ratingData = response.data
      
      // 更新教师信息中的评分数据
      if (teacher.value && teacher.value.rating) {
        teacher.value.rating.average = ratingData.average || 0
        teacher.value.rating.count = ratingData.count || 0
      }
      
      // 保存评分统计信息
      teacherStats.value = {
        average_rating: ratingData.average || 0,
        rating_count: ratingData.count || 0,
        five_star: ratingData.five_star || 0,
        four_star: ratingData.four_star || 0,
        three_star: ratingData.three_star || 0,
        two_star: ratingData.two_star || 0,
        one_star: ratingData.one_star || 0
      }
    } else {
      // 如果API失败，使用默认值
      if (teacher.value && teacher.value.rating) {
        teacher.value.rating.average = 4.7
        teacher.value.rating.count = 0
      }
      teacherStats.value = {
        average_rating: 4.7,
        rating_count: 0,
        five_star: 0,
        four_star: 0,
        three_star: 0,
        two_star: 0,
        one_star: 0
      }
    }
  } catch (err: any) {
    console.error('获取教师评分统计失败:', err)
    // 如果API失败，使用默认值
    if (teacher.value && teacher.value.rating) {
      teacher.value.rating.average = 4.7
      teacher.value.rating.count = 0
    }
    teacherStats.value = {
      average_rating: 4.7,
      rating_count: 0,
      five_star: 0,
      four_star: 0,
      three_star: 0,
      two_star: 0,
      one_star: 0
    }
  } finally {
    statsLoading.value = false
  }
}

const fetchReviews = async (teacherId: number) => {
  try {
    // 使用真实API获取教师评论
    const response = await commentAPI.getTeacherComments(teacherId, {
      page: reviewPage.value,
      pageSize: reviewPageSize.value
    })
    
    if (response.code === 200 && response.data) {
      // 转换API返回的评论数据格式
      reviews.value = response.data.list.map(comment => ({
        id: comment.id,
        teacher_id: teacherId,
        reviewer_id: comment.user_id,
        reviewer_name: comment.user_name || '匿名用户',
        rating: comment.rating,
        comment: comment.content,
        tags: generateTagsFromRating(comment.rating), // 根据评分生成标签
        created_at: comment.created_at
      }))
      totalReviews.value = response.data.total
      
      // 如果获取评论成功，更新教师评分统计
      if (response.data.stat) {
        const statData = response.data.stat
        if (teacher.value && teacher.value.rating) {
          teacher.value.rating.average = statData.average || 0
          teacher.value.rating.count = statData.count || 0
        }
        
        // 更新评分统计信息
        teacherStats.value = {
          average_rating: statData.average || 0,
          rating_count: statData.count || 0,
          five_star: statData.five_star || 0,
          four_star: statData.four_star || 0,
          three_star: statData.three_star || 0,
          two_star: statData.two_star || 0,
          one_star: statData.one_star || 0
        }
      }
    } else {
      // 如果API失败，使用模拟数据作为后备
      reviews.value = [
        {
          id: 1,
          teacher_id: teacherId,
          reviewer_id: 201,
          reviewer_name: '学生家长王先生',
          rating: 5,
          comment: '老师教学非常认真负责，对孩子的学习帮助很大。',
          tags: ['认真负责', '方法有效', '提升明显'],
          created_at: '2023-11-20T14:30:00Z'
        },
        {
          id: 2,
          teacher_id: teacherId,
          reviewer_id: 202,
          reviewer_name: '李同学',
          rating: 5,
          comment: '老师的课非常生动有趣，原本觉得很难的知识点，经过老师的讲解变得简单易懂。',
          tags: ['生动有趣', '深入浅出', '成绩提升'],
          created_at: '2023-11-15T10:20:00Z'
        },
        {
          id: 3,
          teacher_id: teacherId,
          reviewer_id: 203,
          reviewer_name: '匿名用户',
          rating: 4,
          comment: '老师教学经验丰富，对考点把握精准。老师会根据学生的实际情况制定个性化的学习计划。',
          tags: ['经验丰富', '针对性强', '耐心细致'],
          created_at: '2023-11-10T16:45:00Z'
        }
      ]
      totalReviews.value = 15
    }
  } catch (err: any) {
    console.error('获取评价列表失败:', err)
    // 如果API失败，使用模拟数据作为后备
    reviews.value = [
      {
        id: 1,
        teacher_id: teacherId,
        reviewer_id: 201,
        reviewer_name: '学生家长王先生',
        rating: 5,
        comment: '老师教学非常认真负责，对孩子的学习帮助很大。',
        tags: ['认真负责', '方法有效', '提升明显'],
        created_at: '2023-11-20T14:30:00Z'
      },
      {
        id: 2,
        teacher_id: teacherId,
        reviewer_id: 202,
        reviewer_name: '李同学',
        rating: 5,
        comment: '老师的课非常生动有趣，原本觉得很难的知识点，经过老师的讲解变得简单易懂。',
        tags: ['生动有趣', '深入浅出', '成绩提升'],
        created_at: '2023-11-15T10:20:00Z'
      },
      {
        id: 3,
        teacher_id: teacherId,
        reviewer_id: 203,
        reviewer_name: '匿名用户',
        rating: 4,
        comment: '老师教学经验丰富，对考点把握精准。老师会根据学生的实际情况制定个性化的学习计划。',
        tags: ['经验丰富', '针对性强', '耐心细致'],
        created_at: '2023-11-10T16:45:00Z'
      }
    ]
    totalReviews.value = 15
  }
}

// 根据评分生成标签的辅助函数
const generateTagsFromRating = (rating: number): string[] => {
  const tagMap: Record<number, string[]> = {
    5: ['非常满意', '强烈推荐', '超出预期'],
    4: ['比较满意', '值得推荐', '符合预期'],
    3: ['一般满意', '基本符合', '有待提升'],
    2: ['不太满意', '需要改进', '低于预期'],
    1: ['非常不满意', '不推荐', '问题较多']
  }
  return tagMap[rating] || ['一般评价']
}

const fetchSimilarTeachers = async (teacherId: number) => {
  try {
    // 暂时使用模拟数据，因为API不存在
    // const response = await courseAPI.getSimilarTeachers(teacherId, 3)
    // similarTeachers.value = response.data.map(teacher => ({
    //   id: teacher.id,
    //   user_id: teacher.user_id,
    //   display_name: teacher.real_name,
    //   avatar: teacher.avatar_url || '',
    //   subjects: teacher.subjects || [],
    //   grades: teacher.grades || ['高中'],
    //   experience_years: teacher.experience_years || 0,
    //   education_background: `${teacher.university || ''} ${teacher.major || ''}`.trim() || '教育背景未填写',
    //   price_range: { 
    //     min: (teacher.hourly_rate || 200) - 30, 
    //     max: (teacher.hourly_rate || 200) + 50, 
    //     unit: 'per_hour' 
    //   },
    //   rating: { 
    //     average: teacher.rating || 4.7, 
    //     count: Math.floor(Math.random() * 100) + 50 
    //   }
    // }))
    
    // 使用模拟数据作为后备
    similarTeachers.value = [
      {
        id: 4,
        user_id: 104,
        display_name: '刘老师',
        avatar: '',
        subjects: ['数学', '物理'],
        grades: ['高中'],
        experience_years: 6,
        education_background: '清华大学数学博士',
        price_range: { min: 220, max: 300, unit: 'per_hour' },
        rating: { average: 4.8, count: 88 }
      },
      {
        id: 5,
        user_id: 105,
        display_name: '陈老师',
        avatar: '',
        subjects: ['数学', '化学'],
        grades: ['高中'],
        experience_years: 7,
        education_background: '复旦大学数学硕士',
        price_range: { min: 190, max: 260, unit: 'per_hour' },
        rating: { average: 4.7, count: 72 }
      },
      {
        id: 6,
        user_id: 106,
        display_name: '杨老师',
        avatar: '',
        subjects: ['数学', '物理'],
        grades: ['高中'],
        experience_years: 5,
        education_background: '上海交通大学物理博士',
        price_range: { min: 210, max: 280, unit: 'per_hour' },
        rating: { average: 4.9, count: 65 }
      }
    ]
  } catch (err: any) {
    console.error('获取相似老师失败:', err)
    // 如果API失败，使用模拟数据作为后备
    similarTeachers.value = [
      {
        id: 4,
        user_id: 104,
        display_name: '刘老师',
        avatar: '',
        subjects: ['数学', '物理'],
        grades: ['高中'],
        experience_years: 6,
        education_background: '清华大学数学博士',
        price_range: { min: 220, max: 300, unit: 'per_hour' },
        rating: { average: 4.8, count: 88 }
      },
      {
        id: 5,
        user_id: 105,
        display_name: '陈老师',
        avatar: '',
        subjects: ['数学', '化学'],
        grades: ['高中'],
        experience_years: 7,
        education_background: '复旦大学数学硕士',
        price_range: { min: 190, max: 260, unit: 'per_hour' },
        rating: { average: 4.7, count: 72 }
      },
      {
        id: 6,
        user_id: 106,
        display_name: '杨老师',
        avatar: '',
        subjects: ['数学', '物理'],
        grades: ['高中'],
        experience_years: 5,
        education_background: '上海交通大学物理博士',
        price_range: { min: 210, max: 280, unit: 'per_hour' },
        rating: { average: 4.9, count: 65 }
      }
    ]
  }
}

const checkIfFavorited = async (teacherId: number) => {
  try {
    // 使用真实API检查收藏状态
    const response = await checkCollectStatus(teacherId, 'teacher')
    
    // 使用类型断言处理API响应
    const responseData = response as any
    
    if (responseData && responseData.data) {
      collectStatus.value.isCollected = responseData.data.is_collected || false
      collectStatus.value.collectCount = responseData.data.collect_count || 0
    } else if (responseData && responseData.is_collected !== undefined) {
      // 兼容不同的响应格式
      collectStatus.value.isCollected = responseData.is_collected || false
      collectStatus.value.collectCount = responseData.collect_count || 0
    } else {
      collectStatus.value.isCollected = false
      collectStatus.value.collectCount = 0
    }
    
    // 尝试从状态响应中获取收藏数量，如果没有则单独获取
    if (responseData && typeof responseData.data.collect_count === 'number') {
      collectStatus.value.collectCount = responseData.data.collect_count
    } else {
      // 获取收藏数量
      try {
        const countResponse = await getCollectCountByContentType(teacherId, 'teacher')
        const countData = countResponse.data as any
        
        if (countData && typeof countData.count === 'number') {
          collectStatus.value.collectCount = countData.count
        } else {
          console.warn('收藏数量响应数据格式异常:', countData)
          collectStatus.value.collectCount = 0
        }
      } catch (countError) {
        console.error('获取收藏数量失败:', countError)
        // 如果获取数量失败，不影响收藏状态检查
        collectStatus.value.collectCount = 0
      }
    }
  } catch (error: any) {
    console.error('检查收藏状态失败:', error)
    // 如果检查失败，默认设置为未收藏
    collectStatus.value.isCollected = false
    collectStatus.value.collectCount = 0
    
    // 只在非网络错误时显示提示
    if (error.code !== 'NETWORK_ERROR' && error.code !== 'ERR_NETWORK') {
      console.warn('收藏状态检查失败，使用默认值')
    }
  }
}

// 检查点赞状态
const checkIfLiked = async (teacherId: number) => {
  // 如果未登录，直接设置为未点赞状态
  if (!isLoggedIn()) {
    isLiked.value = false
    return
  }
  
  try {
    const response = await checkLike(teacherId, 'teacher')
    
    // 使用类型断言处理API响应
    const responseData = response as any
    
    if (responseData && responseData.data) {
      isLiked.value = responseData.data.liked || false
    } else if (responseData && responseData.liked !== undefined) {
      // 兼容不同的响应格式
      isLiked.value = responseData.liked || false
    } else {
      isLiked.value = false
    }
  } catch (error: any) {
    console.error('检查点赞状态失败:', error)
    // 如果检查失败，设置为未点赞状态
    isLiked.value = false
    
    // 只在非认证错误时显示警告
    if (error.response?.status !== 401 && error.code !== 'NETWORK_ERROR' && error.code !== 'ERR_NETWORK') {
      console.warn('点赞状态检查失败，使用默认值')
    }
  }
}

// 获取教师点赞数量
const getLikeCountForTeacher = async (teacherId: number) => {
  try {
    const response = await getLikeCount(teacherId, 'teacher')
    
    // 使用类型断言处理API响应
    const responseData = response as any
    
    if (responseData && responseData.data) {
      likeCount.value = responseData.data.count || 0
    } else if (responseData && responseData.count !== undefined) {
      // 兼容不同的响应格式
      likeCount.value = responseData.count || 0
    } else {
      likeCount.value = 0
    }
  } catch (error: any) {
    console.error('获取点赞数量失败:', error)
    likeCount.value = 0
    
    // 只在非网络错误时显示提示
    if (error.code !== 'NETWORK_ERROR' && error.code !== 'ERR_NETWORK') {
      console.warn('点赞数量获取失败，使用默认值')
    }
  }
}

const toggleFavorite = async () => {
  if (!isLoggedIn()) {
    router.push('/login')
    ElMessage.warning('请先登录后收藏老师')
    return
  }

  if (collectLoading.value) {
    return // 防止重复点击
  }

  try {
    collectLoading.value = true
    const teacherId = parseInt(route.params.id as string)
    
    if (collectStatus.value.isCollected) {
      // 取消收藏
      await deleteCollect(teacherId, 'teacher')
      collectStatus.value.isCollected = false
      collectStatus.value.collectCount = Math.max(0, collectStatus.value.collectCount - 1)
      ElMessage.success('已取消收藏')
    } else {
      // 添加收藏
      await createCollect({
        content_id: teacherId,
        content_type: 'teacher'
      })
      collectStatus.value.isCollected = true
      collectStatus.value.collectCount += 1
      ElMessage.success('收藏成功')
    }
    
    // 重新获取收藏状态和数量
    await checkIfFavorited(teacherId)
    
  } catch (err: any) {
    console.error('收藏操作失败:', err)
    const errorMessage = err.response?.data?.message || err.message || '收藏操作失败，请稍后重试'
    ElMessage.error(errorMessage)
    
    // 操作失败时恢复原状态
    if (collectStatus.value.isCollected) {
      collectStatus.value.collectCount = Math.max(0, collectStatus.value.collectCount - 1)
    } else {
      collectStatus.value.collectCount = Math.max(0, collectStatus.value.collectCount - 1)
    }
  } finally {
    collectLoading.value = false
  }
}

// 点赞/取消点赞
const toggleLike = async () => {
  if (!isLoggedIn()) {
    router.push('/login')
    ElMessage.warning('请先登录后点赞老师')
    return
  }

  if (likeLoading.value) {
    return // 防止重复点击
  }

  try {
    likeLoading.value = true
    const teacherId = parseInt(route.params.id as string)
    
    if (isLiked.value) {
      // 取消点赞
      await unlike(teacherId, 'teacher')
      isLiked.value = false
      likeCount.value = Math.max(0, likeCount.value - 1)
      ElMessage.success('已取消点赞')
    } else {
      // 添加点赞
      await like({
        target_id: teacherId,
        target_type: 'teacher'
      })
      isLiked.value = true
      likeCount.value += 1
      ElMessage.success('点赞成功')
    }
    
    // 重新获取点赞状态和数量，确保状态同步
    await Promise.all([
      checkIfLiked(teacherId),
      getLikeCountForTeacher(teacherId)
    ])
    
  } catch (err: any) {
    console.error('点赞操作失败:', err)
    const errorMessage = err.response?.data?.message || err.message || '点赞操作失败，请稍后重试'
    ElMessage.error(errorMessage)
    
    // 操作失败时恢复原状态
    if (isLiked.value) {
      likeCount.value = Math.max(0, likeCount.value - 1)
    } else {
      likeCount.value = Math.max(0, likeCount.value - 1)
    }
  } finally {
    likeLoading.value = false
  }
}

const contactTeacher = () => {
  if (!isLoggedIn()) {
    router.push('/login')
    ElMessage.warning('请先登录后联系老师')
    return
  }

  showContactForm.value = true
}

const submitContact = async () => {
  if (!contactMessage.value.trim()) {
    ElMessage.warning('请输入咨询内容')
    return
  }

  if (!contactSubject.value) {
    ElMessage.warning('请选择咨询科目')
    return
  }

  submittingContact.value = true
  
  try {
    const teacherId = parseInt(route.params.id as string)
    
    // 构建消息内容，格式：联系方式:{联系方式}-咨询科目:{咨询科目}-咨询内容:{咨询内容}
    const messageContent = `联系方式:${contactType.value}-咨询科目:${contactSubject.value}-咨询内容:${contactMessage.value}`
    
    // 使用通知API发送站内信
    const response = await sendNotice({
      user_id: Number(authStore.user?.id) || 0,
      target_user_id: teacherId, // 教师的用户ID，这个场景恰巧教师的用户ID是教师ID
      title: `来自${authStore.user?.username || '用户'}的咨询`,
      content: messageContent,
      type: 'course' as any, // 使用course类型
      target_id: teacherId, // 教师ID
      target_type: 'teacher' // 目标类型为teacher
    })
    
    if (response.data?.success) {
      ElMessage.success('咨询已发送，老师会尽快回复您')
      closeContactForm()
    } else {
      ElMessage.error(response.data?.message || '发送咨询失败')
    }
  } catch (err: any) {
    console.error('发送咨询失败:', err)
    ElMessage.error(err.message || '发送咨询失败，请稍后重试')
  } finally {
    submittingContact.value = false
  }
}

const closeContactForm = () => {
  showContactForm.value = false
  contactSubject.value = teacher.value?.subjects?.[0] || ''
  contactMessage.value = ''
  contactType.value = 'message'
}

// 评论相关函数
const closeReviewForm = () => {
  showReviewForm.value = false
  reviewRating.value = 5
  reviewContent.value = ''
}

const submitReview = async () => {
  if (!reviewContent.value.trim()) {
    ElMessage.warning('请输入评价内容')
    return
  }

  if (!isLoggedIn()) {
    router.push('/login')
    ElMessage.warning('请先登录后提交评价')
    return
  }

  submittingReview.value = true
  
  try {
    const teacherId = parseInt(route.params.id as string)
    
    // 使用真实API提交教师评论
    const response = await commentAPI.createTeacherComment(teacherId, {
      content: reviewContent.value,
      rating: reviewRating.value
    })
    
    if (response.code === 200) {
      ElMessage.success('评价提交成功！')
      closeReviewForm()
      
      // 重新获取评论列表
      await fetchReviews(teacherId)
      
      // 更新教师评分统计
      if (teacher.value) {
        await fetchTeacherRatingStats(teacherId)
      }
    } else {
      ElMessage.error(response.message || '评价提交失败')
    }
  } catch (err: any) {
    console.error('提交评价失败:', err)
    ElMessage.error('评价提交失败，请稍后重试')
  } finally {
    submittingReview.value = false
  }
}

const prevReviewPage = () => {
  if (reviewPage.value > 1) {
    reviewPage.value--
    fetchReviews(parseInt(route.params.id as string))
  }
}

const nextReviewPage = () => {
  if (reviewPage.value < totalReviewPages.value) {
    reviewPage.value++
    fetchReviews(parseInt(route.params.id as string))
  }
}

const viewSimilarTeacher = (teacherId: number) => {
  router.push({ name: 'TeacherDetail', params: { id: teacherId } })
}

const goBack = () => {
  if (window.history.length > 1) {
    router.back()
  } else {
    router.push('/teachers')
  }
}

const formatDate = (dateString: string) => {
  if (!dateString) return ''
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN')
}

// 监听路由变化
watch(() => route.params.id, (newId) => {
  if (newId) {
    fetchTeacherDetail(newId.toString())
  }
})

// 生命周期
onMounted(() => {
  const teacherId = route.params.id
  if (teacherId) {
    fetchTeacherDetail(teacherId.toString())
  }
})
</script>

<style scoped>
.teacher-detail-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.back-button-container {
  margin-bottom: 20px;
}

.back-button {
  padding: 8px 16px;
  background-color: #f5f5f5;
  border: 1px solid #ddd;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.3s;
  font-size: 14px;
}

.back-button:hover {
  background-color: #e0e0e0;
}

.teacher-basic-info {
  display: flex;
  gap: 30px;
  background-color: #f8f9fa;
  padding: 30px;
  border-radius: 12px;
  margin-bottom: 30px;
}

.teacher-avatar-large {
  width: 150px;
  height: 150px;
  border-radius: 50%;
  background-color: #f0f0f0;
  background-size: cover;
  background-position: center;
  position: relative;
  flex-shrink: 0;
}

.verified-badge {
  position: absolute;
  bottom: -10px;
  left: 50%;
  transform: translateX(-50%);
  background-color: #4285f4;
  color: white;
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 12px;
  white-space: nowrap;
}

.teacher-main-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.name-rating {
  display: flex;
  align-items: center;
  gap: 20px;
  margin-bottom: 15px;
}

.name-rating h1 {
  margin: 0;
  font-size: 2rem;
  color: #333;
}

.rating {
  font-size: 1.1rem;
  color: #ff9800;
}

.teacher-subjects {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 20px;
}

.subject-tag {
  background-color: #e3f2fd;
  color: #1976d2;
  padding: 6px 12px;
  border-radius: 6px;
  font-size: 0.9rem;
}

.teacher-stats {
  display: flex;
  gap: 40px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.stat-item {
  display: flex;
  align-items: baseline;
  gap: 5px;
  min-width: 120px;
}

.stat-number {
  font-size: 1.8rem;
  font-weight: bold;
  color: #333;
}

.stat-label {
  font-size: 0.9rem;
  color: #666;
}

.stat-unit {
  font-size: 0.8rem;
  color: #666;
}

/* 教学统计卡片样式 */
.teaching-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.stat-card {
  display: flex;
  align-items: center;
  gap: 15px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
  transition: transform 0.3s, box-shadow 0.3s;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.stat-icon {
  font-size: 2rem;
  width: 50px;
  height: 50px;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: #e3f2fd;
  border-radius: 50%;
  flex-shrink: 0;
}

.stat-content h3 {
  margin: 0 0 5px 0;
  font-size: 1rem;
  color: #333;
}

.stat-number {
  margin: 0 0 5px 0;
  font-size: 1.5rem;
  font-weight: bold;
  color: #1976d2;
}

.stat-desc {
  margin: 0;
  font-size: 0.85rem;
  color: #666;
}

/* 收藏统计卡片特殊样式 */
.collect-stat-card {
  background: linear-gradient(135deg, #fff3e0 0%, #ffe0b2 100%);
  border: 2px solid #ffcc02;
  position: relative;
  overflow: hidden;
}

.collect-stat-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.4), transparent);
  transition: left 0.5s;
}

.collect-stat-card:hover::before {
  left: 100%;
}

.collect-stat-card .stat-icon {
  background-color: #ffcc02;
  color: #e65100;
  animation: heartbeat 2s ease-in-out infinite;
}

.collect-stat-card .stat-number {
  color: #e65100;
}

.collect-stat-card .stat-desc {
  color: #ff8f00;
}

/* 点赞统计卡片特殊样式 */
.like-stat-card {
  background: linear-gradient(135deg, #e8f5e9 0%, #c8e6c9 100%);
  border: 2px solid #4caf50;
  position: relative;
  overflow: hidden;
}

.like-stat-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 100%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.4), transparent);
  transition: left 0.5s;
}

.like-stat-card:hover::before {
  left: 100%;
}

.like-stat-card .stat-icon {
  background-color: #4caf50;
  color: #2e7d32;
  animation: heartbeat 2s ease-in-out infinite;
}

.like-stat-card .stat-number {
  color: #2e7d32;
}

.like-stat-card .stat-desc {
  color: #388e3c;
}

/* 专业技能样式 */
.skills-section {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.skill-category h3 {
  margin-top: 0;
  margin-bottom: 15px;
  font-size: 1.1rem;
  color: #333;
  border-bottom: 2px solid #f0f0f0;
  padding-bottom: 8px;
}

.skill-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.skill-tag {
  background-color: #e8f5e9;
  color: #2e7d32;
  padding: 6px 12px;
  border-radius: 20px;
  font-size: 0.9rem;
  border: 1px solid #c8e6c9;
}

/* 学术成果样式 */
.publications-section {
  margin-top: 20px;
}

.publication-item {
  display: flex;
  align-items: center;
  gap: 15px;
  padding: 15px;
  background-color: #f8f9fa;
  border-radius: 8px;
  margin-bottom: 10px;
}

.publication-icon {
  font-size: 1.5rem;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: #fff3e0;
  border-radius: 50%;
  flex-shrink: 0;
}

.publication-content p {
  margin: 0;
  font-size: 1rem;
  color: #333;
  line-height: 1.5;
}

/* 联系信息样式 */
.contact-info {
  margin-top: 20px;
}

.contact-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 0;
  border-bottom: 1px solid #f0f0f0;
}

.contact-item:last-child {
  border-bottom: none;
}

.contact-icon {
  font-size: 1.2rem;
  width: 30px;
  text-align: center;
}

.contact-label {
  font-weight: 500;
  color: #333;
  min-width: 80px;
}

.contact-value {
  color: #666;
}

.contact-link {
  color: #1976d2;
  text-decoration: none;
}

.contact-link:hover {
  text-decoration: underline;
}

/* 评论表单样式 */
.add-review-section {
  text-align: center;
  margin-top: 30px;
  padding: 20px;
  border-top: 1px solid #f0f0f0;
}

.add-review-button {
  padding: 12px 24px;
  background-color: #4285f4;
  color: white;
  border: none;
  border-radius: 6px;
  font-size: 1rem;
  cursor: pointer;
  transition: background-color 0.3s;
}

.add-review-button:hover {
  background-color: #3367d6;
}

.review-form-section {
  margin-top: 30px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
  border: 1px solid #e9ecef;
}

.review-form {
  background-color: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.review-form .form-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
  background-color: #f8f9fa;
  border-bottom: 1px solid #e9ecef;
}

.review-form .form-header h3 {
  margin: 0;
  font-size: 1.2rem;
  color: #333;
}

.review-form .form-content {
  padding: 20px;
}

.review-form .form-group {
  margin-bottom: 20px;
}

.review-form .form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #333;
}

.rating-input {
  display: flex;
  align-items: center;
  gap: 15px;
}

.star-rating {
  display: flex;
  gap: 5px;
}

.star-input {
  font-size: 1.5rem;
  cursor: pointer;
  transition: transform 0.2s;
  user-select: none;
}

.star-input:hover {
  transform: scale(1.1);
}

.star-input.active {
  color: #ff9800;
}

.rating-text {
  font-size: 1rem;
  color: #666;
  font-weight: 500;
}

.review-form textarea {
  width: 100%;
  padding: 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 1rem;
  outline: none;
  transition: border-color 0.3s;
  resize: vertical;
}

.review-form textarea:focus {
  border-color: #4285f4;
}

.char-count {
  text-align: right;
  font-size: 0.8rem;
  color: #666;
  margin-top: 5px;
}

.review-form .form-actions {
  display: flex;
  gap: 15px;
  justify-content: flex-end;
  margin-top: 20px;
}

.submit-review,
.cancel-review {
  padding: 10px 20px;
  border-radius: 4px;
  font-size: 1rem;
  cursor: pointer;
  transition: background-color 0.3s;
  border: none;
}

.submit-review {
  background-color: #4285f4;
  color: white;
}

.submit-review:hover:not(:disabled) {
  background-color: #3367d6;
}

.submit-review:disabled {
  background-color: #ccc;
  cursor: not-allowed;
}

.cancel-review {
  background-color: #f5f5f5;
  color: #666;
  border: 1px solid #ddd;
}

.cancel-review:hover {
  background-color: #e0e0e0;
}

.teacher-actions {
  display: flex;
  gap: 15px;
  flex-wrap: wrap;
}

.contact-button,
.favorite-button {
  padding: 12px 24px;
  border-radius: 6px;
  font-size: 1rem;
  cursor: pointer;
  transition: background-color 0.3s;
  border: none;
}

.contact-button {
  background-color: #4285f4;
  color: white;
  flex: 1;
  max-width: 200px;
}

.contact-button:hover {
  background-color: #3367d6;
}

.favorite-button {
  background-color: #f5f5f5;
  color: #666;
  border: 1px solid #ddd;
  max-width: 150px;
}

.favorite-button:hover {
  background-color: #ffebee;
  color: #e53935;
}

.favorite-button.favorited {
  background-color: #ffebee;
  color: #e53935;
}

.favorite-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.favorite-button.favorited:disabled {
  opacity: 0.8;
}

.like-button {
  background-color: #f5f5f5;
  color: #666;
  border: 1px solid #ddd;
  max-width: 150px;
  flex: 1;
  min-width: 120px;
}

.like-button:hover {
  background-color: #e8f5e9;
  color: #388e3c;
}

.like-button.liked {
  background-color: #e8f5e9;
  color: #388e3c;
}

.like-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.like-button.liked:disabled {
  opacity: 0.8;
}

.collect-stats {
  text-align: center;
  margin-top: 15px;
  padding: 8px 16px;
  background-color: #fff3e0;
  border-radius: 20px;
  font-size: 0.9rem;
  color: #e65100;
  border: 1px solid #ffcc02;
  display: inline-block;
}

.collect-count {
  font-weight: 500;
  color: #e65100;
}

.like-stats {
  text-align: center;
  margin-top: 15px;
  padding: 8px 16px;
  background-color: #e8f5e9;
  border-radius: 20px;
  font-size: 0.9rem;
  color: #388e3c;
  border: 1px solid #4caf50;
  display: inline-block;
  margin-left: 10px;
  min-width: 120px;
}

.like-count {
  font-weight: 500;
  color: #388e3c;
}

.teacher-detail-content {
  margin-bottom: 50px;
}

.detail-section {
  background-color: white;
  border-radius: 12px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  padding: 30px;
  margin-bottom: 30px;
}

.detail-section h2 {
  margin-top: 0;
  margin-bottom: 20px;
  font-size: 1.5rem;
  color: #333;
  border-bottom: 2px solid #f0f0f0;
  padding-bottom: 10px;
}

.introduction-text {
  line-height: 1.8;
  color: #333;
  font-size: 1.05rem;
}

.teaching-features {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.feature-item h3 {
  margin-top: 0;
  margin-bottom: 10px;
  font-size: 1.1rem;
  color: #333;
}

.feature-item p {
  line-height: 1.6;
  color: #666;
  margin: 0;
}

.certification-list {
  list-style: none;
  padding: 0;
  margin: 0;
}

.certification-list li {
  padding: 5px 0;
  border-bottom: 1px dashed #eee;
  color: #666;
}

.certification-list li:last-child {
  border-bottom: none;
}

.service-areas {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.service-item h3 {
  margin-top: 0;
  margin-bottom: 15px;
  font-size: 1.1rem;
  color: #333;
}

.subjects-list,
.grades-list {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.subject-tag-large {
  background-color: #e3f2fd;
  color: #1976d2;
  padding: 8px 16px;
  border-radius: 6px;
  font-size: 1rem;
}

.grade-tag {
  background-color: #e8f5e9;
  color: #388e3c;
  padding: 8px 16px;
  border-radius: 6px;
  font-size: 1rem;
}

.price-info {
  background-color: #f1f8e9;
  padding: 20px;
  border-radius: 8px;
}

.price-range {
  display: flex;
  align-items: center;
  gap: 15px;
  margin-bottom: 10px;
}

.price-label {
  font-weight: bold;
  color: #333;
  font-size: 1.1rem;
}

.price-value {
  font-size: 1.2rem;
  font-weight: bold;
  color: #388e3c;
}

.price-note p {
  margin: 0;
  font-size: 0.9rem;
  color: #666;
  font-style: italic;
}

.reviews-section {
  margin-top: 20px;
}

.overall-rating {
  display: flex;
  align-items: center;
  gap: 30px;
  margin-bottom: 30px;
  padding: 20px;
  background-color: #f9fbe7;
  border-radius: 8px;
}

.rating-score {
  display: flex;
  align-items: baseline;
  gap: 5px;
}

.score-number {
  font-size: 2.5rem;
  font-weight: bold;
  color: #ff9800;
}

.score-max {
  font-size: 1.2rem;
  color: #666;
}

.rating-stars {
  flex: 1;
}

.stars-container {
  position: relative;
  font-size: 1.5rem;
  color: #ddd;
  margin-bottom: 10px;
}

.stars-background {
  color: #ddd;
}

.stars-foreground {
  position: absolute;
  top: 0;
  left: 0;
  color: #ff9800;
  overflow: hidden;
  white-space: nowrap;
}

.rating-count {
  font-size: 0.9rem;
  color: #666;
}

/* 评分分布样式 */
.rating-distribution {
  margin-top: 20px;
  padding: 20px;
  background-color: white;
  border-radius: 8px;
  border: 1px solid #e9ecef;
}

.rating-distribution h4 {
  margin: 0 0 15px 0;
  font-size: 1.1rem;
  color: #333;
  text-align: center;
}

.rating-bars {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.rating-bar-item {
  display: flex;
  align-items: center;
  gap: 15px;
}

.rating-label {
  min-width: 40px;
  font-size: 0.9rem;
  color: #666;
  text-align: center;
}

.rating-bar {
  flex: 1;
  height: 20px;
  background-color: #f0f0f0;
  border-radius: 10px;
  overflow: hidden;
  position: relative;
}

.rating-bar-fill {
  height: 100%;
  background: linear-gradient(90deg, #ff9800, #ffc107);
  border-radius: 10px;
  transition: width 0.8s ease-in-out;
}

.rating-count {
  min-width: 30px;
  font-size: 0.9rem;
  color: #666;
  text-align: right;
}

.review-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.review-item {
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.review-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.reviewer-info {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.reviewer-name {
  font-weight: bold;
  color: #333;
}

.review-date {
  font-size: 0.8rem;
  color: #666;
}

.review-rating {
  display: flex;
  gap: 5px;
  font-size: 1.2rem;
}

.review-content {
  line-height: 1.6;
  color: #333;
  margin-bottom: 15px;
}

.review-tags {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.review-tag {
  background-color: #e3f2fd;
  color: #1976d2;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 0.8rem;
}

.reviews-pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 20px;
  margin-top: 30px;
}

.page-button {
  padding: 8px 16px;
  background-color: #4285f4;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.3s;
}

.page-button:hover:not(:disabled) {
  background-color: #3367d6;
}

.page-button:disabled {
  background-color: #ccc;
  cursor: not-allowed;
}

.page-info {
  font-size: 1rem;
  color: #666;
}

.similar-teachers {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.similar-teacher-card {
  display: flex;
  gap: 15px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
  transition: transform 0.3s, box-shadow 0.3s;
}

.similar-teacher-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 5px 15px rgba(0, 0, 0, 0.1);
}

.similar-teacher-avatar {
  width: 80px;
  height: 80px;
  border-radius: 50%;
  background-color: #f0f0f0;
  background-size: cover;
  background-position: center;
  flex-shrink: 0;
}

.similar-teacher-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.similar-teacher-info h3 {
  margin: 0;
  font-size: 1.1rem;
  color: #333;
}

.similar-teacher-subjects {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
}

.subject-tag-small {
  background-color: #e3f2fd;
  color: #1976d2;
  padding: 3px 8px;
  border-radius: 4px;
  font-size: 0.8rem;
}

.more-subjects {
  font-size: 0.8rem;
  color: #666;
}

.similar-teacher-rating-price {
  display: flex;
  gap: 15px;
  font-size: 0.9rem;
}

.similar-teacher-rating-price .rating {
  color: #ff9800;
}

.similar-teacher-rating-price .price {
  color: #388e3c;
}

.view-similar-detail {
  margin-top: auto;
  padding: 6px 12px;
  background-color: #f5f5f5;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 0.9rem;
  cursor: pointer;
  transition: background-color 0.3s;
}

.view-similar-detail:hover {
  background-color: #e0e0e0;
}

.loading-state,
.empty-state,
.error-state {
  text-align: center;
  padding: 100px 20px;
  color: #666;
}

.loading-spinner {
  width: 60px;
  height: 60px;
  border: 6px solid #f3f3f3;
  border-top: 6px solid #4285f4;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin: 0 auto 20px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

@keyframes heartbeat {
  0%, 40%, 100% { transform: scale(1); }
  20% { transform: scale(1.1); }
}

.back-to-list {
  margin-top: 20px;
  padding: 10px 20px;
  background-color: #4285f4;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 1rem;
}

.back-to-list:hover {
  background-color: #3367d6;
}

.error-state {
  color: #e53935;
}

.error-state .back-to-list {
  background-color: #e53935;
}

.error-state .back-to-list:hover {
  background-color: #c62828;
}

/* 移动端响应式样式 */
@media (max-width: 768px) {
  .teacher-basic-info {
    flex-direction: column;
    text-align: center;
    gap: 20px;
  }
  
  .teacher-stats {
    justify-content: center;
    gap: 20px;
  }
  
  .teaching-stats {
    grid-template-columns: 1fr;
  }
  
  .skills-section {
    grid-template-columns: 1fr;
  }
  
  .similar-teachers {
    grid-template-columns: 1fr;
  }
  
  .contact-form {
    width: 95%;
    margin: 20px;
  }
  
  .review-form-section {
    margin: 15px;
    padding: 15px;
  }
  
  .review-form .form-content {
    padding: 15px;
  }
  
  .review-form .form-actions {
    flex-direction: column;
  }
  
  .submit-review,
  .cancel-review {
    width: 100%;
  }
  
  .rating-distribution {
    margin: 15px;
    padding: 15px;
  }
  
  .rating-bar-item {
    gap: 10px;
  }
  
  .rating-label {
    min-width: 35px;
    font-size: 0.8rem;
  }
  
  .rating-count {
    min-width: 25px;
    font-size: 0.8rem;
  }
}

@keyframes blink {
  0%, 40%, 100% { opacity: 0; }
  20% { opacity: 1; }
}

.contact-form-section {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
}

.contact-form-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
}

.contact-form {
  position: relative;
  background-color: white;
  border-radius: 12px;
  width: 90%;
  max-width: 600px;
  max-height: 90vh;
  overflow-y: auto;
  z-index: 1001;
}

.form-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
  border-bottom: 1px solid #eee;
}

.form-header h3 {
  margin: 0;
  font-size: 1.3rem;
  color: #333;
}

.close-form {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  color: #666;
  padding: 0;
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.form-content {
  padding: 20px;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #333;
}

.form-group select,
.form-group textarea {
  width: 100%;
  padding: 10px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 1rem;
  outline: none;
  transition: border-color 0.3s;
}

.form-group select:focus,
.form-group textarea:focus {
  border-color: #4285f4;
}

.form-actions {
  display: flex;
  gap: 15px;
  justify-content: flex-end;
  margin-top: 30px;
}

.submit-contact,
.cancel-contact {
  padding: 10px 20px;
  border-radius: 4px;
  font-size: 1rem;
  cursor: pointer;
  transition: background-color 0.3s;
  border: none;
}

.submit-contact {
  background-color: #4285f4;
  color: white;
}

.submit-contact:hover:not(:disabled) {
  background-color: #3367d6;
}

.submit-contact:disabled {
  background-color: #ccc;
  cursor: not-allowed;
}

.cancel-contact {
  background-color: #f5f5f5;
  color: #666;
  border: 1px solid #ddd;
}

.cancel-contact:hover {
  background-color: #e0e0e0;
}
</style>