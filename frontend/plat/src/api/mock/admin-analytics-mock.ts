/**
 * 管理员数据分析页面模拟数据服务
 */

// 延迟函数
export const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

// 统计数据接口
export interface AdminAnalyticsStats {
  totalUsers: number;         // 总用户数
  studentCount: number;       // 学生数
  teacherCount: number;       // 教师数
  courseCount: number;        // 课程数
  orderCount: number;         // 订单数
  revenue: number;            // 总收入
  activeStudents: number;     // 活跃学生数
  completionRate: number;     // 平均课程完成率
  userGrowth: number;         // 用户增长率
  courseGrowth: number;       // 课程增长率
  revenueGrowth: number;      // 收入增长率
}

// 平台活跃度数据接口
export interface ActivityData {
  date: string;               // 日期
  users: number;              // 活跃用户数
  courses: number;            // 新增课程数
  orders: number;             // 订单数
}

// 课程分类分布数据接口
export interface CategoryDistribution {
  name: string;               // 分类名称
  value: number;              // 数量
}

// 收入趋势数据接口
export interface RevenueTrend {
  month: string;              // 月份
  revenue: number;            // 收入金额
}

// 学生活跃度排名接口
export interface StudentActivityRank {
  rank: number;               // 排名
  name: string;               // 学生姓名
  id: string;                 // 学生ID
  courses: number;            // 课程数
  progress: number;           // 平均完成进度
  lastActive: string;         // 最后活跃时间
}

// 教师活跃度排名接口
export interface TeacherActivityRank {
  rank: number;               // 排名
  name: string;               // 教师姓名
  id: string;                 // 教师ID
  courses: number;            // 课程数
  students: number;           // 学生数
  rating: number;             // 评分
}

// 数据分析响应接口
export interface AnalyticsResponse {
  stats: AdminAnalyticsStats;
  activityData: ActivityData[];
  categoryDistribution: CategoryDistribution[];
  revenueTrend: RevenueTrend[];
  studentActivity: StudentActivityRank[];
  teacherActivity: TeacherActivityRank[];
}

// 生成过去30天的日期数组
const generateDates = (days: number = 30): string[] => {
  const dates: string[] = [];
  const today = new Date();
  
  for (let i = days - 1; i >= 0; i--) {
    const date = new Date(today);
    date.setDate(today.getDate() - i);
    dates.push(date.toISOString().split('T')[0]);
  }
  
  return dates;
};

// 生成随机数，确保在范围内并保留两位小数
const randomInRange = (min: number, max: number, decimals: number = 0): number => {
  const value = Math.random() * (max - min) + min;
  return decimals > 0 ? parseFloat(value.toFixed(decimals)) : Math.floor(value);
};

// 生成月份数组
const generateMonths = (months: number = 6): string[] => {
  const monthNames = ['一月', '二月', '三月', '四月', '五月', '六月', '七月', '八月', '九月', '十月', '十一月', '十二月'];
  const result: string[] = [];
  const now = new Date();
  
  for (let i = months - 1; i >= 0; i--) {
    const date = new Date(now.getFullYear(), now.getMonth() - i, 1);
    result.push(monthNames[date.getMonth()]);
  }
  
  return result;
};

// 模拟统计数据
const mockStats: AdminAnalyticsStats = {
  totalUsers: 1580,
  studentCount: 1240,
  teacherCount: 340,
  courseCount: 320,
  orderCount: 2850,
  revenue: 425000,
  activeStudents: 850,
  completionRate: 72.5,
  userGrowth: 12.8,
  courseGrowth: 8.5,
  revenueGrowth: 15.3
};

// 模拟平台活跃度数据
const generateActivityData = (): ActivityData[] => {
  const dates = generateDates(30);
  return dates.map(date => ({
    date,
    users: randomInRange(450, 600),
    courses: randomInRange(5, 15),
    orders: randomInRange(60, 120)
  }));
};

// 模拟课程分类分布数据
const mockCategoryDistribution: CategoryDistribution[] = [
  { name: '数学', value: 28 },
  { name: '英语', value: 25 },
  { name: '物理', value: 15 },
  { name: '化学', value: 12 },
  { name: '生物', value: 10 },
  { name: '其他', value: 10 }
];

