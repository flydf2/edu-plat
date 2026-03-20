// 管理员课程详情模拟数据服务
// 创建本地类型定义，因为@/api/course和@/api/user模块无法正常导入类型
interface Course {
  id: number
  ID: number
  title: string
  description: string
  price: number
  original_price: number
  teacher_id: number
  cover_image: string
  status: string
  category_id: number
  tags: string[]
  created_at: string
  updated_at: string
  student_count?: number
  rating?: number
  detail?: string
  duration: number
  end_date: string
  level: string
  start_date: string
  CreatedAt: string
  DeletedAt: string
  UpdatedAt: string
  deleted_at: string
}

interface Chapter {
  id: number
  course_id: number
  title: string
  description: string
  sort_order: number
  level: string
  created_at: string
  updated_at: string
  lessons?: Lesson[]
}

interface Lesson {
  id: number
  chapter_id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  document_url?: string
  content?: string
  type: 'video' | 'document' | 'quiz'
  is_free: boolean
  sort_order: number
  created_at: string
  updated_at: string
}

interface TeacherInfo {
  id: number
  user_id: number
  real_name: string
  avatar_url?: string
  education: string
  major: string
  university: string
  experience_years: number
  subjects: string[]
  certificate_urls: string[]
  introduction: string
  hourly_rate: number
  location: string
  verification_status: string
  rating: number
  total_students: number
  total_hours: number
  created_at: string
  updated_at: string
}

// 模拟延迟函数
export const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

// 模拟课程数据
const mockCourses: Course[] = [
  {
    id: 1,
    title: '高中数学函数专题辅导',
    description: '本课程深入讲解高中数学函数部分的重点难点，包括函数的概念、性质、图像及其应用。通过系统的讲解和大量的实例练习，帮助学生掌握函数知识体系，提高解题能力。',
    price: 200,
    original_price: 250,
    teacher_id: 101,
    cover_image: 'https://via.placeholder.com/300x200?text=Math',
    status: 'published',
    category_id: 1,
    tags: ['高中数学', '函数', '高考'],
    created_at: '2024-01-10T08:00:00Z',
    updated_at: '2024-01-20T14:30:00Z',
    student_count: 120,
    rating: 4.8,
    detail: '详细课程介绍...',
    duration: 60,
    end_date: '2024-06-30T00:00:00Z',
    level: 'intermediate',
    start_date: '2024-01-15T00:00:00Z',
    CreatedAt: '2024-01-10T08:00:00Z',
    DeletedAt: '',
    ID: 1,
    UpdatedAt: '2024-01-20T14:30:00Z',
    deleted_at: ''
  },
  {
    id: 2,
    title: '英语口语提升课程',
    description: '本课程专注于提高英语口语表达能力，涵盖日常会话、商务英语、旅行英语等多个场景。通过大量的互动练习和实际对话，帮助学生克服口语障碍，提高英语交流能力。',
    price: 250,
    original_price: 300,
    teacher_id: 102,
    cover_image: 'https://via.placeholder.com/300x200?text=English',
    status: 'unpublished',
    category_id: 2,
    tags: ['英语口语', '商务英语', '日常交流'],
    created_at: '2024-01-15T10:00:00Z',
    updated_at: '2024-01-15T10:00:00Z',
    student_count: 0,
    rating: 0,
    detail: '详细课程介绍...',
    duration: 45,
    end_date: '2024-07-31T00:00:00Z',
    level: 'beginner',
    start_date: '2024-02-01T00:00:00Z',
    CreatedAt: '2024-01-15T10:00:00Z',
    DeletedAt: '',
    ID: 2,
    UpdatedAt: '2024-01-15T10:00:00Z',
    deleted_at: ''
  },
  {
    id: 3,
    title: '物理力学专项训练',
    description: '本课程针对高中物理力学部分进行系统讲解和训练，包括牛顿定律、机械能、动量守恒等重点内容。通过经典例题解析和针对性练习，帮助学生掌握力学解题方法和技巧。',
    price: 220,
    original_price: 260,
    teacher_id: 103,
    cover_image: 'https://via.placeholder.com/300x200?text=Physics',
    status: 'published',
    category_id: 3,
    tags: ['高中物理', '力学', '高考'],
    created_at: '2023-12-20T09:00:00Z',
    updated_at: '2024-01-18T16:20:00Z',
    student_count: 89,
    rating: 4.6,
    detail: '详细课程介绍...',
    duration: 75,
    end_date: '2024-06-15T00:00:00Z',
    level: 'advanced',
    start_date: '2024-01-05T00:00:00Z',
    CreatedAt: '2023-12-20T09:00:00Z',
    DeletedAt: '',
    ID: 3,
    UpdatedAt: '2024-01-18T16:20:00Z',
    deleted_at: ''
  },
  {
    id: 8,
    title: '化学实验基础课程',
    description: '本课程介绍化学实验的基本操作和安全知识，包括常见实验仪器的使用、实验操作规范、实验数据处理等内容。通过理论学习和实际操作，帮助学生掌握化学实验的基本技能。',
    price: 180,
    original_price: 220,
    teacher_id: 101,
    cover_image: 'https://via.placeholder.com/300x200?text=Chemistry',
    status: 'published',
    category_id: 4,
    tags: ['化学', '实验', '基础'],
    created_at: '2024-02-01T10:00:00Z',
    updated_at: '2024-02-10T14:30:00Z',
    student_count: 65,
    rating: 4.7,
    detail: '详细课程介绍...',
    duration: 50,
    end_date: '2024-08-31T00:00:00Z',
    level: 'beginner',
    start_date: '2024-02-15T00:00:00Z',
    CreatedAt: '2024-02-01T10:00:00Z',
    DeletedAt: '',
    ID: 8,
    UpdatedAt: '2024-02-10T14:30:00Z',
    deleted_at: ''
  }
];

