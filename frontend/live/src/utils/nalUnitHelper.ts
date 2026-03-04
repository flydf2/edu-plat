/**
 * NAL单元处理工具
 * 用于处理H.264视频流中的NAL单元起始码
 */

/**
 * NAL单元类型枚举
 */
export enum NalUnitType {
  UNSPECIFIED = 0,
  SLICE_NON_IDR = 1,
  SLICE_DATA_A = 2,
  SLICE_DATA_B = 3,
  SLICE_DATA_C = 4,
  SLICE_IDR = 5,
  SEI = 6,
  SPS = 7,
  PPS = 8,
  AUD = 9,
  END_SEQUENCE = 10,
  END_STREAM = 11,
  FILLER_DATA = 12,
  SPS_EXT = 13,
  PREFIX_NAL = 14,
  SUBSET_SPS = 15,
  // 16-31 保留
}

/**
 * 检查数据是否已包含NAL起始码
 * @param data - 要检查的数据
 * @returns 是否包含NAL起始码
 */
export function hasNalStartCodes(data: Uint8Array): boolean {
  // 查找0x00000001或0x000001模式
  for (let i = 0; i < data.length - 3; i++) {
    // 检查4字节起始码 0x00000001
    if (data[i] === 0x00 && data[i+1] === 0x00 && data[i+2] === 0x00 && data[i+3] === 0x01) {
      return true;
    }
    // 检查3字节起始码 0x000001 (在数据足够长的情况下)
    if (i < data.length - 2 && data[i] === 0x00 && data[i+1] === 0x00 && data[i+2] === 0x01) {
      return true;
    }
  }
  return false;
}

/**
 * 为H.264数据添加NAL单元起始码
 * @param data - 原始视频数据
 * @returns 添加了起始码的视频数据
 */
export function addNalStartCodes(data: ArrayBuffer): ArrayBuffer {
  try {
    const uint8Data = new Uint8Array(data);
    
    // 检查是否已经包含NAL起始码
    if (hasNalStartCodes(uint8Data)) {
      console.log('数据已包含NAL起始码，无需添加');
      return data;
    }
    
    // 如果没有NAL起始码，添加基本的起始码
    const startCode = new Uint8Array([0x00, 0x00, 0x00, 0x01]);
    const newData = new Uint8Array(startCode.length + uint8Data.length);
    
    // 添加起始码
    newData.set(startCode, 0);
    // 添加原始数据
    newData.set(uint8Data, startCode.length);
    
    console.log('已为H.264数据添加NAL起始码');
    return newData.buffer;
  } catch (error) {
    console.error('添加NAL单元起始码失败:', error);
    // 如果处理失败，返回原始数据
    return data;
  }
}

/**
 * 解析NAL单元头部信息
 * @param data - 包含NAL单元的数据
 * @param offset - NAL单元在数据中的偏移量
 * @returns NAL单元类型信息
 */
export function parseNalUnitHeader(data: Uint8Array, offset: number = 0): { 
  type: NalUnitType; 
  forbiddenZeroBit: boolean; 
  nalRefIdc: number;
  length: number;
} | null {
  // 查找NAL起始码
  let nalStart = -1;
  let startCodeLength = 0;
  
  // 查找起始码 (0x000001 或 0x00000001)
  for (let i = offset; i < data.length - 3; i++) {
    if (data[i] === 0x00 && data[i+1] === 0x00 && data[i+2] === 0x01) {
      nalStart = i + 3;
      startCodeLength = 3;
      break;
    }
    if (data[i] === 0x00 && data[i+1] === 0x00 && data[i+2] === 0x00 && data[i+3] === 0x01) {
      nalStart = i + 4;
      startCodeLength = 4;
      break;
    }
  }
  
  if (nalStart === -1 || nalStart >= data.length) {
    return null;
  }
  
  // 解析NAL头部 (第一个字节)
  const nalHeader = data[nalStart];
  const forbiddenZeroBit = (nalHeader & 0x80) !== 0; // 第1位
  const nalRefIdc = (nalHeader & 0x60) >> 5; // 第2-3位
  const nalType = nalHeader & 0x1F; // 第4-8位
  
  // 计算NAL单元长度 (到下一个起始码或数据结尾)
  let nalEnd = data.length;
  for (let i = nalStart + 1; i < data.length - 3; i++) {
    if (data[i] === 0x00 && data[i+1] === 0x00 && data[i+2] === 0x01) {
      nalEnd = i;
      break;
    }
    if (data[i] === 0x00 && data[i+1] === 0x00 && data[i+2] === 0x00 && data[i+3] === 0x01) {
      nalEnd = i;
      break;
    }
  }
  
  const length = nalEnd - nalStart;
  
  return {
    type: nalType as NalUnitType,
    forbiddenZeroBit,
    nalRefIdc,
    length
  };
}

/**
 * 检查是否为关键帧 (IDR帧)
 * @param data - 视频数据
 * @returns 是否为关键帧
 */
export function isKeyFrame(data: Uint8Array): boolean {
  try {
    const nalInfo = parseNalUnitHeader(data);
    if (nalInfo) {
      return nalInfo.type === NalUnitType.SLICE_IDR;
    }
    return false;
  } catch (error) {
    console.error('检查关键帧失败:', error);
    return false;
  }
}

export default {
  hasNalStartCodes,
  addNalStartCodes,
  parseNalUnitHeader,
  isKeyFrame,
  NalUnitType
};