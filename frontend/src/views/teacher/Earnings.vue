<template>
  <div class="teacher-earnings">
    <!-- 头部信息 -->
    <div class="earnings-header">
      <h2>收入统计</h2>
      <p class="subtitle">查看您的课程收入和统计数据</p>
    </div>

    <!-- 收入概览 -->
    <div class="earnings-overview">
      <el-card class="overview-card">
        <div class="overview-content">
          <div class="overview-icon">
            <el-icon><Money /></el-icon>
          </div>
          <div class="overview-info">
            <h3>总收入</h3>
            <span class="amount">¥{{ totalEarnings }}</span>
          </div>
        </div>
      </el-card>
      
      <el-card class="overview-card">
        <div class="overview-content">
          <div class="overview-icon">
            <el-icon><TrendCharts /></el-icon>
          </div>
          <div class="overview-info">
            <h3>本月收入</h3>
            <span class="amount">¥{{ monthlyEarnings }}</span>
          </div>
        </div>
      </el-card>
      
      <el-card class="overview-card">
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
      
      <el-card class="overview-card">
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
    <el-card class="chart-card">
      <template #header>
        <div class="chart-header">
          <span>收入趋势</span>
          <el-select v-model="chartPeriod" size="small">
            <el-option label="最近7天" value="7days" />
            <el-option label="最近30天" value="30days" />
            <el-option label="最近3个月" value="3months" />
            <el-option label="最近1年" value="1year" />
          </el-select>
        </div>
      </template>
      <div class="chart-container" id="earningsChart">
        <p>收入趋势图表</p>
      </div>
    </el-card>

    <!-- 课程收入排行 -->
    <el-card class="ranking-card">
      <template #header>
        <span>课程收入排行</span>
      </template>
      <div class="course-rankings">
        <div 
          v-for="(course, index) in courseEarnings" 
          :key="course.id"
          class="ranking-item"
        >
          <div class="ranking-number">{{ index + 1 }}</div>
          <div class="course-info">
            <img :src="course.cover" :alt="course.title" class="course-cover" />
            <div class="course-details">
              <h4>{{ course.title }}</h4>
              <p>{{ course.studentCount }} 名学生</p>
            </div>
          </div>
          <div class="earnings-info">
            <span class="earnings-amount">¥{{ course.earnings }}</span>
            <span class="earnings-trend" :class="course.trend > 0 ? 'positive' : 'negative'">
              {{ course.trend > 0 ? '+' : '' }}{{ course.trend }}%
            </span>
          </div>
        </div>
      </div>
    </el-card>

    <!-- 收入明细 -->
    <el-card class="details-card">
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
            />
            <el-select v-model="statusFilter" placeholder="状态筛选" size="small">
              <el-option label="全部" value="all" />
              <el-option label="已结算" value="settled" />
              <el-option label="待结算" value="pending" />
            </el-select>
          </div>
        </div>
      </template>
      
      <el-table :data="earningsDetails" style="width: 100%">
        <el-table-column prop="date" label="日期" width="120" />
        <el-table-column prop="courseTitle" label="课程名称" width="200" />
        <el-table-column prop="studentName" label="学生" width="120" />
        <el-table-column prop="amount" label="金额" width="100">
          <template #default="scope">
            ¥{{ scope.row.amount }}
          </template>
        </el-table-column>
        <el-table-column prop="commission" label="平台抽成" width="100">
          <template #default="scope">
            ¥{{ scope.row.commission }}
          </template>
        </el-table-column>
        <el-table-column prop="netAmount" label="实际收入" width="100">
          <template #default="scope">
            ¥{{ scope.row.netAmount }}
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
      </el-table>
      
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50]"
          :total="totalRecords"
          layout="total, sizes, prev, pager, next, jumper"
        />
      </div>
    </el-card>

    <!-- 提现申请 -->
    <el-card class="withdrawal-card">
      <template #header>
        <span>提现申请</span>
      </template>
      <div class="withdrawal-content">
        <div class="balance-info">
          <h3>可提现余额</h3>
          <span class="balance-amount">¥{{ availableBalance }}</span>
          <p class="balance-note">最低提现金额：¥100</p>
        </div>
        <div class="withdrawal-form">
          <el-form :model="withdrawalForm" label-width="100px">
            <el-form-item label="提现金额">
              <el-input-number
                v-model="withdrawalForm.amount"
                :min="100"
                :max="availableBalance"
                :precision="2"
                controls-position="right"
              />
            </el-form-item>
            <el-form-item label="提现方式">
              <el-select v-model="withdrawalForm.method" placeholder="选择提现方式">
                <el-option label="银行卡" value="bank" />
                <el-option label="支付宝" value="alipay" />
                <el-option label="微信" value="wechat" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button 
                type="primary" 
                @click="submitWithdrawal"
                :disabled="!canWithdraw"
              >
                申请提现
              </el-button>
            </el-form-item>
          </el-form>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref, computed, onMounted, nextTick, watch } from 'vue'
import { Money, TrendCharts, Reading, User } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import * as echarts from 'echarts'

