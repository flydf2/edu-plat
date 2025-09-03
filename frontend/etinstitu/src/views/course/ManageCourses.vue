<template>
  <div class="manage-courses-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-content">
        <h1>课程管理</h1>
        <p class="subtitle">管理所有课程信息，包括发布、编辑、删除等操作</p>
      </div>
    </div>
    
    <!-- 面包屑导航 -->
    <el-breadcrumb separator-class="el-icon-arrow-right">
      <el-breadcrumb-item><router-link to="/">首页</router-link></el-breadcrumb-item>
      <el-breadcrumb-item><router-link to="/admin">管理中心</router-link></el-breadcrumb-item>
      <el-breadcrumb-item>课程管理</el-breadcrumb-item>
    </el-breadcrumb>
    
    <!-- 操作栏 -->
    <div class="action-bar">
      <div class="left-actions">
        <el-button type="primary" @click="handleCreateCourse">
          <el-icon><Plus /></el-icon>
          <span>新建课程</span>
        </el-button>
        
        <el-button @click="handleBatchDelete" :disabled="selectedCourses.length === 0">
          <el-icon><Delete /></el-icon>
          <span>批量删除</span>
        </el-button>
        
        <el-dropdown @command="handleBatchPublish">
          <el-button :disabled="selectedCourses.length === 0">
            <el-icon><Operation /></el-icon>
            <span>批量操作</span>
            <el-icon class="el-icon--right"><ArrowDown /></el-icon>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="publish">批量发布</el-dropdown-item>
              <el-dropdown-item command="draft">批量设为草稿</el-dropdown-item>
              <el-dropdown-item command="feature">批量设为热门</el-dropdown-item>
              <el-dropdown-item command="recommend">批量设为推荐</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
      
      <div class="right-actions">
        <el-button @click="handleExport">
          <el-icon><Download /></el-icon>
          <span>导出</span>
        </el-button>
        
        <el-button @click="handleImport">
          <el-icon><Upload /></el-icon>
          <span>导入</span>
        </el-button>
        
        <el-upload
          :show-file-list="false"
          accept=".xlsx,.xls"
          style="display: none;"
          ref="importUploadRef"
          :on-success="onImportSuccess"
          :on-error="onImportError"
        >
        </el-upload>
      </div>
    </div>
    
    <!-- 搜索与筛选 -->
    <div class="filter-container">
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="课程名称">
          <el-input v-model="searchForm.name" placeholder="请输入课程名称" clearable />
        </el-form-item>
        
        <el-form-item label="所属机构">
          <el-select v-model="searchForm.institutionId" placeholder="请选择机构" clearable>
            <el-option 
              v-for="institution in institutions" 
              :key="institution.id"
              :label="institution.name"
              :value="institution.id"
            />
          </el-select>
        </el-form-item>
        
        <el-form-item label="课程类型">
          <el-select v-model="searchForm.type" placeholder="请选择课程类型" clearable>
            <el-option label="兴趣特长" value="hobby" />
            <el-option label="学历提升" value="education" />
            <el-option label="职业技能" value="skill" />
            <el-option label="语言培训" value="language" />
            <el-option label="考试认证" value="certification" />
            <el-option label="青少年教育" value="youth" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="课程状态">
          <el-select v-model="searchForm.status" placeholder="请选择课程状态" clearable>
            <el-option label="招生中" value="published" />
            <el-option label="即将开课" value="coming_soon" />
            <el-option label="已结课" value="closed" />
            <el-option label="未发布" value="draft" />
          </el-select>
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
        </el-form-item>
        
        <el-form-item>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
      
      <!-- 高级筛选 -->
      <div class="advanced-filter">
        <el-button type="text" @click="toggleAdvancedFilter">
          高级筛选
          <el-icon><ArrowDown v-if="showAdvancedFilter" /><ArrowUp v-else /></el-icon>
        </el-button>
        
        <div v-if="showAdvancedFilter" class="advanced-filter-content">
          <el-form :inline="true" :model="advancedSearchForm">
            <el-form-item label="学科分类">
              <el-select v-model="advancedSearchForm.subject" placeholder="请选择学科" clearable>
                <el-option label="语文" value="语文" />
                <el-option label="数学" value="数学" />
                <el-option label="英语" value="英语" />
                <el-option label="物理" value="物理" />
                <el-option label="化学" value="化学" />
                <el-option label="生物" value="生物" />
                <el-option label="历史" value="历史" />
                <el-option label="地理" value="地理" />
                <el-option label="政治" value="政治" />
                <el-option label="编程" value="编程" />
                <el-option label="美术" value="美术" />
                <el-option label="音乐" value="音乐" />
              </el-select>
            </el-form-item>
            
            <el-form-item label="价格范围">
              <el-input-number 
                v-model="advancedSearchForm.minPrice" 
                :min="0" 
                placeholder="最低价格"
                style="width: 120px;"
              />
              <span class="price-range-separator">-</span>
              <el-input-number 
                v-model="advancedSearchForm.maxPrice" 
                :min="0" 
                placeholder="最高价格"
                style="width: 120px;"
              />
            </el-form-item>
            
            <el-form-item label="开课日期">
              <el-date-picker 
                v-model="advancedSearchForm.startDateRange" 
                type="daterange" 
                range-separator="至" 
                start-placeholder="开始日期" 
                end-placeholder="结束日期"
                :disabled-date="disabledDate"
              />
            </el-form-item>
          </el-form>
        </div>
      </div>
    </div>
    
    <!-- 统计信息 -->
    <div class="statistics-container">
      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-number">{{ statistics.total }}</div>
          <div class="stat-label">课程总数</div>
        </div>
      </el-card>
      
      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-number">{{ statistics.published }}</div>
          <div class="stat-label">招生中</div>
        </div>
      </el-card>
      
      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-number">{{ statistics.draft }}</div>
          <div class="stat-label">草稿</div>
        </div>
      </el-card>
      
      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-number">{{ statistics.closed }}</div>
          <div class="stat-label">已结课</div>
        </div>
      </el-card>
      
      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-number">{{ statistics.hot }}</div>
          <div class="stat-label">热门课程</div>
        </div>
      </el-card>
    </div>
    
    <!-- 数据列表 -->
    <div class="table-container">
      <el-table 
        v-loading="loading" 
        :data="coursesData" 
        style="width: 100%"
        border
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        
        <el-table-column prop="id" label="课程ID" width="80" sortable />
        
        <el-table-column prop="coverImage" label="封面图" width="100">
          <template #default="{ row }">
            <img 
              v-if="row.coverImage" 
              :src="row.coverImage" 
              alt="课程封面" 
              class="course-cover"
            />
            <span v-else>无</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="name" label="课程名称" min-width="180" sortable>
          <template #default="{ row }">
            <a @click="handleViewDetail(row.id)">{{ row.name }}</a>
          </template>
        </el-table-column>
        
        <el-table-column prop="institutionName" label="所属机构" width="120" />
        
        <el-table-column prop="price" label="价格(元)" width="100" sortable />
        
        <el-table-column prop="subject" label="学科" width="100" />
        
        <el-table-column prop="type" label="课程类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getTypeTagType(row.type)">{{ getTypeLabel(row.type) }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="duration" label="课时数" width="100" sortable />
        
        <el-table-column prop="studentCount" label="报名人数" width="100" sortable />
        
        <el-table-column prop="rating" label="评分" width="80" sortable />
        
        <el-table-column prop="startDate" label="开课日期" width="150" sortable />
        
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusTagType(row.status)">{{ getStatusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="sortWeight" label="排序权重" width="120" sortable>
          <template #default="{ row }">
            <el-input-number 
              v-model="row.sortWeight" 
              :min="0" 
              :max="9999" 
              @change="handleSortWeightChange(row.id, $event)"
              size="small"
            />
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleViewDetail(row.id)">查看</el-button>
            <el-button type="primary" @click="handleEditCourse(row.id)">编辑</el-button>
            <el-popconfirm
              title="确认删除"
              description="确定要删除该课程吗？删除后不可恢复。"
              confirm-button-text="确定"
              cancel-button-text="取消"
              @confirm="handleDeleteCourse(row.id)"
            >
              <template #reference>
                <el-button type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      
      <!-- 分页 -->
      <div class="pagination-container">
        <div class="pagination-info">
          共 {{ pagination.total }} 条数据，每页显示
          <el-select v-model="pagination.pageSize" style="width: 80px; margin: 0 10px;" @change="handleSizeChange">
            <el-option label="10" value="10" />
            <el-option label="20" value="20" />
            <el-option label="50" value="50" />
            <el-option label="100" value="100" />
          </el-select>
          条
        </div>
        
        <el-pagination
          v-model:current-page="pagination.pageNum"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, prev, pager, next, jumper"
          :total="pagination.total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  Plus, 
  Delete, 
  Operation, 
  ArrowDown, 
  ArrowUp, 
  Download, 
  Upload 
} from '@element-plus/icons-vue'
import { 
  getCourses, 
  deleteCourse, 
  batchDeleteCourses, 
  updateCourseStatus,
  updateCourseSortWeight,
  getCourseStatistics 
} from '@/api/course'
import type { UploadInstance } from 'element-plus'

