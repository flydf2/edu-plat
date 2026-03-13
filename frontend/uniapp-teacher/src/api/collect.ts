import request from '../utils/request';

export interface CollectItem {
  id: number;
  user_id: number;
  content_id: number;
  content_type: string;
  title: string;
  created_at: string;
}

export interface CollectResponse {
  list: CollectItem[];
  total: number;
}

export const collectAPI = {
  // 获取收藏列表
  getCollects: async (content_type?: string, page: number = 1, pageSize: number = 20): Promise<CollectResponse> => {
    const response = await request.get('/collects', {
      params: {
        content_type,
        page,
        page_size: pageSize
      }
    });
    return response.data;
  },

  // 取消收藏
  deleteCollect: async (content_id: number, content_type: string): Promise<void> => {
    await request.delete('/collects', {
      data: {
        content_id,
        content_type
      }
    });
  }
};
