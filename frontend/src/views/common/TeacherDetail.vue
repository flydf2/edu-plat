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
            <span class="stat-number">{{ teacher.price_range?.min || 0 }}</span>
            <span class="stat-label">起价</span>
            <span class="stat-unit">元/小时</span>
          </div>
          <div class="stat-item">
            <span class="stat-number">{{ teacher.price_range?.max || 0 }}</span>
            <span class="stat-label">最高价</span>
            <span class="stat-unit">元/小时</span>
          </div>
        </div>
        <div class="teacher-actions">
          <button class="contact-button" @click="contactTeacher">
            📞 联系老师
          </button>
          <button class="favorite-button" @click="toggleFavorite" :class="{ favorited }">
            {{ favorited ? '❤️ 已收藏' : '🤍 收藏' }}
          </button>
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

<script>
export default {
  name: 'TeacherDetail',
  data() {
    return {
      teacher: null,
      reviews: [],
      similarTeachers: [],
      loading: true,
      favorited: false,
      reviewPage: 1,
      reviewPageSize: 5,
      totalReviews: 0,
      showContactForm: false,
      contactSubject: '',
      contactMessage: '',
      contactType: 'message',
      submittingContact: false
    };
  },
  computed: {
    totalReviewPages() {
      return Math.ceil(this.totalReviews / this.reviewPageSize);
    }
  },
  created() {
    const teacherId = this.$route.params.id;
    this.fetchTeacherDetail(teacherId);
  },
  methods: {
    async fetchTeacherDetail(teacherId) {
      this.loading = true;
      try {
        // 实际项目中替换为真实的API调用
        // const response = await this.$axios.get(`/api/v1/teachers/${teacherId}`);
        // this.teacher = response.data.data;
        
        // 使用模拟数据
        this.teacher = this.getMockTeacherDetail(teacherId);
        this.fetchReviews(teacherId);
        this.fetchSimilarTeachers(teacherId);
        this.checkIfFavorited(teacherId);
      } catch (error) {
        console.error('获取教师详情失败:', error);
        this.$message.error('获取教师详情失败，请稍后重试');
      } finally {
        this.loading = false;
      }
    },
    async fetchReviews(teacherId) {
      try {
        // 实际项目中替换为真实的API调用
        // const response = await this.$axios.get(`/api/v1/teachers/${teacherId}/reviews`, {
        //   params: { page: this.reviewPage, pageSize: this.reviewPageSize }
        // });
        // this.reviews = response.data.data.list;
        // this.totalReviews = response.data.data.total;
        
        // 使用模拟数据
        this.reviews = this.getMockReviews();
        this.totalReviews = this.reviews.length;
      } catch (error) {
        console.error('获取评价列表失败:', error);
      }
    },
    async fetchSimilarTeachers(teacherId) {
      try {
        // 实际项目中替换为真实的API调用
        // const response = await this.$axios.get(`/api/v1/teachers/recommend`, {
        //   params: { based_on: 'subject', page: 1, pageSize: 3 }
        // });
        // this.similarTeachers = response.data.data.list;
        
        // 使用模拟数据
        this.similarTeachers = this.getMockSimilarTeachers(teacherId);
      } catch (error) {
        console.error('获取相似老师失败:', error);
      }
    },
    checkIfFavorited(teacherId) {
      // 实际项目中检查用户是否收藏了该教师
      // 这里使用随机值模拟
      this.favorited = Math.random() > 0.5;
    },
    toggleFavorite() {
      // 检查用户是否登录
      const isLoggedIn = this.$store.getters.isLoggedIn;
      if (!isLoggedIn) {
        this.$router.push('/login');
        this.$message.warning('请先登录后收藏老师');
        return;
      }

      // 实际项目中调用收藏/取消收藏API
      this.favorited = !this.favorited;
      this.$message.success(this.favorited ? '收藏成功' : '已取消收藏');
    },
    contactTeacher() {
      // 检查用户是否登录
      const isLoggedIn = this.$store.getters.isLoggedIn;
      if (!isLoggedIn) {
        this.$router.push('/login');
        this.$message.warning('请先登录后联系老师');
        return;
      }

      // 显示联系表单
      this.showContactForm = true;
    },
    submitContact() {
      if (!this.contactMessage.trim()) {
        this.$message.warning('请输入咨询内容');
        return;
      }

      this.submittingContact = true;
      
      // 模拟提交请求
      setTimeout(() => {
        try {
          // 实际项目中调用联系老师API
          // await this.$axios.post(`/api/v1/teachers/${this.teacher.id}/contact`, {
          //   message: this.contactMessage,
          //   contact_type: this.contactType,
          //   subject: this.contactSubject
          // });
          
          this.$message.success('咨询已发送，老师会尽快回复您');
          this.closeContactForm();
        } catch (error) {
          console.error('发送咨询失败:', error);
          this.$message.error('发送咨询失败，请稍后重试');
        } finally {
          this.submittingContact = false;
        }
      }, 1000);
    },
    closeContactForm() {
      this.showContactForm = false;
      this.contactSubject = '';
      this.contactMessage = '';
      this.contactType = 'message';
    },
    prevReviewPage() {
      if (this.reviewPage > 1) {
        this.reviewPage--;
        this.fetchReviews(this.teacher.id);
      }
    },
    nextReviewPage() {
      if (this.reviewPage < this.totalReviewPages) {
        this.reviewPage++;
        this.fetchReviews(this.teacher.id);
      }
    },
    viewSimilarTeacher(teacherId) {
      // 重新加载当前页面，显示相似老师的详情
      this.$router.push({ name: 'TeacherDetail', params: { id: teacherId } });
      this.fetchTeacherDetail(teacherId);
    },
    goBack() {
      // 如果有上一页历史记录，则返回上一页，否则返回教师列表页
      if (window.history.length > 1) {
        this.$router.back();
      } else {
        this.$router.push('/teachers');
      }
    },
    formatDate(dateString) {
      if (!dateString) return '';
      const date = new Date(dateString);
      return date.toLocaleDateString('zh-CN');
    },
    // 模拟数据，实际项目中应删除
    getMockTeacherDetail(teacherId) {
      // 模拟教师详情数据
      const mockTeachers = [
        {
          id: 1,
          user_id: 101,
          display_name: '张老师',
          avatar: '',
          subjects: ['数学', '物理'],
          grades: ['高中'],
          experience_years: 8,
          education_background: '北京大学数学硕士',
          certifications: ['高中数学教师资格证', '高中物理教师资格证', '心理咨询师二级'],
          teaching_style: '注重基础，循序渐进，善于通过生活实例讲解抽象概念',
          introduction: '8年高中数学教学经验，曾任重点高中数学备课组长，善于讲解难点，帮助学生建立完整的知识体系。尤其擅长函数、导数、立体几何等高考重点内容的教学。已帮助200余名学生提升数学成绩，其中30余名考入985、211高校。教学风格耐心细致，注重与学生的沟通，能够根据学生的特点制定个性化教学方案。',
          price_range: { min: 200, max: 280, unit: 'per_hour' },
          service_areas: [],
          available_times: {
            weekday: ['周一晚上', '周二晚上', '周四晚上'],
            weekend: ['周六上午', '周六下午', '周日全天']
          },
          rating: { average: 4.9, count: 126 },
          status: 'active',
          is_verified: true,
          created_at: '2023-01-15T08:00:00Z',
          updated_at: '2023-12-10T14:30:00Z'
        },
        {
          id: 2,
          user_id: 102,
          display_name: '李老师',
          avatar: '',
          subjects: ['英语'],
          grades: ['初中', '高中'],
          experience_years: 6,
          education_background: '北京外国语大学英语专业',
          certifications: ['英语专业八级', '高中英语教师资格证', '商务英语高级'],
          teaching_style: '互动教学，注重听说读写全面提升，强调实际应用能力',
          introduction: '专注于英语教学6年，曾担任某知名教育机构英语学科带头人。擅长帮助学生提高听说读写能力，尤其是口语表达和阅读理解。对于高中英语语法、词汇和写作有深入研究，能够帮助学生系统掌握英语学习方法。教学风格活泼有趣，注重互动，善于激发学生的学习兴趣。已帮助众多学生在高考、托福、雅思等考试中取得优异成绩。',
          price_range: { min: 180, max: 250, unit: 'per_hour' },
          service_areas: [],
          available_times: {
            weekday: ['周三晚上', '周五晚上'],
            weekend: ['周六全天', '周日上午']
          },
          rating: { average: 4.8, count: 98 },
          status: 'active',
          is_verified: true,
          created_at: '2023-03-20T10:15:00Z',
          updated_at: '2023-11-25T16:45:00Z'
        },
        {
          id: 3,
          user_id: 103,
          display_name: '王老师',
          avatar: '',
          subjects: ['语文', '历史'],
          grades: ['初中', '高中'],
          experience_years: 5,
          education_background: '北京师范大学中文专业',
          certifications: ['高中语文教师资格证', '高中历史教师资格证'],
          teaching_style: '文学素养培养，注重阅读理解，强调写作技巧训练',
          introduction: '5年语文教学经验，曾任某重点中学语文教师。擅长培养学生的文学素养和阅读理解能力，对于高考语文命题规律有深入研究。尤其在作文教学方面有独特的方法，能够帮助学生快速提升写作水平。同时，对于高中历史学科也有丰富的教学经验，能够将历史知识与语文学习相结合，提高学生的综合素养。教学风格严谨而不失生动，注重知识的系统性和实用性。',
          price_range: { min: 160, max: 220, unit: 'per_hour' },
          service_areas: [],
          available_times: {
            weekday: ['周二晚上', '周三晚上', '周五晚上'],
            weekend: ['周日下午']
          },
          rating: { average: 4.7, count: 75 },
          status: 'active',
          is_verified: true,
          created_at: '2023-05-10T09:30:00Z',
          updated_at: '2023-12-05T11:20:00Z'
        }
      ];

      // 根据ID查找教师
      const teacher = mockTeachers.find(t => t.id === parseInt(teacherId));
      return teacher || null;
    },
    getMockReviews() {
      // 模拟评价数据
      return [
        {
          id: 1,
          teacher_id: 1,
          reviewer_id: 201,
          reviewer_name: '学生家长王先生',
          rating: 5,
          comment: '张老师教学非常认真负责，对孩子的数学学习帮助很大。孩子原本数学成绩在班级中等，经过三个月的辅导，现在已经进入班级前十。老师不仅教授知识，还注重学习方法的指导，孩子现在对数学学习的兴趣也提高了很多。非常感谢张老师！',
          tags: ['认真负责', '方法有效', '提升明显'],
          created_at: '2023-11-20T14:30:00Z'
        },
        {
          id: 2,
          teacher_id: 1,
          reviewer_id: 202,
          reviewer_name: '李同学',
          rating: 5,
          comment: '张老师的课非常生动有趣，原本觉得很难的立体几何，经过老师的讲解变得简单易懂。老师总是能用生活中的例子来解释抽象的数学概念，让我对数学产生了浓厚的兴趣。在老师的帮助下，我的数学成绩从80分提高到了120分，非常感谢！',
          tags: ['生动有趣', '深入浅出', '成绩提升'],
          created_at: '2023-11-15T10:20:00Z'
        },
        {
          id: 3,
          teacher_id: 1,
          reviewer_id: 203,
          reviewer_name: '匿名用户',
          rating: 4,
          comment: '张老师教学经验丰富，对高考考点把握精准。老师会根据学生的实际情况制定个性化的学习计划，讲解清晰，耐心细致。唯一的小建议是希望能增加一些实战模拟题的训练。总体来说非常满意。',
          tags: ['经验丰富', '针对性强', '耐心细致'],
          created_at: '2023-11-10T16:45:00Z'
        },
        {
          id: 4,
          teacher_id: 1,
          reviewer_id: 204,
          reviewer_name: '赵同学',
          rating: 5,
          comment: '张老师是我遇到过的最好的数学老师！之前我对数学完全没有信心，甚至有些抵触。但老师没有放弃我，而是从基础开始，一步步帮我建立信心。现在我不仅数学成绩提高了，对数学的兴趣也大大增加。非常感谢张老师的耐心教导！',
          tags: ['耐心教导', '建立信心', '兴趣培养'],
          created_at: '2023-11-05T09:15:00Z'
        },
        {
          id: 5,
          teacher_id: 1,
          reviewer_id: 205,
          reviewer_name: '陈同学',
          rating: 5,
          comment: '张老师的导数和函数讲解非常精彩，原本以为很难的知识点，经过老师的讲解变得清晰明了。老师还会教我们一些解题技巧和方法，让我们在考试中能够快速准确地答题。在老师的帮助下，我的数学高考成绩取得了138分的好成绩，非常感谢！',
          tags: ['讲解清晰', '解题技巧', '高分突破'],
          created_at: '2023-10-30T15:30:00Z'
        }
      ];
    },
    getMockSimilarTeachers(teacherId) {
      // 模拟相似教师数据
      const allTeachers = [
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
      ];

      // 排除当前教师
      return allTeachers.filter(t => t.id !== parseInt(teacherId)).slice(0, 3);
    }
  }
};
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
}

.stat-item {
  display: flex;
  align-items: baseline;
  gap: 5px;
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

.teacher-actions {
  display: flex;
  gap: 15px;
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

.loading-state,
.empty-state {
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

.back-to-list {
  margin-top: 20px;
  padding: 10px 20px;
  background-color: #4285f4;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
}

.back-to-list:hover {
  background-color: #3367d6;
}

@media (max-width: 768px) {
  .teacher-basic-info {
    flex-direction: column;
    align-items: center;
    text-align: center;
  }
  
  .name-rating {
    flex-direction: column;
    gap: 10px;
  }
  
  .teacher-stats {
    justify-content: center;
    gap: 20px;
  }
  
  .teacher-actions {
    justify-content: center;
    flex-wrap: wrap;
  }
  
  .contact-button,
  .favorite-button {
    max-width: none;
  }
  
  .overall-rating {
    flex-direction: column;
    gap: 20px;
    text-align: center;
  }
  
  .teaching-features,
  .service-areas,
  .similar-teachers {
    grid-template-columns: 1fr;
  }
  
  .similar-teacher-card {
    flex-direction: column;
    align-items: center;
    text-align: center;
  }
}
</style>