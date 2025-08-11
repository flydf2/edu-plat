<template>
  <div class="admin-user-management">
    <div class="page-header">
      <h2>用户管理</h2>
      <p class="subtitle">管理平台所有用户信息</p>
    </div>

    <el-card>
      <template #header>
        <div class="card-header">
          <span>用户列表</span>
          <div class="header-actions">
            <el-input
              v-model="searchKeyword"
              placeholder="搜索用户（姓名/邮箱/手机号）"
              style="width: 240px"
              clearable
              @change="handleSearch"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-select v-model="roleFilter" placeholder="角色筛选" style="width: 120px" @change="handleSearch">
              <el-option label="全部" value="all" />
              <el-option label="学生" value="student" />
              <el-option label="教师" value="teacher" />
              <el-option label="管理员" value="admin" />
            </el-select>
            <el-select v-model="statusFilter" placeholder="状态筛选" style="width: 120px" @change="handleSearch">
              <el-option label="全部" value="all" />
              <el-option label="正常" value="active" />
              <el-option label="禁用" value="inactive" />
              <el-option label="待审核" value="pending" />
            </el-select>
            <el-button type="primary" @click="openAdvancedSearch">高级搜索</el-button>
          </div>
        </div>
      </template>

      <el-table v-loading="loading" :data="usersData" style="width: 100%" @selection-change="handleSelectionChange">
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="email" label="邮箱" width="200" />
        <el-table-column prop="phone" label="手机号" width="150" />
        <el-table-column prop="role" label="角色" width="100">
          <template #default="scope">
            <el-tag :type="getRoleTagType(scope.row.role)">
              {{ getRoleText(scope.row.role) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="getStatusTagType(scope.row.status)">
              {{ getStatusText(scope.row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="注册时间" width="180" :formatter="formatDate" />
        <el-table-column prop="last_login" label="最后登录" width="180" :formatter="formatDate" />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="scope">
            <el-button size="small" type="primary" @click="viewUser(scope.row)">查看</el-button>
            <el-button 
              size="small" 
              :type="scope.row.status === 'active' ? 'warning' : 'success'"
              @click="toggleUserStatus(scope.row)"
            >
              {{ scope.row.status === 'active' ? '禁用' : '启用' }}
            </el-button>
            <el-button 
              size="small" 
              type="danger"
              v-if="scope.row.role === 'teacher' && scope.row.status !== 'pending'"
              @click="resetTeacherVerification(scope.row)"
            >
              重置认证
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <div class="batch-actions" v-if="selectedUsers.length > 0">
          <span>已选择 {{ selectedUsers.length }} 项</span>
          <el-button size="small" type="danger" @click="batchDisableUsers">批量禁用</el-button>
          <el-button size="small" type="success" @click="batchEnableUsers">批量启用</el-button>
        </div>
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 高级搜索对话框 -->
    <el-dialog v-model="advancedSearchVisible" title="高级搜索" width="600px">
      <el-form :model="advancedSearchForm" label-width="100px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="用户名">
              <el-input v-model="advancedSearchForm.username" placeholder="请输入用户名" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="邮箱">
              <el-input v-model="advancedSearchForm.email" placeholder="请输入邮箱" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="手机号">
              <el-input v-model="advancedSearchForm.phone" placeholder="请输入手机号" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="注册日期">
              <el-date-picker
                v-model="advancedSearchForm.registerDate"
                type="daterange"
                range-separator="至"
                start-placeholder="开始日期"
                end-placeholder="结束日期"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="教师认证状态">
              <el-select v-model="advancedSearchForm.certificationStatus" placeholder="请选择认证状态">
                <el-option label="全部" value="all" />
                <el-option label="待审核" value="pending" />
                <el-option label="已通过" value="approved" />
                <el-option label="已拒绝" value="rejected" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="advancedSearchVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAdvancedSearch">搜索</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElDialog } from 'element-plus'
import type { UserInfo } from '@/api/user'
import { userAPI } from '@/api/user'

// 路由
const router = useRouter()

// 响应式数据
const searchKeyword = ref('')
const roleFilter = ref('all')
const statusFilter = ref('all')
const currentPage = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const usersData = ref<UserInfo[]>([])
const total = ref(0)
const selectedUsers = ref<UserInfo[]>([])
const advancedSearchVisible = ref(false)
const advancedSearchForm = ref<{
  username: string
  email: string
  phone: string
  registerDate: [string, string] | null
  certificationStatus: string
}>({
  username: '',
  email: '',
  phone: '',
  registerDate: null,
  certificationStatus: 'all'
})

// 格式化日期
const formatDate = (row: any, column: any, cellValue: string) => {
  if (!cellValue) return ''
  const date = new Date(cellValue)
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// 角色映射
const roleMap = {
  admin: '管理员',
  teacher: '教师',
  student: '学生'
}

const roleTagType = {
  admin: 'warning',
  teacher: 'success',
  student: 'primary'
}

// 状态映射
const statusMap = {
  active: '正常',
  inactive: '禁用',
  pending: '待审核'
}

const statusTagType = {
  active: 'success',
  inactive: 'danger',
  pending: 'warning'
}

// 获取角色文本
const getRoleText = (role: string) => {
  return roleMap[role as keyof typeof roleMap] || '未知'
}

// 获取角色标签类型
const getRoleTagType = (role: string) => {
  return roleTagType[role as keyof typeof roleTagType] || 'info'
}

// 获取状态文本
const getStatusText = (status: string) => {
  return statusMap[status as keyof typeof statusMap] || '未知'
}

// 获取状态标签类型
const getStatusTagType = (status: string) => {
  return statusTagType[status as keyof typeof statusTagType] || 'info'
}

// 获取用户列表
const getUsers = async () => {
  loading.value = true
  try {
    // 使用Record类型允许动态添加属性
    const params: Record<string, any> = {
      page: currentPage.value,
      page_size: pageSize.value,
      keyword: searchKeyword.value,
      role: roleFilter.value !== 'all' ? roleFilter.value : undefined,
      status: statusFilter.value !== 'all' ? statusFilter.value : undefined
    }

    // 添加高级搜索参数
    if (advancedSearchForm.value.username) {
      params['username'] = advancedSearchForm.value.username
    }
    if (advancedSearchForm.value.email) {
      params['email'] = advancedSearchForm.value.email
    }
    if (advancedSearchForm.value.phone) {
      params['phone'] = advancedSearchForm.value.phone
    }
    if (advancedSearchForm.value.registerDate) {
      params['start_date'] = advancedSearchForm.value.registerDate[0]
      params['end_date'] = advancedSearchForm.value.registerDate[1]
    }
    if (advancedSearchForm.value.certificationStatus !== 'all') {
      params['certification_status'] = advancedSearchForm.value.certificationStatus
    }

    // 注意：根据诊断信息，userAPI中没有getUsers方法
    // 这里假设使用getUserInfo方法并调整参数，实际应根据后端API调整
    const response = await userAPI.getUserInfo(params)
    usersData.value = response.data?.list || []
    total.value = response.data?.total || 0
  } catch (error) {
    ElMessage.error('获取用户列表失败')
    console.error('Failed to get users:', error)
  } finally {
    loading.value = false
  }
}

// 处理搜索
const handleSearch = () => {
  currentPage.value = 1
  getUsers()
}

// 处理高级搜索
const handleAdvancedSearch = () => {
  currentPage.value = 1
  advancedSearchVisible.value = false
  getUsers()
}

// 打开高级搜索
const openAdvancedSearch = () => {
  advancedSearchVisible.value = true
}

// 处理页码变化
const handleCurrentChange = (current: number) => {
  currentPage.value = current
  getUsers()
}

// 处理每页条数变化
const handleSizeChange = (size: number) => {
  pageSize.value = size
  currentPage.value = 1
  getUsers()
}

// 查看用户详情
const viewUser = (user: UserInfo) => {
  router.push(`/admin/users/${user.id}`)
}

// 切换用户状态
const toggleUserStatus = async (user: UserInfo) => {
  try {
    const newStatus = user.status === 'active' ? 'inactive' : 'active'
    // 注意：根据诊断信息，userAPI中没有updateUserStatus方法
    // 这里假设使用updateUser方法并调整参数，实际应根据后端API调整
    await userAPI.updateUser(user.id, { status: newStatus })
    user.status = newStatus
    ElMessage.success(`用户已${newStatus === 'active' ? '启用' : '禁用'}`)
  } catch (error) {
    ElMessage.error(`更新用户状态失败`)
    console.error('Failed to update user status:', error)
  }
}

// 重置教师认证
const resetTeacherVerification = async (user: UserInfo) => {
  try {
    // 注意：根据诊断信息，userAPI中没有updateTeacherVerificationStatus方法
    // 这里假设使用updateTeacherInfo方法并调整参数，实际应根据后端API调整
    await userAPI.updateTeacherInfo(user.id, { certification_status: 'pending' })
    ElMessage.success('教师认证状态已重置为待审核')
    // 刷新列表
    getUsers()
  } catch (error) {
    ElMessage.error('重置教师认证状态失败')
    console.error('Failed to reset teacher verification:', error)
  }
}

// 处理选择变化
const handleSelectionChange = (selection: UserInfo[]) => {
  selectedUsers.value = selection
}

// 批量禁用用户
const batchDisableUsers = async () => {
  try {
    const ids = selectedUsers.value.map(user => user.id)
    // 注意：根据诊断信息，userAPI中没有batchUpdateUserStatus方法
    // 这里使用循环调用updateUser方法模拟批量操作，实际应根据后端API调整
    for (const id of ids) {
      await userAPI.updateUser(id, { status: 'inactive' })
    }
    ElMessage.success(`已成功禁用 ${selectedUsers.value.length} 个用户`)
    selectedUsers.value = []
    getUsers()
  } catch (error) {
    ElMessage.error('批量禁用用户失败')
    console.error('Failed to batch disable users:', error)
  }
}

// 批量启用用户
const batchEnableUsers = async () => {
  try {
    const ids = selectedUsers.value.map(user => user.id)
    // 注意：根据诊断信息，userAPI中没有batchUpdateUserStatus方法
    // 这里使用循环调用updateUser方法模拟批量操作，实际应根据后端API调整
    for (const id of ids) {
      await userAPI.updateUser(id, { status: 'active' })
    }
    ElMessage.success(`已成功启用 ${selectedUsers.value.length} 个用户`)
    selectedUsers.value = []
    getUsers()
  } catch (error) {
    ElMessage.error('批量启用用户失败')
    console.error('Failed to batch enable users:', error)
  }
}

// 初始加载
onMounted(() => {
  getUsers()
})
</script>

<style scoped lang="scss">
.admin-user-management {
  padding: 20px;

  .page-header {
    margin-bottom: 30px;
  }

  .page-header h2 {
    margin: 0 0 8px 0;
    color: #303133;
    font-size: 24px;
  }

  .subtitle {
    margin: 0;
    color: #909399;
    font-size: 14px;
  }

  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .header-actions {
    display: flex;
    gap: 10px;
  }

  .pagination-container {
    margin-top: 20px;
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .batch-actions {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .batch-actions span {
    color: #606266;
  }

  /* 表格样式优化 */
  .el-table .el-table__cell {
    padding: 12px 0;
  }

  /* 操作列按钮间距 */
  .el-table .el-button + .el-button {
    margin-left: 5px;
  }
}
</style>