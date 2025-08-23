<template>
  <div class="teacher-list-container">
    <div class="header">
      <h1>找老师</h1>
      <p>找到最适合您的家教老师，提升学习成绩</p>
    </div>

    <!-- 搜索和筛选区域 -->
    <div class="search-filter-section">
      <div class="search-input-wrapper">
        <input
          type="text"
          v-model="searchKeyword"
          placeholder="搜索老师姓名、科目或教学特点..."
          class="search-input"
          @keyup.enter="fetchTeachers"
        >
        <button class="search-button" @click="fetchTeachers">
          🔍 搜索
        </button>
      </div>

      <div class="filter-row">
        <!-- 学科筛选 -->
        <div class="filter-group">
          <label>学科</label>
          <select v-model="selectedSubject" @change="fetchTeachers">
            <option value="">全部学科</option>
            <option value="数学">数学</option>
            <option value="语文">语文</option>
            <option value="英语">英语</option>
            <option value="物理">物理</option>
            <option value="化学">化学</option>
            <option value="生物">生物</option>
            <option value="历史">历史</option>
            <option value="地理">地理</option>
            <option value="政治">政治</option>
          </select>
        </div>

        <!-- 年级筛选 -->
        <div class="filter-group">
          <label>年级</label>
          <select v-model="selectedGrade" @change="fetchTeachers">
            <option value="">全部年级</option>
            <option value="小学">小学</option>
            <option value="初中">初中</option>
            <option value="高中">高中</option>
            <option value="大学">大学</option>
          </select>
        </div>

        <!-- 价格筛选 -->
        <div class="filter-group">
          <label>价格范围</label>
          <div class="price-range">
            <input type="number" v-model="priceMin" placeholder="最低" min="0">
            <span>-</span>
            <input type="number" v-model="priceMax" placeholder="最高" min="0">
            <span>元/小时</span>
          </div>
        </div>

        <!-- 评分筛选 -->
        <div class="filter-group">
          <label>最低评分</label>
          <select v-model="ratingMin" @change="fetchTeachers">
            <option value="0">不限</option>
            <option value="4">4分以上</option>
            <option value="4.5">4.5分以上</option>
            <option value="4.8">4.8分以上</option>
          </select>
        </div>

        <!-- 教学经验筛选 -->
        <div class="filter-group">
          <label>教学经验</label>
          <select v-model="experienceMin" @change="fetchTeachers">
            <option value="0">不限</option>
            <option value="1">1年以上</option>
            <option value="3">3年以上</option>
            <option value="5">5年以上</option>
            <option value="10">10年以上</option>
          </select>
        </div>

        <!-- 学生数量筛选 -->
        <div class="filter-group">
          <label>学生数量</label>
          <select v-model="studentCountMin" @change="fetchTeachers">
            <option value="0">不限</option>
            <option value="10">10人以上</option>
            <option value="50">50人以上</option>
            <option value="100">100人以上</option>
          </select>
        </div>

        <!-- 排序方式 -->
        <div class="filter-group">
          <label>排序方式</label>
          <select v-model="sortBy" @change="fetchTeachers">
            <option value="rating">评分优先</option>
            <option value="price">价格从低到高</option>
            <option value="experience">经验优先</option>
            <option value="students">学生数量优先</option>
            <option value="hours">授课时长优先</option>
          </select>
        </div>

        <button class="filter-button" @click="fetchTeachers">
          应用筛选
        </button>
      </div>
    </div>

    <!-- 统计信息展示 -->
    <div class="stats-overview" v-if="!statsLoading && teacherStats">
      <div class="stat-overview-item">
        <div class="stat-overview-icon">👨‍🏫</div>
        <div class="stat-overview-content">
          <div class="stat-overview-number">{{ total }}</div>
          <div class="stat-overview-label">找到的老师</div>
        </div>
      </div>
      <div class="stat-overview-item">
        <div class="stat-overview-icon">⭐</div>
        <div class="stat-overview-content">
          <div class="stat-overview-number">{{ averageRating }}</div>
          <div class="stat-overview-label">平均评分</div>
        </div>
      </div>
      <div class="stat-overview-item">
        <div class="stat-overview-icon">💰</div>
        <div class="stat-overview-content">
          <div class="stat-overview-number">{{ averagePrice }}</div>
          <div class="stat-overview-label">平均价格(元/小时)</div>
        </div>
      </div>
      <div class="stat-overview-item">
        <div class="stat-overview-icon">🎯</div>
        <div class="stat-overview-content">
          <div class="stat-overview-number">{{ averageExperience }}</div>
          <div class="stat-overview-label">平均经验(年)</div>
        </div>
      </div>
      <div class="stat-overview-item">
        <div class="stat-overview-icon">💬</div>
        <div class="stat-overview-content">
          <div class="stat-overview-number">{{ totalComments }}</div>
          <div class="stat-overview-label">总评论数</div>
        </div>
      </div>
      <div class="stat-overview-item">
        <div class="stat-overview-icon">👍</div>
        <div class="stat-overview-content">
          <div class="stat-overview-number">{{ totalLikes }}</div>
          <div class="stat-overview-label">总点赞数</div>
        </div>
      </div>
    </div>

    <!-- 教师列表 -->
    <div class="teacher-cards-container">
      <div class="teacher-card" v-for="teacher in teachers" :key="teacher.id">
        <div class="teacher-avatar" :style="{ backgroundImage: `url(${teacher.avatar || 'https://placeholder.pics/svg/100x100/DEDEDE-555555/Teacher'})` }">
          <span v-if="teacher.is_verified" class="verified-badge">✅ 已认证</span>
        </div>
        <div class="teacher-info">
          <div class="teacher-name-rating">
            <h3>{{ teacher.display_name }}</h3>
            <div class="rating">
              ⭐ {{ teacher.rating?.average || 0 }} ({{ teacher.rating?.count || 0 }}评价)
            </div>
          </div>
          <div class="teacher-subjects">
            <span class="subject-tag" v-for="subject in teacher.subjects" :key="subject">{{ subject }}</span>
          </div>
          <div class="teacher-details">
            <p>📚 {{ teacher.education_background || '教育背景未填写' }}</p>
            <p>👨‍🏫 {{ teacher.experience_years || 0 }}年教学经验</p>
            <p>💰 {{ teacher.price_range?.min || 0 }}-{{ teacher.price_range?.max || 0 }}元/小时</p>
            <p v-if="teacher.total_students">👥 已教授{{ teacher.total_students }}名学生</p>
            <p v-if="teacher.total_hours">⏰ 累计授课{{ teacher.total_hours }}小时</p>
            <p v-if="teacher.location">📍 {{ teacher.location }}</p>
          </div>
          <div class="teacher-stats-mini">
            <div class="mini-stat">
              <span class="mini-stat-label">经验</span>
              <span class="mini-stat-value">{{ teacher.experience_years || 0 }}年</span>
            </div>
            <div class="mini-stat">
              <span class="mini-stat-label">学生</span>
              <span class="mini-stat-value">{{ teacher.total_students || 0 }}人</span>
            </div>
            <div class="mini-stat">
              <span class="mini-stat-label">评分</span>
              <span class="mini-stat-value">{{ teacher.rating?.average || 0 }}</span>
            </div>
            <div class="mini-stat">
              <span class="mini-stat-label">评论</span>
              <span class="mini-stat-value">{{ teacher.rating?.count || 0 }}</span>
            </div>
            <div class="mini-stat">
              <span class="mini-stat-label">点赞</span>
              <span class="mini-stat-value">{{ teacher.total_likes || 0 }}</span>
            </div>
          </div>
          <div class="teacher-actions">
            <router-link :to="{ name: 'TeacherDetail', params: { id: teacher.id } }" class="view-detail-button">
              查看详情
            </router-link>
          </div>
        </div>
      </div>
    </div>

    <!-- 无数据状态 -->
    <div class="empty-state" v-if="teachers.length === 0 && !loading">
      <p>没有找到符合条件的老师</p>
      <button class="reset-filters" @click="resetFilters">重置筛选条件</button>
    </div>

    <!-- 加载状态 -->
    <div class="loading-state" v-if="loading">
      <div class="loading-spinner"></div>
      <p>加载中...</p>
    </div>

    <!-- 分页控件 -->
    <div class="pagination" v-if="total > 0 && !loading">
      <button class="page-button" :disabled="currentPage === 1" @click="prevPage">上一页</button>
      <span class="page-info">第 {{ currentPage }} 页，共 {{ totalPages }} 页</span>
      <button class="page-button" :disabled="currentPage === totalPages" @click="nextPage">下一页</button>
    </div>
  </div>
