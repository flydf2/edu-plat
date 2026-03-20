<template>
  <div class="teacher-verify-page">
    <div class="container">
      <div class="page-header">
        <h1>教师审核</h1>
        <p>审核教师认证申请</p>
      </div>

      <el-card class="verify-card">
        <template #header>
          <div class="card-header">
            <span>待审核教师列表</span>
            <div class="search-container">
              <el-input
                v-model="searchQuery"
                placeholder="搜索教师姓名或ID"
                prefix-icon="Search"
                class="search-input"
              />
              <el-button type="primary" @click="searchTeachers">搜索</el-button>
            </div>
          </div>
        </template>

        <el-table
          :data="pendingTeachers"
          border
          style="width: 100%"
          class="teachers-table"
        >
          <el-table-column prop="id" label="教师ID" width="80" />
          <el-table-column prop="name" label="姓名" width="120" />
          <el-table-column prop="email" label="邮箱" width="200" />
          <el-table-column prop="phone" label="电话" width="150" />
          <el-table-column prop="subjects" label="申请科目" width="200">
            <template #default="scope">
              <span v-for="(subject, index) in scope.row.subjects" :key="index" class="subject-tag">
                {{ subject }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="applyTime" label="申请时间" width="180" />
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="viewDetails(scope.row.id)">查看详情</el-button>
              <el-button type="success" size="small" @click="approveApplication(scope.row.id)">通过</el-button>
              <el-button type="danger" size="small" @click="rejectApplication(scope.row.id)">拒绝</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="pagination-container">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="total"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </el-card>

      <!-- 详情弹窗 -->
      <el-dialog
        v-model="showDetailDialog"
        title="教师认证详情"
        :width="'80%'"
        :before-close="handleDetailDialogClose"
      >
        <div v-if="currentTeacher" class="teacher-detail">
          <div class="detail-section">
            <h3>基本信息</h3>
            <el-descriptions title="" :column="2" border>
              <el-descriptions-item label="教师ID">{{ currentTeacher.id }}</el-descriptions-item>
              <el-descriptions-item label="姓名">{{ currentTeacher.name }}</el-descriptions-item>
              <el-descriptions-item label="邮箱">{{ currentTeacher.email }}</el-descriptions-item>
              <el-descriptions-item label="电话">{{ currentTeacher.phone }}</el-descriptions-item>
              <el-descriptions-item label="身份证号">{{ currentTeacher.idCard }}</el-descriptions-item>
              <el-descriptions-item label="申请时间">{{ currentTeacher.applyTime }}</el-descriptions-item>
            </el-descriptions>
          </div>

          <div class="detail-section">
            <h3>教育背景</h3>
            <el-descriptions title="" :column="2" border>
              <el-descriptions-item label="学历">{{ formatEducation(currentTeacher.education) }}</el-descriptions-item>
              <el-descriptions-item label="毕业院校">{{ currentTeacher.school }}</el-descriptions-item>
              <el-descriptions-item label="专业">{{ currentTeacher.major }}</el-descriptions-item>
              <el-descriptions-item label="毕业时间">{{ currentTeacher.graduationDate }}</el-descriptions-item>
            </el-descriptions>
          </div>

          <div class="detail-section">
            <h3>教学信息</h3>
            <el-descriptions title="" :column="1" border>
              <el-descriptions-item label="教学科目">
                <span v-for="(subject, index) in currentTeacher.subjects" :key="index" class="subject-tag">
                  {{ subject }}
                </span>
              </el-descriptions-item>
              <el-descriptions-item label="教学经历">{{ currentTeacher.teachingExperience }}</el-descriptions-item>
              <el-descriptions-item label="个人陈述">{{ currentTeacher.personalStatement }}</el-descriptions-item>
            </el-descriptions>
          </div>

          <div class="detail-section">
            <h3>证书文件</h3>
            <div class="certificate-files">
              <div v-for="(file, index) in currentTeacher.certificates" :key="index" class="file-item">
                <el-icon><Document /></el-icon>
                <span class="file-name">{{ file.name }}</span>
                <el-button type="text" @click="downloadFile(file.url)">下载</el-button>
              </div>
            </div>
          </div>
        </div>

        <template #footer>
          <div class="dialog-footer">
            <el-button @click="showDetailDialog = false">关闭</el-button>
            <el-button type="success" @click="approveApplication(currentTeacher?.id)">通过认证</el-button>
            <el-button type="danger" @click="rejectApplication(currentTeacher?.id)">拒绝申请</el-button>
          </div>
        </template>
      </el-dialog>

      <!-- 拒绝原因弹窗 -->
      <el-dialog
        v-model="showRejectDialog"
        title="拒绝原因"
        :width="'500px'"
      >
        <el-form ref="rejectFormRef" :model="rejectForm" :rules="rejectRules">
          <el-form-item prop="reason">
            <el-input
              v-model="rejectForm.reason"
              type="textarea"
              placeholder="请输入拒绝原因"
              rows="4"
            />
          </el-form-item>
        </el-form>

        <template #footer>
          <div class="dialog-footer">
            <el-button @click="showRejectDialog = false">取消</el-button>
            <el-button type="primary" @click="submitRejectReason">提交</el-button>
          </div>
        </template>
      </el-dialog>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElForm, ElPagination } from 'element-plus'
import { userAPI } from '@/api/user'

declare interface Teacher {
  id: number
  name: string
  email: string
  phone: string
  idCard: string
  education: string
  school: string
  major: string
  graduationDate: string
  subjects: string[]
  teachingExperience: string
  personalStatement: string
  certificates: { name: string; url: string }[]
  applyTime: string
  status: string
}

declare interface RejectForm {
  reason: string
}

