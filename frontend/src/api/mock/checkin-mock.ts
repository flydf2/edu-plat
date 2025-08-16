// 签到模拟API
import { Transaction } from '../transaction';
import { mockTransactions } from './transaction-mock';

// 签到方法枚举
export enum CheckinMethod {
  QR_CODE = 'qr_code',
  LOCATION = 'location',
  CODE = 'code'
}

// 签到结果接口
export interface CheckinResult {
  success: boolean;
  message: string;
  timestamp: string;
}

// 签到参数接口
export interface CheckinParams {
  transaction_id: string | number;
  method: string;
  code?: string;
  location?: {
    latitude: number;
    longitude: number;
  };
}

// 二维码接口
export interface QrCodeInfo {
  qr_code_url: string;
  expires_at: string;
}

// 模拟延迟
const delay = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

// 模拟签到API
export const checkinAPI = {
  /**
   * 生成签到二维码
   * @param transactionId 交易ID
   * @returns 二维码信息
   */
  generateCheckinQrCode: async (transactionId: string | number): Promise<QrCodeInfo> => {
    await delay(800);
    
    // 检查交易是否存在
    const transaction = mockTransactions.find(t => t.id === Number(transactionId));
    if (!transaction) {
      throw new Error('交易不存在');
    }
    
    // 模拟生成二维码URL
    const expiryTime = new Date();
    expiryTime.setMinutes(expiryTime.getMinutes() + 3); // 3分钟后过期
    
    return {
      qr_code_url: `https://picsum.photos/400/400?random=${transactionId}`,
      expires_at: expiryTime.toISOString()
    };
  },
  
  /**
   * 提交签到
   * @param params 签到参数
   * @returns 签到结果
   */
  submitCheckin: async (params: CheckinParams): Promise<CheckinResult> => {
    await delay(1000);
    
    // 检查交易是否存在
    const transaction = mockTransactions.find(t => t.id === Number(params.transaction_id));
    if (!transaction) {
      return {
        success: false,
        message: '交易不存在',
        timestamp: new Date().toISOString()
      };
    }
    
    // 根据不同的签到方式进行处理
    if (params.method === CheckinMethod.CODE) {
      // 验证码签到
      if (!params.code || params.code !== '123456') {
        return {
          success: false,
          message: '验证码错误',
          timestamp: new Date().toISOString()
        };
      }
    } else if (params.method === CheckinMethod.LOCATION) {
      // 位置签到
      if (!params.location) {
        return {
          success: false,
          message: '位置信息缺失',
          timestamp: new Date().toISOString()
        };
      }
      
      // 模拟验证位置（这里简化为始终成功）
      // 实际应用中应该调用地理位置API验证距离
    }
    
    // 模拟签到成功
    // 在实际应用中，这里应该添加签到记录到交易中
    
    return {
      success: true,
      message: '签到成功',
      timestamp: new Date().toISOString()
    };
  },
  
  /**
   * 验证签到验证码
   * @param transactionId 交易ID
   * @param code 验证码
   * @returns 验证结果
   */
  verifyCheckinCode: async (transactionId: string | number, code: string): Promise<boolean> => {
    await delay(500);
    
    // 简化实现，固定验证码为123456
    return code === '123456';
  },
  
  /**
   * 获取签到状态
   * @param transactionId 交易ID
   * @returns 签到状态
   */
  getCheckinStatus: async (transactionId: string | number): Promise<{
    has_checked_in: boolean;
    checkin_time?: string;
  }> => {
    await delay(300);
    
    // 检查交易是否存在
    const transaction = mockTransactions.find(t => t.id === Number(transactionId));
    if (!transaction) {
      throw new Error('交易不存在');
    }
    
    // 检查是否已有签到记录
    const hasCheckedIn = transaction.checkin_records && transaction.checkin_records.length > 0;
    
    return {
      has_checked_in: hasCheckedIn,
      checkin_time: hasCheckedIn ? transaction.checkin_records[0].checkin_time : undefined
    };
  }
};