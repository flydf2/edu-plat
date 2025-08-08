<template>
  <div class="admin-dashboard">
    <h1>管理员仪表板</h1>

    <!-- 统计卡片区域 -->
    <div class="stats-cards">
      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-label">总用户数</div>
          <div class="stat-value">{{ totalUsers }}</div>
          <div class="stat-change">
            <span :class="{ 'text-green-500': userGrowth > 0, 'text-red-500': userGrowth < 0 }">{{ userGrowth > 0 ? '+' : '' }}{{ userGrowth }}%</span> 较上月
          </div>
        </div>
        <div class="stat-icon">
          <el-icon class="icon-users"><user /></el-icon>
        </div>
      </el-card>

      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-label">总课程数</div>
          <div class="stat-value">{{ totalCourses }}</div>
          <div class="stat-change">
            <span :class="{ 'text-green-500': courseGrowth > 0, 'text-red-500': courseGrowth < 0 }">{{ courseGrowth > 0 ? '+' : '' }}{{ courseGrowth }}%</span> 较上月
          </div>
        </div>
        <div class="stat-icon">
          <el-icon class="icon-book"><BookOpen /></el-icon>
        </div>
      </el-card>

      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-label">总订单数</div>
          <div class="stat-value">{{ totalOrders }}</div>
          <div class="stat-change">
            <span :class="{ 'text-green-500': orderGrowth > 0, 'text-red-500': orderGrowth < 0 }">{{ orderGrowth > 0 ? '+' : '' }}{{ orderGrowth }}%</span> 较上月
          </div>
        </div>
        <div class="stat-icon">
          <el-icon class="icon-shopping-cart"><shopping-cart /></el-icon>
        </div>
      </el-card>

      <el-card class="stat-card">
        <div class="stat-content">
          <div class="stat-label">总交易额</div>
          <div class="stat-value">{{ totalRevenue }}</div>
          <div class="stat-change">
            <span :class="{ 'text-green-500': revenueGrowth > 0, 'text-red-500': revenueGrowth < 0 }">{{ revenueGrowth > 0 ? '+' : '' }}{{ revenueGrowth }}%</span> 较上月
          </div>
        </div>
        <div class="stat-icon">
          <el-icon class="icon-money"><money /></el-icon>
        </div>
      </el-card>
    </div>

    <!-- 图表区域 -->
    <div class="charts-container">
      <el-card class="chart-card">
        <template #header>
          <div class="card-header">
            <span>平台活跃度趋势</span>
          </div>
        </template>
        <div class="chart-content">
          <div ref="activityChartRef" class="chart"></div>
        </div>
      </el-card>

      <el-card class="chart-card">
        <template #header>
          <div class="card-header">
            <span>用户类型分布</span>
          </div>
        </template>
        <div class="chart-content">
          <div ref="userTypeChartRef" class="chart"></div>
        </div>
      </el-card>
    </div>

    <!-- 最近订单表格 -->
    <el-card class="recent-orders-card">
      <template #header>
        <div class="card-header">
          <span>最近订单</span>
          <el-button type="primary" size="small">查看全部</el-button>
        </div>
      </template>
      <el-table :data="recentOrders" style="width: 100%">
        <el-table-column prop="id" label="订单ID" width="100" />
        <el-table-column prop="courseName" label="课程名称" width="200" />
        <el-table-column prop="studentName" label="学生姓名" width="120" />
        <el-table-column prop="teacherName" label="教师姓名" width="120" />
        <el-table-column prop="amount" label="金额" width="100" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">{{ formatOrderStatus(row.status) }}</template>
        </el-table-column>
        <el-table-column prop="createTime" label="创建时间" width="180" />
        <el-table-column label="操作" width="120">
          <template #default="{ row }">
            <el-button type="primary" size="small" @click="viewOrderDetail(row.id)">查看</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, reactive, toRefs } from 'vue'
import { ElMessage } from 'element-plus'
import * as echarts from 'echarts'
import { User, BookOpen, ShoppingCart, Money } from '@element-plus/icons-vue'

declare interface Order {
  id: string
  courseName: string
  studentName: string
  teacherName: string
  amount: string
  status: number
  createTime: string
}

declare interface DashboardStats {
  totalUsers: number
  userGrowth: number
  totalCourses: number
  courseGrowth: number
  totalOrders: number
  orderGrowth: number
  totalRevenue: string
  revenueGrowth: number
}

// 统计数据
const stats = reactive<DashboardStats>({
  totalUsers: 2580,
  userGrowth: 12.5,
  totalCourses: 326,
  courseGrowth: 8.3,
  totalOrders: 1560,
  orderGrowth: 15.2,
  totalRevenue: '¥186,500',
  revenueGrowth: 20.7
})

// 将stats解构为ref以便在模板中使用
const { totalUsers, userGrowth, totalCourses, courseGrowth, totalOrders, orderGrowth, totalRevenue, revenueGrowth } = toRefs(stats)

