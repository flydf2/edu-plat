/**
 * 收藏API
 * 文档地址: /System/Volumes/Data/webcode/service-edt-plat/frontend/docs/api/collect-service_api_documentation.md
 */
import type {
  CreateCollectRequest,
  CreateCollectResponse,
  DeleteCollectResponse,
  CheckCollectStatusResponse,
  GetCollectsResponse,
  GetCollectCountResponse
} from '@/types/collect';
import request from '@/utils/request';

/**
 * 创建收藏
 * @param data 收藏数据
 * @returns 创建收藏结果
 */
export const createCollect = async (data: CreateCollectRequest) => {
  return request.post<CreateCollectResponse>('/api/v1/collects', data);
};

/**
 * 取消收藏
 * @param contentId 内容ID
 * @param contentType 内容类型
 * @returns 取消收藏结果
 */
export const deleteCollect = async (contentId: number, contentType: string) => {
  return request.delete<DeleteCollectResponse>(`/api/v1/collects/${contentType}/${contentId}`);
};

/**
 * 检查收藏状态
 * @param contentId 内容ID
 * @param contentType 内容类型
 * @returns 收藏状态
 */
export const checkCollectStatus = async (contentId: number, contentType: string) => {
  return request.get<CheckCollectStatusResponse>(`/api/v1/collects/status/${contentType}/${contentId}`);
};
/**
 * 获取收藏对象的收藏数
 * @param contentType 内容类型(可选)
 * @returns 收藏数量
 */
export const getCollectCountByContentType = async (contentId: number, contentType: string) => {
  return request.get<CheckCollectStatusResponse>(`/api/v1/collects/count/${contentType}/${contentId}`);
};
/**
 * 获取收藏列表
 * @param contentType 内容类型(可选)
 * @param page 页码(默认: 1)
 * @param pageSize 每页数量(默认: 20)
 * @returns 收藏列表
 */
export const getCollects = async (
  contentType?: string,
  page: number = 1,
  pageSize: number = 20
) => {
  return request.get<GetCollectsResponse>('/api/v1/collects', {
    params: {
      content_type: contentType,
      page,
      page_size: pageSize
    }
  });
};

/**
 * 获取收藏数量
 * @param contentType 内容类型(可选)
 * @returns 收藏数量
 */
export const getCollectCount = async (contentType?: string) => {
  return request.get<GetCollectCountResponse>('/api/v1/collects/count', {
    params: {
      content_type: contentType
    }
  });
};


