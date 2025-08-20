// 教师列表模拟API
import type { Teacher } from './teacher-detail-mock';
import { TeacherStatus, PriceUnit } from './teacher-detail-mock';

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
    certifications: ['高中数学教师资格证'],
    teaching_style: '注重基础，循序渐进',
    introduction: '8年高中数学教学经验，善于讲解难点，帮助学生建立知识体系',
    price_range: { min: 200, max: 280, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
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
    certifications: ['英语专业八级', '高中英语教师资格证'],
    teaching_style: '互动教学，注重听说读写全面提升',
    introduction: '专注于英语教学，擅长帮助学生提高听说读写能力，尤其是口语表达',
    price_range: { min: 180, max: 250, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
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
    certifications: ['高中语文教师资格证'],
    teaching_style: '文学素养培养，注重阅读理解',
    introduction: '5年语文教学经验，擅长培养学生的文学素养和阅读理解能力',
    price_range: { min: 160, max: 220, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
    rating: { average: 4.7, count: 75 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-05-10T09:30:00Z',
    updated_at: '2023-12-05T11:20:00Z'
  },
  {
    id: 4,
    user_id: 104,
    display_name: '陈老师',
    avatar: '',
    subjects: ['化学', '生物'],
    grades: ['高中'],
    experience_years: 7,
    education_background: '清华大学化学博士',
    certifications: ['高中化学教师资格证'],
    teaching_style: '实验导向，理论联系实际',
    introduction: '7年高中化学教学经验，善于通过实验帮助学生理解抽象概念',
    price_range: { min: 220, max: 300, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
    rating: { average: 4.9, count: 88 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-02-25T14:20:00Z',
    updated_at: '2023-12-01T09:15:00Z'
  },
  {
    id: 5,
    user_id: 105,
    display_name: '刘老师',
    avatar: '',
    subjects: ['数学'],
    grades: ['小学', '初中'],
    experience_years: 4,
    education_background: '首都师范大学数学专业',
    certifications: ['初中数学教师资格证'],
    teaching_style: '趣味教学，培养数学思维',
    introduction: '专注于小学数学和初中数学教学，善于通过趣味教学培养学生的数学思维',
    price_range: { min: 150, max: 200, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
    rating: { average: 4.8, count: 65 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-07-08T11:40:00Z',
    updated_at: '2023-12-12T15:10:00Z'
  },
  {
    id: 6,
    user_id: 106,
    display_name: '赵老师',
    avatar: '',
    subjects: ['英语'],
    grades: ['小学', '初中'],
    experience_years: 3,
    education_background: '北京语言大学英语专业',
    certifications: ['英语专业八级'],
    teaching_style: '游戏教学，激发学习兴趣',
    introduction: '3年小学英语教学经验，善于通过游戏和互动激发学生的学习兴趣',
    price_range: { min: 140, max: 180, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
    rating: { average: 4.7, count: 45 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-09-15T16:30:00Z',
    updated_at: '2023-11-30T10:40:00Z'
  },
  {
    id: 7,
    user_id: 107,
    display_name: '孙老师',
    avatar: '',
    subjects: ['物理', '数学'],
    grades: ['高中'],
    experience_years: 9,
    education_background: '复旦大学物理博士',
    certifications: ['高中物理教师资格证'],
    teaching_style: '深入浅出，注重思维训练',
    introduction: '9年高中物理教学经验，擅长将复杂概念简化，培养学生的物理思维',
    price_range: { min: 240, max: 320, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
    rating: { average: 4.9, count: 112 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-01-20T09:15:00Z',
    updated_at: '2023-12-08T14:25:00Z'
  },
  {
    id: 8,
    user_id: 108,
    display_name: '周老师',
    avatar: '',
    subjects: ['生物', '化学'],
    grades: ['高中'],
    experience_years: 6,
    education_background: '上海交通大学生物学硕士',
    certifications: ['高中生物教师资格证'],
    teaching_style: '实验演示，联系生活',
    introduction: '6年高中生物教学经验，擅长通过实验演示和生活实例帮助学生理解知识点',
    price_range: { min: 190, max: 260, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
    rating: { average: 4.8, count: 76 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-04-12T10:30:00Z',
    updated_at: '2023-11-20T15:40:00Z'
  },
  {
    id: 9,
    user_id: 109,
    display_name: '吴老师',
    avatar: '',
    subjects: ['历史', '政治'],
    grades: ['高中'],
    experience_years: 7,
    education_background: '南京大学历史系硕士',
    certifications: ['高中历史教师资格证'],
    teaching_style: '纵横对比，培养思辨能力',
    introduction: '7年高中历史教学经验，擅长通过纵横对比帮助学生建立知识网络，培养思辨能力',
    price_range: { min: 170, max: 230, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
    rating: { average: 4.7, count: 68 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-06-05T11:20:00Z',
    updated_at: '2023-12-03T10:15:00Z'
  },
  {
    id: 10,
    user_id: 110,
    display_name: '郑老师',
    avatar: '',
    subjects: ['地理'],
    grades: ['高中'],
    experience_years: 5,
    education_background: '中国地质大学地理科学专业',
    certifications: ['高中地理教师资格证'],
    teaching_style: '地图教学，直观易懂',
    introduction: '5年高中地理教学经验，擅长利用地图进行直观教学，帮助学生理解地理概念',
    price_range: { min: 160, max: 220, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
    rating: { average: 4.8, count: 54 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-08-18T14:10:00Z',
    updated_at: '2023-11-28T09:30:00Z'
  },
  {
    id: 11,
    user_id: 111,
    display_name: '钱老师',
    avatar: '',
    subjects: ['数学'],
    grades: ['大学'],
    experience_years: 10,
    education_background: '浙江大学数学博士',
    certifications: ['大学数学教师资格证'],
    teaching_style: '逻辑清晰，注重应用',
    introduction: '10年大学数学教学经验，擅长高等数学、线性代数、概率论等课程教学',
    price_range: { min: 300, max: 400, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
    rating: { average: 4.9, count: 42 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-02-10T15:30:00Z',
    updated_at: '2023-12-15T16:20:00Z'
  },
  {
    id: 12,
    user_id: 112,
    display_name: '孙老师',
    avatar: '',
    subjects: ['英语'],
    grades: ['大学'],
    experience_years: 8,
    education_background: '上海外国语大学英语语言文学博士',
    certifications: ['英语专业八级', '大学英语教师资格证'],
    teaching_style: '学术英语，专注提升',
    introduction: '8年大学英语教学经验，擅长学术英语写作和口语表达能力提升',
    price_range: { min: 280, max: 380, unit: PriceUnit.PER_HOUR },
    service_areas: [],
    available_times: { weekday: [], weekend: [] },
    rating: { average: 4.8, count: 36 },
    status: TeacherStatus.ACTIVE,
    is_verified: true,
    created_at: '2023-03-15T10:45:00Z',
    updated_at: '2023-11-15T11:25:00Z'
  }
];

// 教师列表API接口
export const teacherListAPI = {
  /**
   * 获取教师列表
   * @param params 查询参数
   * @returns 教师列表和分页信息
   */
  getTeacherList: (params: {
    page: number;
    pageSize: number;
    keyword?: string;
    subjects?: string;
    grades?: string;
    price_min?: number;
    price_max?: number;
    rating_min?: number;
    sort_by?: string;
    sort_order?: string;
  }) => {
    // 模拟筛选和分页
    let filteredTeachers = [...mockTeachers];

    // 按关键词筛选
    if (params.keyword) {
      const keyword = params.keyword.toLowerCase();
      filteredTeachers = filteredTeachers.filter(teacher => 
        teacher.display_name.toLowerCase().includes(keyword) ||
        teacher.subjects.some(subject => subject.toLowerCase().includes(keyword)) ||
        teacher.education_background.toLowerCase().includes(keyword)
      );
    }

    // 按学科筛选
    if (params.subjects) {
      filteredTeachers = filteredTeachers.filter(teacher => 
        teacher.subjects.includes(params.subjects!)
      );
    }

    // 按年级筛选
    if (params.grades) {
      filteredTeachers = filteredTeachers.filter(teacher => 
        teacher.grades.includes(params.grades!)
      );
    }

    // 按价格筛选
    if (params.price_min !== undefined && params.price_min !== null) {
      filteredTeachers = filteredTeachers.filter(teacher => 
        teacher.price_range.min >= params.price_min!
      );
    }

    if (params.price_max !== undefined && params.price_max !== null) {
      filteredTeachers = filteredTeachers.filter(teacher => 
        teacher.price_range.max <= params.price_max!
      );
    }

    // 按评分筛选
    if (params.rating_min !== undefined && params.rating_min !== null && params.rating_min > 0) {
      filteredTeachers = filteredTeachers.filter(teacher => 
        teacher.rating.average >= params.rating_min!
      );
    }

    // 排序
    if (params.sort_by) {
      switch (params.sort_by) {
        case 'rating':
          filteredTeachers.sort((a, b) => (params.sort_order === 'asc' ? 1 : -1) * (a.rating.average - b.rating.average));
          break;
        case 'price':
          filteredTeachers.sort((a, b) => (params.sort_order === 'asc' ? 1 : -1) * (a.price_range.min - b.price_range.min));
          break;
        case 'experience':
          filteredTeachers.sort((a, b) => (params.sort_order === 'asc' ? 1 : -1) * (a.experience_years - b.experience_years));
          break;
        default:
          break;
      }
    }

    // 分页
    const page = params.page || 1;
    const pageSize = params.pageSize || 12;
    const startIndex = (page - 1) * pageSize;
    const paginatedTeachers = filteredTeachers.slice(startIndex, startIndex + pageSize);

    return Promise.resolve({
      code: 200,
      message: 'success',
      data: {
        list: paginatedTeachers,
        total: filteredTeachers.length,
        page,
        pageSize
      },
      timestamp: new Date().toISOString()
    });
  },

  /**
   * 联系老师
   * @param teacherId 教师ID
   * @returns 联系结果
   */
  contactTeacher: (_teacherId: number) => {
    return Promise.resolve({
      code: 200,
      message: '联系请求已发送，请等待老师回复',
      data: null,
      timestamp: new Date().toISOString()
    });
  }
};