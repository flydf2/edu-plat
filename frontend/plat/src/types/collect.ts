/**
 * 收藏内容类型
 */
export type CollectContentType = 'course' | 'article' | 'video' | 'teacher';

/**
 * 创建收藏请求参数
 */
export interface CreateCollectRequest {
  content_id: number;
  content_type: CollectContentType;
}

/**
 * 创建收藏响应数据
 */
export interface CreateCollectResponse {
  code: number;
  message: string;
  data: {
    collect: string;
  };
}

/**
 * 取消收藏响应数据
 */
export interface DeleteCollectResponse {
  code: number;
  message: string;
  data: {
    collect: string;
  };
}

/**
 * 检查收藏状态响应数据
 */
export interface CheckCollectStatusResponse {
  code: number;
  message: string;
  data: {
    is_collected: boolean;
    collect_count?: number;
  };
}

/**
 * 收藏列表项
 */
export interface CollectItem {
  id: number;
  user_id: number;
  content_id: number;
  content_type: CollectContentType;
  created_at: string;
  updated_at: string;
}

/**
 * 获取收藏列表响应数据
 */
export interface GetCollectsResponse {
  code: number;
  message: string;
  data: {
    list: CollectItem[];
    total: number;
    page: number;
    page_size: number;
  };
}

/**
 * 获取收藏数量响应数据
 */
export interface GetCollectCountResponse {
  code: number;
  message: string;
  data: {
    count: number;
  };
}