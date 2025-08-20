/**
 * 用户相关模拟API
 * 用于开发环境的模拟数据
 */
import type {
  GetUserListRequest,
  GetUserListResponse,
  GetUserDetailResponse,
  UpdateUserStatusRequest,
  UpdateUserStatusResponse,
  DeleteUserResponse,
  TeacherInfo,
  StudentInfo,
  TeacherCertificationDetails
} from '@/types/user';

// 模拟延迟函数
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

// 生成随机头像URL
const getRandomAvatar = (id: number) => `https://picsum.photos/seed/user${id}/200/200`;

// 模拟用户数据
const mockUsers = [
  {
    id: 1,
    username: 'admin',
    email: 'admin@example.com',
    phone: '13800138000',
    nickname: '系统管理员',
    title: '平台管理员',
    role: 'admin',
    real_name: '张三',
    avatar_url: getRandomAvatar(1),
    gender: 1,
    birth_date: '1990-01-01',
    status: 'active',
    created_at: '2023-01-01 00:00:00',
    updated_at: '2023-01-10 12:30:00'
  },
  {
    id: 2,
    username: 'teacher1',
    email: 'teacher1@example.com',
    phone: '13800138001',
    nickname: '王老师',
    title: '数学教师',
    role: 'teacher',
    real_name: '王数学',
    avatar_url: getRandomAvatar(2),
    gender: 1,
    birth_date: '1985-05-15',
    status: 'active',
    created_at: '2023-01-02 00:00:00',
    updated_at: '2023-01-15 15:20:00'
  },
  {
    id: 3,
    username: 'teacher2',
    email: 'teacher2@example.com',
    phone: '13800138002',
    nickname: '李老师',
    title: '英语教师',
    role: 'teacher',
    real_name: '李英语',
    avatar_url: getRandomAvatar(3),
    gender: 0,
    birth_date: '1988-08-20',
    status: 'pending',
    created_at: '2023-01-03 00:00:00',
    updated_at: '2023-01-20 09:45:00'
  },
  {
    id: 4,
    username: 'student1',
    email: 'student1@example.com',
    phone: '13800138003',
    nickname: '小明同学',
    title: '高中学生',
    role: 'student',
    real_name: '小明',
    avatar_url: getRandomAvatar(4),
    gender: 1,
    birth_date: '2005-03-10',
    status: 'active',
    created_at: '2023-01-04 00:00:00',
    updated_at: '2023-01-25 14:10:00'
  },
  {
    id: 5,
    username: 'student2',
    email: 'student2@example.com',
    phone: '13800138004',
    nickname: '小红同学',
    title: '初中学生',
    role: 'student',
    real_name: '小红',
    avatar_url: getRandomAvatar(5),
    gender: 0,
    birth_date: '2008-07-25',
    status: 'active',
    created_at: '2023-01-05 00:00:00',
    updated_at: '2023-01-30 11:20:00'
  },
  {
    id: 6,
    username: 'student3',
    email: 'student3@example.com',
    phone: '13800138005',
    nickname: '小李同学',
    title: '小学生',
    role: 'student',
    real_name: '小李',
    avatar_url: getRandomAvatar(6),
    gender: 1,
    birth_date: '2012-02-15',
    status: 'inactive',
    created_at: '2023-01-06 00:00:00',
    updated_at: '2023-02-05 16:30:00'
  }
];

// 模拟教师信息
const mockTeachers: TeacherInfo[] = [
  {
    id: 1,
    user_id: 2,
    real_name: '王数学',
    avatar_url: getRandomAvatar(2),
    education: '博士',
    major: '数学',
    university: '北京大学',
    experience_years: 8,
    subjects: ['数学', '物理'],
    certificate_urls: ['https://picsum.photos/seed/cert1/800/600'],
    introduction: '北京大学数学博士，8年教学经验，擅长高中数学和物理辅导。',
    hourly_rate: 300,
    location: '北京市',
    verification_status: 'approved',
    rating: 4.8,
    total_students: 120,
    total_hours: 500,
    created_at: '2023-01-02 00:00:00',
    updated_at: '2023-01-15 15:20:00'
  },
  {
    id: 2,
    user_id: 3,
    real_name: '李英语',
    avatar_url: getRandomAvatar(3),
    education: '硕士',
    major: '英语语言文学',
    university: '复旦大学',
    experience_years: 5,
    subjects: ['英语', '托福', '雅思'],
    certificate_urls: ['https://picsum.photos/seed/cert2/800/600'],
    introduction: '复旦大学英语硕士，5年教学经验，擅长英语听说读写全方位提升。',
    hourly_rate: 280,
    location: '上海市',
    verification_status: 'pending',
    rating: 0,
    total_students: 0,
    total_hours: 0,
    created_at: '2023-01-03 00:00:00',
    updated_at: '2023-01-20 09:45:00'
  }
];

