<template>
  <div class="edit-institution-container">
    <!-- 页面加载状态 -->
    <div v-if="loading" class="loading-container">
      <el-icon><Loading /></el-icon>
      <span>加载机构信息中...</span>
    </div>
    
    <!-- 页面头部 -->
    <div v-else class="page-header">
      <h1>编辑机构</h1>
      <div class="header-actions">
        <el-button @click="handleCancel">取消</el-button>
        <el-button type="primary" @click="handleSubmit">保存修改</el-button>
      </div>
    </div>
    
    <!-- 面包屑导航 -->
    <el-breadcrumb separator-class="el-icon-arrow-right">
      <el-breadcrumb-item><router-link to="/admin/dashboard">仪表盘</router-link></el-breadcrumb-item>
      <el-breadcrumb-item><router-link to="/admin/institutions">机构管理</router-link></el-breadcrumb-item>
      <el-breadcrumb-item>编辑机构</el-breadcrumb-item>
    </el-breadcrumb>
    
    <!-- 表单内容 -->
    <div class="form-container">
      <el-form 
        :model="institutionForm" 
        :rules="institutionRules" 
        ref="institutionFormRef"
        label-width="120px"
        :inline-message="false"
      >
        <!-- 基本信息 -->
        <div class="form-section">
          <h2 class="section-title">基本信息</h2>
          <div class="form-row">
            <el-form-item label="机构名称" prop="name" class="form-item">
              <el-input 
                v-model="institutionForm.name" 
                placeholder="请输入机构名称" 
                maxlength="50"
                show-word-limit
              />
            </el-form-item>
            
            <el-form-item label="机构简称" prop="shortName" class="form-item">
              <el-input 
                v-model="institutionForm.shortName" 
                placeholder="请输入机构简称（可选）"
                maxlength="20"
                show-word-limit
              />
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="机构类型" prop="type" class="form-item">
              <el-select v-model="institutionForm.type" placeholder="请选择机构类型" filterable>
                <el-option label="培训机构" value="training" />
                <el-option label="教育咨询" value="consulting" />
                <el-option label="国际学校" value="international" />
                <el-option label="语言学校" value="language" />
                <el-option label="艺术学校" value="art" />
                <el-option label="职业教育" value="vocational" />
                <el-option label="其他类型" value="other" />
              </el-select>
            </el-form-item>
            
            <el-form-item label="机构等级" prop="level" class="form-item">
              <el-select v-model="institutionForm.level" placeholder="请选择机构等级" filterable>
                <el-option label="初级" value="primary" />
                <el-option label="中级" value="intermediate" />
                <el-option label="高级" value="advanced" />
                <el-option label="特级" value="special" />
              </el-select>
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="联系电话" prop="phone" class="form-item">
              <el-input 
                v-model="institutionForm.phone" 
                placeholder="请输入联系电话"
              />
            </el-form-item>
            
            <el-form-item label="邮箱地址" prop="email" class="form-item">
              <el-input 
                v-model="institutionForm.email" 
                type="email" 
                placeholder="请输入邮箱地址（可选）"
              />
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="官方网站" prop="website" class="form-item">
              <el-input 
                v-model="institutionForm.website" 
                placeholder="请输入官方网站（可选）"
              />
            </el-form-item>
            
            <el-form-item label="成立年份" prop="establishmentYear" class="form-item">
              <el-select 
                v-model="institutionForm.establishmentYear" 
                placeholder="请选择成立年份"
                filterable
              >
                <el-option 
                  v-for="year in getYears()" 
                  :key="year" 
                  :label="`${year}年`" 
                  :value="year"
                />
              </el-select>
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="机构规模" prop="scale" class="form-item">
              <el-select v-model="institutionForm.scale" placeholder="请选择机构规模" filterable>
                <el-option label="小型（1-50人）" value="small" />
                <el-option label="中型（51-200人）" value="medium" />
                <el-option label="大型（201-500人）" value="large" />
                <el-option label="超大型（500人以上）" value="superLarge" />
              </el-select>
            </el-form-item>
            
            <el-form-item label="机构状态" prop="status" class="form-item">
              <el-select v-model="institutionForm.status" placeholder="请选择机构状态" filterable>
                <el-option label="正常营业" value="normal" />
                <el-option label="暂停营业" value="suspended" />
                <el-option label="即将开业" value="upcoming" />
                <el-option label="已关闭" value="closed" />
              </el-select>
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="业务范围" prop="businessScope" class="form-item full-width">
              <el-select 
                v-model="institutionForm.businessScope" 
                multiple 
                placeholder="请选择业务范围（可多选）"
                collapse-tags
              >
                <el-option label="K12教育" value="k12" />
                <el-option label="学前教育" value="preschool" />
                <el-option label="高等教育" value="higher" />
                <el-option label="职业教育" value="vocational" />
                <el-option label="语言培训" value="language" />
                <el-option label="艺术培训" value="art" />
                <el-option label="留学服务" value="studyAbroad" />
                <el-option label="教育科技" value="edtech" />
                <el-option label="教育咨询" value="consulting" />
              </el-select>
            </el-form-item>
          </div>
        </div>
        
        <!-- 地址信息 -->
        <div class="form-section">
          <h2 class="section-title">地址信息</h2>
          <div class="form-row">
            <el-form-item label="省/市" prop="province" class="form-item">
              <el-select v-model="institutionForm.province" placeholder="请选择省/市" @change="handleProvinceChange">
                <el-option 
                  v-for="province in provinces" 
                  :key="province.value" 
                  :label="province.label" 
                  :value="province.value"
                />
              </el-select>
            </el-form-item>
            
            <el-form-item label="城市" prop="city" class="form-item">
              <el-select v-model="institutionForm.city" placeholder="请选择城市" @change="handleCityChange">
                <el-option 
                  v-for="city in cities" 
                  :key="city.value" 
                  :label="city.label" 
                  :value="city.value"
                />
              </el-select>
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="区/县" prop="district" class="form-item">
              <el-select v-model="institutionForm.district" placeholder="请选择区/县">
                <el-option 
                  v-for="district in districts" 
                  :key="district.value" 
                  :label="district.label" 
                  :value="district.value"
                />
              </el-select>
            </el-form-item>
            
            <el-form-item label="街道" prop="street" class="form-item">
              <el-input 
                v-model="institutionForm.street" 
                placeholder="请输入街道信息"
              />
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="详细地址" prop="address" class="form-item full-width">
              <el-input 
                v-model="institutionForm.address" 
                placeholder="请输入详细地址信息"
                maxlength="200"
                show-word-limit
              />
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="经度" prop="longitude" class="form-item">
              <el-input 
                v-model="institutionForm.longitude" 
                placeholder="请输入经度（可选）"
                type="number"
                :min="0"
                :max="360"
                step="0.000001"
              />
            </el-form-item>
            
            <el-form-item label="纬度" prop="latitude" class="form-item">
              <el-input 
                v-model="institutionForm.latitude" 
                placeholder="请输入纬度（可选）"
                type="number"
                :min="0"
                :max="360"
                step="0.000001"
              />
            </el-form-item>
          </div>
        </div>
        
        <!-- 详细描述 -->
        <div class="form-section">
          <h2 class="section-title">详细描述</h2>
          <div class="form-row">
            <el-form-item label="机构简介" prop="description" class="form-item full-width">
              <el-input 
                v-model="institutionForm.description" 
                type="textarea" 
                placeholder="请输入机构简介"
                :rows="4"
                maxlength="1000"
                show-word-limit
              />
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="教学优势" prop="advantages" class="form-item full-width">
              <el-input 
                v-model="institutionForm.advantages" 
                type="textarea" 
                placeholder="请输入教学优势（可选）"
                :rows="3"
                maxlength="500"
                show-word-limit
              />
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="招生范围" prop="recruitmentScope" class="form-item full-width">
              <el-input 
                v-model="institutionForm.recruitmentScope" 
                type="textarea" 
                placeholder="请输入招生范围（可选）"
                :rows="2"
                maxlength="300"
                show-word-limit
              />
            </el-form-item>
          </div>
        </div>
        
        <!-- 经营信息 -->
        <div class="form-section">
          <h2 class="section-title">经营信息</h2>
          <div class="form-row">
            <el-form-item label="营业执照" prop="businessLicense" class="form-item">
              <el-upload 
                ref="uploadRef" 
                :auto-upload="false"
                :on-change="handleLicenseUpload"
                :show-file-list="false"
                :file-list="licenseFileList"
              >
                <el-button type="primary">上传营业执照</el-button>
                <template #tip>
                  <div class="el-upload__tip">
                    支持JPG、PNG格式，文件大小不超过5MB
                  </div>
                </template>
              </el-upload>
              <div v-if="institutionForm.businessLicense" class="upload-preview">
                <img :src="institutionForm.businessLicense" alt="营业执照" class="license-image">
                <el-button type="text" @click="removeLicense">移除</el-button>
              </div>
            </el-form-item>
            
            <el-form-item label="机构资质" prop="qualifications" class="form-item">
              <el-upload 
                ref="qualificationUploadRef" 
                :auto-upload="false"
                :on-change="handleQualificationUpload"
                multiple
                :show-file-list="false"
                :file-list="qualificationFileList"
              >
                <el-button>上传机构资质</el-button>
                <template #tip>
                  <div class="el-upload__tip">
                    支持JPG、PNG格式，单个文件大小不超过5MB
                  </div>
                </template>
              </el-upload>
              <div v-if="qualificationFileList.length > 0" class="qualifications-preview">
                <div v-for="(file, index) in qualificationFileList" :key="index" class="qualification-item">
                  <img :src="file.url" alt="机构资质" class="qualification-image">
                  <el-button type="text" @click="removeQualification(index)">移除</el-button>
                </div>
              </div>
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="法人姓名" prop="legalPerson" class="form-item">
              <el-input 
                v-model="institutionForm.legalPerson" 
                placeholder="请输入法人姓名"
              />
            </el-form-item>
            
            <el-form-item label="联系电话" prop="contactPersonPhone" class="form-item">
              <el-input 
                v-model="institutionForm.contactPersonPhone" 
                placeholder="请输入联系人电话"
              />
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="工作时间" prop="businessHours" class="form-item full-width">
              <el-input 
                v-model="institutionForm.businessHours" 
                placeholder="请输入工作时间（如：周一至周五 9:00-21:00，周六至周日 8:00-22:00）"
                maxlength="200"
                show-word-limit
              />
            </el-form-item>
          </div>
        </div>
        
        <!-- 特色标签 -->
        <div class="form-section">
          <h2 class="section-title">特色标签</h2>
          <div class="form-row">
            <el-form-item label="热门标签" class="form-item full-width">
              <el-checkbox-group v-model="institutionForm.featureTags">
                <el-checkbox v-for="tag in featureTags" :key="tag.value" :label="tag.value">
                  {{ tag.label }}
                </el-checkbox>
              </el-checkbox-group>
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="自定义标签" prop="customTags" class="form-item full-width">
              <el-input 
                v-model="customTagsText" 
                placeholder="请输入自定义标签，多个标签用逗号分隔"
                maxlength="100"
                show-word-limit
                @blur="handleCustomTagsInput"
              />
            </el-form-item>
          </div>
        </div>
        
        <!-- 图片设置 -->
        <div class="form-section">
          <h2 class="section-title">图片设置</h2>
          <div class="form-row">
            <el-form-item label="机构封面" prop="coverImage" class="form-item">
              <el-upload 
                ref="coverUploadRef" 
                :auto-upload="false"
                :on-change="handleCoverUpload"
                :show-file-list="false"
                :file-list="coverFileList"
              >
                <el-button type="primary">上传封面图片</el-button>
                <template #tip>
                  <div class="el-upload__tip">
                    支持JPG、PNG格式，建议尺寸1920*600，文件大小不超过5MB
                  </div>
                </template>
              </el-upload>
              <div v-if="institutionForm.coverImage" class="upload-preview">
                <img :src="institutionForm.coverImage" alt="机构封面" class="cover-image">
                <el-button type="text" @click="removeCover">移除</el-button>
              </div>
            </el-form-item>
            
            <el-form-item label="环境图片" prop="environmentImages" class="form-item">
              <el-upload 
                ref="environmentUploadRef" 
                :auto-upload="false"
                :on-change="handleEnvironmentUpload"
                multiple
                :show-file-list="false"
                :file-list="environmentFileList"
              >
                <el-button>上传环境图片</el-button>
                <template #tip>
                  <div class="el-upload__tip">
                    支持JPG、PNG格式，单个文件大小不超过5MB
                  </div>
                </template>
              </el-upload>
              <div v-if="environmentFileList.length > 0" class="environment-preview">
                <div v-for="(file, index) in environmentFileList" :key="index" class="environment-item">
                  <img :src="file.url" alt="环境图片" class="environment-image">
                  <el-button type="text" @click="removeEnvironment(index)">移除</el-button>
                </div>
              </div>
            </el-form-item>
          </div>
        </div>
        
        <!-- 额外设置 -->
        <div class="form-section">
          <h2 class="section-title">额外设置</h2>
          <div class="form-row">
            <el-form-item label="是否热门" prop="isHot" class="form-item">
              <el-switch v-model="institutionForm.isHot" />
            </el-form-item>
            
            <el-form-item label="是否推荐" prop="isRecommended" class="form-item">
              <el-switch v-model="institutionForm.isRecommended" />
            </el-form-item>
          </div>
          
          <div class="form-row">
            <el-form-item label="评分设置" prop="rating" class="form-item">
              <el-rate v-model="institutionForm.rating" :max="5" :step="0.1" show-score score-template="{{ value }}" />
            </el-form-item>
            
            <el-form-item label="排序权重" prop="sortWeight" class="form-item">
              <el-slider v-model="institutionForm.sortWeight" :min="0" :max="100" />
            </el-form-item>
          </div>
        </div>
        
        <!-- 提交按钮 -->
        <div class="form-actions">
          <el-button @click="handleCancel">取消</el-button>
          <el-button type="primary" @click="handleSubmit">保存修改</el-button>
        </div>
      </el-form>
    </div>
    
    <!-- 提交成功对话框 -->
    <el-dialog v-model="successDialogVisible" title="保存成功" width="30%">
      <div class="success-message">
        <el-icon><Check /></el-icon>
        <p>机构信息已成功更新！</p>
      </div>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="handleViewInstitution">查看机构</el-button>
          <el-button type="primary" @click="handleBackToList">返回列表</el-button>
        </span>
      </template>
    </el-dialog>
    
    <!-- 加载失败提示 -->
    <div v-if="error" class="error-container">
      <el-icon><Warning /></el-icon>
      <span>{{ error }}</span>
      <el-button type="primary" @click="loadInstitutionDetail">重新加载</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, FormInstance, FormRules } from 'element-plus'
