// 测试文件 - 验证环境变量类型
if (import.meta.env.DEV) {
  console.log('开发环境')
}

if (import.meta.env.PROD) {
  console.log('生产环境')
}

const mode: string = import.meta.env.MODE
const baseUrl: string = import.meta.env.BASE_URL