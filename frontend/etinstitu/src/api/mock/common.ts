// 通用模拟数据生成器

// 省份数据
export const provinces = [
  { code: '110000', name: '北京市' },
  { code: '120000', name: '天津市' },
  { code: '130000', name: '河北省' },
  { code: '140000', name: '山西省' },
  { code: '150000', name: '内蒙古自治区' },
  { code: '210000', name: '辽宁省' },
  { code: '220000', name: '吉林省' },
  { code: '230000', name: '黑龙江省' },
  { code: '310000', name: '上海市' },
  { code: '320000', name: '江苏省' },
  { code: '330000', name: '浙江省' },
  { code: '340000', name: '安徽省' },
  { code: '350000', name: '福建省' },
  { code: '360000', name: '江西省' },
  { code: '370000', name: '山东省' },
  { code: '410000', name: '河南省' },
  { code: '420000', name: '湖北省' },
  { code: '430000', name: '湖南省' },
  { code: '440000', name: '广东省' },
  { code: '450000', name: '广西壮族自治区' },
  { code: '460000', name: '海南省' },
  { code: '500000', name: '重庆市' },
  { code: '510000', name: '四川省' },
  { code: '520000', name: '贵州省' },
  { code: '530000', name: '云南省' },
  { code: '540000', name: '西藏自治区' },
  { code: '610000', name: '陕西省' },
  { code: '620000', name: '甘肃省' },
  { code: '630000', name: '青海省' },
  { code: '640000', name: '宁夏回族自治区' },
  { code: '650000', name: '新疆维吾尔自治区' }
]

// 城市数据（以广东省为例）
export const cities = {
  '440000': [
    { code: '440100', name: '广州市' },
    { code: '440200', name: '韶关市' },
    { code: '440300', name: '深圳市' },
    { code: '440400', name: '珠海市' },
    { code: '440500', name: '汕头市' },
    { code: '440600', name: '佛山市' },
    { code: '440700', name: '江门市' },
    { code: '440800', name: '湛江市' },
    { code: '440900', name: '茂名市' },
    { code: '441200', name: '肇庆市' },
    { code: '441300', name: '惠州市' },
    { code: '441400', name: '梅州市' },
    { code: '441500', name: '汕尾市' },
    { code: '441600', name: '河源市' },
    { code: '441700', name: '阳江市' },
    { code: '441800', name: '清远市' },
    { code: '441900', name: '东莞市' },
    { code: '442000', name: '中山市' },
    { code: '445100', name: '潮州市' },
    { code: '445200', name: '揭阳市' },
    { code: '445300', name: '云浮市' }
  ]
}

// 区县数据（以深圳市为例）
export const districts = {
  '440300': [
    { code: '440303', name: '罗湖区' },
    { code: '440304', name: '福田区' },
    { code: '440305', name: '南山区' },
    { code: '440306', name: '宝安区' },
    { code: '440307', name: '龙岗区' },
    { code: '440308', name: '盐田区' },
    { code: '440309', name: '龙华区' },
    { code: '440310', name: '坪山区' },
    { code: '440311', name: '光明区' }
  ]
}

// 生成模拟地理位置数据
export function generateMockLocation() {
  const province = provinces[Math.floor(Math.random() * provinces.length)]
  const cityList = cities[province.code] || []
  const city = cityList.length > 0 ? cityList[Math.floor(Math.random() * cityList.length)] : { code: '000000', name: '未知城市' }
  const districtList = districts[city.code] || []
  const district = districtList.length > 0 ? districtList[Math.floor(Math.random() * districtList.length)] : { code: '000000', name: '未知区县' }
  
  return {
    province: province.name,
    city: city.name,
    district: district.name,
    street: `${getRandomStreetName()}`,
    address: `${province.name}${city.name}${district.name}${getRandomStreetName()}${Math.floor(Math.random() * 100) + 1}号`
  }
}

// 获取随机街道名称
function getRandomStreetName(): string {
  const streetNames = [
    '科技园路', '创业路', '创新路', '发展路', '建设路', '和平路', '人民路', '中山路',
    '解放路', '民主路', '自由路', '平等路', '博爱路', '和谐路', '文明路', '进步路',
    '振兴路', '繁荣路', '富强路', '民主路', '文明路', '和谐路', '自由路', '平等路'
  ]
  return streetNames[Math.floor(Math.random() * streetNames.length)]
}

// 生成模拟用户数据
export function generateMockUser() {
  const surnames = ['张', '李', '王', '赵', '孙', '周', '吴', '郑', '陈', '刘', '马', '朱', '胡', '林', '何', '郭', '高', '罗', '杨', '黄']
  const names = ['伟', '芳', '娜', '敏', '静', '丽', '强', '磊', '军', '洋', '勇', '艳', '杰', '娟', '涛', '明', '超', '秀', '霞', '平']
  
  const surname = surnames[Math.floor(Math.random() * surnames.length)]
  const name = names[Math.floor(Math.random() * names.length)]
  
  return {
    id: Math.floor(Math.random() * 10000) + 1,
    name: surname + name,
    email: `${surname.toLowerCase()}${name.toLowerCase()}${Math.floor(Math.random() * 1000)}@example.com`,
    phone: `13${Math.floor(Math.random() * 100000000).toString().padStart(8, '0')}`,
    avatar: `https://picsum.photos/seed/user${Math.floor(Math.random() * 1000)}/200/200`
  }
}

// 生成模拟时间数据
export function generateMockTime() {
  const now = new Date()
  const pastDays = Math.floor(Math.random() * 365)
  const futureDays = Math.floor(Math.random() * 30)
  
  return {
    createdAt: new Date(now.getTime() - pastDays * 24 * 60 * 60 * 1000).toISOString(),
    updatedAt: new Date(now.getTime() - Math.floor(Math.random() * pastDays) * 24 * 60 * 60 * 1000).toISOString(),
    startDate: new Date(now.getTime() + futureDays * 24 * 60 * 60 * 1000).toISOString().split('T')[0],
    endDate: new Date(now.getTime() + (futureDays + Math.floor(Math.random() * 60)) * 24 * 60 * 60 * 1000).toISOString().split('T')[0]
  }
}

// 生成模拟评分数据
export function generateMockRating(min: number = 3.5, max: number = 5.0): number {
  return Math.floor((Math.random() * (max - min) + min) * 10) / 10
}

// 生成模拟价格数据
export function generateMockPrice(min: number = 100, max: number = 5000): number {
  return Math.floor(Math.random() * (max - min) + min)
}

// 生成模拟数量数据
export function generateMockCount(min: number = 1, max: number = 100): number {
  return Math.floor(Math.random() * (max - min) + min)
}
