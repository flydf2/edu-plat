// 任务广场模拟数据

// 任务类型枚举
export type TaskType = 'tutoring_request' | 'teaching_offer';

// 任务状态枚举
export type TaskStatus = 'active' | 'paused' | 'completed' | 'cancelled';

// 价格单位枚举
export type PriceUnit = 'per_hour' | 'per_session' | 'total';

// 频率枚举
export type ScheduleFrequency = 'weekly' | 'twice_weekly' | 'flexible' | 'daily';

// 任务数据结构
export interface Task {
  id: number;
  user_id: number;
  task_type: TaskType;
  title: string;
  description: string;
  subject: string;
  grade: string;
  location: {
    address: string;
    latitude: number;
    longitude: number;
  };
  schedule: {
    start_date: string;
    end_date: string;
    duration: number;
    frequency: ScheduleFrequency;
    preferred_times: string[];
  };
  price: {
    amount: number;
    unit: PriceUnit;
  };
  student_count: number;
  requirements: string;
  status: TaskStatus;
  applications_count: number;
  created_at: string;
  updated_at: string;
  user: {
    id: number;
    name: string;
    avatar: string;
  };
}

// 热门任务数据结构
export interface PopularTask {
  id: number;
  title: string;
  price: {
    amount: number;
    unit: PriceUnit;
  };
  rank: number;
}

// 任务统计数据结构
export interface TaskStats {
  total: number;
  active: number;
  newToday: number;
}