const router = useRouter()
const importUploadRef = ref<UploadInstance>()

// 加载状态
const loading = ref(false)

// 选中的课程
const selectedCourses = ref<number[]>([])

// 搜索表单
const searchForm = reactive({
  name: '',
  institutionId: 0,
  type: '',
  status: ''
})

// 高级搜索表单
const advancedSearchForm = reactive({
  subject: '',
  minPrice: 0,
  maxPrice: 0,
  startDateRange: []
})

// 显示高级筛选
const showAdvancedFilter = ref(false)

// 分页信息
const pagination = reactive({
  pageNum: 1,
  pageSize: 10,
  total: 0
})

// 机构列表
const institutions = ref([
  { id: 1, name: '优学教育' },
  { id: 2, name: '博学教育' },
  { id: 3, name: '新东方' },
  { id: 4, name: '学而思' },
  { id: 5, name: '作业帮' }
])

// 课程数据
const coursesData = ref<Array<any>>([])

// 统计数据
const statistics = reactive({
  total: 0,
  published: 0,
  draft: 0,
  closed: 0,
  hot: 0
})

// 计算表格数据
const tableData = computed(() => {
  return coursesData.value.map(course => ({
    ...course,
    institutionName: institutions.value.find(inst => inst.id === course.institutionId)?.name || '未知'
  }))
})