// 模拟学生信息
const mockStudents: StudentInfo[] = [
  {
    id: 1,
    user_id: 4,
    real_name: '小明',
    avatar_url: getRandomAvatar(4),
    grade: '高中二年级',
    subjects: ['数学', '物理', '化学'],
    learning_goals: '提高理科成绩，备战高考',
    created_at: '2023-01-04 00:00:00',
    updated_at: '2023-01-25 14:10:00'
  },
  {
    id: 2,
    user_id: 5,
    real_name: '小红',
    avatar_url: getRandomAvatar(5),
    grade: '初中三年级',
    subjects: ['英语', '语文', '历史'],
    learning_goals: '提升文科综合能力',
    created_at: '2023-01-05 00:00:00',
    updated_at: '2023-01-30 11:20:00'
  },
  {
    id: 3,
    user_id: 6,
    real_name: '小李',
    avatar_url: getRandomAvatar(6),
    grade: '小学六年级',
    subjects: ['数学', '语文', '英语'],
    learning_goals: '基础巩固，培养学习兴趣',
    created_at: '2023-01-06 00:00:00',
    updated_at: '2023-02-05 16:30:00'
  }
];

// 模拟教师认证详情
const mockTeacherCertifications: TeacherCertificationDetails[] = [
  {
    id: 2,
    name: '李英语',
    email: 'teacher2@example.com',
    phone: '13800138002',
    idCard: '310104198808201234',
    education: '硕士',
    school: '复旦大学',
    major: '英语语言文学',
    graduationDate: '2015-06-30',
    subjects: ['英语', '托福', '雅思'],
    teachingExperience: '5年英语教学经验，曾在知名教育机构担任英语教师。',
    personalStatement: '热爱教育事业，善于激发学生学习兴趣，注重培养学生的实际应用能力。',
    certificates: [
      { name: '英语专业八级证书', url: 'https://picsum.photos/seed/cert3/800/600' },
      { name: '托福考试官方培训师证书', url: 'https://picsum.photos/seed/cert4/800/600' }
    ],
    applyTime: '2023-01-20 09:45:00',
    status: 'pending'
  }
];

