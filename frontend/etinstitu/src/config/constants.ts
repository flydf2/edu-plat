// 应用常量配置

export const APP_CONFIG = {
  // 应用基本信息
  appName: '教培机构平台',
  appVersion: '1.0.0',
  
  // API配置
  apiBaseUrl: 'http://localhost:8080',
  apiTimeout: 30000, // 30秒
  
  // 缓存配置
  cachePrefix: 'etinstitu_',
  cacheExpiry: 7 * 24 * 60 * 60 * 1000, // 7天
  
  // 分页配置
  defaultPageSize: 10,
  pageSizes: [10, 20, 50, 100],
  
  // 地图配置
  mapZoom: 12,
  nearbyRadius: 5000, // 5公里
  
  // 上传配置
  maxUploadSize: 10 * 1024 * 1024, // 10MB
  supportedImageTypes: ['image/jpeg', 'image/png', 'image/gif', 'image/webp'],
  
  // 状态码
  STATUS: {
    SUCCESS: 200,
    CREATED: 201,
    BAD_REQUEST: 400,
    UNAUTHORIZED: 401,
    FORBIDDEN: 403,
    NOT_FOUND: 404,
    SERVER_ERROR: 500
  },
  
  // 用户角色
  ROLES: {
    ADMIN: 'admin',
    INSTITUTION_ADMIN: 'institution_admin',
    TEACHER: 'teacher',
    STUDENT: 'student',
    PARENT: 'parent'
  },
  
  // 机构状态
  INSTITUTION_STATUS: {
    PENDING: 0, // 待审核
    ACTIVE: 1, // 活跃
    INACTIVE: 2, // 非活跃
    SUSPENDED: 3 // 暂停
  },
  
  // 课程状态
  COURSE_STATUS: {
    DRAFT: 0, // 草稿
    PUBLISHED: 1, // 已发布
    ENDED: 2, // 已结束
    ARCHIVED: 3 // 已归档
  },
  
  // 排序类型
  SORT_TYPE: {
    ASC: 'asc',
    DESC: 'desc'
  },
  
  // 排序字段
  SORT_FIELDS: {
    NAME: 'name',
    CREATED_AT: 'created_at',
    UPDATED_AT: 'updated_at',
    RATING: 'rating',
    DISTANCE: 'distance'
  },
  
  // 调试模式
  debugMode: false
}

// 本地存储键名
export const STORAGE_KEYS = {
  TOKEN: 'etinstitu_token',
  USER_INFO: 'etinstitu_user_info',
  USER_ROLE: 'etinstitu_user_role',
  SETTINGS: 'etinstitu_settings',
  SEARCH_HISTORY: 'etinstitu_search_history',
  FAVORITES: 'etinstitu_favorites'
}

// 路由名称常量
export const ROUTE_NAMES = {
  LOGIN: 'Login',
  REGISTER: 'Register',
  FORGOT_PASSWORD: 'ForgotPassword',
  INSTITUTION_LIST: 'InstitutionList',
  INSTITUTION_DETAIL: 'InstitutionDetail',
  NEARBY_INSTITUTIONS: 'NearbyInstitutions',
  HOT_INSTITUTIONS: 'HotInstitutions',
  RECOMMENDED_INSTITUTIONS: 'RecommendedInstitutions',
  CREATE_INSTITUTION: 'CreateInstitution',
  EDIT_INSTITUTION: 'EditInstitution',
  MANAGE_INSTITUTIONS: 'ManageInstitutions',
  COURSE_LIST: 'CourseList',
  COURSE_DETAIL: 'CourseDetail',
  CREATE_COURSE: 'CreateCourse',
  EDIT_COURSE: 'EditCourse',
  LESSON_LIST: 'LessonList',
  LESSON_DETAIL: 'LessonDetail',
  CREATE_LESSON: 'CreateLesson',
  EDIT_LESSON: 'EditLesson',
  ADMIN_DASHBOARD: 'AdminDashboard',
  ADMIN_USERS: 'AdminUsers',
  ADMIN_ALL_INSTITUTIONS: 'AdminAllInstitutions',
  ADMIN_SETTINGS: 'AdminSettings',
  NOT_FOUND: 'NotFound',
  FORBIDDEN: 'Forbidden',
  SERVER_ERROR: 'ServerError'
}

// API路径常量
export const API_PATHS = {
  // 认证相关
  AUTH: {
    LOGIN: '/api/auth/login',
    REGISTER: '/api/auth/register',
    LOGOUT: '/api/auth/logout',
    REFRESH_TOKEN: '/api/auth/refresh',
    FORGOT_PASSWORD: '/api/auth/forgot-password',
    RESET_PASSWORD: '/api/auth/reset-password'
  },
  
  // 机构相关
  INSTITUTION: {
    LIST: '/api/institutions',
    DETAIL: '/api/institutions/{id}',
    CREATE: '/api/institutions',
    UPDATE: '/api/institutions/{id}',
    DELETE: '/api/institutions/{id}',
    NEARBY: '/api/institutions/nearby',
    HOT: '/api/institutions/hot',
    RECOMMENDED: '/api/institutions/recommended'
  },
  
  // 课程相关
  COURSE: {
    LIST: '/api/courses',
    DETAIL: '/api/courses/{id}',
    CREATE: '/api/courses',
    UPDATE: '/api/courses/{id}',
    DELETE: '/api/courses/{id}',
    BY_INSTITUTION: '/api/institutions/{id}/courses'
  },
  
  // 课时相关
  LESSON: {
    LIST: '/api/lessons',
    DETAIL: '/api/lessons/{id}',
    CREATE: '/api/lessons',
    UPDATE: '/api/lessons/{id}',
    DELETE: '/api/lessons/{id}',
    BY_COURSE: '/api/courses/{id}/lessons'
  },
  
  // 管理员相关
  ADMIN: {
    DASHBOARD: '/api/admin/dashboard',
    USERS: '/api/admin/users',
    ALL_INSTITUTIONS: '/api/admin/institutions',
    SETTINGS: '/api/admin/settings'
  },
  
  // 通用
  HEALTH: '/api/health'
}