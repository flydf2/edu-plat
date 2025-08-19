/**
 * 点赞API
 * 文档地址: /System/Volumes/Data/webcode/service-edt-plat/frontend/docs/api/like-service_api.md
 */
import type {
  LikeRequest,
  LikeResponse,
  CheckLikeResponse,
  LikeCountResponse,
  UserLikeListResponse
} from '@/types/like';
import request from '@/utils/request';

/**
 * 点赞
 * @param data 点赞数据
 * @returns 点赞结果
 */
export const like = async (data: LikeRequest) => {
  return request.post<LikeResponse>('/api/v1/likes', data);
};

/**
 * 取消点赞
 * @param targetId 目标ID
 * @param targetType 目标类型
 * @returns 取消点赞结果
 */
export const unlike = async (targetId: number, targetType: string) => {
  return request.delete<LikeResponse>(`/api/v1/likes`, {
    data: {
      target_id: targetId,
      target_type: targetType
    }
  });
};

/**
 * 检查点赞状态
 * @param targetId 目标ID
 * @param targetType 目标类型
 * @returns 点赞状态
 */
export const checkLike = async (targetId: number, targetType: string) => {
  return request.get<CheckLikeResponse>('/api/v1/likes/check', {
    params: {
      target_id: targetId,
      target_type: targetType
    }
  });
};

/**
 * 获取点赞数量
 * @param targetId 目标ID
 * @param targetType 目标类型
 * @returns 点赞数量
 */
export const getLikeCount = async (targetId: number, targetType: string) => {
  return request.get<LikeCountResponse>('/api/v1/likes/count', {
    params: {
      target_id: targetId,
      target_type: targetType
    }
  });
};

/**
 * 获取用户点赞列表
 * @param page 页码
 * @param pageSize 每页数量
 * @param targetType 目标类型(可选)
 * @returns 用户点赞列表
 */
export const getUserLikes = async (
  page: number,
  pageSize: number,
  targetType?: string
) => {
  return request.get<UserLikeListResponse>('/api/v1/likes/user', {
    params: {
      page,
      page_size: pageSize,
      target_type: targetType
    }
  });
};