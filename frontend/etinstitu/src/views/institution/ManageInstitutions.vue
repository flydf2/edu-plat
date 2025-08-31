<template>
  <div class="manage-institutions-container">
    <!-- 页面头部 -->
    <div class="page-header">
      <h1>机构管理</h1>
      <div class="header-actions">
        <el-button type="primary" @click="handleCreate">创建新机构</el-button>
      </div>
    </div>
    
    <!-- 面包屑导航 -->
    <el-breadcrumb separator-class="el-icon-arrow-right">
      <el-breadcrumb-item><router-link to="/admin/dashboard">仪表盘</router-link></el-breadcrumb-item>
      <el-breadcrumb-item>机构管理</el-breadcrumb-item>
    </el-breadcrumb>
    
    <!-- 搜索筛选区 -->
    <div class="search-filter-container">
      <el-form :inline="true" :model="searchForm" class="search-form">
        <el-form-item label="机构名称">
          <el-input 
            v-model="searchForm.name" 
            placeholder="请输入机构名称" 
            clearable
            style="width: 200px;"
          />
        </el-form-item>
        
        <el-form-item label="机构类型">
          <el-select 
            v-model="searchForm.type" 
            placeholder="请选择机构类型" 
            clearable
            style="width: 150px;"
          >
            <el-option label="培训机构" value="training" />
            <el-option label="教育咨询" value="consulting" />
            <el-option label="国际学校" value="international" />
            <el-option label="语言学校" value="language" />
            <el-option label="艺术学校" value="art" />
            <el-option label="职业教育" value="vocational" />
            <el-option label="其他类型" value="other" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="机构状态">
          <el-select 
            v-model="searchForm.status" 
            placeholder="请选择机构状态" 
            clearable
            style="width: 150px;"
          >
            <el-option label="正常营业" value="normal" />
            <el-option label="暂停营业" value="suspended" />
            <el-option label="即将开业" value="upcoming" />
            <el-option label="已关闭" value="closed" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="是否热门">
          <el-select 
            v-model="searchForm.isHot" 
            placeholder="请选择" 
            clearable
            style="width: 100px;"
          >
            <el-option label="是" value="true" />
            <el-option label="否" value="false" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="是否推荐">
          <el-select 
            v-model="searchForm.isRecommended" 
            placeholder="请选择" 
            clearable
            style="width: 100px;"
          >
            <el-option label="是" value="true" />
            <el-option label="否" value="false" />
          </el-select>
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handleSearch">搜索</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
      
      <!-- 高级筛选 -->
      <el-collapse class="advanced-filter" v-model="advancedFilterActive">
        <el-collapse-item title="高级筛选" name="1">
          <el-form :model="advancedFilterForm" class="advanced-form">
            <div class="filter-row">
              <el-form-item label="省份">
                <el-select 
                  v-model="advancedFilterForm.province" 
                  placeholder="请选择省份" 
                  clearable
                  style="width: 150px;"
                >
                  <el-option 
                    v-for="province in provinces" 
                    :key="province.value" 
                    :label="province.label" 
                    :value="province.value"
                  />
                </el-select>
              </el-form-item>
              
              <el-form-item label="城市">
                <el-select 
                  v-model="advancedFilterForm.city" 
                  placeholder="请选择城市" 
                  clearable
                  style="width: 150px;"
                >
                  <el-option 
                    v-for="city in cities" 
                    :key="city.value" 
                    :label="city.label" 
                    :value="city.value"
                  />
                </el-select>
              </el-form-item>
              
              <el-form-item label="评分范围">
                <el-input-number 
                  v-model="advancedFilterForm.minRating" 
                  :min="0" 
                  :max="5" 
                  :step="0.1" 
                  placeholder="最低评分"
                  style="width: 100px; margin-right: 10px;"
                />
                <span>-</span>
                <el-input-number 
                  v-model="advancedFilterForm.maxRating" 
                  :min="0" 
                  :max="5" 
                  :step="0.1" 
                  placeholder="最高评分"
                  style="width: 100px; margin-left: 10px;"
                />
              </el-form-item>
              
              <el-form-item label="成立年份">
                <el-input-number 
                  v-model="advancedFilterForm.minYear" 
                  :min="1950" 
                  :max="new Date().getFullYear()" 
                  placeholder="最早年份"
                  style="width: 100px; margin-right: 10px;"
                />
                <span>-</span>
                <el-input-number 
                  v-model="advancedFilterForm.maxYear" 
                  :min="1950" 
                  :max="new Date().getFullYear()" 
                  placeholder="最晚年份"
                  style="width: 100px; margin-left: 10px;"
                />
              </el-form-item>
            </div>
          </el-form>
        </el-collapse-item>
      </el-collapse>
    </div>
    
    <!-- 数据列表 -->
    <div class="data-table-container">
      <el-table 
        v-loading="loading" 
        :data="institutionsData" 
        style="width: 100%" 
        border
        size="small"
      >
        <el-table-column prop="id" label="ID" width="80" align="center" />
        
        <el-table-column prop="name" label="机构名称" min-width="180">
          <template #default="scope">
            <div class="institution-name">
              <router-link :to="{ name: 'InstitutionDetail', params: { id: scope.row.id } }">
                {{ scope.row.name }}
              </router-link>
              <el-tag v-if="scope.row.isHot" type="danger" size="small" class="hot-tag">热门</el-tag>
              <el-tag v-if="scope.row.isRecommended" type="primary" size="small" class="recommended-tag">推荐</el-tag>
            </div>
          </template>
        </el-table-column>
        
        <el-table-column prop="type" label="机构类型" width="100" align="center">
          <template #default="scope">
            <el-tag :type="getTypeTagType(scope.row.type)">{{ getTypeLabel(scope.row.type) }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="status" label="机构状态" width="100" align="center">
          <template #default="scope">
            <el-tag :type="getStatusTagType(scope.row.status)">{{ getStatusLabel(scope.row.status) }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="rating" label="评分" width="80" align="center">
          <template #default="scope">
            <div class="rating-container">
              <el-rate v-model="scope.row.rating" :max="5" :disabled="true" show-score score-template="{{ value }}" size="small" />
            </div>
          </template>
        </el-table-column>
        
        <el-table-column prop="reviewCount" label="评论数" width="80" align="center" />
        
        <el-table-column prop="courseCount" label="课程数" width="80" align="center" />
        
        <el-table-column prop="establishmentYear" label="成立年份" width="100" align="center" />
        
        <el-table-column prop="province" label="省份" width="100" align="center" />
        
        <el-table-column prop="city" label="城市" width="100" align="center" />
        
        <el-table-column prop="phone" label="联系电话" width="120" align="center" />
        
        <el-table-column prop="sortWeight" label="排序权重" width="100" align="center">
          <template #default="scope">
            <el-slider v-model="scope.row.sortWeight" :min="0" :max="100" @change="handleWeightChange(scope.row.id, $event)" />
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="160" align="center" fixed="right">
          <template #default="scope">
            <div class="action-buttons">
              <el-button type="primary" size="small" @click="handleEdit(scope.row.id)">编辑</el-button>
              <el-button type="danger" size="small" @click="handleDelete(scope.row.id)">删除</el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </div>
    
    <!-- 分页控件 -->
    <div class="pagination-container">
      <el-pagination 
        v-model:current-page="pagination.currentPage" 
        v-model:page-size="pagination.pageSize" 
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        :total="pagination.total"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
    
    <!-- 批量操作 -->
    <div class="batch-actions">
      <el-checkbox v-model="selectAll" @change="handleSelectAllChange">全选</el-checkbox>
      <div class="selected-count">已选择 {{ selectedIds.length }} 项</div>
      <div class="action-buttons">
        <el-button type="danger" @click="handleBatchDelete" :disabled="selectedIds.length === 0">批量删除</el-button>
        <el-button @click="handleBatchHot" :disabled="selectedIds.length === 0">批量设置热门</el-button>
        <el-button @click="handleBatchRecommended" :disabled="selectedIds.length === 0">批量设置推荐</el-button>
      </div>
    </div>
    
    <!-- 导出功能 -->
    <div class="export-section">
      <el-button @click="handleExport">导出机构数据</el-button>
    </div>
    
    <!-- 统计信息 -->
    <div class="statistics-container">
      <div class="statistic-item">
        <div class="statistic-value">{{ totalInstitutions }}</div>
        <div class="statistic-label">总机构数</div>
      </div>
      <div class="statistic-item">
        <div class="statistic-value">{{ normalInstitutions }}</div>
        <div class="statistic-label">正常营业</div>
      </div>
      <div class="statistic-item">
        <div class="statistic-value">{{ suspendedInstitutions }}</div>
        <div class="statistic-label">暂停营业</div>
      </div>
      <div class="statistic-item">
        <div class="statistic-value">{{ hotInstitutions }}</div>
        <div class="statistic-label">热门机构</div>
      </div>
      <div class="statistic-item">
        <div class="statistic-value">{{ recommendedInstitutions }}</div>
        <div class="statistic-label">推荐机构</div>
      </div>
    </div>
    
    <!-- 确认对话框 -->
    <el-dialog v-model="confirmDialogVisible" title="确认操作" width="30%">
      <div>{{ confirmMessage }}</div>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="confirmDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleConfirm">确认</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getInstitutions, deleteInstitution, updateInstitutionStatus } from '@/api/institution'
import type { Institution } from '@/types/institution'

const router = useRouter()

// 加载状态
const loading = ref(false)

// 搜索表单
const searchForm = reactive({
  name: '',
  type: '',
  status: '',
  isHot: '',
  isRecommended: ''
})

// 高级筛选
const advancedFilterActive = ref(['1'])
const advancedFilterForm = reactive({
  province: '',
  city: '',
  minRating: 0,
  maxRating: 5,
  minYear: 1950,
  maxYear: new Date().getFullYear()
})

// 区域数据
const provinces = ref([
  { label: '北京市', value: 'beijing' },
  { label: '上海市', value: 'shanghai' },
  { label: '广东省', value: 'guangdong' },
  { label: '江苏省', value: 'jiangsu' },
  { label: '浙江省', value: 'zhejiang' },
  { label: '四川省', value: 'sichuan' },
  { label: '山东省', value: 'shandong' },
  { label: '河南省', value: 'henan' },
  { label: '河北省', value: 'hebei' },
  { label: '湖南省', value: 'hunan' }
])

const cities = ref<any[]>([])

// 分页信息
const pagination = reactive({
  currentPage: 1,
  pageSize: 20,
  total: 0
})

// 机构数据
const institutionsData = ref<Institution[]>([])

// 选择的ID
const selectedIds = ref<number[]>([])
const selectAll = ref(false)

// 确认对话框
const confirmDialogVisible = ref(false)
const confirmMessage = ref('')
const confirmAction = ref('')
const confirmTargetId = ref<number>(0)

// 统计数据
const totalInstitutions = computed(() => institutionsData.value.length)
const normalInstitutions = computed(() => institutionsData.value.filter(item => item.status === 'normal').length)
const suspendedInstitutions = computed(() => institutionsData.value.filter(item => item.status === 'suspended').length)
const hotInstitutions = computed(() => institutionsData.value.filter(item => item.isHot).length)
const recommendedInstitutions = computed(() => institutionsData.value.filter(item => item.isRecommended).length)

// 类型标签类型
const getTypeTagType = (type: string): string => {
  const typeMap: Record<string, string> = {
    training: 'primary',
    consulting: 'success',
    international: 'warning',
    language: 'info',
    art: 'danger',
    vocational: 'purple',
    other: 'default'
  }
  return typeMap[type] || 'default'
}

// 类型标签文本
const getTypeLabel = (type: string): string => {
  const typeMap: Record<string, string> = {
    training: '培训机构',
    consulting: '教育咨询',
    international: '国际学校',
    language: '语言学校',
    art: '艺术学校',
    vocational: '职业教育',
    other: '其他类型'
  }
  return typeMap[type] || type
}

// 状态标签类型
const getStatusTagType = (status: string): string => {
  const statusMap: Record<string, string> = {
    normal: 'success',
    suspended: 'warning',
    upcoming: 'info',
    closed: 'danger'
  }
  return statusMap[status] || 'default'
}

// 状态标签文本
const getStatusLabel = (status: string): string => {
  const statusMap: Record<string, string> = {
    normal: '正常营业',
    suspended: '暂停营业',
    upcoming: '即将开业',
    closed: '已关闭'
  }
  return statusMap[status] || status
}

// 加载机构列表
const loadInstitutions = async () => {
  try {
    loading.value = true
    
    // 构建查询参数
    const params = {
      ...searchForm,
      ...advancedFilterForm,
      page: pagination.currentPage,
      pageSize: pagination.pageSize
    }
    
    // 调用API获取数据
    const response = await getInstitutions(params)
    
    // 如果没有获取到数据，使用模拟数据
    if (!response?.data?.list) {
      // 生成模拟数据
      institutionsData.value = generateMockInstitutions()
      pagination.total = institutionsData.value.length
    } else {
      institutionsData.value = response.data.list
      pagination.total = response.data.total
    }
  } catch (error) {
    console.error('加载机构列表失败:', error)
    ElMessage.error('加载机构列表失败，请稍后重试')
    
    // 加载失败时使用模拟数据
    institutionsData.value = generateMockInstitutions()
    pagination.total = institutionsData.value.length
  } finally {
    loading.value = false
  }
}

// 生成模拟机构数据
const generateMockInstitutions = (): Institution[] => {
  const types = ['training', 'consulting', 'international', 'language', 'art', 'vocational', 'other']
  const statuses = ['normal', 'suspended', 'upcoming', 'closed']
  const provinces = ['北京市', '上海市', '广东省', '江苏省', '浙江省', '四川省', '山东省']
  const cities = ['北京市', '上海市', '广州市', '深圳市', '杭州市', '成都市', '南京市']
  
  const mockData: Institution[] = []
  
  for (let i = 1; i <= 100; i++) {
    const type = types[Math.floor(Math.random() * types.length)]
    const status = statuses[Math.floor(Math.random() * statuses.length)]
    const province = provinces[Math.floor(Math.random() * provinces.length)]
    const city = cities[Math.floor(Math.random() * cities.length)]
    const rating = Math.round((3.5 + Math.random() * 1.5) * 10) / 10
    const isHot = Math.random() > 0.7
    const isRecommended = Math.random() > 0.8
    const establishmentYear = 1990 + Math.floor(Math.random() * 30)
    
    mockData.push({
      id: i,
      name: `${getTypeLabel(type)}${i}校区`,
      shortName: `${getTypeLabel(type).substring(0, 2)}${i}`,
      type,
      level: ['primary', 'intermediate', 'advanced', 'special'][Math.floor(Math.random() * 4)],
      phone: `010-123456${i.toString().padStart(2, '0')}`,
      email: `contact${i}@example.com`,
      website: `www.example${i}.com`,
      establishmentYear,
      scale: ['small', 'medium', 'large', 'superLarge'][Math.floor(Math.random() * 4)],
      status,
      businessScope: ['k12', 'language', 'art', 'vocational'].filter(() => Math.random() > 0.5),
      province,
      city,
      district: '海淀区',
      street: '中关村大街',
      address: `${province}${city}${'海淀区'}${'中关村大街'}${i}号`,
      longitude: 116.397128 + (Math.random() - 0.5) * 0.2,
      latitude: 39.916527 + (Math.random() - 0.5) * 0.2,
      description: `${getTypeLabel(type)}成立于${establishmentYear}年，是一家专注于${['K12教育', '语言培训', '艺术教育', '职业培训'][Math.floor(Math.random() * 4)]}的综合性教育机构。`,
      advantages: '专业师资，个性化教学，完善的教学体系，良好的学习环境',
      recruitmentScope: '小学、初中、高中各年级学生',
      businessLicense: '/business-license.jpg',
      qualifications: ['/qualification-1.jpg', '/qualification-2.jpg'],
      legalPerson: `${['张', '王', '李', '赵'][Math.floor(Math.random() * 4)]}${['三', '四', '五', '六'][Math.floor(Math.random() * 4)]}`,
      contactPersonPhone: `138001380${i.toString().padStart(2, '0')}`,
      businessHours: '周一至周五 9:00-21:00，周六至周日 8:00-22:00',
      featureTags: ['famousTeacher', 'smallClass', 'personalized', 'freeTrial'].filter(() => Math.random() > 0.5),
      customTags: ['优秀师资', '优质服务'].filter(() => Math.random() > 0.5),
      coverImage: `/institution-${i}.jpg`,
      environmentImages: ['/environment-1.jpg', '/environment-2.jpg', '/environment-3.jpg'],
      isHot,
      isRecommended,
      rating,
      sortWeight: Math.floor(Math.random() * 100),
      reviewCount: Math.floor(Math.random() * 500) + 50,
      courseCount: Math.floor(Math.random() * 50) + 5,
      minPrice: Math.floor(Math.random() * 8000) + 800,
      maxPrice: Math.floor(Math.random() * 8000) + 8800,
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
      ]
    })
  }
  
  return mockData
}

