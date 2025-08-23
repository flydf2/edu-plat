/**
 * 点赞目标类型
 */
export type LikeTargetType = 'comment' | 'article' | 'course' | 'teacher';

/**
 * 点赞请求参数
 */
export interface LikeRequest {
  target_id: number;
  target_type: LikeTargetType;
}

/**
 * 点赞响应数据
 */
export interface LikeResponse {
  code: number;
  message: string;
  data: {
    success: boolean;
    error?: string;
  };
}

/**
 * 检查点赞响应数据
 */
export interface CheckLikeResponse {
  code: number;
  message: string;
  data: {
    is_liked: boolean;
  };
}

/**
 * 点赞数量响应数据
 */
export interface LikeCountResponse {
  code: number;
  message: string;
  data: {
    count: number;
  };
}

/**
 * 用户点赞列表项
 */
export interface UserLikeItem {
  id: number;
  target_id: number;
  target_type: LikeTargetType;
  created_at: string;
}

/**
 * 用户点赞列表响应数据
 */
export interface UserLikeListResponse {
  code: number;
  message: string;
  data: {
    likes: UserLikeItem[];
    total: number;
    page: number;
    page_size: number;
  };
}