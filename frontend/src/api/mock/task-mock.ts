// 任务模拟数据
import { ref } from 'vue';

// 模拟任务详情数据
const mockTask = {
  id: 1,
  user_id: 101,
  task_type: 'tutoring_request',
  title: '高中数学函数与导数一对一辅导',
  description: '需要高中数学辅导，重点是函数和导数部分，希望老师有丰富的教学经验，能够针对高考进行系统辅导。我们希望老师能够制定个性化的学习计划，根据学生的实际情况进行针对性教学，帮助学生建立清晰的数学思维，掌握解题技巧，提高学习成绩。\n\n具体内容包括：\n1. 函数的概念、性质及应用\n2. 导数的定义、计算及应用\n3. 函数与导数的综合应用\n4. 高考常见题型解析\n5. 解题技巧和方法指导\n\n希望老师有耐心、责任心强，能够与学生良好沟通，激发学习兴趣。',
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
  requirements: '有高中数学教学经验，熟悉高考考点，能够制定个性化教学计划，有良好的沟通能力和教学方法。',
  status: 'active',
  applications_count: 12,
  created_at: '2024-01-15T10:30:00Z',
  updated_at: '2024-01-15T10:30:00Z',
  user: {
    id: 101,
    name: '张先生',
    avatar: 'https://dummyimage.com/40x40/cccccc/666666.png&text=张'
  }
};

// 模拟相关任务数据
const mockRelatedTasks = [
  {
    id: 3,
    title: '高中数学三角函数专题辅导',
    subject: '数学',
    grade: '高二',
    price: {
      amount: 190,
      unit: 'per_hour'
    }
  },
  {
    id: 6,
    title: '高中数学立体几何一对一辅导',
    subject: '数学',
    grade: '高二',
    price: {
      amount: 210,
      unit: 'per_hour'
    }
  },
  {
    id: 7,
    title: '高中数学数列与不等式专项训练',
    subject: '数学',
    grade: '高二',
    price: {
      amount: 200,
      unit: 'per_hour'
    }
  }
];

// 获取任务详情的模拟函数
export const getTaskDetail = (taskId: number) => {
  // 模拟异步请求
  return new Promise((resolve) => {
    setTimeout(() => {
      // 实际项目中应该根据taskId筛选数据
      resolve(mockTask);
    }, 500);
  });
};

// 获取相关任务的模拟函数
export const getRelatedTasks = () => {
  // 模拟异步请求
  return new Promise((resolve) => {
    setTimeout(() => {
      resolve(mockRelatedTasks);
    }, 500);
  });
};

// 申请任务的模拟函数
export const applyForTask = (taskId: number) => {
  return new Promise((resolve) => {
    setTimeout(() => {
      resolve({
        success: true,
        message: '申请成功'
      });
    }, 500);
  });
};

// 联系发布者的模拟函数
export const contactPublisher = (userId: number) => {
  return new Promise((resolve) => {
    setTimeout(() => {
      resolve({
        success: true,
        message: '已发送联系请求'
      });
    }, 500);
  });
};