const pendingTeachers = ref<Teacher[]>([])
const currentTeacher = ref<Teacher | null>(null)
const showDetailDialog = ref(false)
const showRejectDialog = ref(false)
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const rejectForm = reactive<RejectForm>({ reason: '' })
const rejectFormRef = ref<InstanceType<typeof ElForm>>()
const teacherIdToReject = ref<number | null>(null)

// 验证规则
const rejectRules = {
  reason: [{ required: true, message: '请输入拒绝原因', trigger: 'blur' }]
}

// 格式化学历
const formatEducation = (education: string) => {
  const educationMap: Record<string, string> = {
    highSchool: '高中及以下',
    college: '大专',
    bachelor: '本科',
    master: '硕士',
    doctor: '博士及以上'
  }
  return educationMap[education] || education
}

// 格式化科目
const formatSubjects = (subjects: string[]) => {
  const subjectMap: Record<string, string> = {
    chinese: '语文',
    math: '数学',
    english: '英语',
    physics: '物理',
    chemistry: '化学',
    biology: '生物',
    history: '历史',
    geography: '地理',
    politics: '政治',
    music: '音乐',
    art: '美术',
    pe: '体育',
    computer: '计算机'
  }
  return subjects.map(subject => subjectMap[subject] || subject)
}

// 搜索教师
const searchTeachers = () => {
  currentPage.value = 1
  loadPendingTeachers()
}

// 处理分页大小变化
const handleSizeChange = (size: number) => {
  pageSize.value = size
  loadPendingTeachers()
}

// 处理当前页码变化
const handleCurrentChange = (current: number) => {
  currentPage.value = current
  loadPendingTeachers()
}

// 查看详情
const viewDetails = async (teacherId: number) => {
  try {
    const response = await userAPI.getTeacherInfo(teacherId)
    const teacherData = response.data
    // 格式化科目
    teacherData.subjects = formatSubjects(teacherData.subjects)
    currentTeacher.value = teacherData
    showDetailDialog.value = true
  } catch (error: any) {
    const errorMessage = error.response?.data?.message || error.message || '获取教师详情失败'
    ElMessage.error(errorMessage)
    console.error('Get teacher details error:', error)
  }
}

// 批准申请
const approveApplication = async (teacherId: number | undefined) => {
  if (!teacherId) return

  try {
    await userAPI.updateTeacherVerificationStatus(teacherId, { status: 'approved' })
    ElMessage.success('教师认证已通过')
    showDetailDialog.value = false
    loadPendingTeachers()
  } catch (error: any) {
    const errorMessage = error.response?.data?.message || error.message || '操作失败，请稍后重试'
    ElMessage.error(errorMessage)
    console.error('Approve teacher certification error:', error)
  }
}

// 拒绝申请
const rejectApplication = (teacherId: number | undefined) => {
  if (!teacherId) return

  teacherIdToReject.value = teacherId
  rejectForm.reason = ''
  showRejectDialog.value = true
}

// 提交拒绝原因
const submitRejectReason = async () => {
  rejectFormRef.value?.validate(async (valid) => {
    if (valid && teacherIdToReject.value) {
      try {
        await userAPI.updateTeacherVerificationStatus(teacherIdToReject.value, { 
          status: 'rejected',
          reject_reason: rejectForm.reason
        })
        ElMessage.success('已拒绝教师认证申请')
        showRejectDialog.value = false
        showDetailDialog.value = false
        loadPendingTeachers()
      } catch (error: any) {
        const errorMessage = error.response?.data?.message || error.message || '操作失败，请稍后重试'
        ElMessage.error(errorMessage)
        console.error('Reject teacher certification error:', error)
      }
    }
  })
}

// 处理详情弹窗关闭
const handleDetailDialogClose = () => {
  showDetailDialog.value = false
  currentTeacher.value = null
}

// 下载文件
const downloadFile = (fileUrl: string) => {
  // 实现文件下载逻辑
  window.open(fileUrl, '_blank')
}

// 加载待审核教师
const loadPendingTeachers = async () => {
  try {
    const response = await userAPI.getPendingTeacherCertifications({
      page: currentPage.value,
      pageSize: pageSize.value,
      query: searchQuery.value
    })
    pendingTeachers.value = response.data.items
    total.value = response.data.total
  } catch (error: any) {
    const errorMessage = error.response?.data?.message || error.message || '获取待审核教师列表失败'
    ElMessage.error(errorMessage)
    console.error('Load pending teachers error:', error)
  }
}

// 初始加载
onMounted(() => {
  loadPendingTeachers()
})
</script>

<style lang="scss" scoped>
.teacher-verify-page {
  min-height: 100vh;
  background-color: #f5f7fa;
  padding: 20px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.page-header {
  margin-bottom: 30px;

  h1 {
    font-size: 2rem;
    color: #303133;
    margin-bottom: 10px;
  }

  p {
    font-size: 1.1rem;
    color: #606266;
  }
}

.verify-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}

.search-container {
  display: flex;
  gap: 10px;
}

.search-input {
  width: 250px;
}

.teachers-table {
  margin-top: 10px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

.teacher-detail {
  padding: 10px;
}

.detail-section {
  margin-bottom: 20px;
}

.detail-section h3 {
  font-size: 1.2rem;
  margin-bottom: 10px;
  color: #303133;
  border-bottom: 1px solid #e4e7ed;
  padding-bottom: 5px;
}

.subject-tag {
  display: inline-block;
  background-color: #f5f7fa;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  padding: 2px 8px;
  margin-right: 5px;
  margin-bottom: 5px;
  font-size: 0.9rem;
}

.certificate-files {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 10px;
}

.file-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  background-color: #f5f7fa;
  border-radius: 4px;
  width: 300px;
}

.file-name {
  flex: 1;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>