import { Loading, Check, Warning } from '@element-plus/icons-vue'
import { getInstitutionById, updateInstitution } from '@/api/institution'
import type { Institution } from '@/types/api'

// 定义InstitutionForm类型
interface InstitutionForm {
  id: number
  name: string
  shortName?: string
  type: string
  level: string
  phone: string
  email: string
  website?: string
  establishmentYear?: number
  scale: string
  status: string
  businessScope: string[]
  province: string
  city: string
  district: string
  street: string
  address: string
  longitude?: number | null
  latitude?: number | null
  description: string
  advantages?: string
  recruitmentScope?: string
  businessLicense: string
  qualifications: string[]
  legalPerson: string
  contactPersonPhone: string
  businessHours?: string
  featureTags: string[]
  customTags: string[]
  coverImage: string
  environmentImages: string[]
  isHot: boolean
  isRecommended: boolean
  rating: number
  sortWeight: number
}

const route = useRoute()
const router = useRouter()

// 表单引用
const institutionFormRef = ref<FormInstance>()

// 加载状态
const loading = ref(true)
const error = ref('')

// 机构ID
const institutionId = route.params.id ? String(route.params.id) : ''

// 调试信息
console.log('路由参数:', route.params)
console.log('机构ID:', institutionId)

// 验证机构ID
if (!institutionId) {
  console.error('机构ID缺失:', route.params)
  error.value = '机构ID无效，请检查URL'
  loading.value = false
}

