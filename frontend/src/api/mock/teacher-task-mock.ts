// 教师任务管理模拟数据

// 任务列表模拟数据
export const mockTasks = [
  {
    id: 1,
    title: '高一数学函数专题辅导',
    subject: '数学',
    grade: '高一',
    price: { amount: 200, unit: 'per_hour' },
    status: 'active',
    applications_count: 5,
    created_at: '2024-01-10 14:30:00'
  },
  {
    id: 2,
    title: '英语口语提高训练',
    subject: '英语',
    grade: '高一',
    price: { amount: 250, unit: 'per_hour' },
    status: 'in_progress',
    applications_count: 2,
    created_at: '2024-01-08 09:15:00'
  },
  {
    id: 3,
    title: '物理力学专项辅导',
    subject: '物理',
    grade: '高三',
    price: { amount: 220, unit: 'per_hour' },
    status: 'completed',
    applications_count: 3,
    created_at: '2024-01-05 16:45:00'
  },
  {
    id: 4,
    title: '初中化学基础课程',
    subject: '化学',
    grade: '初三',
    price: { amount: 180, unit: 'per_hour' },
    status: 'paused',
    applications_count: 1,
    created_at: '2024-01-12 10:20:00'
  },
  {
    id: 5,
    title: '高中生物遗传学精讲',
    subject: '生物',
    grade: '高二',
    price: { amount: 190, unit: 'per_hour' },
    status: 'active',
    applications_count: 8,
    created_at: '2024-01-11 15:30:00'
  }
];

// 任务报名申请模拟数据
export const mockApplications = [
  {
    id: 1,
    task_id: 1,
    applicant_id: 1001,
    applicant_type: 'student',
    message: '老师您好，我对您的数学辅导很感兴趣，希望能提高我的函数成绩。',
    price_offer: 180,
    status: 'pending',
    created_at: '2024-01-11 09:00:00',
    applicant: {
      id: 1001,
      display_name: '张三',
      avatar: 'https://picsum.photos/200/200?random=1',
      student_id: '2023001'
    }
  },
  {
    id: 2,
    task_id: 1,
    applicant_id: 1002,
    applicant_type: 'student',
    message: '我需要在高考前提高数学成绩，希望老师能给予指导。',
    price_offer: null,
    status: 'pending',
    created_at: '2024-01-11 10:30:00',
    applicant: {
      id: 1002,
      display_name: '李四',
      avatar: 'https://picsum.photos/200/200?random=2',
      student_id: '2023002'
    }
  },
  {
    id: 3,
    task_id: 2,
    applicant_id: 1003,
    applicant_type: 'student',
    message: '英语口语是我的弱项，希望能得到老师的专业指导。',
    price_offer: 220,
    status: 'accepted',
    created_at: '2024-01-09 14:15:00',
    applicant: {
      id: 1003,
      display_name: '王五',
      avatar: 'https://picsum.photos/200/200?random=3',
      student_id: '2023003'
    }
  }
];

// 任务统计模拟数据
export const mockTaskStats = {
  total: 10,
  active: 5,
  inProgress: 3,
  completed: 2
};

// 模拟API函数
export const teacherTaskAPI = {
  // 获取任务列表
  getTaskList: (params: {
    page: number;
    pageSize: number;
    keyword?: string;
    status?: string;
    subject?: string;
  }) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        let filteredTasks = [...mockTasks];
        
        // 根据关键词筛选
        if (params.keyword) {
          filteredTasks = filteredTasks.filter(task => 
            task.title.includes(params.keyword!) ||
            task.subject.includes(params.keyword!)
          );
        }
        
        // 根据状态筛选
        if (params.status) {
          filteredTasks = filteredTasks.filter(task => task.status === params.status);
        }
        
        // 根据学科筛选
        if (params.subject) {
          filteredTasks = filteredTasks.filter(task => task.subject === params.subject);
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

  // 获取任务报名申请
  getApplications: (taskId: number) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        const applications = mockApplications.filter(app => app.task_id === taskId);
        resolve({
          code: 200,
          data: applications
        });
      }, 500);
    });
  },

  // 更新任务状态
  updateTaskStatus: (_taskId: number, _status: string, _reason?: string) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        // 模拟更新成功
        resolve({
          code: 200,
          message: '任务状态更新成功'
        });
      }, 500);
    });
  },

  // 删除任务
  deleteTask: (_taskId: number) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        resolve({
          code: 200,
          message: '任务删除成功'
        });
      }, 500);
    });
  },

  // 处理报名申请
  handleApplication: (_applicationId: number, action: 'accept' | 'reject', _message?: string) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        resolve({
          code: 200,
          message: `申请${action === 'accept' ? '接受' : '拒绝'}成功`
        });
      }, 500);
    });
  },
  
  // 创建任务
  createTask: (data: any) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        const newTask = {
          id: mockTasks.length + 1,
          ...data,
          applications_count: 0,
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString(),
          user: {
            id: 1,
            username: 'teacher_zhang',
            nickname: '张老师',
            role: 'teacher'
          }
        };
        mockTasks.push(newTask);
        resolve({
          code: 200,
          data: newTask,
          message: '任务创建成功'
        });
      }, 500);
    });
  },
  
  // 更新任务
  updateTask: (id: number, data: any) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        const taskIndex = mockTasks.findIndex(task => task.id === id);
        if (taskIndex !== -1) {
          mockTasks[taskIndex] = {
            ...mockTasks[taskIndex],
            ...data,
            updated_at: new Date().toISOString()
          };
          resolve({
            code: 200,
            data: mockTasks[taskIndex],
            message: '任务更新成功'
          });
        } else {
          resolve({
            code: 404,
            message: '任务不存在'
          });
        }
      }, 500);
    });
  },
  
  // 获取任务详情
  getTaskDetail: (id: number) => {
    return new Promise((resolve) => {
      setTimeout(() => {
        const task = mockTasks.find(task => task.id === id);
        if (task) {
          resolve({
            code: 200,
            data: task
          });
        } else {
          resolve({
            code: 404,
            message: '任务不存在'
          });
        }
      }, 500);
    });
  }
};

export default teacherTaskAPI;