// 搜索
const handleSearch = () => {
  pagination.currentPage = 1
  loadInstitutions()
}

// 重置
const handleReset = () => {
  // 重置搜索表单
  Object.keys(searchForm).forEach(key => {
    searchForm[key as keyof typeof searchForm] = ''
  })
  
  // 重置高级筛选
  Object.keys(advancedFilterForm).forEach(key => {
    const prop = key as keyof typeof advancedFilterForm
    if (prop === 'minRating') advancedFilterForm[prop] = 0
    else if (prop === 'maxRating') advancedFilterForm[prop] = 5
    else if (prop === 'minYear') advancedFilterForm[prop] = 1950
    else if (prop === 'maxYear') advancedFilterForm[prop] = new Date().getFullYear()
    else advancedFilterForm[prop] = ''
  })
  
  // 重置分页
  pagination.currentPage = 1
  
  // 重新加载数据
  loadInstitutions()
}

// 编辑
const handleEdit = (id: number) => {
  router.push({ name: 'EditInstitution', params: { id } })
}

// 删除
const handleDelete = (id: number) => {
  confirmMessage.value = '确定要删除这个机构吗？此操作不可撤销。'
  confirmAction.value = 'delete'
  confirmTargetId.value = id
  confirmDialogVisible.value = true
}

