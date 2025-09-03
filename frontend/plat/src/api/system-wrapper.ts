/**
 * 系统设置API包装器
 * 通过环境变量控制是否使用模拟数据
 */
import systemAPI from './system';
import systemAPIMock from './mock/system-mock';

// 通过环境变量控制是否使用模拟数据
const USE_MOCK = import.meta.env.VITE_USE_MOCK === 'true';

// 根据环境变量选择使用真实API还是模拟API
export const systemAPIWrapper = USE_MOCK ? systemAPIMock : systemAPI;

export default systemAPIWrapper;