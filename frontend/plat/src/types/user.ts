/**
 * 用户相关类型定义
 */

/**
 * 用户基本信息接口
 */
export interface UserInfo {
  id: number;
  username: string;
  email: string;
  phone?: string;
  nickname?: string;
  title?: string;
  role: string;
  real_name?: string;
  avatar_url?: string;
  gender?: number;
  birth_date?: string;
  status: string;
  created_at: string;
  updated_at?: string;
}

/**
 * 获取用户列表请求参数接口
 */
export interface GetUserListRequest {
  page: number;
  pageSize: number;
  role?: string;
  status?: string;
  keyword?: string;
  username?: string;
  email?: string;
  phone?: string;
  start_date?: string;
  end_date?: string;
}

/**
 * 获取用户列表响应接口
 */
export interface GetUserListResponse {
  success: boolean;
  data: {
    list: UserInfo[];
    total: number;
    page: number;
    size: number;
  };
}

/**
 * 获取用户详情响应接口
 */
export interface GetUserDetailResponse {
  success: boolean;
  data: UserInfo;
}

/**
 * 更新用户状态请求接口
 */
export interface UpdateUserStatusRequest {
  status: string;
}

/**
 * 更新用户状态响应接口
 */
export interface UpdateUserStatusResponse {
  success: boolean;
  message: string;
}

/**
 * 删除用户响应接口
 */
export interface DeleteUserResponse {
  success: boolean;
  message: string;
}

/**
 * 教师信息接口
 */
export interface TeacherInfo {
  id: number;
  user_id: number;
  real_name: string;
  avatar_url?: string;
  education: string;
  major: string;
  university: string;
  experience_years: number;
  subjects: string[];
  certificate_urls: string[];
  introduction: string;
  hourly_rate: number;
  location: string;
  verification_status: string;
  rating: number;
  total_students: number;
  total_hours: number;
  created_at: string;
  updated_at: string;
}

/**
 * 学生信息接口
 */
export interface StudentInfo {
  id: number;
  user_id: number;
  real_name: string;
  avatar_url?: string;
  grade: string;
  subjects: string[];
  learning_goals: string;
  created_at: string;
  updated_at: string;
}

/**
 * 教师认证详情接口
 */
export interface TeacherCertificationDetails {
  id: number;
  name: string;
  email: string;
  phone: string;
  idCard: string;
  education: string;
  school: string;
  major: string;
  graduationDate: string;
  subjects: string[];
  teachingExperience: string;
  personalStatement: string;
  certificates: Array<{name: string; url: string}>;
  applyTime: string;
  status: string;
}