export default {
  name: 'TeacherEarnings',
  components: {
    Money,
    TrendCharts,
    Reading,
    User
  },
  setup() {
    const chartPeriod = ref('30days')
    const dateRange = ref('')
    const statusFilter = ref('all')
    const currentPage = ref(1)
    const pageSize = ref(20)
    
    // 提现表单
    const withdrawalForm = ref({
      amount: 0,
      method: ''
    })
    
    // 模拟数据
    const totalEarnings = ref(25680)
    const monthlyEarnings = ref(3250)
    const soldCourses = ref(8)
    const totalStudents = ref(342)
    const availableBalance = ref(2150)
    
    const courseEarnings = ref([
      {
        id: 1,
        title: '高中数学进阶',
        cover: '/images/course1.jpg',
        studentCount: 156,
        earnings: 8520,
        trend: 12.5
      },
      {
        id: 2,
        title: '物理力学基础',
        cover: '/images/course2.jpg',
        studentCount: 89,
        earnings: 6890,
        trend: -3.2
      },
      {
        id: 3,
        title: '化学实验技巧',
        cover: '/images/course3.jpg',
        studentCount: 97,
        earnings: 5270,
        trend: 8.7
      }
    ])
    
    const earningsDetails = ref([
      {
        date: '2024-01-15',
        courseTitle: '高中数学进阶',
        studentName: '张小明',
        amount: 299,
        commission: 30,
        netAmount: 269,
        status: 'settled',
        orderNo: 'ORD20240115001'
      },
      {
        date: '2024-01-14',
        courseTitle: '物理力学基础',
        studentName: '李小红',
        amount: 199,
        commission: 20,
        netAmount: 179,
        status: 'pending',
        orderNo: 'ORD20240114002'
      }
    ])
    
    const totalRecords = ref(150)
    
    // 计算属性
    const canWithdraw = computed(() => {
      return withdrawalForm.value.amount >= 100 && 
             withdrawalForm.value.amount <= availableBalance.value &&
             withdrawalForm.value.method
    })
    
    // 方法
    const submitWithdrawal = () => {
      if (!canWithdraw.value) {
        ElMessage.warning('请检查提现信息')
        return
      }
      
      ElMessage.success('提现申请已提交，请等待审核')
      withdrawalForm.value = { amount: 0, method: '' }
    }
    
    onMounted(() => {
      // 初始化图表
      nextTick(() => {
        initEarningsChart()
      })
    })

    // 初始化收入趋势图表
    const initEarningsChart = () => {
      const chartDom = document.getElementById('earningsChart')
      if (!chartDom) return

      const myChart = echarts.init(chartDom)

      // 生成模拟数据
      const generateChartData = () => {
        const data = []
        let baseAmount = 1000
        const today = new Date()
        let daysCount = 30

        // 根据选择的周期调整天数
        if (chartPeriod.value === '7days') daysCount = 7
        else if (chartPeriod.value === '3months') daysCount = 90
        else if (chartPeriod.value === '1year') daysCount = 365

        for (let i = daysCount; i >= 0; i--) {
          const date = new Date(today)
          date.setDate(today.getDate() - i)
          const dateStr = `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`

          // 随机波动
          const fluctuation = (Math.random() - 0.5) * 0.3
          baseAmount = baseAmount * (1 + fluctuation)
          data.push({
            date: dateStr,
            earnings: Math.round(baseAmount)
          })
        }

        return data
      }

      // 初始数据
      const chartData = generateChartData()
      const xAxisData = chartData.map(item => item.date)
      const seriesData = chartData.map(item => item.earnings)

      // 图表配置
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
          data: xAxisData,
          axisLabel: {
            rotate: 45,
            interval: Math.ceil(xAxisData.length / 7) - 1 // 控制显示的标签数量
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
          data: seriesData,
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

      myChart.setOption(option)

      // 监听窗口大小变化，重置图表
      window.addEventListener('resize', () => {
        myChart.resize()
      })

      // 监听周期变化，更新图表
      chartPeriod.value && watch(chartPeriod, () => {
        const newData = generateChartData()
        myChart.setOption({
          xAxis: {
            data: newData.map(item => item.date)
          },
          series: [{
            data: newData.map(item => item.earnings)
          }]
        })
      })
    }
    
    return {
      chartPeriod,
      dateRange,
      statusFilter,
      currentPage,
      pageSize,
      withdrawalForm,
      totalEarnings,
      monthlyEarnings,
      soldCourses,
      totalStudents,
      availableBalance,
      courseEarnings,
      earningsDetails,
      totalRecords,
      canWithdraw,
      submitWithdrawal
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
  display: flex;
  align-items: center;
  justify-content: center;
  background: #F5F7FA;
  border-radius: 8px;
  color: #909399;
}

.ranking-card {
  margin-bottom: 30px;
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
}

.ranking-item:hover {
  border-color: #409EFF;
  box-shadow: 0 4px 8px rgba(64, 158, 255, 0.1);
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
  margin: 0;
  color: #909399;
  font-size: 12px;
}

.withdrawal-form {
  flex: 1;
  max-width: 400px;
}

@media (max-width: 768px) {
  .earnings-overview {
    grid-template-columns: 1fr;
  }
  
  .filter-controls {
    flex-direction: column;
    gap: 10px;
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
}
</style>