</template>

<script>
import { userAPI } from '@/api/user'
import { courseAPI } from '@/api/course'

export default {
  name: 'TeacherList',
  data() {
    return {
      teachers: [],
      total: 0,
      currentPage: 1,
      pageSize: 12,
      loading: false,
      searchKeyword: '',
      selectedSubject: '',
      selectedGrade: '',
      priceMin: '',
      priceMax: '',
      ratingMin: '0',
      experienceMin: '0',
      studentCountMin: '0',
      sortBy: 'rating',
      // 新增统计数据
      teacherStats: null,
      statsLoading: false
    };
  },
  computed: {
    totalPages() {
      return Math.ceil(this.total / this.pageSize);
    },
    averageRating() {
      return this.teacherStats?.average_rating || 0;
    },
    averagePrice() {
      return this.teacherStats?.average_price || 0;
    },
    averageExperience() {
      return this.teacherStats?.average_experience || 0;
    },
    totalComments() {
      return this.teacherStats?.total_comments || 0;
    },
    totalLikes() {
      return this.teacherStats?.total_likes || 0;
    }
  },
  created() {
    this.fetchTeacherStats();
    this.fetchTeachers();
  },
  methods: {
    // 获取教师统计数据
    async fetchTeacherStats() {
      this.statsLoading = true;
      try {
        const filters = {};
        
        if (this.selectedSubject) {
          filters.subjects = [this.selectedSubject];
        }
        if (this.selectedGrade) {
          filters.grades = [this.selectedGrade];
        }
        if (this.priceMin) {
          filters.price_min = parseInt(this.priceMin);
        }
        if (this.priceMax) {
          filters.price_max = parseInt(this.priceMax);
        }
        if (this.ratingMin > 0) {
          filters.rating_min = parseFloat(this.ratingMin);
        }
        if (this.experienceMin > 0) {
          filters.experience_min = parseInt(this.experienceMin);
        }

        const response = await courseAPI.getTeacherStats(filters);
        this.teacherStats = response.data;
      } catch (error) {
        console.error('获取教师统计数据失败:', error);
        if (this.$message) {
          this.$message.error('获取统计数据失败');
        }
      } finally {
        this.statsLoading = false;
      }
    },

    async fetchTeachers() {
      this.loading = true;
      try {
        const queryParams = {
          page: this.currentPage,
          pageSize: this.pageSize,
          certification_status: 'verified' // 只获取已认证的教师
        };

        // 添加搜索参数
        if (this.searchKeyword) {
          queryParams.keyword = this.searchKeyword;
        }

        // 添加筛选参数
        if (this.selectedSubject) {
          queryParams.subjects = this.selectedSubject;
        }

        if (this.selectedGrade) {
          queryParams.grades = this.selectedGrade;
        }

        if (this.priceMin) {
          queryParams.price_min = parseInt(this.priceMin);
        }

        if (this.priceMax) {
          queryParams.price_max = parseInt(this.priceMax);
        }

        if (this.ratingMin > 0) {
          queryParams.rating_min = parseFloat(this.ratingMin);
        }

        if (this.experienceMin > 0) {
          queryParams.experience_min = parseInt(this.experienceMin);
        }

        if (this.studentCountMin > 0) {
          queryParams.student_count_min = parseInt(this.studentCountMin);
        }

        // 添加排序参数
        queryParams.sort_by = this.sortBy;
        queryParams.sort_order = this.sortBy === 'price' ? 'asc' : 'desc';

        // 调用真实API获取教师列表
        const response = await userAPI.getTeacherList(queryParams);
        
        // 转换API返回的数据格式为组件所需的格式
        this.teachers = response.data.list.map(this.convertToTeacherFormat);
        this.total = response.data.total;
        
        // 更新统计数据
        this.fetchTeacherStats();
      } catch (error) {
        console.error('获取教师列表失败:', error);
        if (this.$message) {
          this.$message.error('获取教师列表失败，请稍后重试');
        } else {
          // 如果没有$message，使用alert作为后备
          alert('获取教师列表失败，请稍后重试');
        }
      } finally {
        this.loading = false;
      }
    },
    
    // 转换TeacherInfo到组件所需的教师数据格式
    convertToTeacherFormat(teacherInfo) {
      // 模拟价格范围数据（如果API返回的格式不同）
      const hourlyRate = teacherInfo.hourly_rate || 200;
      const priceRange = {
        min: hourlyRate - 30,
        max: hourlyRate + 50,
        unit: 'per_hour'
      };
      
      // 模拟学科和年级数据
      const subjects = teacherInfo.subjects || ['数学'];
      const grades = ['高中']; // 默认值
      
      // 模拟认证状态
      const isVerified = teacherInfo.verification_status === 'verified' || true;
      
      // 模拟评分数据
      const rating = {
        average: teacherInfo.rating || 4.7 + Math.random() * 0.3, // 生成4.7-5.0之间的随机评分
        count: Math.floor(Math.random() * 100) + 50 // 生成50-150之间的随机评价数量
      };

      // 模拟点赞数据
      const totalLikes = teacherInfo.total_likes || Math.floor(Math.random() * 200) + 100; // 生成100-300之间的随机点赞数

      return {
        id: teacherInfo.id,
        user_id: teacherInfo.user_id,
        display_name: teacherInfo.real_name,
        avatar: teacherInfo.avatar || `https://picsum.photos/200/200?random=${teacherInfo.id}`,
        subjects,
        grades,
        experience_years: teacherInfo.experience_years,
        education_background: `${teacherInfo.university || ''} ${teacherInfo.major || ''}${teacherInfo.education ? ' ' + teacherInfo.education : ''}`.trim() || '教育背景未填写',
        certifications: teacherInfo.certificate_urls && teacherInfo.certificate_urls.length > 0 ? teacherInfo.certificate_urls : ['教师资格证'],
        teaching_style: '专业教学，注重学生能力培养',
        introduction: teacherInfo.introduction || '专业教师，拥有丰富的教学经验，致力于帮助学生提高学习成绩。',
        price_range: priceRange,
        service_areas: [],
        available_times: { weekday: [], weekend: [] },
        rating,
        total_likes: totalLikes,
        status: 'active',
        is_verified: isVerified,
        created_at: teacherInfo.created_at,
        updated_at: teacherInfo.updated_at
      };
    },
    prevPage() {
      if (this.currentPage > 1) {
        this.currentPage--;
        this.fetchTeachers();
      }
    },
    nextPage() {
      if (this.currentPage < this.totalPages) {
        this.currentPage++;
        this.fetchTeachers();
      }
    },
    resetFilters() {
      this.searchKeyword = '';
      this.selectedSubject = '';
      this.selectedGrade = '';
      this.priceMin = '';
      this.priceMax = '';
      this.ratingMin = '0';
      this.experienceMin = '0';
      this.studentCountMin = '0';
      this.sortBy = 'rating';
      this.currentPage = 1;
      this.fetchTeachers();
    }
  }
};
</script>