// 模拟教师数据
const mockTeachers: TeacherInfo[] = [
  {
    id: 1,
    user_id: 101,
    real_name: '张数学老师',
    avatar_url: 'https://picsum.photos/200/200?random=1',
    education: '北京大学数学硕士',
    major: '应用数学',
    university: '北京大学',
    experience_years: 8,
    subjects: ['数学', '物理'],
    certificate_urls: ['https://example.com/cert1.jpg', 'https://example.com/cert2.jpg'],
    introduction: '8年高中数学教学经验，专注于高考数学辅导，善于讲解难点知识，帮助学生建立系统化的知识体系。',
    hourly_rate: 200,
    location: '北京市海淀区',
    verification_status: 'verified',
    rating: 4.8,
    total_students: 356,
    total_hours: 1200,
    created_at: '2022-03-15T10:00:00Z',
    updated_at: '2024-01-20T14:30:00Z'
  },
  {
    id: 2,
    user_id: 102,
    real_name: '李英语老师',
    avatar_url: 'https://picsum.photos/200/200?random=2',
    education: '北京外国语大学英语专业',
    major: '英语教育',
    university: '北京外国语大学',
    experience_years: 6,
    subjects: ['英语', '商务英语'],
    certificate_urls: ['https://example.com/cert3.jpg'],
    introduction: '6年英语教学经验，曾任外企高级翻译，擅长英语口语和商务英语教学，注重培养学生的实际交流能力。',
    hourly_rate: 250,
    location: '北京市朝阳区',
    verification_status: 'verified',
    rating: 4.9,
    total_students: 289,
    total_hours: 950,
    created_at: '2022-06-10T09:00:00Z',
    updated_at: '2024-01-15T10:00:00Z'
  },
  {
    id: 3,
    user_id: 103,
    real_name: '王物理老师',
    avatar_url: 'https://picsum.photos/200/200?random=3',
    education: '清华大学物理学博士',
    major: '理论物理',
    university: '清华大学',
    experience_years: 10,
    subjects: ['物理', '数学'],
    certificate_urls: ['https://example.com/cert4.jpg', 'https://example.com/cert5.jpg'],
    introduction: '10年高中物理教学经验，曾获全国优秀教师称号，专注于物理竞赛和高考物理辅导，培养了多名物理竞赛获奖者。',
    hourly_rate: 280,
    location: '北京市海淀区',
    verification_status: 'verified',
    rating: 4.7,
    total_students: 412,
    total_hours: 1500,
    created_at: '2021-09-05T11:00:00Z',
    updated_at: '2024-01-18T16:20:00Z'
  }
];

// 模拟章节和课时数据
const mockChapters: Record<number, Chapter[]> = {
  1: [
    {
      id: 101,
      course_id: 1,
      title: '函数的基本概念',
      description: '本章节讲解函数的定义、定义域、值域、表示方法等基本概念。',
      sort_order: 1,
      level: 'beginner',
      created_at: '2024-01-10T09:00:00Z',
      updated_at: '2024-01-10T09:00:00Z',
      lessons: [
        {
          id: 1001,
          chapter_id: 101,
          title: '函数的定义与表示',
          description: '详细讲解函数的数学定义和常用的表示方法。',
          duration: 45,
          video_url: 'https://example.com/video1.mp4',
          type: 'video',
          is_free: true,
          sort_order: 1,
          created_at: '2024-01-10T09:30:00Z',
          updated_at: '2024-01-10T09:30:00Z'
        },
        {
          id: 1002,
          chapter_id: 101,
          title: '定义域与值域',
          description: '学习如何确定函数的定义域和值域，以及相关的求解方法。',
          duration: 40,
          video_url: 'https://example.com/video2.mp4',
          type: 'video',
          is_free: false,
          sort_order: 2,
          created_at: '2024-01-10T10:20:00Z',
          updated_at: '2024-01-10T10:20:00Z'
        }
      ]
    },
    {
      id: 102,
      course_id: 1,
      title: '函数的性质',
      description: '本章节讲解函数的单调性、奇偶性、周期性等重要性质。',
      sort_order: 2,
      level: 'intermediate',
      created_at: '2024-01-12T10:00:00Z',
      updated_at: '2024-01-12T10:00:00Z',
      lessons: [
        {
          id: 1003,
          chapter_id: 102,
          title: '函数的单调性',
          description: '学习函数单调性的定义、判定方法和应用。',
          duration: 45,
          video_url: 'https://example.com/video3.mp4',
          type: 'video',
          is_free: false,
          sort_order: 1,
          created_at: '2024-01-12T10:30:00Z',
          updated_at: '2024-01-12T10:30:00Z'
        },
        {
          id: 1004,
          chapter_id: 102,
          title: '函数的奇偶性与周期性',
          description: '详细讲解函数的奇偶性和周期性的概念、判定和应用。',
          duration: 50,
          video_url: 'https://example.com/video4.mp4',
          type: 'video',
          is_free: false,
          sort_order: 2,
          created_at: '2024-01-12T11:20:00Z',
          updated_at: '2024-01-12T11:20:00Z'
        }
      ]
    }
  ],
  2: [
    // 英语口语课程的章节
  ],
  3: [
    // 物理力学课程的章节
  ]
};