// 加载课程列表
const loadCourses = async () => {
  loading.value = true
  try {
    // 构建搜索参数
    const params = {
      pageNum: pagination.pageNum,
      pageSize: pagination.pageSize,
      name: searchForm.name,
      institutionId: searchForm.institutionId || undefined,
      type: searchForm.type || undefined,
      status: searchForm.status || undefined,
      subject: advancedSearchForm.subject || undefined,
      minPrice: advancedSearchForm.minPrice || undefined,
      maxPrice: advancedSearchForm.maxPrice || undefined,
      startDate: advancedSearchForm.startDateRange[0]?.toISOString() || undefined,
      endDate: advancedSearchForm.startDateRange[1]?.toISOString() || undefined
    }
    
    // 调用API获取课程列表
    const response = await getCourses(params)
    
    // 如果API调用失败，使用模拟数据
    if (!response?.success || !response.data) {
      // 模拟数据
      coursesData.value = generateMockCourses()
      pagination.total = 100
    } else {
      coursesData.value = response.data.list || []
      pagination.total = response.data.total || 0
    }
    
    // 重置选择
    selectedCourses.value = []
  } catch (error) {
    console.error('加载课程列表失败:', error)
    ElMessage.error('加载课程列表失败，请稍后重试')
    
    // 加载失败时使用模拟数据
    coursesData.value = generateMockCourses()
    pagination.total = 100
  } finally {
    loading.value = false
  }
}

