// 课程相关类型
export interface Course {
  id: number
  title: string
  description: string
  cover: string
  price: number
  studentCount: number
  rating: number | null
  status: 'draft' | 'published' | 'offline'
  chapters: Chapter[]
  totalEarnings: number
  viewCount: number
}

export interface Chapter {
  id: number
  title: string
  description?: string
  lessons?: Lesson[]
  videoCount?: number
  duration?: string
  order?: number
}

export interface Lesson {
  id: number
  title: string
  description?: string
  duration: number
  video_url?: string
  order?: number
}

// 任务相关类型
export interface Task {
  id: number
  title: string
  description: string
  subject: string
  grade: string
  status: string
  price: {
    amount: number
    unit: string
  }
  created_at: string
  location: {
    address: string
    area?: string
  }
  schedule: {
    start_date: string
    end_date: string
    duration: number
    frequency: string
    preferred_times: string[]
  }
  student_count: number
  learning_objectives?: string
}

export interface Application {
  id: number
  task_id: number
  applicant_id: number
  applicant_type: string
  message: string
  price_offer?: number
  status: string
  created_at: string
  applicant: {
    id: number
    display_name: string
    avatar: string
  }
}

// 教师信息类型
export interface TeacherInfo {
  real_name: string
  avatar_url: string
  email: string
  phone: string
  location: string
  bio: string
  education: string
  major: string
  university: string
  experience_years: number
  hourly_rate: number
  subjects: string[]
  educationDetails: Education[]
  certificates: Certificate[]
  awards: Award[]
  teachingHistory: TeachingExperience[]
  skills: string[]
  languages: string[]
  research_interests: string[]
  publications: any[]
  linkedin?: string
  website?: string
  wechat?: string
  certificate_urls: string[]
  teaching_philosophy: string
  teaching_style: string
}

// 其他辅助类型
interface Education {
  degree: string
  university: string
  major: string
  start_year: number
  end_year: number
}

interface Certificate {
  name: string
  issuing_organization: string
  issue_date: string
}

interface Award {
  name: string
  year: number
}

interface TeachingExperience {
  institution: string
  position: string
  start_date: string
  end_date: string
  description: string
}
