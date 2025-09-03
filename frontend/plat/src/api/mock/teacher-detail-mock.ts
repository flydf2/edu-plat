/**
 * 教师详情页模拟数据
 * 提供教师详情、评价、相似教师等API接口
 */

// 定义枚举类型
export enum TeacherStatus {
  ACTIVE = 'active',
  INACTIVE = 'inactive',
  SUSPENDED = 'suspended'
}

export enum PriceUnit {
  PER_HOUR = 'per_hour',
  PER_SESSION = 'per_session',
  PER_MONTH = 'per_month'
}

// 定义接口类型
export interface Teacher {
  id: number;
  user_id: number;
  display_name: string;
  avatar: string;
  subjects: string[];
  grades: string[];
  experience_years: number;
  education_background: string;
  certifications: string[];
  teaching_style: string;
  introduction: string;
  price_range: {
    min: number;
    max: number;
    unit: PriceUnit;
  };
  service_areas: string[];
  available_times: {
    weekday: string[];
    weekend: string[];
  };
  rating: {
    average: number;
    count: number;
  };
  status: TeacherStatus;
  is_verified: boolean;
  created_at: string;
  updated_at: string;
  // 教学特点 - 用于TeacherProfile页面
  teachingFeatures?: Array<{ 
    id: number,
    icon: string,
    title: string,
    description: string 
  }>;
  // 教学经历 - 用于TeacherProfile页面
  experiences?: Array<{ 
    id: number,
    startDate: string,
    endDate?: string,
    title: string,
    organization: string,
    description: string 
  }>;
  // 评价 - 用于TeacherProfile页面
  reviews?: Array<{ 
    id: number,
    studentId: number,
    studentName: string,
    studentAvatar?: string,
    rating: number,
    content: string,
    createdAt: string,
    reply?: string 
  }>;
  // 课程 - 用于TeacherProfile页面
  courses?: Array<{ 
    id: number,
    title: string,
    description: string,
    coverImage?: string,
    price: number,
    studentCount: number 
  }>;
}

export interface Review {
  id: number;
  teacher_id: number;
  reviewer_id: number;
  reviewer_name: string;
  reviewer_avatar?: string;
  rating: number;
  comment: string;
  tags: string[];
  created_at: string;
}

export interface SimilarTeacher {
  id: number;
  user_id: number;
  display_name: string;
  avatar: string;
  subjects: string[];
  grades: string[];
  experience_years: number;
  education_background: string;
  price_range: {
    min: number;
    max: number;
    unit: PriceUnit;
  };
  rating: {
    average: number;
    count: number;
  };
}