// 模拟API实现
export const userAPIMock = {
  /**
   * 获取用户列表
   */
  getUserList: async (params: GetUserListRequest): Promise<GetUserListResponse> => {
    await delay(500);
    
    let filteredUsers = [...mockUsers];
    
    // 根据角色过滤
    if (params.role) {
      filteredUsers = filteredUsers.filter(user => user.role === params.role);
    }
    
    // 根据状态过滤
    if (params.status) {
      filteredUsers = filteredUsers.filter(user => user.status === params.status);
    }
    
    // 根据关键词搜索
    if (params.keyword) {
      const keyword = params.keyword.toLowerCase();
      filteredUsers = filteredUsers.filter(user => 
        user.username.toLowerCase().includes(keyword) ||
        user.email.toLowerCase().includes(keyword) ||
        user.phone?.includes(keyword) ||
        user.real_name?.toLowerCase().includes(keyword)
      );
    }
    
    // 根据用户名过滤
    if (params.username) {
      filteredUsers = filteredUsers.filter(user => 
        user.username.toLowerCase().includes(params.username!.toLowerCase())
      );
    }
    
    // 根据邮箱过滤
    if (params.email) {
      filteredUsers = filteredUsers.filter(user => 
        user.email.toLowerCase().includes(params.email!.toLowerCase())
      );
    }
    
    // 根据手机号过滤
    if (params.phone) {
      filteredUsers = filteredUsers.filter(user => 
        user.phone?.includes(params.phone!)
      );
    }
    
    // 根据日期范围过滤
    if (params.start_date) {
      filteredUsers = filteredUsers.filter(user => 
        user.created_at >= params.start_date!
      );
    }
    
    if (params.end_date) {
      filteredUsers = filteredUsers.filter(user => 
        user.created_at <= params.end_date!
      );
    }
    
    // 分页处理
    const total = filteredUsers.length;
    const page = params.page || 1;
    const pageSize = params.pageSize || 10;
    const startIndex = (page - 1) * pageSize;
    const paginatedUsers = filteredUsers.slice(startIndex, startIndex + pageSize);
    
    return {
      success: true,
      data: {
        list: paginatedUsers,
        total,
        page,
        size: pageSize
      }
    };
  },
  
  /**
   * 获取用户详情
   */
  getUserInfo: async (id: number): Promise<GetUserDetailResponse> => {
    await delay(300);
    
    const user = mockUsers.find(user => user.id === id);
    
    if (!user) {
      return {
        success: false,
        data: {} as any
      };
    }
    
    return {
      success: true,
      data: user
    };
  },
  
  /**
   * 更新用户状态
   */
  updateUserStatus: async (userId: number, data: UpdateUserStatusRequest): Promise<UpdateUserStatusResponse> => {
    await delay(300);
    
    const userIndex = mockUsers.findIndex(user => user.id === userId);
    
    if (userIndex === -1) {
      return {
        success: false,
        message: '用户不存在'
      };
    }
    
    mockUsers[userIndex].status = data.status;
    mockUsers[userIndex].updated_at = new Date().toLocaleString('zh-CN');
    
    return {
      success: true,
      message: '用户状态更新成功'
    };
  },
  
  /**
   * 删除用户
   */
  deleteUser: async (id: number): Promise<DeleteUserResponse> => {
    await delay(500);
    
    const userIndex = mockUsers.findIndex(user => user.id === id);
    
    if (userIndex === -1) {
      return {
        success: false,
        message: '用户不存在'
      };
    }
    
    // 不能删除管理员账号
    if (mockUsers[userIndex].role === 'admin') {
      return {
        success: false,
        message: '管理员账号不能删除'
      };
    }
    
    mockUsers.splice(userIndex, 1);
    
    // 同时删除相关的教师或学生信息
    const teacherIndex = mockTeachers.findIndex(teacher => teacher.user_id === id);
    if (teacherIndex !== -1) {
      mockTeachers.splice(teacherIndex, 1);
    }
    
    const studentIndex = mockStudents.findIndex(student => student.user_id === id);
    if (studentIndex !== -1) {
      mockStudents.splice(studentIndex, 1);
    }
    
    return {
      success: true,
      message: '用户删除成功'
    };
  },
  
  /**
   * 获取教师信息
   */
  getTeacherInfo: async (userId: number): Promise<{ success: boolean; data: TeacherInfo }> => {
    await delay(300);
    
    const teacher = mockTeachers.find(teacher => teacher.user_id === userId);
    
    if (!teacher) {
      return {
        success: false,
        data: {} as any
      };
    }
    
    return {
      success: true,
      data: teacher
    };
  },
  
  /**
   * 获取教师列表
   */
  getTeacherList: async (params: { page: number; pageSize: number; certification_status?: string }) => {
    await delay(500);
    
    let filteredTeachers = [...mockTeachers];
    
    // 根据认证状态过滤
    if (params.certification_status) {
      filteredTeachers = filteredTeachers.filter(
        teacher => teacher.verification_status === params.certification_status
      );
    }
    
    // 分页处理
    const total = filteredTeachers.length;
    const page = params.page || 1;
    const pageSize = params.pageSize || 10;
    const startIndex = (page - 1) * pageSize;
    const paginatedTeachers = filteredTeachers.slice(startIndex, startIndex + pageSize);
    
    return {
      success: true,
      data: {
        list: paginatedTeachers,
        total,
        page,
        size: pageSize
      }
    };
  },
  
  /**
   * 获取学生信息
   */
  getStudentInfo: async (userId: number): Promise<{ success: boolean; data: StudentInfo }> => {
    await delay(300);
    
    const student = mockStudents.find(student => student.user_id === userId);
    
    if (!student) {
      return {
        success: false,
        data: {} as any
      };
    }
    
    return {
      success: true,
      data: student
    };
  },
  
  /**
   * 获取学生列表
   */
  getStudentList: async (params: { page: number; pageSize: number; grade?: string }) => {
    await delay(500);
    
    let filteredStudents = [...mockStudents];
    
    // 根据年级过滤
    if (params.grade) {
      filteredStudents = filteredStudents.filter(student => 
        student.grade.includes(params.grade!)
      );
    }
    
    // 分页处理
    const total = filteredStudents.length;
    const page = params.page || 1;
    const pageSize = params.pageSize || 10;
    const startIndex = (page - 1) * pageSize;
    const paginatedStudents = filteredStudents.slice(startIndex, startIndex + pageSize);
    
    return {
      success: true,
      data: {
        list: paginatedStudents,
        total,
        page,
        size: pageSize
      }
    };
  },
  
  /**
   * 获取待审核教师认证申请列表
   */
  getPendingTeacherCertifications: async (params: { page: number; pageSize: number; query?: string }) => {
    await delay(500);
    
    let filteredCertifications = mockTeacherCertifications.filter(cert => cert.status === 'pending');
    
    // 根据查询关键词过滤
    if (params.query) {
      const query = params.query.toLowerCase();
      filteredCertifications = filteredCertifications.filter(cert => 
        cert.name.toLowerCase().includes(query) ||
        cert.email.toLowerCase().includes(query) ||
        cert.phone.includes(query)
      );
    }
    
    // 分页处理
    const total = filteredCertifications.length;
    const page = params.page || 1;
    const pageSize = params.pageSize || 10;
    const startIndex = (page - 1) * pageSize;
    const paginatedCertifications = filteredCertifications.slice(startIndex, startIndex + pageSize);
    
    // 转换为前端需要的格式
    const formattedCertifications = paginatedCertifications.map(cert => ({
      id: cert.id,
      name: cert.name,
      email: cert.email,
      phone: cert.phone,
      subjects: cert.subjects,
      applyTime: cert.applyTime,
      status: cert.status
    }));
    
    return {
      success: true,
      data: {
        items: formattedCertifications,
        total
      }
    };
  },
  
  /**
   * 获取教师认证详情
   */
  getTeacherCertificationDetails: async (teacherId: number): Promise<{ success: boolean; data: TeacherCertificationDetails }> => {
    await delay(300);
    
    const certification = mockTeacherCertifications.find(cert => cert.id === teacherId);
    
    if (!certification) {
      return {
        success: false,
        data: {} as any
      };
    }
    
    return {
      success: true,
      data: certification
    };
  },
  
  /**
   * 批准教师认证
   */
  approveTeacherCertification: async (teacherId: number): Promise<{ success: boolean; message: string }> => {
    await delay(500);
    
    const certificationIndex = mockTeacherCertifications.findIndex(cert => cert.id === teacherId);
    const teacherIndex = mockTeachers.findIndex(teacher => teacher.id === teacherId);
    const userIndex = mockUsers.findIndex(user => user.id === teacherId);
    
    if (certificationIndex === -1) {
      return {
        success: false,
        message: '认证申请不存在'
      };
    }
    
    // 更新认证状态
    mockTeacherCertifications[certificationIndex].status = 'approved';
    
    // 如果存在教师信息，也更新其认证状态
    if (teacherIndex !== -1) {
      mockTeachers[teacherIndex].verification_status = 'approved';
    }
    
    // 如果存在用户信息，更新其状态
    if (userIndex !== -1) {
      mockUsers[userIndex].status = 'active';
      mockUsers[userIndex].updated_at = new Date().toLocaleString('zh-CN');
    }
    
    return {
      success: true,
      message: '教师认证已批准'
    };
  },
  
  /**
   * 拒绝教师认证
   */
  rejectTeacherCertification: async (teacherId: number, _data: { reason: string }): Promise<{ success: boolean; message: string }> => {
    await delay(500);
    
    const certificationIndex = mockTeacherCertifications.findIndex(cert => cert.id === teacherId);
    
    if (certificationIndex === -1) {
      return {
        success: false,
        message: '认证申请不存在'
      };
    }
    
    // 更新认证状态
    mockTeacherCertifications[certificationIndex].status = 'rejected';
    
    return {
      success: true,
      message: '教师认证已拒绝'
    };
  }
};

export default userAPIMock;