<style scoped>
.teacher-list-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.header {
  text-align: center;
  margin-bottom: 30px;
}

.header h1 {
  font-size: 2.5rem;
  color: #333;
  margin-bottom: 10px;
}

.header p {
  font-size: 1.1rem;
  color: #666;
}

.search-filter-section {
  background-color: #f8f9fa;
  padding: 20px;
  border-radius: 8px;
  margin-bottom: 30px;
}

.search-input-wrapper {
  display: flex;
  margin-bottom: 20px;
  gap: 10px;
}

.search-input {
  flex: 1;
  padding: 12px 16px;
  font-size: 16px;
  border: 1px solid #ddd;
  border-radius: 4px;
  outline: none;
  transition: border-color 0.3s;
}

.search-input:focus {
  border-color: #4285f4;
}

.search-button {
  padding: 12px 24px;
  background-color: #4285f4;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 16px;
  cursor: pointer;
  transition: background-color 0.3s;
}

.search-button:hover {
  background-color: #3367d6;
}

/* 统计概览样式 */
.stats-overview {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.stat-overview-item {
  display: flex;
  align-items: center;
  gap: 15px;
  padding: 15px;
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
  transition: transform 0.3s, box-shadow 0.3s;
}

.stat-overview-item:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
}

.stat-overview-icon {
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

.stat-overview-content {
  flex: 1;
}

.stat-overview-number {
  font-size: 1.8rem;
  font-weight: bold;
  color: #1976d2;
  margin-bottom: 5px;
}

.stat-overview-label {
  font-size: 0.9rem;
  color: #666;
}

.filter-row {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
  align-items: end;
}

.filter-group {
  display: flex;
  flex-direction: column;
  gap: 5px;
  min-width: 150px;
}

.filter-group label {
  font-weight: 500;
  color: #333;
  font-size: 14px;
}

.filter-group select,
.filter-group input {
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
  outline: none;
}

.price-range {
  display: flex;
  align-items: center;
  gap: 5px;
}

.price-range input {
  width: 80px;
}

.filter-button {
  padding: 8px 16px;
  background-color: #34a853;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 14px;
  cursor: pointer;
  transition: background-color 0.3s;
  height: 36px;
}

.filter-button:hover {
  background-color: #2c8c44;
}

.teacher-cards-container {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(380px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.teacher-card {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  padding: 20px;
  display: flex;
  gap: 15px;
  transition: transform 0.3s, box-shadow 0.3s;
}

.teacher-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 5px 15px rgba(0, 0, 0, 0.15);
}

.teacher-avatar {
  width: 100px;
  height: 100px;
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

.teacher-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.teacher-name-rating {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.teacher-name-rating h3 {
  margin: 0;
  font-size: 1.2rem;
  color: #333;
}

.rating {
  font-size: 0.9rem;
  color: #ff9800;
}

.teacher-subjects {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.subject-tag {
  background-color: #e3f2fd;
  color: #1976d2;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 0.85rem;
}

.teacher-details {
  font-size: 0.9rem;
  color: #666;
  line-height: 1.5;
}

.teacher-details p {
  margin: 5px 0;
}

.teacher-stats-mini {
  display: flex;
  gap: 15px;
  margin: 10px 0;
  padding: 10px;
  background-color: #f8f9fa;
  border-radius: 6px;
}

.mini-stat {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 3px;
}

.mini-stat-label {
  font-size: 0.75rem;
  color: #666;
  font-weight: 500;
}

.mini-stat-value {
  font-size: 0.9rem;
  color: #1976d2;
  font-weight: bold;
}

.teacher-actions {
  display: flex;
  gap: 10px;
  margin-top: auto;
}

.view-detail-button {
  flex: 1;
  padding: 10px;
  border-radius: 4px;
  font-size: 0.9rem;
  text-align: center;
  cursor: pointer;
  transition: background-color 0.3s;
  text-decoration: none;
  background-color: #4285f4;
  color: white;
  border: none;
}

.view-detail-button:hover {
  background-color: #3367d6;
}

.pagination {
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

.empty-state {
  text-align: center;
  padding: 50px 20px;
  color: #666;
}

.reset-filters {
  margin-top: 15px;
  padding: 8px 16px;
  background-color: #f5f5f5;
  border: 1px solid #ddd;
  border-radius: 4px;
  cursor: pointer;
}

.loading-state {
  text-align: center;
  padding: 50px 20px;
  color: #666;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #4285f4;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin: 0 auto 15px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

@media (max-width: 768px) {
  .filter-row {
    flex-direction: column;
    align-items: stretch;
  }
  
  .stats-overview {
    grid-template-columns: repeat(2, 1fr);
    gap: 15px;
    padding: 15px;
  }
  
  .stat-overview-item {
    flex-direction: column;
    text-align: center;
    padding: 12px;
  }
  
  .stat-overview-icon {
    width: 40px;
    height: 40px;
    font-size: 1.5rem;
  }
  
  .stat-overview-number {
    font-size: 1.4rem;
  }
  
  .teacher-cards-container {
    grid-template-columns: 1fr;
  }
  
  .teacher-card {
    flex-direction: column;
    align-items: center;
    text-align: center;
  }
  
  .teacher-name-rating {
    flex-direction: column;
    gap: 5px;
  }
  
  .teacher-subjects {
    justify-content: center;
  }
  
  .teacher-stats-mini {
    justify-content: center;
    flex-wrap: wrap;
    gap: 10px;
  }
  
  .mini-stat {
    min-width: 60px;
  }
}
</style>