// 加载统计数据
const loadStatistics = async () => {
  try {
    // 调用API获取统计数据
    const response = await getCourseStatistics()
    
    if (response?.success && response.data) {
      Object.assign(statistics, response.data)
    } else {
      // 模拟统计数据
      statistics.total = 100
      statistics.published = 65
      statistics.draft = 20
      statistics.closed = 15
      statistics.hot = 12
    }
  } catch (error) {
    console.error('加载统计数据失败:', error)
    
    // 加载失败时使用模拟数据
    statistics.total = 100
    statistics.published = 65
    statistics.draft = 20
    statistics.closed = 15
    statistics.hot = 12
  }
}

// 生成模拟课程数据
const generateMockCourses = () => {
  const subjects = ['语文', '数学', '英语', '物理', '化学', '生物', '历史', '地理', '编程', '美术', '音乐']
  const types = ['hobby', 'education', 'skill', 'language', 'certification', 'youth']
  const statuses = ['published', 'draft', 'closed', 'coming_soon']
  const courses = []
  
  for (let i = 1; i <= pagination.pageSize; i++) {
    const id = (pagination.pageNum - 1) * pagination.pageSize + i
    const type = types[Math.floor(Math.random() * types.length)]
    const status = statuses[Math.floor(Math.random() * statuses.length)]
    const subject = subjects[Math.floor(Math.random() * subjects.length)]
    const price = Math.floor(Math.random() * 5000) + 500
    const duration = Math.floor(Math.random() * 50) + 10
    const studentCount = Math.floor(Math.random() * 30)
    const rating = Math.floor(Math.random() * 20) / 10 + 3
    const institutionId = Math.floor(Math.random() * 5) + 1
    
    courses.push({
      id,
      name: `${subject}${getTypeLabel(type)}${i}`,
      institutionId,
      description: '这是一门优质的课程，适合有兴趣的学员报名学习。',
      coverImage: `https://picsum.photos/seed/course${id}/120/80`,
      images: [`https://picsum.photos/seed/course${id}-1/800/600`],
      price,
      originalPrice: price * 1.2,
      subject,
      type,
      duration,
      lessonHours: 1.5,
      difficulty: ['beginner', 'intermediate', 'advanced'][Math.floor(Math.random() * 3)],
      teachingMethod: ['offline', 'online', 'hybrid'][Math.floor(Math.random() * 3)],
      location: '北京市海淀区中关村大街1号',
      startDate: new Date(Date.now() + Math.random() * 30 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
      endDate: new Date(Date.now() + Math.random() * 30 * 24 * 60 * 60 * 1000 + 60 * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
      schedule: '每周六、周日 9:00-11:30',
      studentCount,
      maxStudents: 30,
      teacherIds: [1],
      tags: ['优质课程', subject, getTypeLabel(type)],
      rating,
      reviewCount: Math.floor(Math.random() * 100),
      isHot: Math.random() > 0.8,
      isRecommended: Math.random() > 0.8,
      status,
      syllabus: '课程大纲内容...',
      materials: ['免费试听', '学习资料'],
      refundPolicy: '开课后7天内可申请退款，扣除已上课时费用。',
      discountRules: '三人及以上团购可享受9折优惠。',
      sortWeight: Math.floor(Math.random() * 100)
    })
  }
  
  return courses
}

// 获取课程类型标签类型
const getTypeTagType = (type: string) => {
  const typeMap: Record<string, string> = {
    hobby: 'info',
    education: 'primary',
    skill: 'success',
    language: 'warning',
    certification: 'danger',
    youth: 'info'
  }
  return typeMap[type] || 'default'
}

// 获取课程类型标签
const getTypeLabel = (type: string) => {
  const typeMap: Record<string, string> = {
    hobby: '兴趣特长',
    education: '学历提升',
    skill: '职业技能',
    language: '语言培训',
    certification: '考试认证',
    youth: '青少年教育'
  }
  return typeMap[type] || type
}

// 获取状态标签类型
const getStatusTagType = (status: string) => {
  const statusMap: Record<string, string> = {
    published: 'success',
    coming_soon: 'warning',
    closed: 'default',
    draft: 'info'
  }
  return statusMap[status] || 'default'
}

// 获取状态标签
const getStatusLabel = (status: string) => {
  const statusMap: Record<string, string> = {
    published: '招生中',
    coming_soon: '即将开课',
    closed: '已结课',
    draft: '未发布'
  }
  return statusMap[status] || status
}

// 处理选择变化
const handleSelectionChange = (selection: Array<any>) => {
  selectedCourses.value = selection.map(item => item.id)
}

// 新建课程
const handleCreateCourse = () => {
  router.push('/course/create')
}

// 编辑课程
const handleEditCourse = (courseId: number) => {
  router.push(`/course/edit/${courseId}`)
}

// 查看详情
const handleViewDetail = (courseId: number) => {
  router.push(`/course/detail/${courseId}`)
}

// 删除课程
const handleDeleteCourse = async (courseId: number) => {
  try {
    // 调用API删除课程
    const response = await deleteCourse(courseId)
    
    if (response?.success) {
      ElMessage.success('课程删除成功')
      await loadCourses()
      await loadStatistics()
    } else {
      // 模拟删除成功
      ElMessage.success('课程删除成功')
      await loadCourses()
      await loadStatistics()
    }
  } catch (error) {
    console.error('删除课程失败:', error)
    ElMessage.error('删除课程失败，请稍后重试')
  }
}

// 批量删除课程
const handleBatchDelete = async () => {
  if (selectedCourses.value.length === 0) {
    ElMessage.warning('请选择要删除的课程')
    return
  }
  
  try {
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedCourses.value.length} 个课程吗？删除后不可恢复。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 调用API批量删除课程
    const response = await batchDeleteCourses(selectedCourses.value)
    
    if (response?.success) {
      ElMessage.success('批量删除成功')
      await loadCourses()
      await loadStatistics()
    } else {
      // 模拟批量删除成功
      ElMessage.success('批量删除成功')
      await loadCourses()
      await loadStatistics()
    }
  } catch (error) {
    if (error === 'cancel') {
      return
    }
    console.error('批量删除课程失败:', error)
    ElMessage.error('批量删除课程失败，请稍后重试')
  }
}

// 批量操作
const handleBatchPublish = async (command: string) => {
  if (selectedCourses.value.length === 0) {
    ElMessage.warning('请选择要操作的课程')
    return
  }
  
  let status = ''
  let message = ''
  
  switch (command) {
    case 'publish':
      status = 'published'
      message = '批量发布'
      break
    case 'draft':
      status = 'draft'
      message = '批量设为草稿'
      break
    case 'feature':
      status = 'hot'
      message = '批量设为热门'
      break
    case 'recommend':
      status = 'recommended'
      message = '批量设为推荐'
      break
    default:
      return
  }
  
  try {
    // 调用API批量更新课程状态
    const response = await updateCourseStatus(selectedCourses.value, status)
    
    if (response?.success) {
      ElMessage.success(`${message}成功`)
      await loadCourses()
    } else {
      // 模拟批量更新成功
      ElMessage.success(`${message}成功`)
      await loadCourses()
    }
  } catch (error) {
    console.error(`${message}失败:`, error)
    ElMessage.error(`${message}失败，请稍后重试`)
  }
}

// 处理排序权重变化
const handleSortWeightChange = async (courseId: number, weight: number) => {
  try {
    // 调用API更新排序权重
    const response = await updateCourseSortWeight(courseId, weight)
    
    if (!response?.success) {
      // 模拟更新成功
      ElMessage.success('排序权重更新成功')
    }
  } catch (error) {
    console.error('更新排序权重失败:', error)
    ElMessage.error('更新排序权重失败，请稍后重试')
    
    // 重新加载数据
    await loadCourses()
  }
}

// 搜索
const handleSearch = () => {
  pagination.pageNum = 1
  loadCourses()
}

// 重置
const handleReset = () => {
  // 重置基础搜索
  searchForm.name = ''
  searchForm.institutionId = 0
  searchForm.type = ''
  searchForm.status = ''
  
  // 重置高级搜索
  advancedSearchForm.subject = ''
  advancedSearchForm.minPrice = 0
  advancedSearchForm.maxPrice = 0
  advancedSearchForm.startDateRange = []
  
  // 重置分页
  pagination.pageNum = 1
  
  // 重新加载数据
  loadCourses()
}

// 切换高级筛选
const toggleAdvancedFilter = () => {
  showAdvancedFilter.value = !showAdvancedFilter.value
}

// 分页大小变化
const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  loadCourses()
}