// 最近订单数据
const recentOrders = ref<Order[]>([
  { id: 'ORD-20230615-001', courseName: '高等数学', studentName: '张三', teacherName: '李教授', amount: '¥2,000', status: 1, createTime: '2023-06-15 10:20:30' },
  { id: 'ORD-20230615-002', courseName: '英语口语', studentName: '李四', teacherName: '王老师', amount: '¥1,500', status: 2, createTime: '2023-06-15 09:15:20' },
  { id: 'ORD-20230614-003', courseName: '编程入门', studentName: '王五', teacherName: '张老师', amount: '¥1,800', status: 3, createTime: '2023-06-14 16:40:10' },
  { id: 'ORD-20230614-002', courseName: '物理实验', studentName: '赵六', teacherName: '孙教授', amount: '¥2,200', status: 1, createTime: '2023-06-14 14:30:50' },
  { id: 'ORD-20230614-001', courseName: '化学基础', studentName: '钱七', teacherName: '周老师', amount: '¥1,600', status: 4, createTime: '2023-06-14 11:10:25' },
])

// 图表引用
const activityChartRef = ref<HTMLDivElement | null>(null)
const userTypeChartRef = ref<HTMLDivElement | null>(null)

// 格式化订单状态
const formatOrderStatus = (status: number): string => {
  switch (status) {
    case 1:
      return '未付款'
    case 2:
      return '已付款'
    case 3:
      return '进行中'
    case 4:
      return '已完成'
    case 5:
      return '已取消'
    default:
      return '未知状态'
  }
}

// 查看订单详情
const viewOrderDetail = (orderId: string) => {
  ElMessage.info(`查看订单 ${orderId} 详情`)
  // 实际应用中，这里应该跳转到订单详情页
}

// 初始化图表
const initCharts = () => {
  // 平台活跃度趋势图表
  if (activityChartRef.value) {
    const activityChart = echarts.init(activityChartRef.value)
    activityChart.setOption({
      tooltip: {
        trigger: 'axis',
        axisPointer: {
          type: 'shadow'
        }
      },
      legend: {
        data: ['注册用户', '活跃用户', '订单数量']
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true
      },
      xAxis: {
        type: 'category',
        data: ['1月', '2月', '3月', '4月', '5月', '6月']
      },
      yAxis: {
        type: 'value'
      },
      series: [
        {
          name: '注册用户',
          type: 'line',
          data: [320, 332, 301, 334, 390, 410]
        },
        {
          name: '活跃用户',
          type: 'line',
          data: [120, 132, 101, 134, 90, 210]
        },
        {
          name: '订单数量',
          type: 'line',
          data: [220, 182, 191, 234, 290, 330]
        }
      ]
    })

    // 响应式调整
    window.addEventListener('resize', () => {
      activityChart.resize()
    })
  }

  // 用户类型分布图表
  if (userTypeChartRef.value) {
    const userTypeChart = echarts.init(userTypeChartRef.value)
    userTypeChart.setOption({
      tooltip: {
        trigger: 'item'
      },
      legend: {
        top: '5%',
        left: 'center'
      },
      series: [
        {
          name: '用户类型',
          type: 'pie',
          radius: ['40%', '70%'],
          avoidLabelOverlap: false,
          itemStyle: {
            borderRadius: 10,
            borderColor: '#fff',
            borderWidth: 2
          },
          label: {
            show: false,
            position: 'center'
          },
          emphasis: {
            label: {
              show: true,
              fontSize: '18',
              fontWeight: 'bold'
            }
          },
          labelLine: {
            show: false
          },
          data: [
            {
              value: 65,
              name: '学生'
            },
            {
              value: 25,
              name: '教师'
            },
            {
              value: 10,
              name: '管理员'
            }
          ]
        }
      ]
    })

    // 响应式调整
    window.addEventListener('resize', () => {
      userTypeChart.resize()
    })
  }
}

// 组件挂载时初始化图表
onMounted(() => {
  initCharts()
})
</script>

<style lang="scss" scoped>
.admin-dashboard {
  padding: 20px;
}

.stats-cards {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 20px;
}

.stat-card {
  flex: 1 1 200px;
  min-width: 200px;
  max-width: calc(25% - 20px);
  display: flex;
  padding: 16px;
}

.stat-content {
  flex: 1;
}

.stat-label {
  font-size: 14px;
  color: #666;
  margin-bottom: 4px;
}

.stat-value {
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin-bottom: 4px;
}

.stat-change {
  font-size: 12px;
}

.stat-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background-color: rgba(236, 238, 241, 0.8);
  margin-left: 16px;
}

.icon-users,
.icon-book-open,
.icon-shopping-cart,
.icon-money {
  font-size: 24px;
  color: #e6a23c;
}

.charts-container {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  margin-bottom: 20px;
}

.chart-card {
  flex: 1 1 400px;
  min-width: 300px;
}

.chart-content {
  height: 300px;
}

.chart {
  width: 100%;
  height: 100%;
}

.recent-orders-card {
  margin-top: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.text-green-500 {
  color: #67c23a;
}

.text-red-500 {
  color: #f56c6c;
}
</style>