// 表单数据
const institutionForm = reactive<InstitutionForm>({
  id: 0,
  name: '',
  shortName: '',
  type: 'training',
  level: 'intermediate',
  phone: '',
  email: '',
  website: '',
  establishmentYear: new Date().getFullYear(),
  scale: 'medium',
  status: 'normal',
  businessScope: [],
  province: '',
  city: '',
  district: '',
  street: '',
  address: '',
  longitude: null,
  latitude: null,
  description: '',
  advantages: '',
  recruitmentScope: '',
  businessLicense: '',
  qualifications: [],
  legalPerson: '',
  contactPersonPhone: '',
  businessHours: '',
  featureTags: [],
  customTags: [],
  coverImage: '',
  environmentImages: [],
  isHot: false,
  isRecommended: false,
  rating: 4.0,
  sortWeight: 50
})

// 图片上传相关
const licenseFileList = ref<any[]>([])
const qualificationFileList = ref<any[]>([])
const coverFileList = ref<any[]>([])
const environmentFileList = ref<any[]>([])

// 自定义标签输入
const customTagsText = ref('')

// 成功对话框
const successDialogVisible = ref(false)

// 区域数据
const provinces = ref([
  { label: '北京市', value: 'beijing' },
  { label: '上海市', value: 'shanghai' },
  { label: '广东省', value: 'guangdong' },
  { label: '江苏省', value: 'jiangsu' },
  { label: '浙江省', value: 'zhejiang' },
  { label: '四川省', value: 'sichuan' },
  { label: '山东省', value: 'shandong' },
  { label: '河南省', value: 'henan' },
  { label: '河北省', value: 'hebei' },
  { label: '湖南省', value: 'hunan' }
])