// 模拟任务数据
export const mockTasks: Task[] = [
  {
    id: 1,
    user_id: 101,
    task_type: 'tutoring_request',
    title: '高中数学函数与导数一对一辅导',
    description: '需要高中数学辅导，重点是函数和导数部分，希望老师有丰富的教学经验，能够针对高考进行系统辅导。',
    subject: '数学',
    grade: '高二',
    location: {
      address: '北京市朝阳区建国路88号',
      latitude: 39.9042,
      longitude: 116.4074
    },
    schedule: {
      start_date: '2024-01-01',
      end_date: '2024-06-30',
      duration: 120,
      frequency: 'weekly',
      preferred_times: ['周六下午', '周日上午']
    },
    price: {
      amount: 200,
      unit: 'per_hour'
    },
    student_count: 1,
    requirements: '有高中数学教学经验，熟悉高考考点',
    status: 'active',
    applications_count: 12,
    created_at: '2024-01-15T10:30:00Z',
    updated_at: '2024-01-15T10:30:00Z',
    user: {
      id: 101,
      name: '张先生',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=张'
    }
  },
  {
    id: 2,
    user_id: 102,
    task_type: 'teaching_offer',
    title: '英语外教一对一课程',
    description: '英国伦敦大学语言学硕士，5年教学经验，提供专业英语口语和听力训练，适合准备出国留学或提高英语实用能力的学生。',
    subject: '英语',
    grade: '高中',
    location: {
      address: '北京市海淀区中关村大街1号',
      latitude: 39.9847,
      longitude: 116.3055
    },
    schedule: {
      start_date: '2024-01-01',
      end_date: '2024-12-31',
      duration: 60,
      frequency: 'flexible',
      preferred_times: ['周一至周五晚上', '周末全天']
    },
    price: {
      amount: 350,
      unit: 'per_hour'
    },
    student_count: 1,
    requirements: '有一定英语基础，能够进行简单对话',
    status: 'active',
    applications_count: 23,
    created_at: '2024-01-14T14:20:00Z',
    updated_at: '2024-01-14T14:20:00Z',
    user: {
      id: 102,
      name: 'Emma Johnson',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=E'
    }
  },
  {
    id: 3,
    user_id: 103,
    task_type: 'tutoring_request',
    title: '初中物理力学部分补课',
    description: '孩子上初二，物理力学部分学习有困难，希望找一位有耐心的老师进行一对一辅导，帮助孩子建立物理思维。',
    subject: '物理',
    grade: '初二',
    location: {
      address: '上海市浦东新区陆家嘴环路1000号',
      latitude: 31.2304,
      longitude: 121.5090
    },
    schedule: {
      start_date: '2024-01-20',
      end_date: '2024-03-20',
      duration: 90,
      frequency: 'twice_weekly',
      preferred_times: ['周二、周四晚上']
    },
    price: {
      amount: 150,
      unit: 'per_hour'
    },
    student_count: 1,
    requirements: '有初中物理教学经验，善于与孩子沟通',
    status: 'active',
    applications_count: 8,
    created_at: '2024-01-13T09:15:00Z',
    updated_at: '2024-01-13T09:15:00Z',
    user: {
      id: 103,
      name: '李女士',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=李'
    }
  },
  {
    id: 4,
    user_id: 104,
    task_type: 'teaching_offer',
    title: '高考语文作文专项辅导',
    description: '重点高中语文教师，10年教学经验，专注高考语文作文提分，熟悉高考作文评分标准和命题规律，帮助学生快速提高作文水平。',
    subject: '语文',
    grade: '高三',
    location: {
      address: '广州市天河区天河路385号',
      latitude: 23.1300,
      longitude: 113.3317
    },
    schedule: {
      start_date: '2024-01-01',
      end_date: '2024-06-01',
      duration: 120,
      frequency: 'weekly',
      preferred_times: ['周日上午']
    },
    price: {
      amount: 220,
      unit: 'per_hour'
    },
    student_count: 4,
    requirements: '高三学生，有一定语文基础',
    status: 'active',
    applications_count: 16,
    created_at: '2024-01-12T16:45:00Z',
    updated_at: '2024-01-12T16:45:00Z',
    user: {
      id: 104,
      name: '王老师',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=王'
    }
  },
  {
    id: 5,
    user_id: 105,
    task_type: 'tutoring_request',
    title: '小学奥数思维训练',
    description: '孩子小学五年级，对数学有浓厚兴趣，希望学习奥数，培养数学思维能力和解题技巧。',
    subject: '数学',
    grade: '五年级',
    location: {
      address: '深圳市南山区科技园南区',
      latitude: 22.5431,
      longitude: 113.9411
    },
    schedule: {
      start_date: '2024-02-01',
      end_date: '2024-07-01',
      duration: 60,
      frequency: 'weekly',
      preferred_times: ['周六上午']
    },
    price: {
      amount: 180,
      unit: 'per_hour'
    },
    student_count: 1,
    requirements: '有奥数教学经验，能够激发孩子学习兴趣',
    status: 'active',
    applications_count: 9,
    created_at: '2024-01-11T11:20:00Z',
    updated_at: '2024-01-11T11:20:00Z',
    user: {
      id: 105,
      name: '刘先生',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=刘'
    }
  },
  {
    id: 6,
    user_id: 106,
    task_type: 'teaching_offer',
    title: '化学实验技能强化训练',
    description: '化学专业硕士，重点中学化学教师，提供化学实验技能强化训练，包括实验操作、实验设计、实验报告撰写等。',
    subject: '化学',
    grade: '高中',
    location: {
      address: '杭州市西湖区文三路478号',
      latitude: 30.2741,
      longitude: 120.1551
    },
    schedule: {
      start_date: '2024-01-15',
      end_date: '2024-06-15',
      duration: 90,
      frequency: 'weekly',
      preferred_times: ['周六下午']
    },
    price: {
      amount: 280,
      unit: 'per_hour'
    },
    student_count: 2,
    requirements: '高中化学基础，对实验感兴趣',
    status: 'active',
    applications_count: 7,
    created_at: '2024-01-10T13:30:00Z',
    updated_at: '2024-01-10T13:30:00Z',
    user: {
      id: 106,
      name: '陈老师',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=陈'
    }
  },
  {
    id: 7,
    user_id: 107,
    task_type: 'tutoring_request',
    title: '初中英语语法系统学习',
    description: '初二学生，英语语法基础薄弱，希望系统学习英语语法，提高英语成绩。',
    subject: '英语',
    grade: '初二',
    location: {
      address: '成都市高新区天府大道中段',
      latitude: 30.5728,
      longitude: 104.0668
    },
    schedule: {
      start_date: '2024-01-25',
      end_date: '2024-05-25',
      duration: 90,
      frequency: 'twice_weekly',
      preferred_times: ['周三、周五晚上']
    },
    price: {
      amount: 120,
      unit: 'per_hour'
    },
    student_count: 1,
    requirements: '有初中英语教学经验，耐心细致',
    status: 'active',
    applications_count: 11,
    created_at: '2024-01-09T16:45:00Z',
    updated_at: '2024-01-09T16:45:00Z',
    user: {
      id: 107,
      name: '赵女士',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=赵'
    }
  },
  {
    id: 8,
    user_id: 108,
    task_type: 'teaching_offer',
    title: '生物竞赛培训',
    description: '生物竞赛金牌教练，10年竞赛培训经验，提供生物竞赛系统培训，包括知识点梳理、解题技巧、竞赛策略等。',
    subject: '生物',
    grade: '高中',
    location: {
      address: '南京市鼓楼区中山路268号',
      latitude: 32.0603,
      longitude: 118.7969
    },
    schedule: {
      start_date: '2024-01-10',
      end_date: '2024-05-10',
      duration: 120,
      frequency: 'twice_weekly',
      preferred_times: ['周二、周四晚上']
    },
    price: {
      amount: 320,
      unit: 'per_hour'
    },
    student_count: 3,
    requirements: '高中生物基础好，有志于参加生物竞赛',
    status: 'active',
    applications_count: 14,
    created_at: '2024-01-08T10:15:00Z',
    updated_at: '2024-01-08T10:15:00Z',
    user: {
      id: 108,
      name: '周老师',
      avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=周'
    }
  }
];