// 模拟教师数据
const mockTeachers: Teacher[] = [
  {
    id: 1,
    user_id: 101,
    display_name: '张老师',
    avatar: '',
    subjects: ['数学', '物理'],
    grades: ['高中'],
    experience_years: 8,
    education_background: '北京大学数学硕士',
    certifications: ['高中数学教师资格证', '高中物理教师资格证', '心理咨询师二级'],
    teaching_style: '注重基础，循序渐进，善于通过生活实例讲解抽象概念',
    introduction: '8年高中数学教学经验，曾任重点高中数学备课组长，善于讲解难点，帮助学生建立完整的知识体系。尤其擅长函数、导数、立体几何等高考重点内容的教学。已帮助200余名学生提升数学成绩，其中30余名考入985、211高校。教学风格耐心细致，注重与学生的沟通，能够根据学生的特点制定个性化教学方案。',
    price_range: { min: 200, max: 280, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: {
      weekday: ['周一晚上', '周二晚上', '周四晚上'],
      weekend: ['周六上午', '周六下午', '周日全天']
    },
    rating: { average: 4.9, count: 126 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-01-15T08:00:00Z',
    updated_at: '2023-12-10T14:30:00Z'
  },
  {
    id: 2,
    user_id: 102,
    display_name: '李老师',
    avatar: '',
    subjects: ['英语'],
    grades: ['初中', '高中'],
    experience_years: 6,
    education_background: '北京外国语大学英语专业',
    certifications: ['英语专业八级', '高中英语教师资格证', '商务英语高级'],
    teaching_style: '互动教学，注重听说读写全面提升，强调实际应用能力',
    introduction: '专注于英语教学6年，曾担任某知名教育机构英语学科带头人。擅长帮助学生提高听说读写能力，尤其是口语表达和阅读理解。对于高中英语语法、词汇和写作有深入研究，能够帮助学生系统掌握英语学习方法。教学风格活泼有趣，注重互动，善于激发学生的学习兴趣。已帮助众多学生在高考、托福、雅思等考试中取得优异成绩。',
    price_range: { min: 180, max: 250, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: {
      weekday: ['周三晚上', '周五晚上'],
      weekend: ['周六全天', '周日上午']
    },
    rating: { average: 4.8, count: 98 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-03-20T10:15:00Z',
    updated_at: '2023-11-25T16:45:00Z'
  },
  {
    id: 3,
    user_id: 103,
    display_name: '王老师',
    avatar: '',
    subjects: ['语文', '历史'],
    grades: ['初中', '高中'],
    experience_years: 5,
    education_background: '北京师范大学中文专业',
    certifications: ['高中语文教师资格证', '高中历史教师资格证'],
    teaching_style: '文学素养培养，注重阅读理解，强调写作技巧训练',
    introduction: '5年语文教学经验，曾任某重点中学语文教师。擅长培养学生的文学素养和阅读理解能力，对于高考语文命题规律有深入研究。尤其在作文教学方面有独特的方法，能够帮助学生快速提升写作水平。同时，对于高中历史学科也有丰富的教学经验，能够将历史知识与语文学习相结合，提高学生的综合素养。教学风格严谨而不失生动，注重知识的系统性和实用性。',
    price_range: { min: 160, max: 220, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: {
      weekday: ['周二晚上', '周三晚上', '周五晚上'],
      weekend: ['周日下午']
    },
    rating: { average: 4.7, count: 75 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-05-10T09:30:00Z',
    updated_at: '2023-12-05T11:20:00Z'
  }
];

// 模拟评价数据
const mockReviews: Review[] = [
  {
    id: 1,
    teacher_id: 1,
    reviewer_id: 201,
    reviewer_name: '学生家长王先生',
    rating: 5,
    comment: '张老师教学非常认真负责，对孩子的数学学习帮助很大。孩子原本数学成绩在班级中等，经过三个月的辅导，现在已经进入班级前十。老师不仅教授知识，还注重学习方法的指导，孩子现在对数学学习的兴趣也提高了很多。非常感谢张老师！',
    tags: ['认真负责', '方法有效', '提升明显'],
    created_at: '2023-11-20T14:30:00Z'
  },
  {
    id: 2,
    teacher_id: 1,
    reviewer_id: 202,
    reviewer_name: '李同学',
    rating: 5,
    comment: '张老师的课非常生动有趣，原本觉得很难的立体几何，经过老师的讲解变得简单易懂。老师总是能用生活中的例子来解释抽象的数学概念，让我对数学产生了浓厚的兴趣。在老师的帮助下，我的数学成绩从80分提高到了120分，非常感谢！',
    tags: ['生动有趣', '深入浅出', '成绩提升'],
    created_at: '2023-11-15T10:20:00Z'
  },
  {
    id: 3,
    teacher_id: 1,
    reviewer_id: 203,
    reviewer_name: '匿名用户',
    rating: 4,
    comment: '张老师教学经验丰富，对高考考点把握精准。老师会根据学生的实际情况制定个性化的学习计划，讲解清晰，耐心细致。唯一的小建议是希望能增加一些实战模拟题的训练。总体来说非常满意。',
    tags: ['经验丰富', '针对性强', '耐心细致'],
    created_at: '2023-11-10T16:45:00Z'
  },
  {
    id: 4,
    teacher_id: 1,
    reviewer_id: 204,
    reviewer_name: '赵同学',
    rating: 5,
    comment: '张老师是我遇到过的最好的数学老师！之前我对数学完全没有信心，甚至有些抵触。但老师没有放弃我，而是从基础开始，一步步帮我建立信心。现在我不仅数学成绩提高了，对数学的兴趣也大大增加。非常感谢张老师的耐心教导！',
    tags: ['耐心教导', '建立信心', '兴趣培养'],
    created_at: '2023-11-05T09:15:00Z'
  },
  {
    id: 5,
    teacher_id: 1,
    reviewer_id: 205,
    reviewer_name: '陈同学',
    rating: 5,
    comment: '张老师的导数和函数讲解非常精彩，原本以为很难的知识点，经过老师的讲解变得清晰明了。老师还会教我们一些解题技巧和方法，让我们在考试中能够快速准确地答题。在老师的帮助下，我的数学高考成绩取得了138分的好成绩，非常感谢！',
    tags: ['讲解清晰', '解题技巧', '高分突破'],
    created_at: '2023-10-30T15:30:00Z'
  }
];

// 模拟相似教师数据
const mockSimilarTeachers: SimilarTeacher[] = [
  {
    id: 4,
    user_id: 104,
    display_name: '刘老师',
    avatar: '',
    subjects: ['数学', '物理'],
    grades: ['高中'],
    experience_years: 6,
    education_background: '清华大学数学博士',
    price_range: { min: 220, max: 300, unit: PriceUnit.PER_HOUR },
    rating: { average: 4.8, count: 88 }
  },
  {
    id: 5,
    user_id: 105,
    display_name: '陈老师',
    avatar: '',
    subjects: ['数学', '化学'],
    grades: ['高中'],
    experience_years: 7,
    education_background: '复旦大学数学硕士',
    price_range: { min: 190, max: 260, unit: PriceUnit.PER_HOUR },
    rating: { average: 4.7, count: 72 }
  },
  {
    id: 6,
    user_id: 106,
    display_name: '杨老师',
    avatar: '',
    subjects: ['数学', '物理'],
    grades: ['高中'],
    experience_years: 5,
    education_background: '上海交通大学物理博士',
    price_range: { min: 210, max: 280, unit: PriceUnit.PER_HOUR },
    rating: { average: 4.9, count: 65 }
  }
];

// API函数集合
export const teacherDetailAPI = {
  /**
   * 获取教师详情
   * @param teacherId 教师ID
   * @returns Promise<Teacher>
   */
  async getTeacherDetail(teacherId: number): Promise<Teacher> {
    return new Promise((resolve, reject) => {
      setTimeout(() => {
        const teacher = mockTeachers.find(t => t.id === teacherId);
        if (teacher) {
          resolve(teacher);
        } else {
          reject(new Error('教师不存在'));
        }
      }, 800);
    });
  },
  
  /**
   * 获取教师个人资料详情（用于学生端查看）
   * @param teacherId 教师ID
   * @returns Promise<Teacher> 包含完整教师资料的Promise
   */
  async getTeacherProfile(teacherId: number): Promise<Teacher> {
    return new Promise((resolve, reject) => {
      setTimeout(() => {
        const teacher = mockTeachers.find(t => t.id === teacherId);
        if (teacher) {
          // 为教师添加教学特点、经历、评价和课程信息
          const enrichedTeacher = {
            ...teacher,
            // 适配TeacherProfile页面的字段名
            name: teacher.display_name,
            subject: teacher.subjects[0],
            hourlyRate: teacher.price_range.min,
            reviewCount: teacher.rating.count,
            
            // 教学特点
            teachingFeatures: [
              {
                id: 1,
                icon: '📚',
                title: '基础巩固',
                description: teacher.teaching_style.includes('基础') ? 
                  '注重基础知识的讲解和巩固，为学生构建扎实的知识体系' : 
                  '系统讲解学科知识点，帮助学生构建完整知识体系'
              },
              {
                id: 2,
                icon: '🔍',
                title: '方法指导',
                description: '传授高效学习方法和解题技巧，提高学习效率'
              },
              {
                id: 3,
                icon: '💡',
                title: '思维训练',
                description: '注重培养学生的思维能力和问题解决能力'
              }
            ],
            
            // 教学经历
            experiences: [
              {
                id: 1,
                startDate: '2018-09',
                endDate: '至今',
                title: '高中' + teacher.subjects[0] + '教师',
                organization: teacher.education_background.includes('北京') ? '北京某重点高中' : '上海某重点高中',
                description: `担任高中${teacher.subjects[0]}教师，负责教学工作，所带班级学生成绩优异。`
              },
              {
                id: 2,
                startDate: '2016-09',
                endDate: '2018-08',
                title: teacher.subjects[0] + '培训教师',
                organization: '某知名教育培训机构',
                description: `担任${teacher.subjects[0]}培训教师，专注于升学辅导，帮助学生提高成绩。`
              }
            ],
            
            // 评价
            reviews: [
              {
                id: 1,
                studentId: 1001,
                studentName: '李同学',
                studentAvatar: `https://picsum.photos/200/200?random=${teacherId * 10 + 1}`,
                rating: 5,
                content: `${teacher.display_name}讲课非常清晰，解题思路很独特，帮助我解决了很多${teacher.subjects[0]}难题，成绩有了明显提高，非常感谢！`,
                createdAt: new Date(Date.now() - 30 * 24 * 60 * 60 * 1000).toISOString(),
                reply: '感谢你的认可，看到你取得好成绩我也很开心，继续加油！'
              },
              {
                id: 2,
                studentId: 1002,
                studentName: '王同学',
                studentAvatar: `https://picsum.photos/200/200?random=${teacherId * 10 + 2}`,
                rating: 4,
                content: `${teacher.display_name}教学经验丰富，讲解耐心细致，我的${teacher.subjects[0]}成绩有了很大进步，非常满意。`,
                createdAt: new Date(Date.now() - 45 * 24 * 60 * 60 * 1000).toISOString(),
                reply: '谢谢你的反馈，继续努力，你会取得更好的成绩！'
              },
              {
                id: 3,
                studentId: 1003,
                studentName: '赵同学',
                studentAvatar: `https://picsum.photos/200/200?random=${teacherId * 10 + 3}`,
                rating: 5,
                content: `${teacher.display_name}的教学方法很巧妙，让我对${teacher.subjects[0]}产生了兴趣，不再害怕这门学科了，非常感谢！`,
                createdAt: new Date(Date.now() - 60 * 24 * 60 * 60 * 1000).toISOString(),
                reply: '兴趣是最好的老师，很高兴你对${teacher.subjects[0]}产生了兴趣，继续保持！'
              }
            ],
            
            // 课程
            courses: [
              {
                id: teacherId * 10 + 1,
                title: `${teacher.subjects[0]}高考冲刺班`,
                description: `针对高考${teacher.subjects[0]}进行系统复习和冲刺训练，帮助学生在高考中取得优异成绩。`,
                coverImage: `https://picsum.photos/400/200?random=${teacherId * 20 + 1}`,
                price: teacher.price_range.min * 20,
                studentCount: Math.floor(Math.random() * 200) + 50
              },
              {
                id: teacherId * 10 + 2,
                title: `${teacher.subjects[0]}${teacher.grades[0]}专项突破`,
                description: `专注于${teacher.subjects[0]}${teacher.grades[0]}部分的专项训练，帮助学生攻克难点。`,
                coverImage: `https://picsum.photos/400/200?random=${teacherId * 20 + 2}`,
                price: teacher.price_range.min * 15,
                studentCount: Math.floor(Math.random() * 150) + 30
              }
            ]
          };
          
          resolve(enrichedTeacher);
        } else {
          reject(new Error('教师不存在'));
        }
      }, 800);
    });
  },

  /**
   * 获取教师评价列表
   * @param teacherId 教师ID
   * @param page 页码
   * @param pageSize 每页数量
   * @returns Promise<{ reviews: Review[], total: number }>
   */
  async getTeacherReviews(
    _teacherId: number,
    page: number = 1,
    pageSize: number = 10
  ): Promise<{ reviews: Review[], total: number }> {
    return new Promise((resolve) => {
      setTimeout(() => {
        const reviews = mockReviews.filter(r => r.teacher_id === _teacherId);
        const startIndex = (page - 1) * pageSize;
        const endIndex = startIndex + pageSize;
        const paginatedReviews = reviews.slice(startIndex, endIndex);
        
        resolve({
          reviews: paginatedReviews,
          total: reviews.length
        });
      }, 600);
    });
  },

  /**
   * 获取相似教师列表
   * @param teacherId 教师ID
   * @param limit 返回数量限制
   * @returns Promise<SimilarTeacher[]>
   */
  async getSimilarTeachers(
    _teacherId: number,
    limit: number = 3
  ): Promise<SimilarTeacher[]> {
    return new Promise((resolve) => {
      setTimeout(() => {
        const similarTeachers = mockSimilarTeachers.filter(
          t => t.id !== _teacherId
        ).slice(0, limit);
        resolve(similarTeachers);
      }, 500);
    });
  },

  /**
   * 收藏/取消收藏教师
   * @param teacherId 教师ID
   * @param isFavorite 是否收藏
   * @returns Promise<boolean>
   */
  async toggleFavorite(_teacherId: number, _isFavorite: boolean): Promise<boolean> {
    return new Promise((resolve) => {
      setTimeout(() => {
        // 模拟收藏操作成功
        resolve(true);
      }, 300);
    });
  },

  /**
   * 提交咨询表单
   * @param teacherId 教师ID
   * @param consultationData 咨询数据
   * @returns Promise<boolean>
   */
  async submitConsultation(
    _teacherId: number,
    consultationData: {
      subject: string;
      content: string;
      contactMethod: string;
      contactInfo: string;
    }
  ): Promise<boolean> {
    return new Promise((resolve, reject) => {
      setTimeout(() => {
        // 模拟表单提交
        if (consultationData.content.trim().length < 10) {
          reject(new Error('咨询内容不能少于10个字符'));
        } else {
          resolve(true);
        }
      }, 1000);
    });
  }
};