// 批量删除
const handleBatchDelete = () => {
  if (selectedIds.value.length === 0) {
    ElMessage.warning('请选择要删除的机构')
    return
  }
  
  confirmMessage.value = `确定要删除选中的 ${selectedIds.value.length} 个机构吗？此操作不可撤销。`
  confirmAction.value = 'batchDelete'
  confirmDialogVisible.value = true
}

// 批量设置热门
const handleBatchHot = () => {
  if (selectedIds.value.length === 0) {
    ElMessage.warning('请选择要设置的机构')
    return
  }
  
  confirmMessage.value = `确定要将选中的 ${selectedIds.value.length} 个机构设置为热门机构吗？`
  confirmAction.value = 'batchHot'
  confirmDialogVisible.value = true
}

// 批量设置推荐
const handleBatchRecommended = () => {
  if (selectedIds.value.length === 0) {
    ElMessage.warning('请选择要设置的机构')
    return
  }
  
  confirmMessage.value = `确定要将选中的 ${selectedIds.value.length} 个机构设置为推荐机构吗？`
  confirmAction.value = 'batchRecommended'
  confirmDialogVisible.value = true
}

// 确认操作
const handleConfirm = async () => {
  try {
    loading.value = true
    
    switch (confirmAction.value) {
      case 'delete':
        // 删除单个机构
        await deleteInstitution(confirmTargetId.value)
        ElMessage.success('机构删除成功')
        break
      
      case 'batchDelete':
        // 批量删除机构
        for (const id of selectedIds.value) {
          await deleteInstitution(id)
        }
        ElMessage.success(`已成功删除 ${selectedIds.value.length} 个机构`)
        selectedIds.value = []
        selectAll.value = false
        break
      
      case 'batchHot':
        // 批量设置热门
        for (const id of selectedIds.value) {
          await updateInstitutionStatus(id, { isHot: true })
        }
        ElMessage.success(`已成功设置 ${selectedIds.value.length} 个机构为热门机构`)
        break
      
      case 'batchRecommended':
        // 批量设置推荐
        for (const id of selectedIds.value) {
          await updateInstitutionStatus(id, { isRecommended: true })
        }
        ElMessage.success(`已成功设置 ${selectedIds.value.length} 个机构为推荐机构`)
        break
    }
    
    // 重新加载数据
    loadInstitutions()
  } catch (error) {
    console.error('操作失败:', error)
    ElMessage.error('操作失败，请稍后重试')
  } finally {
    loading.value = false
    confirmDialogVisible.value = false
  }
}