// 热门任务模拟数据
export const mockPopularTasks: PopularTask[] = [
  { id: 2, title: '英语外教一对一课程', price: { amount: 350, unit: 'per_hour' }, rank: 1 },
  { id: 1, title: '高中数学函数与导数一对一辅导', price: { amount: 200, unit: 'per_hour' }, rank: 2 },
  { id: 4, title: '高考语文作文专项辅导', price: { amount: 220, unit: 'per_hour' }, rank: 3 },
  { id: 8, title: '生物竞赛培训', price: { amount: 320, unit: 'per_hour' }, rank: 4 },
  { id: 5, title: '小学奥数思维训练', price: { amount: 180, unit: 'per_hour' }, rank: 5 }
];

// 任务统计模拟数据
export const mockTaskStats: TaskStats = {
  total: 150,
  active: 45,
  newToday: 8
};

// 模拟API函数
export const taskMarketAPI = {
  // 获取任务列表
  getTaskList: (params: {
    page: number;
    pageSize: number;
    keyword?: string;
    taskType?: TaskType;
    subject?: string;
    grade?: string;
    priceMin?: number;
    priceMax?: number;
    sortBy?: string;
  }) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        let filteredTasks = [...mockTasks];
        
        // 根据关键词筛选
        if (params.keyword) {
          const keyword = params.keyword.toLowerCase();
          filteredTasks = filteredTasks.filter(task => 
            task.title.toLowerCase().includes(keyword) || 
            task.description.toLowerCase().includes(keyword)
          );
        }
        
        // 根据任务类型筛选
        if (params.taskType) {
          filteredTasks = filteredTasks.filter(task => task.task_type === params.taskType);
        }
        
        // 根据学科筛选
        if (params.subject) {
          filteredTasks = filteredTasks.filter(task => task.subject === params.subject);
        }
        
        // 根据年级筛选
        if (params.grade) {
          filteredTasks = filteredTasks.filter(task => task.grade === params.grade);
        }
        
        // 根据价格范围筛选
        if (params.priceMin !== undefined && params.priceMin !== null && params.priceMin !== '') {
          filteredTasks = filteredTasks.filter(task => task.price.amount >= Number(params.priceMin));
        }
        if (params.priceMax !== undefined && params.priceMax !== null && params.priceMax !== '') {
          filteredTasks = filteredTasks.filter(task => task.price.amount <= Number(params.priceMax));
        }
        
        // 排序
        if (params.sortBy === 'price_asc') {
          filteredTasks.sort((a, b) => a.price.amount - b.price.amount);
        } else if (params.sortBy === 'price_desc') {
          filteredTasks.sort((a, b) => b.price.amount - a.price.amount);
        } else if (params.sortBy === 'applications_desc') {
          filteredTasks.sort((a, b) => b.applications_count - a.applications_count);
        } else {
          // 默认按创建时间倒序
          filteredTasks.sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime());
        }
        
        // 分页处理
        const startIndex = (params.page - 1) * params.pageSize;
        const endIndex = startIndex + params.pageSize;
        const paginatedTasks = filteredTasks.slice(startIndex, endIndex);
        
        resolve({
          code: 200,
          data: {
            list: paginatedTasks,
            total: filteredTasks.length
          }
        });
      }, 500);
    });
  },

  // 获取热门任务
  getPopularTasks: () => {
    return new Promise((resolve) => {
      setTimeout(() => {
        resolve({
          code: 200,
          data: mockPopularTasks
        });
      }, 300);
    });
  },

  // 获取任务统计
  getTaskListtats: () => {
    return new Promise((resolve) => {
      setTimeout(() => {
        resolve({
          code: 200,
          data: mockTaskStats
        });
      }, 200);
    });
  }
};

export default taskMarketAPI;