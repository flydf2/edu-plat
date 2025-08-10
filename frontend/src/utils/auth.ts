// auth.ts - 认证相关工具函数

/**
 * 获取认证token
 * @returns token字符串，如果不存在则返回空字符串
 */
export function getToken(): string {
  return localStorage.getItem('token') || ''
}

/**
 * 设置认证token
 * @param token - 要设置的token字符串
 */
export function setToken(token: string): void {
  localStorage.setItem('token', token)
}

/**
 * 删除认证token
 */
export function removeToken(): void {
  localStorage.removeItem('token')
}

/**
 * 检查是否已登录
 * @returns 是否已登录的布尔值
 */
export function isLoggedIn(): boolean {
  return !!getToken()
}