// 模拟收入趋势数据
const generateRevenueTrend = (): RevenueTrend[] => {
  const months = generateMonths(6);
  let prevRevenue = 50000;
  
  return months.map(month => {
    // 随机增长5%-15%
    const growthRate = randomInRange(0.05, 0.15, 2);
    prevRevenue = Math.floor(prevRevenue * (1 + growthRate));
    return {
      month,
      revenue: prevRevenue
    };
  });
};

// 模拟学生活跃度排名数据
const mockStudentActivity: StudentActivityRank[] = [
  { rank: 1, name: '张明', id: '2023001', courses: 8, progress: 92.5, lastActive: '2024-01-20 19:30' },
  { rank: 2, name: '李华', id: '2023002', courses: 6, progress: 88.3, lastActive: '2024-01-20 15:45' },
  { rank: 3, name: '王芳', id: '2023003', courses: 7, progress: 85.7, lastActive: '2024-01-19 21:10' },
  { rank: 4, name: '赵强', id: '2023004', courses: 5, progress: 82.9, lastActive: '2024-01-20 10:25' },
  { rank: 5, name: '陈静', id: '2023005', courses: 6, progress: 80.4, lastActive: '2024-01-20 14:30' },
  { rank: 6, name: '刘阳', id: '2023006', courses: 4, progress: 78.6, lastActive: '2024-01-19 18:20' },
  { rank: 7, name: '黄婷', id: '2023007', courses: 5, progress: 77.2, lastActive: '2024-01-19 16:15' },
  { rank: 8, name: '周杰', id: '2023008', courses: 4, progress: 75.8, lastActive: '2024-01-20 09:30' }
];

// 模拟教师活跃度排名数据
const mockTeacherActivity: TeacherActivityRank[] = [
  { rank: 1, name: '王老师', id: 'T2023001', courses: 12, students: 48, rating: 4.9 },
  { rank: 2, name: '李老师', id: 'T2023002', courses: 10, students: 42, rating: 4.8 },
  { rank: 3, name: '张老师', id: 'T2023003', courses: 9, students: 36, rating: 4.7 },
  { rank: 4, name: '刘老师', id: 'T2023004', courses: 8, students: 32, rating: 4.7 },
  { rank: 5, name: '陈老师', id: 'T2023005', courses: 7, students: 28, rating: 4.6 },
  { rank: 6, name: '赵老师', id: 'T2023006', courses: 6, students: 24, rating: 4.5 },
  { rank: 7, name: '黄老师', id: 'T2023007', courses: 6, students: 22, rating: 4.5 },
  { rank: 8, name: '周老师', id: 'T2023008', courses: 5, students: 20, rating: 4.4 }
];

// 模拟API服务
export const adminAnalyticsMockAPI = {
  // 获取数据分析数据
  getAnalyticsData: async (_params: { timeRange?: string } = {}): Promise<AnalyticsResponse> => {
    await delay(800); // 模拟网络延迟
    
    return {
      stats: mockStats,
      activityData: generateActivityData(),
      categoryDistribution: mockCategoryDistribution,
      revenueTrend: generateRevenueTrend(),
      studentActivity: mockStudentActivity,
      teacherActivity: mockTeacherActivity
    };
  },
  
  // 获取统计数据
  getStats: async (): Promise<AdminAnalyticsStats> => {
    await delay(500);
    return mockStats;
  },
  
  // 获取平台活跃度数据
  getActivityData: async (_days: number = 30): Promise<ActivityData[]> => {
    await delay(600);
    return generateActivityData();
  },
  
  // 获取收入趋势数据
  getRevenueTrend: async (_months: number = 6): Promise<RevenueTrend[]> => {
    await delay(700);
    return generateRevenueTrend();
  },
  
  // 获取学生活跃度排名
  getStudentActivityRank: async (): Promise<StudentActivityRank[]> => {
    await delay(500);
    return mockStudentActivity;
  },
  
  // 获取教师活跃度排名
  getTeacherActivityRank: async (): Promise<TeacherActivityRank[]> => {
    await delay(500);
    return mockTeacherActivity;
  }
};

export default adminAnalyticsMockAPI;