// 模拟课程API
export const adminCourseDetailMockAPI = {
  // 获取课程详情
  getCourseDetail: async (courseId: number) => {
    await delay(800); // 模拟网络延迟
    const course = mockCourses.find(c => c.id === courseId);
    if (!course) {
      throw new Error('课程不存在');
    }
    return {
      code: 200,
      message: '获取成功',
      data: course
    };
  },

  // 获取教师信息
  getTeacherInfo: async (teacherId: number) => {
    await delay(500); // 模拟网络延迟
    const teacher = mockTeachers.find(t => t.user_id === teacherId);
    if (!teacher) {
      throw new Error('教师不存在');
    }
    return {
      code: 200,
      message: '获取成功',
      data: teacher
    };
  },

  // 获取课程章节
  getCourseChapters: async (courseId: number) => {
    await delay(600); // 模拟网络延迟
    const chapters = mockChapters[courseId] || [];
    return {
      code: 200,
      message: '获取成功',
      data: chapters
    };
  },

  // 发布课程
  publishCourse: async (courseId: number) => {
    await delay(1000); // 模拟网络延迟
    const course = mockCourses.find(c => c.id === courseId);
    if (!course) {
      throw new Error('课程不存在');
    }
    course.status = 'published';
    course.updated_at = new Date().toISOString();
    return {
      code: 200,
      message: '发布成功'
    };
  },

  // 下架课程
  unpublishCourse: async (courseId: number) => {
    await delay(1000); // 模拟网络延迟
    const course = mockCourses.find(c => c.id === courseId);
    if (!course) {
      throw new Error('课程不存在');
    }
    course.status = 'unpublished';
    course.updated_at = new Date().toISOString();
    return {
      code: 200,
      message: '下架成功'
    };
  },

  // 删除章节
  deleteChapter: async (courseId: number, chapterId: number) => {
    await delay(800); // 模拟网络延迟
    const chapters = mockChapters[courseId];
    if (!chapters) {
      throw new Error('课程章节不存在');
    }
    const chapterIndex = chapters.findIndex(c => c.id === chapterId);
    if (chapterIndex === -1) {
      throw new Error('章节不存在');
    }
    chapters.splice(chapterIndex, 1);
    return {
      code: 200,
      message: '删除成功'
    };
  },

  // 删除课时
  deleteLesson: async (chapterId: number, lessonId: number) => {
    await delay(600); // 模拟网络延迟
    // 查找包含该章节的课程
    let found = false;
    for (const courseChapters of Object.values(mockChapters)) {
      const chapter = courseChapters.find(c => c.id === chapterId);
      if (chapter && chapter.lessons) {
        const lessonIndex = chapter.lessons.findIndex(l => l.id === lessonId);
        if (lessonIndex !== -1) {
          chapter.lessons.splice(lessonIndex, 1);
          found = true;
          break;
        }
      }
    }
    if (!found) {
      throw new Error('课时不存在');
    }
    return {
      code: 200,
      message: '删除成功'
    };
  },

  // 添加章节（待实现）
  addChapter: async (_courseId: number, _data: Record<string, any>) => {
    await delay(800);
    return {
      code: 200,
      message: '章节添加成功'
    };
  },

  // 编辑章节（待实现）
  updateChapter: async (_courseId: number, _chapterId: number, _data: Record<string, any>) => {
    await delay(800);
    return {
      code: 200,
      message: '章节更新成功'
    };
  },

  // 添加课时（待实现）
  addLesson: async (_chapterId: number, _data: Record<string, any>) => {
    await delay(600);
    return {
      code: 200,
      message: '课时添加成功'
    };
  },

  // 编辑课时（待实现）
  updateLesson: async (_chapterId: number, _lessonId: number, _data: Record<string, any>) => {
    await delay(600);
    return {
      code: 200,
      message: '课时更新成功'
    };
  }
};

// 默认导出
export default adminCourseDetailMockAPI;