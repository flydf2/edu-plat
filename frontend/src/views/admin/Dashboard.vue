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
          <el-icon class="icon-book"><Notebook /></el-icon>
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
import { ref, onMounted, reactive, toRefs, computed } from 'vue'
import { ElMessage } from 'element-plus'
import * as echarts from 'echarts'
import { User, Notebook, ShoppingCart, Money } from '@element-plus/icons-vue'
import { userAPI } from '@/api/user'
import type { UserInfo, TeacherInfo } from '@/api/user'
import { courseAPI } from '@/api/course'
import type { Course } from '@/api/course'
import { orderAPI, OrderStatus } from '@/api/order'
import type { Order as ApiOrder } from '@/api/order'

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
  totalUsers: 0,
  userGrowth: 0,
  totalCourses: 0,
  courseGrowth: 0,
  totalOrders: 0,
  orderGrowth: 0,
  totalRevenue: '¥0',
  revenueGrowth: 0
})

// 将stats解构为ref以便在模板中使用
const { totalUsers, userGrowth, totalCourses, courseGrowth, totalOrders, orderGrowth, totalRevenue, revenueGrowth } = toRefs(stats)

// 最近订单数据
const recentOrders = ref<Order[]>([])

// 图表数据
const activityData = ref<{
  months: string[]
  registeredUsers: number[]
  activeUsers: number[]
  orderCounts: number[]
}>({
  months: ['1月', '2月', '3月', '4月', '5月', '6月'],
  registeredUsers: [],
  activeUsers: [],
  orderCounts: []
})

const userTypeData = ref<{
  name: string
  value: number
}[]>([])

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

// 获取统计数据
const fetchStatsData = async () => {
  try {
    // 获取当前月份的日期范围
    const now = new Date();
    const currentYear = now.getFullYear();
    const currentMonth = now.getMonth() + 1;
    
    // 获取上月的日期范围
    const lastMonthDate = new Date(currentYear, currentMonth - 2, 1);
    const lastMonthYear = lastMonthDate.getFullYear();
    const lastMonth = lastMonthDate.getMonth() + 1;
    
    // 格式化日期字符串为YYYY-MM-dd格式
    const formatDate = (year: number, month: number, day: number) => {
      return `${year}-${month.toString().padStart(2, '0')}-${day.toString().padStart(2, '0')}`;
    };
    
    // 获取当月第一天和最后一天
    const currentMonthStart = formatDate(currentYear, currentMonth, 1);
    const currentMonthEnd = formatDate(currentYear, currentMonth, new Date(currentYear, currentMonth, 0).getDate());
    
    // 获取上月第一天和最后一天
    const lastMonthStart = formatDate(lastMonthYear, lastMonth, 1);
    const lastMonthEnd = formatDate(lastMonthYear, lastMonth, new Date(lastMonthYear, lastMonth, 0).getDate());
    
    // 获取用户总数（当月）
    const userResponse = await userAPI.getUserList({
      page: 1, 
      pageSize: 1,
      start_date: currentMonthStart,
      end_date: currentMonthEnd
    });
    const totalUsers = userResponse.data.total;

    // 获取上个月用户总数
    const lastMonthUserResponse = await userAPI.getUserList({
      page: 1, 
      pageSize: 1,
      start_date: lastMonthStart,
      end_date: lastMonthEnd
    });
    const lastMonthUsers = lastMonthUserResponse.data.total;
    const userGrowth = lastMonthUsers > 0 ? 
      ((totalUsers - lastMonthUsers) / lastMonthUsers * 100).toFixed(1) : '0';

    // 获取课程总数（当月）
    const courseResponse = await courseAPI.getCourseList({ page: 1, pageSize: 1 });
    const totalCourses = courseResponse.data.total;

    // 获取上个月课程总数
    // 使用类型断言来传递额外的日期参数
    const lastMonthCourseResponse = await courseAPI.getCourseList({
      page: 1, 
      pageSize: 1,
      start_date: lastMonthStart,
      end_date: lastMonthEnd
    } as any);
    const lastMonthCourses = lastMonthCourseResponse.data.total;
    const courseGrowth = lastMonthCourses > 0 ? 
      ((totalCourses - lastMonthCourses) / lastMonthCourses * 100).toFixed(1) : '0';

    // 获取订单总数和总交易额（当月）
    // 使用类型断言来传递订单状态参数
    const orderResponse = await orderAPI.getOrderList({
      page: 1, 
      pageSize: 1000,
      status: OrderStatus.PAID // 只统计已支付的订单
    } as any);
    const totalOrders = orderResponse.data.total;
    const totalRevenueValue = orderResponse.data.list.reduce((sum: number, order: ApiOrder) => {
      return sum + order.items.reduce((itemSum: number, item: any) => {
        return itemSum + (item.price * item.quantity);
      }, 0);
    }, 0);
    const totalRevenue = `¥${totalRevenueValue.toLocaleString()}`;

    // 获取上个月订单总数和总交易额
    // 使用类型断言来传递额外的参数
    const lastMonthOrderResponse = await orderAPI.getOrderList({
      page: 1, 
      pageSize: 1000,
      status: OrderStatus.PAID,
      start_date: lastMonthStart,
      end_date: lastMonthEnd
    } as any);
    const lastMonthOrders = lastMonthOrderResponse.data.total;
    const lastMonthRevenueValue = lastMonthOrderResponse.data.list.reduce((sum: number, order: ApiOrder) => {
      return sum + order.items.reduce((itemSum: number, item: any) => {
        return itemSum + (item.price * item.quantity);
      }, 0);
    }, 0);
    
    const revenueGrowth = lastMonthRevenueValue > 0 ? 
      ((totalRevenueValue - lastMonthRevenueValue) / lastMonthRevenueValue * 100).toFixed(1) : '0';
    const orderGrowth = lastMonthOrders > 0 ? 
      ((totalOrders - lastMonthOrders) / lastMonthOrders * 100).toFixed(1) : '0';

    // 更新统计数据
    stats.totalUsers = totalUsers;
    stats.userGrowth = parseFloat(userGrowth);
    stats.totalCourses = totalCourses;
    stats.courseGrowth = parseFloat(courseGrowth);
    stats.totalOrders = totalOrders;
    stats.orderGrowth = parseFloat(orderGrowth);
    stats.totalRevenue = totalRevenue;
    stats.revenueGrowth = parseFloat(revenueGrowth);
  } catch (error) {
    ElMessage.error('获取统计数据失败')
    console.error('Failed to fetch stats data:', error)
  }
}

