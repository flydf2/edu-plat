// auth.ts - 认证相关工具函数

/**
 * 获取认证token
 * @returns token字符串，如果不存在则返回空字符串
 */
export function getToken(): string {
  const auth = localStorage.getItem('auth')
  if (auth) {
    return JSON.parse(auth).token
  }
  return ''
}



/**
 * 检查是否已登录
 * @returns 是否已登录的布尔值
 */
export function isLoggedIn(): boolean {
  return !!getToken()
}