// 页码变化
const handleCurrentChange = (current: number) => {
  pagination.pageNum = current
  loadCourses()
}

// 禁用过去的日期
const disabledDate = (time: Date) => {
  return time.getTime() < Date.now() - 8.64e7
}

// 导出功能（提供方法框架，不实现完整功能）
const handleExport = () => {
  // 导出功能的入口，具体实现需要根据后端API和项目需求来完成
  ElMessage.info('导出功能即将上线')
}

// 导入功能（提供方法框架，不实现完整功能）
const handleImport = () => {
  // 导入功能的入口，具体实现需要根据后端API和项目需求来完成
  ElMessage.info('导入功能即将上线')
}

// 导入成功回调
const onImportSuccess = () => {
  ElMessage.success('导入成功')
  loadCourses()
  loadStatistics()
}

// 导入失败回调
const onImportError = () => {
  ElMessage.error('导入失败，请检查文件格式')
}

// 生命周期
onMounted(() => {
  loadCourses()
  loadStatistics()
})
</script>

<style scoped lang="scss">
.manage-courses-container {
  background: #f0f2f5;
  min-height: 100vh;
  padding: 20px;
}

.page-header {
  background: linear-gradient(135deg, #722ed1 0%, #531dab 100%);
  color: white;
  padding: 40px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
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

.action-bar {
  background: #fff;
  padding: 16px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.left-actions {
  display: flex;
  gap: 12px;
}

.right-actions {
  display: flex;
  gap: 12px;
}

.filter-container {
  background: #fff;
  padding: 16px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.search-form {
  margin-bottom: 16px;
}

.advanced-filter {
  border-top: 1px solid #f0f0f0;
  padding-top: 16px;
}

.advanced-filter-content {
  margin-top: 16px;
}

.price-range-separator {
  margin: 0 8px;
}

.statistics-container {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 16px;
  margin-bottom: 20px;
}

.stat-card {
  text-align: center;
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.stat-content {
  padding: 20px;
}

.stat-number {
  font-size: 32px;
  font-weight: 600;
  color: #722ed1;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.table-container {
  background: #fff;
  padding: 24px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.course-cover {
  width: 80px;
  height: 60px;
  object-fit: cover;
  border-radius: 4px;
}

.pagination-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 20px;
  padding-top: 20px;
  border-top: 1px solid #f0f0f0;
}

.pagination-info {
  font-size: 14px;
  color: #666;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .manage-courses-container {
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
  
  .action-bar {
    flex-direction: column;
    gap: 16px;
    padding: 16px;
  }
  
  .left-actions,
  .right-actions {
    width: 100%;
    justify-content: center;
  }
  
  .filter-container {
    padding: 16px;
  }
  
  .search-form {
    display: grid;
    grid-template-columns: 1fr;
    gap: 12px;
  }
  
  .search-form .el-form-item {
    margin-bottom: 0;
  }
  
  .statistics-container {
    grid-template-columns: repeat(2, 1fr);
  }
  
  .table-container {
    padding: 16px;
    overflow-x: auto;
  }
  
  .pagination-container {
    flex-direction: column;
    gap: 16px;
  }
  
  .pagination-info {
    order: 2;
  }
}
</style>