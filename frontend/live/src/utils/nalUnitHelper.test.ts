/**
 * NAL单元处理工具测试
 */

import { hasNalStartCodes, addNalStartCodes, parseNalUnitHeader, isKeyFrame, NalUnitType } from './nalUnitHelper';

describe('NAL单元处理工具测试', () => {
  // 测试数据
  const testDataWithStartCode4 = new Uint8Array([
    0x00, 0x00, 0x00, 0x01, // 4字节起始码
    0x67, 0x42, 0x00, 0x0A, // SPS NAL单元示例数据
    0x00, 0x00, 0x00, 0x01, // 另一个4字节起始码
    0x68, 0xCE, 0x3C, 0x80  // PPS NAL单元示例数据
  ]);
  
  const testDataWithStartCode3 = new Uint8Array([
    0x00, 0x00, 0x01,       // 3字节起始码
    0x67, 0x42, 0x00, 0x0A, // SPS NAL单元示例数据
    0x00, 0x00, 0x01,       // 另一个3字节起始码
    0x68, 0xCE, 0x3C, 0x80  // PPS NAL单元示例数据
  ]);
  
  const testDataWithoutStartCode = new Uint8Array([
    0x67, 0x42, 0x00, 0x0A, // SPS NAL单元示例数据
    0x68, 0xCE, 0x3C, 0x80  // PPS NAL单元示例数据
  ]);

  test('检测4字节NAL起始码', () => {
    expect(hasNalStartCodes(testDataWithStartCode4)).toBe(true);
  });

  test('检测3字节NAL起始码', () => {
    expect(hasNalStartCodes(testDataWithStartCode3)).toBe(true);
  });

  test('检测无NAL起始码的数据', () => {
    expect(hasNalStartCodes(testDataWithoutStartCode)).toBe(false);
  });

  test('为无起始码数据添加NAL起始码', () => {
    const result = addNalStartCodes(testDataWithoutStartCode.buffer);
    const resultArray = new Uint8Array(result);
    
    // 检查是否添加了4字节起始码
    expect(resultArray[0]).toBe(0x00);
    expect(resultArray[1]).toBe(0x00);
    expect(resultArray[2]).toBe(0x00);
    expect(resultArray[3]).toBe(0x01);
    
    // 检查原始数据是否完整保留
    for (let i = 0; i < testDataWithoutStartCode.length; i++) {
      expect(resultArray[i + 4]).toBe(testDataWithoutStartCode[i]);
    }
  });

  test('解析NAL单元头部信息', () => {
    // SPS NAL单元 (类型7)
    const spsData = new Uint8Array([0x00, 0x00, 0x00, 0x01, 0x67, 0x42, 0x00, 0x0A]);
    const spsInfo = parseNalUnitHeader(spsData);
    
    expect(spsInfo).not.toBeNull();
    expect(spsInfo?.type).toBe(NalUnitType.SPS);
    expect(spsInfo?.forbiddenZeroBit).toBe(false);
    expect(spsInfo?.nalRefIdc).toBe(3); // 0x67 >> 5 = 3
    
    // PPS NAL单元 (类型8)
    const ppsData = new Uint8Array([0x00, 0x00, 0x00, 0x01, 0x68, 0xCE, 0x3C, 0x80]);
    const ppsInfo = parseNalUnitHeader(ppsData);
    
    expect(ppsInfo).not.toBeNull();
    expect(ppsInfo?.type).toBe(NalUnitType.PPS);
    expect(ppsInfo?.forbiddenZeroBit).toBe(false);
    expect(ppsInfo?.nalRefIdc).toBe(3); // 0x68 >> 5 = 3
    
    // IDR帧 (类型5)
    const idrData = new Uint8Array([0x00, 0x00, 0x00, 0x01, 0x65, 0x88, 0x84, 0x00]);
    const idrInfo = parseNalUnitHeader(idrData);
    
    expect(idrInfo).not.toBeNull();
    expect(idrInfo?.type).toBe(NalUnitType.SLICE_IDR);
    expect(idrInfo?.forbiddenZeroBit).toBe(false);
    expect(idrInfo?.nalRefIdc).toBe(3); // 0x65 >> 5 = 3
  });

  test('检测关键帧', () => {
    // IDR帧数据
    const idrFrameData = new Uint8Array([0x00, 0x00, 0x00, 0x01, 0x65, 0x88, 0x84, 0x00]);
    expect(isKeyFrame(idrFrameData)).toBe(true);
    
    // 非IDR帧数据
    const nonIdrFrameData = new Uint8Array([0x00, 0x00, 0x00, 0x01, 0x61, 0xE2, 0x04, 0x00]);
    expect(isKeyFrame(nonIdrFrameData)).toBe(false);
    
    // SPS数据（不是帧）
    const spsData = new Uint8Array([0x00, 0x00, 0x00, 0x01, 0x67, 0x42, 0x00, 0x0A]);
    expect(isKeyFrame(spsData)).toBe(false);
  });
});