const cities = ref<any[]>([])
const districts = ref<any[]>([])

// 特色标签
const featureTags = ref([
  { label: '名师授课', value: 'famousTeacher' },
  { label: '小班教学', value: 'smallClass' },
  { label: '个性化定制', value: 'personalized' },
  { label: '免费试听', value: 'freeTrial' },
  { label: '一对一辅导', value: 'oneToOne' },
  { label: '课后辅导', value: 'afterSchool' },
  { label: '在线课程', value: 'onlineCourse' },
  { label: '国际课程', value: 'internationalCourse' },
  { label: '竞赛辅导', value: 'competition' },
  { label: '升学指导', value: 'admissionGuidance' }
])

// 表单验证规则
const institutionRules = reactive<FormRules>({
  name: [
    { required: true, message: '请输入机构名称', trigger: 'blur' },
    { min: 2, max: 50, message: '机构名称长度应在 2 到 50 个字符之间', trigger: 'blur' }
  ],
  phone: [
    { required: true, message: '请输入联系电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$|^0\d{2,3}-\d{7,8}$/, message: '请输入正确的联系电话格式', trigger: 'blur' }
  ],
  email: [
    { pattern: /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$/, message: '请输入正确的邮箱地址格式', trigger: 'blur' }
  ],
  province: [
    { required: true, message: '请选择省/市', trigger: 'change' }
  ],
  city: [
    { required: true, message: '请选择城市', trigger: 'change' }
  ],
  district: [
    { required: true, message: '请选择区/县', trigger: 'change' }
  ],
  street: [
    { required: true, message: '请输入街道信息', trigger: 'blur' }
  ],
  address: [
    { required: true, message: '请输入详细地址', trigger: 'blur' },
    { min: 5, max: 200, message: '详细地址长度应在 5 到 200 个字符之间', trigger: 'blur' }
  ],
  description: [
    { required: true, message: '请输入机构简介', trigger: 'blur' },
    { min: 20, max: 1000, message: '机构简介长度应在 20 到 1000 个字符之间', trigger: 'blur' }
  ],
  businessLicense: [
    { required: true, message: '请上传营业执照', trigger: 'change' }
  ],
  legalPerson: [
    { required: true, message: '请输入法人姓名', trigger: 'blur' }
  ],
  contactPersonPhone: [
    { required: true, message: '请输入联系人电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$|^0\d{2,3}-\d{7,8}$/, message: '请输入正确的联系电话格式', trigger: 'blur' }
  ],
  coverImage: [
    { required: true, message: '请上传机构封面图片', trigger: 'change' }
  ],
  rating: [
    { required: true, message: '请设置机构评分', trigger: 'change' }
  ]
})

// 方法
const loadInstitutionDetail = async () => {
  if (!institutionId) {
    loading.value = false
    error.value = '机构ID无效'
    return
  }
  
  try {
    loading.value = true
    error.value = ''
    
    const response = await getInstitutionById(Number(institutionId))
    
    let institutionData: Institution | null = null
    
    // 如果没有获取到数据，使用模拟数据
    if (!response?.data) {
      institutionData = generateMockInstitutionDetail()
    } else {
      institutionData = response.data
    }
    
    if (institutionData) {
      // 填充表单数据
      populateFormData(institutionData)
    } else {
      error.value = '未找到该机构信息'
    }
  } catch (err) {
    console.error('加载机构详情失败:', err)
    error.value = '加载机构详情失败，请稍后重试'
    
    // 加载失败时使用模拟数据
    const mockData = generateMockInstitutionDetail()
    populateFormData(mockData)
  } finally {
    loading.value = false
  }
}

const populateFormData = (data: Institution) => {
  // 基本信息
  institutionForm.id = data.id
  institutionForm.name = data.name
  institutionForm.shortName = data.shortName || ''
  institutionForm.type = data.type || 'training'
  institutionForm.level = data.level || 'intermediate'
  institutionForm.phone = data.phone
  institutionForm.email = data.email || ''
  institutionForm.website = data.website || ''
  institutionForm.establishmentYear = data.establishmentYear || new Date().getFullYear()
  institutionForm.scale = data.scale || 'medium'
  institutionForm.status = data.status || 'normal'
  institutionForm.businessScope = data.businessScope || []
  
  // 地址信息
  institutionForm.province = data.province || ''
  institutionForm.city = data.city || ''
  institutionForm.district = data.district || ''
  institutionForm.street = data.street || ''
  institutionForm.address = data.address
  institutionForm.longitude = data.longitude || null
  institutionForm.latitude = data.latitude || null
  
  // 详细描述
  institutionForm.description = data.description
  institutionForm.advantages = data.advantages || ''
  institutionForm.recruitmentScope = data.recruitmentScope || ''
  
  // 经营信息
  institutionForm.businessLicense = data.businessLicense || ''
  institutionForm.qualifications = data.qualifications || []
  institutionForm.legalPerson = data.legalPerson || ''
  institutionForm.contactPersonPhone = data.contactPersonPhone || ''
  institutionForm.businessHours = data.businessHours || ''
  
  // 特色标签
  institutionForm.featureTags = data.featureTags || []
  institutionForm.customTags = data.customTags || []
  customTagsText.value = (data.customTags || []).join(', ')
  
  // 图片设置
  institutionForm.coverImage = data.coverImage || ''
  institutionForm.environmentImages = data.environmentImages || []
  
  // 额外设置
  institutionForm.isHot = data.isHot || false
  institutionForm.isRecommended = data.isRecommended || false
  institutionForm.rating = data.rating || 4.0
  institutionForm.sortWeight = data.sortWeight || 50
  
  // 处理上传文件列表
  if (institutionForm.businessLicense) {
    licenseFileList.value = [{ url: institutionForm.businessLicense }]
  }
  
  if (institutionForm.qualifications.length > 0) {
    qualificationFileList.value = institutionForm.qualifications.map((url, index) => ({
      url,
      uid: `qualification-${index}`
    }))
  }
  
  if (institutionForm.coverImage) {
    coverFileList.value = [{ url: institutionForm.coverImage }]
  }
  
  if (institutionForm.environmentImages.length > 0) {
    environmentFileList.value = institutionForm.environmentImages.map((url, index) => ({
      url,
      uid: `environment-${index}`
    }))
  }
  
  // 初始化区域数据
  handleProvinceChange()
  handleCityChange()
}

const getYears = () => {
  const currentYear = new Date().getFullYear()
  const years = []
  for (let i = currentYear; i >= 1950; i--) {
    years.push(i)
  }
  return years
}

const handleProvinceChange = () => {
  // 清空城市和区县
  if (institutionForm.province !== (route.query.lastProvince as string)) {
    institutionForm.city = ''
    institutionForm.district = ''
    districts.value = []
  }
  
  // 根据省份获取城市数据（模拟）
  if (institutionForm.province === 'beijing') {
    cities.value = [
      { label: '北京市', value: 'beijing' }
    ]
  } else if (institutionForm.province === 'shanghai') {
    cities.value = [
      { label: '上海市', value: 'shanghai' }
    ]
  } else if (institutionForm.province === 'guangdong') {
    cities.value = [
      { label: '广州市', value: 'guangzhou' },
      { label: '深圳市', value: 'shenzhen' },
      { label: '东莞市', value: 'dongguan' }
    ]
  } else {
    cities.value = [
      { label: '城市1', value: 'city1' },
      { label: '城市2', value: 'city2' },
      { label: '城市3', value: 'city3' }
    ]
  }
}

const handleCityChange = () => {
  // 清空区县
  if (institutionForm.city !== (route.query.lastCity as string)) {
    institutionForm.district = ''
  }
  
  // 根据城市获取区县数据（模拟）
  districts.value = [
    { label: '区县1', value: 'district1' },
    { label: '区县2', value: 'district2' },
    { label: '区县3', value: 'district3' }
  ]
}

const handleLicenseUpload = (file: any) => {
  // 模拟上传，实际项目中需要调用上传接口
  const reader = new FileReader()
  reader.onload = (e) => {
    institutionForm.businessLicense = e.target?.result as string
    licenseFileList.value = [file]
    ElMessage.success('营业执照上传成功')
  }
  reader.readAsDataURL(file.raw)
}

const removeLicense = () => {
  institutionForm.businessLicense = ''
  licenseFileList.value = []
  ElMessage.success('营业执照已移除')
}

const handleQualificationUpload = (file: any) => {
  // 模拟上传，实际项目中需要调用上传接口
  const reader = new FileReader()
  reader.onload = (e) => {
    const newFile = { ...file, url: e.target?.result as string }
    qualificationFileList.value.push(newFile)
    institutionForm.qualifications.push(e.target?.result as string)
    ElMessage.success('机构资质上传成功')
  }
  reader.readAsDataURL(file.raw)
}

const removeQualification = (index: number) => {
  qualificationFileList.value.splice(index, 1)
  institutionForm.qualifications.splice(index, 1)
  ElMessage.success('机构资质已移除')
}

const handleCoverUpload = (file: any) => {
  // 模拟上传，实际项目中需要调用上传接口
  const reader = new FileReader()
  reader.onload = (e) => {
    institutionForm.coverImage = e.target?.result as string
    coverFileList.value = [file]
    ElMessage.success('封面图片上传成功')
  }
  reader.readAsDataURL(file.raw)
}

const removeCover = () => {
  institutionForm.coverImage = ''
  coverFileList.value = []
  ElMessage.success('封面图片已移除')
}

const handleEnvironmentUpload = (file: any) => {
  // 模拟上传，实际项目中需要调用上传接口
  const reader = new FileReader()
  reader.onload = (e) => {
    const newFile = { ...file, url: e.target?.result as string }
    environmentFileList.value.push(newFile)
    institutionForm.environmentImages.push(e.target?.result as string)
    ElMessage.success('环境图片上传成功')
  }
  reader.readAsDataURL(file.raw)
}

const removeEnvironment = (index: number) => {
  environmentFileList.value.splice(index, 1)
  institutionForm.environmentImages.splice(index, 1)
  ElMessage.success('环境图片已移除')
}

const handleCustomTagsInput = () => {
  if (customTagsText.value.trim()) {
    const tags = customTagsText.value.split(',').map(tag => tag.trim()).filter(tag => tag)
    institutionForm.customTags = tags
  } else {
    institutionForm.customTags = []
  }
}

const handleSubmit = async () => {
  if (!institutionFormRef.value) return
  
  try {
    await institutionFormRef.value.validate()
    
    // 提交表单数据
    const response = await updateInstitution(institutionForm)
    
    // 模拟成功响应
    if (!response) {
      // 模拟更新成功
      successDialogVisible.value = true
    } else {
      successDialogVisible.value = true
    }
    
    ElMessage.success('机构信息更新成功')
  } catch (error) {
    console.error('更新机构信息失败:', error)
    ElMessage.error('更新机构信息失败，请稍后重试')
  }
}

const handleCancel = () => {
  // 确认是否放弃编辑
  if (hasFormDataChanged()) {
    ElMessage.confirm('您有未保存的修改，确定要离开吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }).then(() => {
      router.back()
    }).catch(() => {
      // 取消离开
    })
  } else {
    router.back()
  }
}

const hasFormDataChanged = (): boolean => {
  // 检查表单是否有修改
  // 这里简化处理，实际项目中需要更复杂的比较逻辑
  return institutionForm.name !== '' ||
         institutionForm.phone !== '' ||
         institutionForm.address !== '' ||
         institutionForm.description !== ''
}

const handleViewInstitution = () => {
  // 跳转到机构详情页
  router.push({ name: 'InstitutionDetail', params: { id: institutionId } })
}

const handleBackToList = () => {
  // 返回到机构管理列表
  router.push('/admin/institutions')
}

// 生成模拟机构详情数据
const generateMockInstitutionDetail = (): Institution => {
  return {
    id: institutionId as number || 1,
    name: '优学教育精品校区',
    shortName: '优学教育',
    type: 'training',
    level: 'intermediate',
    phone: '010-12345678',
    email: 'contact@youxue.com',
    website: 'www.youxue.com',
    establishmentYear: 2005,
    scale: 'medium',
    status: 'normal',
    businessScope: ['k12', 'language', 'art'],
    province: 'beijing',
    city: 'beijing',
    district: 'haidian',
    street: '中关村大街1号',
    address: '北京市海淀区中关村大街1号科技大厦A座5层',
    longitude: 116.397128,
    latitude: 39.916527,
    description: '优学教育创立于2005年，是一家专注于K12教育的综合性培训机构。我们拥有一支高素质的教师团队，其中80%以上具有硕士及以上学历，教学经验丰富。我们采用个性化的教学方式，为每个学生量身定制学习计划，帮助学生提高学习成绩，培养学习兴趣和良好的学习习惯。多年来，我们已经帮助数万名学生实现了自己的升学梦想，受到了家长和学生的广泛好评。',
    advantages: '1. 专业师资：80%以上教师具有硕士及以上学历，教学经验丰富\n2. 个性化教学：为每个学生量身定制学习计划，因材施教\n3. 完善的教学体系：系统化的课程设置和科学的教学方法\n4. 良好的学习环境：现代化的教学设施和舒适的学习环境',
    recruitmentScope: '小学、初中、高中各年级学生',
    businessLicense: '/business-license.jpg',
    qualifications: ['/qualification-1.jpg', '/qualification-2.jpg'],
    legalPerson: '张三',
    contactPersonPhone: '13800138000',
    businessHours: '周一至周五 9:00-21:00，周六至周日 8:00-22:00',
    featureTags: ['famousTeacher', 'smallClass', 'personalized', 'freeTrial'],
    customTags: ['优秀师资', '优质服务'],
    coverImage: '/institution-1.jpg',
    environmentImages: ['/environment-1.jpg', '/environment-2.jpg', '/environment-3.jpg'],
    isHot: true,
    isRecommended: true,
    rating: 4.8,
    sortWeight: 80,
    reviewCount: 235,
    courseCount: 25,
    minPrice: 800,
    maxPrice: 8800,
    categories: [
      { id: 1, name: '小学教育' },
      { id: 2, name: '初中教育' },
      { id: 3, name: '高中教育' }
    ],
    features: [
      { id: 1, name: '名师授课' },
      { id: 2, name: '个性化定制' },
      { id: 3, name: '小班教学' },
      { id: 4, name: '免费试听' },
      { id: 5, name: '课后辅导' }
    ]
  }
}

// 生命周期
onMounted(() => {
  loadInstitutionDetail()
})
</script>

<style scoped lang="scss">
.edit-institution-container {
  background: #f0f2f5;
  min-height: 100vh;
  padding: 20px;
}

.loading-container,
.error-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 50vh;
  gap: 16px;
  color: #666;
}