// 获取最近订单数据
const fetchRecentOrders = async () => {
  try {
    const response = await orderAPI.getOrderList({ page: 1, pageSize: 5 })
    const orders = response.data.list

    // 格式化订单数据
    const formattedOrders: Order[] = await Promise.all(orders.map(async (order: ApiOrder) => {
      // 获取课程信息
      const courseResponse = await courseAPI.getCourseDetail(order.items[0].course_id)
      const course = courseResponse.data as Course

      // 获取学生信息
      const studentResponse = await userAPI.getUserInfo(order.user_id)
      const student = studentResponse.data

      // 获取教师信息
      const teacherResponse = await userAPI.getTeacherInfo(course.teacher_id)
      const teacher = teacherResponse.data

      return {
        id: order.order_no,
        courseName: course.title,
        studentName: student.real_name || student.username,
        teacherName: teacher.real_name,
        amount: `¥${(order.items[0].price * order.items[0].quantity).toFixed(2)}`,
        status: order.status === 'paid' ? 2 : order.status === 'completed' ? 4 : order.status === 'cancelled' ? 5 : order.status === 'confirmed' ? 3 : 1,
        createTime: order.created_at
      }
    }))

    recentOrders.value = formattedOrders
  } catch (error) {
    ElMessage.error('获取最近订单失败')
    console.error('Failed to fetch recent orders:', error)
  }
}

// 获取图表数据
const fetchChartData = async () => {
  try {
    // 获取活跃度趋势数据
    // 生成最近6个月的月份名称
    const now = new Date();
    const months = [];
    const registeredUsers = [];
    const activeUsers = [];
    const orderCounts = [];
    
    // 获取过去6个月的数据
    for (let i = 5; i >= 0; i--) {
      const date = new Date(now.getFullYear(), now.getMonth() - i, 1);
      const year = date.getFullYear();
      const month = date.getMonth() + 1;
      const monthName = `${month}月`;
      
      const monthStart = `${year}-${month.toString().padStart(2, '0')}-01`;
      const monthEnd = `${year}-${month.toString().padStart(2, '0')}-${new Date(year, month, 0).getDate()}`;
      
      // 获取当月注册用户数
      // 使用类型断言来传递额外的日期参数
      const userResponse = await userAPI.getUserList({
        page: 1, 
        pageSize: 1,
        start_date: monthStart,
        end_date: monthEnd
      } as any);
      
      // 获取当月活跃用户数（这里简化处理，实际可能需要特定API）
      // 假设活跃用户是指在当月有登录记录的用户
      // 注意：这里可能需要实际的活跃用户API，当前使用模拟数据
      const activeUserCount = Math.floor(userResponse.data.total * 0.3);
      
      // 获取当月订单数
      // 使用类型断言来传递额外的日期参数
      const orderResponse = await orderAPI.getOrderList({
        page: 1, 
        pageSize: 1,
        start_date: monthStart,
        end_date: monthEnd
      } as any);
      
      months.push(monthName);
      registeredUsers.push(userResponse.data.total);
      activeUsers.push(activeUserCount);
      orderCounts.push(orderResponse.data.total);
    }
    
    activityData.value = {
      months,
      registeredUsers,
      activeUsers,
      orderCounts
    };

    // 获取用户类型分布数据
    const studentResponse = await userAPI.getUserList({ page: 1, pageSize: 1, role: 'student' })
    const teacherResponse = await userAPI.getUserList({ page: 1, pageSize: 1, role: 'teacher' })
    const adminResponse = await userAPI.getUserList({ page: 1, pageSize: 1, role: 'admin' })

    userTypeData.value = [
      { name: '学生', value: studentResponse.data.total },
      { name: '教师', value: teacherResponse.data.total },
      { name: '管理员', value: adminResponse.data.total }
    ]

    // 初始化图表
    initCharts()
  } catch (error) {
    ElMessage.error('获取图表数据失败')
    console.error('Failed to fetch chart data:', error)
  }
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
        data: activityData.value.months
      },
      yAxis: {
        type: 'value'
      },
      series: [
        {
          name: '注册用户',
          type: 'line',
          data: activityData.value.registeredUsers
        },
        {
          name: '活跃用户',
          type: 'line',
          data: activityData.value.activeUsers
        },
        {
          name: '订单数量',
          type: 'line',
          data: activityData.value.orderCounts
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
          data: userTypeData.value
        }
      ]
    })

    // 响应式调整
    window.addEventListener('resize', () => {
      userTypeChart.resize()
    })
  }
}

// 组件挂载时获取数据并初始化图表
onMounted(async () => {
  await fetchStatsData()
  await fetchRecentOrders()
  await fetchChartData()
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
.icon-notebook,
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