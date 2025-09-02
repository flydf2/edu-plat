// 路由参数验证工具

/**
 * 验证路由参数中的ID是否有效
 * @param id 要验证的ID参数
 * @param paramName 参数名称，用于错误提示
 * @returns 验证结果，true表示有效，false表示无效
 */
export function validateRouteId(id: any, paramName: string = 'id'): boolean {
  // 检查是否为数字
  if (typeof id === 'number') {
    return id > 0
  }
  
  // 检查是否为字符串数字
  if (typeof id === 'string') {
    const numId = parseInt(id, 10)
    return !isNaN(numId) && numId > 0
  }
  
  // 其他类型都视为无效
  return false
}

/**
 * 安全的路由跳转，包含参数验证
 * @param router Vue Router实例
 * @param routeName 路由名称
 * @param params 路由参数
 * @param fallback 验证失败时的回调函数
 */
export function safeRouterPush(
  router: any,
  routeName: string,
  params: Record<string, any>,
  fallback?: () => void
): void {
  // 验证必需的ID参数
  if (params.id !== undefined && !validateRouteId(params.id)) {
    console.error(`路由参数验证失败: ${routeName} 的 id 参数无效`, params)
    if (fallback) {
      fallback()
    }
    return
  }
  
  // 验证其他必需的参数
  const requiredParams = ['institutionId', 'courseId', 'lessonId']
  for (const param of requiredParams) {
    if (params[param] !== undefined && !validateRouteId(params[param], param)) {
      console.error(`路由参数验证失败: ${routeName} 的 ${param} 参数无效`, params)
      if (fallback) {
        fallback()
      }
      return
    }
  }
  
  // 参数验证通过，执行跳转
  try {
    router.push({ name: routeName, params })
  } catch (error) {
    console.error(`路由跳转失败: ${routeName}`, error)
    if (fallback) {
      fallback()
    }
  }
}

/**
 * 验证当前路由参数
 * @param route 当前路由对象
 * @param requiredParams 必需的参数列表
 * @returns 验证结果
 */
export function validateCurrentRoute(
  route: any,
  requiredParams: string[] = ['id']
): { isValid: boolean; invalidParams: string[] } {
  const invalidParams: string[] = []
  
  for (const param of requiredParams) {
    if (!validateRouteId(route.params[param], param)) {
      invalidParams.push(param)
    }
  }
  
  return {
    isValid: invalidParams.length === 0,
    invalidParams
  }
}

/**
 * 获取有效的路由ID
 * @param id 原始ID值
 * @param defaultValue 默认值
 * @returns 有效的ID值
 */
export function getValidRouteId(id: any, defaultValue: number = 0): number {
  if (validateRouteId(id)) {
    return typeof id === 'string' ? parseInt(id, 10) : id
  }
  return defaultValue
}