.loading-container i,
.error-container i {
  font-size: 48px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #fff;
  padding: 20px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.page-header h1 {
  font-size: 24px;
  font-weight: 600;
  color: #333;
  margin: 0;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.el-breadcrumb {
  background: #fff;
  padding: 12px 24px;
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.form-container {
  background: #fff;
  padding: 24px;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.form-section {
  margin-bottom: 32px;
  padding-bottom: 24px;
  border-bottom: 1px solid #f0f0f0;
}

.form-section:last-child {
  border-bottom: none;
  margin-bottom: 0;
  padding-bottom: 0;
}

.section-title {
  font-size: 18px;
  font-weight: 600;
  color: #333;
  margin: 0 0 20px 0;
  padding: 0;
}

.form-row {
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
  margin-bottom: 24px;
}

.form-row:last-child {
  margin-bottom: 0;
}

.form-item {
  flex: 1;
  min-width: 300px;
}

.form-item.full-width {
  flex: 100%;
  min-width: 100%;
}

.upload-preview {
  margin-top: 12px;
}

.license-image,
.cover-image {
  max-width: 200px;
  max-height: 150px;
  object-fit: contain;
  border: 1px solid #e8e8e8;
  border-radius: 4px;
  padding: 4px;
}

.qualifications-preview,
.environment-preview {
  margin-top: 12px;
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.qualification-item,
.environment-item {
  position: relative;
}

.qualification-image,
.environment-image {
  width: 120px;
  height: 120px;
  object-fit: contain;
  border: 1px solid #e8e8e8;
  border-radius: 4px;
  padding: 4px;
}

.qualification-item .el-button,
.environment-item .el-button {
  position: absolute;
  top: 0;
  right: 0;
  background: rgba(0, 0, 0, 0.5);
  color: white;
  padding: 2px;
  min-width: auto;
  height: 24px;
  line-height: 24px;
  border-radius: 0 4px 0 4px;
}

.qualification-item .el-button:hover,
.environment-item .el-button:hover {
  background: rgba(0, 0, 0, 0.7);
  color: white;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding-top: 24px;
  border-top: 1px solid #f0f0f0;
}

.success-message {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 20px 0;
}

.success-message i {
  font-size: 48px;
  color: #52c41a;
  margin-bottom: 16px;
}

.success-message p {
  font-size: 16px;
  color: #333;
  margin: 0;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .form-item {
    min-width: 250px;
  }
}

@media (max-width: 768px) {
  .edit-institution-container {
    padding: 10px;
  }
  
  .page-header {
    flex-direction: column;
    align-items: stretch;
    gap: 16px;
    padding: 16px;
  }
  
  .header-actions {
    justify-content: flex-end;
  }
  
  .el-breadcrumb {
    padding: 12px 16px;
    overflow-x: auto;
    white-space: nowrap;
  }
  
  .form-container {
    padding: 16px;
  }
  
  .form-row {
    flex-direction: column;
    gap: 16px;
  }
  
  .form-item {
    min-width: 100%;
  }
  
  .section-title {
    font-size: 16px;
  }
  
  .form-actions {
    flex-direction: column;
  }
  
  .dialog-footer {
    flex-direction: column;
  }
}
</style>