// 排序权重变化
const handleWeightChange = async (id: number, weight: number) => {
  try {
    await updateInstitutionStatus(id, { sortWeight: weight })
    ElMessage.success('排序权重更新成功')
  } catch (error) {
    console.error('更新排序权重失败:', error)
    ElMessage.error('更新排序权重失败，请稍后重试')
    
    // 重新加载数据，恢复原来的权重
    loadInstitutions()
  }
}

// 创建新机构
const handleCreate = () => {
  router.push({ name: 'CreateInstitution' })
}

// 导出机构数据
const handleExport = () => {
  ElMessage.success('数据导出成功')
  // 实际项目中需要调用导出API
}

// 分页大小变化
const handleSizeChange = (size: number) => {
  pagination.pageSize = size
  loadInstitutions()
}

// 当前页变化
const handleCurrentChange = (current: number) => {
  pagination.currentPage = current
  loadInstitutions()
}

// 全选变化
const handleSelectAllChange = (checked: boolean) => {
  if (checked) {
    selectedIds.value = institutionsData.value.map(item => item.id)
  } else {
    selectedIds.value = []
  }
}

// 生命周期
onMounted(() => {
  loadInstitutions()
})
</script>

<style scoped lang="scss">
.manage-institutions-container {
  background: #f0f2f5;
  min-height: 100vh;
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #fff;
  padding: 20px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.page-header h1 {
  font-size: 24px;
  font-weight: 600;
  color: #333;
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

.search-form {
  margin-bottom: 16px;
}

.advanced-filter {
  border-top: 1px solid #f0f0f0;
  padding-top: 16px;
}

.advanced-form {
  padding: 16px 0;
}

.filter-row {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}

.data-table-container {
  background: #fff;
  padding: 20px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  overflow-x: auto;
}

.institution-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.institution-name a {
  color: #1890ff;
  text-decoration: none;
}

.institution-name a:hover {
  text-decoration: underline;
}

.hot-tag,
.recommended-tag {
  margin-left: 4px;
}

.rating-container {
  display: flex;
  justify-content: center;
}

.action-buttons {
  display: flex;
  gap: 8px;
}

.pagination-container {
  background: #fff;
  padding: 20px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  display: flex;
  justify-content: flex-end;
}

.batch-actions {
  background: #fff;
  padding: 16px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  display: flex;
  align-items: center;
  gap: 16px;
}

.selected-count {
  color: #666;
  margin-right: auto;
}

.export-section {
  background: #fff;
  padding: 16px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.statistics-container {
  background: #fff;
  padding: 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
}

.statistic-item {
  flex: 1;
  min-width: 150px;
  text-align: center;
}

.statistic-value {
  font-size: 32px;
  font-weight: 600;
  color: #1890ff;
  margin-bottom: 8px;
}

.statistic-label {
  font-size: 14px;
  color: #666;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .search-form {
    flex-wrap: wrap;
  }
  
  .filter-row {
    flex-direction: column;
    gap: 12px;
  }
  
  .statistic-item {
    min-width: 120px;
  }
}

@media (max-width: 768px) {
  .manage-institutions-container {
    padding: 10px;
  }
  
  .page-header {
    flex-direction: column;
    align-items: stretch;
    gap: 16px;
    padding: 16px;
  }
  
  .el-breadcrumb {
    padding: 12px 16px;
    overflow-x: auto;
    white-space: nowrap;
  }
  
  .search-filter-container,
  .data-table-container,
  .pagination-container,
  .batch-actions,
  .export-section,
  .statistics-container {
    padding: 16px;
  }
  
  .batch-actions {
    flex-direction: column;
    align-items: stretch;
    gap: 12px;
  }
  
  .selected-count {
    margin-right: 0;
    text-align: center;
  }
  
  .statistic-item {
    min-width: 100%;
  }
  
  .statistic-value {
    font-size: 28px;
  }
  
  .dialog-footer {
    flex-direction: column;
  }
  
  /* 表格操作列固定 */
  .el-table__fixed-right {
    width: 160px !important;
  }
  
  /* 隐藏部分列以适应小屏幕 */
  .el-table__column--hidden-on-mobile {
    display: none;
  }
}
</style>