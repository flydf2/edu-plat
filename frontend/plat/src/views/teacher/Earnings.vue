<template>
  <div class="teacher-earnings">
    <!-- 头部信息 -->
    <div class="earnings-header">
      <h2>收入统计</h2>
      <p class="subtitle">查看您的课程收入和统计数据</p>
    </div>

    <!-- 收入概览 -->
    <div class="earnings-overview">
      <el-card class="overview-card" :loading="loading.overview">
        <div class="overview-content">
          <div class="overview-icon">
            <el-icon><Money /></el-icon>
          </div>
          <div class="overview-info">
            <h3>总收入</h3>
            <span class="amount">¥{{ formatCurrency(totalEarnings) }}</span>
          </div>
        </div>
      </el-card>
      
      <el-card class="overview-card" :loading="loading.overview">
        <div class="overview-content">
          <div class="overview-icon">
            <el-icon><TrendCharts /></el-icon>
          </div>
          <div class="overview-info">
            <h3>本月收入</h3>
            <span class="amount">¥{{ formatCurrency(monthlyEarnings) }}</span>
          </div>
        </div>
      </el-card>
      
      <el-card class="overview-card" :loading="loading.overview">
        <div class="overview-content">
          <div class="overview-icon">
            <el-icon><Reading /></el-icon>
          </div>
          <div class="overview-info">
            <h3>销售课程</h3>
            <span class="count">{{ soldCourses }}</span>
          </div>
        </div>
      </el-card>
      
      <el-card class="overview-card" :loading="loading.overview">
        <div class="overview-content">
          <div class="overview-icon">
            <el-icon><User /></el-icon>
          </div>
          <div class="overview-info">
            <h3>学生总数</h3>
            <span class="count">{{ totalStudents }}</span>
          </div>
        </div>
      </el-card>
    </div>

    <!-- 收入趋势图表 -->
    <el-card class="chart-card" :loading="loading.chart">
      <template #header>
        <div class="chart-header">
          <span>收入趋势</span>
          <el-select v-model="chartPeriod" size="small" @change="updateChart">
            <el-option label="最近7天" value="7days" />
            <el-option label="最近30天" value="30days" />
            <el-option label="最近3个月" value="3months" />
            <el-option label="最近1年" value="1year" />
          </el-select>
        </div>
      </template>
      <div class="chart-container" id="earningsChart"></div>
    </el-card>

    <!-- 课程收入排行 -->
    <el-card class="ranking-card" :loading="loading.ranking">
      <template #header>
        <div class="ranking-header">
          <span>课程收入排行</span>
          <el-button type="primary" size="small" @click="refreshRanking">刷新</el-button>
        </div>
      </template>
      <div class="course-rankings">
        <div 
          v-for="(course, index) in courseEarnings" 
          :key="course.id"
          class="ranking-item"
          @click="viewCourseDetail(course.id)"
        >
          <div class="ranking-number" :class="getRankingClass(index + 1)">{{ index + 1 }}</div>
          <div class="course-info">
            <img :src="course.cover || '/images/default-course.jpg'" :alt="course.title" class="course-cover" />
            <div class="course-details">
              <h4>{{ course.title }}</h4>
              <p>{{ course.studentCount }} 名学生</p>
            </div>
          </div>
          <div class="earnings-info">
            <span class="earnings-amount">¥{{ formatCurrency(course.earnings) }}</span>
            <span class="earnings-trend" :class="course.trend > 0 ? 'positive' : 'negative'">
              {{ course.trend > 0 ? '+' : '' }}{{ course.trend }}%
            </span>
          </div>
        </div>
        <div v-if="courseEarnings.length === 0" class="empty-state">
          <el-empty description="暂无课程收入数据" />
        </div>
      </div>
    </el-card>

    <!-- 收入明细 -->
    <el-card class="details-card" :loading="loading.details">
      <template #header>
        <div class="details-header">
          <span>收入明细</span>
          <div class="filter-controls">
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              size="small"
              @change="handleDateRangeChange"
            />
            <el-select v-model="statusFilter" placeholder="状态筛选" size="small" @change="handleFilterChange">
              <el-option label="全部" value="all" />
              <el-option label="已结算" value="settled" />
              <el-option label="待结算" value="pending" />
            </el-select>
            <el-button type="primary" size="small" @click="exportEarnings">导出明细</el-button>
          </div>
        </div>
      </template>
      
      <el-table :data="earningsDetails" style="width: 100%" v-loading="loading.table">
        <el-table-column prop="date" label="日期" width="120" sortable />
        <el-table-column prop="courseTitle" label="课程名称" width="200" />
        <el-table-column prop="studentName" label="学生" width="120" />
        <el-table-column prop="amount" label="金额" width="100" sortable>
          <template #default="scope">
            ¥{{ formatCurrency(scope.row.amount) }}
          </template>
        </el-table-column>
        <el-table-column prop="commission" label="平台抽成" width="100">
          <template #default="scope">
            ¥{{ formatCurrency(scope.row.commission) }}
          </template>
        </el-table-column>
        <el-table-column prop="netAmount" label="实际收入" width="100" sortable>
          <template #default="scope">
            ¥{{ formatCurrency(scope.row.netAmount) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.status === 'settled' ? 'success' : 'warning'">
              {{ scope.row.status === 'settled' ? '已结算' : '待结算' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="orderNo" label="订单号" width="150" />
        <el-table-column label="操作" width="100">
          <template #default="scope">
            <el-button type="text" size="small" @click="viewOrderDetail(scope.row.orderNo)">
              查看详情
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="totalRecords"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 提现申请 -->
    <el-card class="withdrawal-card" :loading="loading.withdrawal">
      <template #header>
        <span>提现申请</span>
      </template>
      <div class="withdrawal-content">
        <div class="balance-info">
          <h3>可提现余额</h3>
          <span class="balance-amount">¥{{ formatCurrency(availableBalance) }}</span>
          <p class="balance-note">最低提现金额：¥100</p>
          <div class="balance-actions">
            <el-button type="primary" size="small" @click="refreshBalance">刷新余额</el-button>
            <el-button type="text" size="small" @click="viewWithdrawalHistory">提现记录</el-button>
          </div>
        </div>
        <div class="withdrawal-form">
          <el-form :model="withdrawalForm" :rules="withdrawalRules" ref="withdrawalFormRef" label-width="100px">
            <el-form-item label="提现金额" prop="amount">
              <el-input-number
                v-model="withdrawalForm.amount"
                :min="100"
                :max="availableBalance"
                :precision="2"
                controls-position="right"
                placeholder="请输入提现金额"
                style="width: 100%"
              />
            </el-form-item>
            <el-form-item label="提现方式" prop="method">
              <el-select v-model="withdrawalForm.method" placeholder="选择提现方式" style="width: 100%">
                <el-option label="银行卡" value="bank" />
                <el-option label="支付宝" value="alipay" />
                <el-option label="微信" value="wechat" />
              </el-select>
            </el-form-item>
            <el-form-item label="备注" prop="remark">
              <el-input
                v-model="withdrawalForm.remark"
                type="textarea"
                :rows="3"
                placeholder="可选，备注信息"
                maxlength="200"
                show-word-limit
              />
            </el-form-item>
            <el-form-item>
              <el-button 
                type="primary" 
                @click="submitWithdrawal"
                :loading="submitting"
                :disabled="!canWithdraw"
              >
                申请提现
              </el-button>
              <el-button @click="resetWithdrawalForm">重置</el-button>
            </el-form-item>
          </el-form>
        </div>
      </div>
    </el-card>

    <!-- 提现记录对话框 -->
    <el-dialog
      v-model="withdrawalHistoryVisible"
      title="提现记录"
      width="800px"
      :close-on-click-modal="false"
    >
      <el-table :data="withdrawalHistory" style="width: 100%">
        <el-table-column prop="date" label="申请时间" width="150" />
        <el-table-column prop="amount" label="提现金额" width="120">
          <template #default="scope">
            ¥{{ formatCurrency(scope.row.amount) }}
          </template>
        </el-table-column>
        <el-table-column prop="method" label="提现方式" width="100" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="getWithdrawalStatusType(scope.row.status)">
              {{ getWithdrawalStatusText(scope.row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" />
      </el-table>
    </el-dialog>
  </div>
</template>

<script>
import { ref, computed, onMounted, nextTick, watch } from 'vue'
import { Money, TrendCharts, Reading, User } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import * as echarts from 'echarts'
import EarningsAPI from '@/api/earnings'

export default {
  name: 'TeacherEarnings',
  components: {
    Money,
    TrendCharts,
    Reading,
    User
  },
  setup() {
    // 响应式数据
    const chartPeriod = ref('30days')
    const dateRange = ref('')
    const statusFilter = ref('all')
    const currentPage = ref(1)
    const pageSize = ref(20)
    const submitting = ref(false)
    const withdrawalHistoryVisible = ref(false)
    
    // 加载状态
    const loading = ref({
      overview: false,
      chart: false,
      ranking: false,
      details: false,
      withdrawal: false,
      table: false
    })
    
    // 提现表单
    const withdrawalForm = ref({
      amount: 0,
      method: '',
      remark: ''
    })
    
    const withdrawalFormRef = ref(null)
    
    // 提现表单验证规则
    const withdrawalRules = {
      amount: [
        { required: true, message: '请输入提现金额', trigger: 'blur' },
        { type: 'number', min: 100, message: '提现金额不能少于100元', trigger: 'blur' }
      ],
      method: [
        { required: true, message: '请选择提现方式', trigger: 'change' }
      ]
    }
    
    // 数据状态
    const totalEarnings = ref(0)
    const monthlyEarnings = ref(0)
    const soldCourses = ref(0)
    const totalStudents = ref(0)
    const availableBalance = ref(0)
    
    const courseEarnings = ref([])
    const earningsDetails = ref([])
    const totalRecords = ref(0)
    const withdrawalHistory = ref([])
    
    // 图表实例
    let earningsChart = null
    
    // 计算属性
    const canWithdraw = computed(() => {
      return withdrawalForm.value.amount >= 100 && 
             withdrawalForm.value.amount <= availableBalance.value &&
             withdrawalForm.value.method
    })
    
    // 方法
    const formatCurrency = (amount) => {
      return Number(amount).toLocaleString('zh-CN', {
        minimumFractionDigits: 2,
        maximumFractionDigits: 2
      })
    }
    
    const getRankingClass = (rank) => {
      if (rank === 1) return 'rank-first'
      if (rank === 2) return 'rank-second'
      if (rank === 3) return 'rank-third'
      return ''
    }
    
    const getWithdrawalStatusType = (status) => {
      const statusMap = {
        'pending': 'warning',
        'processing': 'primary',
        'completed': 'success',
        'failed': 'danger'
      }
      return statusMap[status] || 'info'
    }
    
    const getWithdrawalStatusText = (status) => {
      const statusMap = {
        'pending': '待处理',
        'processing': '处理中',
        'completed': '已完成',
        'failed': '失败'
      }
      return statusMap[status] || '未知'
    }
    
    // 获取收入概览数据
    const fetchOverviewData = async () => {
      loading.value.overview = true
      try {
        const response = await EarningsAPI.getOverview()
        
        // 更新数据
        totalEarnings.value = response.totalEarnings || 0
        monthlyEarnings.value = response.monthlyEarnings || 0
        soldCourses.value = response.soldCourses || 0
        totalStudents.value = response.totalStudents || 0
        availableBalance.value = response.availableBalance || 0
      } catch (error) {
        ElMessage.error('获取概览数据失败')
        console.error('获取概览数据失败:', error)
        
        // 如果API调用失败，使用默认值
        totalEarnings.value = 0
        monthlyEarnings.value = 0
        soldCourses.value = 0
        totalStudents.value = 0
        availableBalance.value = 0
      } finally {
        loading.value.overview = false
      }
    }
    
    // 获取课程收入排行
    const fetchCourseRankings = async () => {
      loading.value.ranking = true
      try {
        const response = await EarningsAPI.getCourseRankings({ limit: 10 })
        courseEarnings.value = response || []
      } catch (error) {
        ElMessage.error('获取课程排行失败')
        console.error('获取课程排行失败:', error)
        courseEarnings.value = []
      } finally {
        loading.value.ranking = false
      }
    }
    
    // 获取收入明细
    const fetchEarningsDetails = async () => {
      loading.value.table = true
      try {
        const params = {
          page: currentPage.value,
          pageSize: pageSize.value
        }
        
        // 添加日期范围筛选
        if (dateRange.value && dateRange.value.length === 2) {
          params.startDate = dateRange.value[0]
          params.endDate = dateRange.value[1]
        }
        
        // 添加状态筛选
        if (statusFilter.value !== 'all') {
          params.status = statusFilter.value
        }
        
        const response = await EarningsAPI.getEarningsDetails(params)
        
        earningsDetails.value = response || []
        totalRecords.value = response.total || 0
      } catch (error) {
        ElMessage.error('获取收入明细失败')
        console.error('获取收入明细失败:', error)
        earningsDetails.value = []
        totalRecords.value = 0
      } finally {
        loading.value.table = false
      }
    }
    
    // 获取提现记录
    const fetchWithdrawalHistory = async () => {
      try {
        const response = await EarningsAPI.getWithdrawalHistory({
          page: 1,
          pageSize: 50
        })
        withdrawalHistory.value = response || []
      } catch (error) {
        ElMessage.error('获取提现记录失败')
        console.error('获取提现记录失败:', error)
        withdrawalHistory.value = []
      }
    }
    
    // 刷新数据
    const refreshRanking = () => {
      fetchCourseRankings()
    }
    
    const refreshBalance = async () => {
      loading.value.withdrawal = true
      try {
        const response = await EarningsAPI.getBalance()
        availableBalance.value = response.availableBalance || 0
        ElMessage.success('余额已刷新')
      } catch (error) {
        ElMessage.error('刷新余额失败')
        console.error('刷新余额失败:', error)
      } finally {
        loading.value.withdrawal = false
      }
    }
    
    // 查看课程详情
    const viewCourseDetail = (courseId) => {
      // 这里可以跳转到课程详情页面
      ElMessage.info(`查看课程详情: ${courseId}`)
    }
    
    // 查看订单详情
    const viewOrderDetail = (orderNo) => {
      // 这里可以跳转到订单详情页面
      ElMessage.info(`查看订单详情: ${orderNo}`)
    }
    
    // 查看提现记录
    const viewWithdrawalHistory = () => {
      withdrawalHistoryVisible.value = true
      fetchWithdrawalHistory()
    }
    
    // 导出收入明细
    const exportEarnings = async () => {
      try {
        const params = {}
        
        // 添加日期范围筛选
        if (dateRange.value && dateRange.value.length === 2) {
          params.startDate = dateRange.value[0]
          params.endDate = dateRange.value[1]
        }
        
        // 添加状态筛选
        if (statusFilter.value !== 'all') {
          params.status = statusFilter.value
        }
        
        const blob = await EarningsAPI.exportEarnings(params)
        
        // 创建下载链接
        const url = window.URL.createObjectURL(blob)
        const link = document.createElement('a')
        link.href = url
        link.download = `收入明细_${new Date().toISOString().split('T')[0]}.xlsx`
        document.body.appendChild(link)
        link.click()
        document.body.removeChild(link)
        window.URL.revokeObjectURL(url)
        
        ElMessage.success('导出成功')
      } catch (error) {
        ElMessage.error('导出失败')
        console.error('导出失败:', error)
      }
    }
    
    // 分页处理
    const handleSizeChange = (val) => {
      pageSize.value = val
      currentPage.value = 1
      fetchEarningsDetails()
    }
    
    const handleCurrentChange = (val) => {
      currentPage.value = val
      fetchEarningsDetails()
    }
    
    // 筛选处理
    const handleDateRangeChange = () => {
      currentPage.value = 1
      fetchEarningsDetails()
    }
    
    const handleFilterChange = () => {
      currentPage.value = 1
      fetchEarningsDetails()
    }
    
    // 提现处理
    const submitWithdrawal = async () => {
      if (!withdrawalFormRef.value) return
      
      try {
        await withdrawalFormRef.value.validate()
        submitting.value = true
        
        const withdrawalData = {
          amount: withdrawalForm.value.amount,
          method: withdrawalForm.value.method,
          remark: withdrawalForm.value.remark || ''
        }
        
        const response = await EarningsAPI.submitWithdrawal(withdrawalData)
        
        ElMessage.success(response.message || '提现申请已提交，请等待审核')
        resetWithdrawalForm()
        
        // 刷新余额
        await refreshBalance()
        
        // 刷新提现记录
        if (withdrawalHistoryVisible.value) {
          await fetchWithdrawalHistory()
        }
      } catch (error) {
        if (error.message) {
          ElMessage.error(error.message)
        } else {
          ElMessage.error('提现申请失败，请重试')
        }
        console.error('提现申请失败:', error)
      } finally {
        submitting.value = false
      }
    }
    
    const resetWithdrawalForm = () => {
      withdrawalForm.value = { amount: 0, method: '', remark: '' }
      if (withdrawalFormRef.value) {
        withdrawalFormRef.value.resetFields()
      }
    }
    
    // 图表相关方法
    const initEarningsChart = () => {
      const chartDom = document.getElementById('earningsChart')
      if (!chartDom) return

      earningsChart = echarts.init(chartDom)
      updateChart()
      
      // 监听窗口大小变化
      window.addEventListener('resize', () => {
        if (earningsChart) {
          earningsChart.resize()
        }
      })
    }
    
    const updateChart = async () => {
      if (!earningsChart) return
      
      loading.value.chart = true
      
      try {
        // 调用真实API获取趋势数据
        const timeRangeMap = {
          '7days': '7d',
          '30days': '30d',
          '3months': '3m',
          '1year': '1y'
        }
        
        const params = {
          timeRange: timeRangeMap[chartPeriod.value] || '30d'
        }
        
        const response = await EarningsAPI.getEarningsTrend(params)
        
        if (response && response.dates && response.earnings) {
          const option = {
            tooltip: {
              trigger: 'axis',
              formatter: '{b}: ¥{c}',
              axisPointer: {
                type: 'shadow'
              }
            },
            grid: {
              left: '3%',
              right: '4%',
              bottom: '3%',
              containLabel: true
            },
            xAxis: {
              type: 'category',
              data: response.dates,
              axisLabel: {
                rotate: 45,
                interval: Math.ceil(response.dates.length / 7) - 1
              }
            },
            yAxis: {
              type: 'value',
              name: '收入 (¥)',
              axisLabel: {
                formatter: '¥{value}'
              }
            },
            series: [{
              data: response.earnings,
              type: 'line',
              smooth: true,
              itemStyle: {
                color: '#409EFF'
              },
              areaStyle: {
                color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{
                  offset: 0,
                  color: 'rgba(64, 158, 255, 0.5)'
                }, {
                  offset: 1,
                  color: 'rgba(64, 158, 255, 0.1)'
                }])
              }
            }]
          }

          earningsChart.setOption(option)
        } else {
          // 如果API返回数据为空，显示空状态
          earningsChart.setOption({
            graphic: {
              type: 'text',
              left: 'center',
              top: 'middle',
              style: {
                text: '暂无数据',
                fontSize: 16,
                fill: '#999'
              }
            }
          })
        }
      } catch (error) {
        console.error('获取收入趋势数据失败:', error)
        // 显示错误状态
        earningsChart.setOption({
          graphic: {
            type: 'text',
            left: 'center',
            top: 'middle',
            style: {
              text: '数据加载失败',
              fontSize: 16,
              fill: '#f56c6c'
            }
          }
        })
      } finally {
        loading.value.chart = false
      }
    }
    
    // 生命周期
    onMounted(() => {
      fetchOverviewData()
      fetchCourseRankings()
      fetchEarningsDetails()
      
      nextTick(() => {
        initEarningsChart()
      })
    })
    
    // 监听器
    watch(chartPeriod, () => {
      updateChart()
    })
    
    return {
      // 响应式数据
      chartPeriod,
      dateRange,
      statusFilter,
      currentPage,
      pageSize,
      submitting,
      withdrawalHistoryVisible,
      loading,
      withdrawalForm,
      withdrawalFormRef,
      withdrawalRules,
      totalEarnings,
      monthlyEarnings,
      soldCourses,
      totalStudents,
      availableBalance,
      courseEarnings,
      earningsDetails,
      totalRecords,
      withdrawalHistory,
      
      // 计算属性
      canWithdraw,
      
      // 方法
      formatCurrency,
      getRankingClass,
      getWithdrawalStatusType,
      getWithdrawalStatusText,
      refreshRanking,
      refreshBalance,
      viewCourseDetail,
      viewOrderDetail,
      viewWithdrawalHistory,
      exportEarnings,
      handleSizeChange,
      handleCurrentChange,
      handleDateRangeChange,
      handleFilterChange,
      submitWithdrawal,
      resetWithdrawalForm,
      updateChart
    }
  }
}
</script>

<style scoped>
.teacher-earnings {
  padding: 20px;
}

.earnings-header {
  margin-bottom: 30px;
}

.earnings-header h2 {
  margin: 0 0 8px 0;
  color: #303133;
  font-size: 24px;
}

.subtitle {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.earnings-overview {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.overview-card {
  text-align: center;
  transition: all 0.3s ease;
}

.overview-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.overview-content {
  display: flex;
  align-items: center;
  gap: 15px;
}

.overview-icon {
  width: 50px;
  height: 50px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #F0F9FF;
  color: #409EFF;
  font-size: 24px;
}

.overview-info h3 {
  margin: 0 0 8px 0;
  color: #909399;
  font-size: 14px;
  font-weight: normal;
}

.amount {
  font-size: 28px;
  font-weight: bold;
  color: #67C23A;
}

.count {
  font-size: 28px;
  font-weight: bold;
  color: #409EFF;
}

.chart-card {
  margin-bottom: 30px;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.chart-container {
  height: 300px;
  width: 100%;
}

.ranking-card {
  margin-bottom: 30px;
}

.ranking-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.course-rankings {
  space-y: 15px;
}

.ranking-item {
  display: flex;
  align-items: center;
  padding: 15px;
  border: 1px solid #EBEEF5;
  border-radius: 8px;
  margin-bottom: 15px;
  transition: all 0.3s;
  cursor: pointer;
}

.ranking-item:hover {
  border-color: #409EFF;
  box-shadow: 0 4px 8px rgba(64, 158, 255, 0.1);
  transform: translateY(-1px);
}

.ranking-number {
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: #409EFF;
  color: white;
  font-weight: bold;
  margin-right: 15px;
}

.ranking-number.rank-first {
  background: #FFD700;
}

.ranking-number.rank-second {
  background: #C0C0C0;
}

.ranking-number.rank-third {
  background: #CD7F32;
}

.course-info {
  display: flex;
  align-items: center;
  flex: 1;
}

.course-cover {
  width: 50px;
  height: 50px;
  border-radius: 8px;
  object-fit: cover;
  margin-right: 12px;
}

.course-details h4 {
  margin: 0 0 4px 0;
  color: #303133;
  font-size: 14px;
}

.course-details p {
  margin: 0;
  color: #909399;
  font-size: 12px;
}

.earnings-info {
  text-align: right;
}

.earnings-amount {
  display: block;
  font-size: 18px;
  font-weight: bold;
  color: #67C23A;
  margin-bottom: 4px;
}

.earnings-trend {
  font-size: 12px;
}

.earnings-trend.positive {
  color: #67C23A;
}

.earnings-trend.negative {
  color: #F56C6C;
}

.empty-state {
  padding: 40px 0;
}

.details-card {
  margin-bottom: 30px;
}

.details-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-controls {
  display: flex;
  gap: 10px;
  align-items: center;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: center;
}

.withdrawal-card {
  margin-bottom: 30px;
}

.withdrawal-content {
  display: flex;
  gap: 40px;
  align-items: flex-start;
}

.balance-info {
  flex: 1;
  text-align: center;
}

.balance-info h3 {
  margin: 0 0 10px 0;
  color: #303133;
  font-size: 18px;
}

.balance-amount {
  display: block;
  font-size: 36px;
  font-weight: bold;
  color: #67C23A;
  margin-bottom: 10px;
}

.balance-note {
  margin: 0 0 15px 0;
  color: #909399;
  font-size: 12px;
}

.balance-actions {
  display: flex;
  gap: 10px;
  justify-content: center;
}

.withdrawal-form {
  flex: 1;
  max-width: 400px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .earnings-overview {
    grid-template-columns: 1fr;
  }
  
  .filter-controls {
    flex-direction: column;
    gap: 10px;
    align-items: stretch;
  }
  
  .withdrawal-content {
    flex-direction: column;
    gap: 20px;
  }
  
  .ranking-item {
    flex-direction: column;
    text-align: center;
    gap: 10px;
  }
  
  .earnings-info {
    text-align: center;
  }
  
  .chart-header {
    flex-direction: column;
    gap: 10px;
    align-items: flex-start;
  }
}

@media (max-width: 480px) {
  .teacher-earnings {
    padding: 10px;
  }
  
  .overview-card {
    min-width: auto;
  }
  
  .chart-container {
    height: 250px;
  }
}
</style>