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
              placeholder="搜索用户"
              style="width: 200px"
              clearable
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-select v-model="roleFilter" placeholder="角色筛选" style="width: 120px">
              <el-option label="全部" value="all" />
              <el-option label="学生" value="student" />
              <el-option label="教师" value="teacher" />
              <el-option label="管理员" value="admin" />
            </el-select>
          </div>
        </div>
      </template>

      <el-table :data="filteredUsers" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="姓名" width="120" />
        <el-table-column prop="email" label="邮箱" width="200" />
        <el-table-column prop="role" label="角色" width="100">
          <template #default="scope">
            <el-tag :type="getRoleTagType(scope.row.role)">
              {{ getRoleText(scope.row.role) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.status === 'active' ? 'success' : 'danger'">
              {{ scope.row.status === 'active' ? '正常' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="注册时间" width="150" />
        <el-table-column prop="lastLogin" label="最后登录" width="150" />
        <el-table-column label="操作" width="200">
          <template #default="scope">
            <el-button size="small" @click="viewUser(scope.row)">查看</el-button>
            <el-button 
              size="small" 
              :type="scope.row.status === 'active' ? 'warning' : 'success'"
              @click="toggleUserStatus(scope.row)"
            >
              {{ scope.row.status === 'active' ? '禁用' : '启用' }}
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50]"
          :total="totalUsers"
          layout="total, sizes, prev, pager, next, jumper"
        />
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

export default {
  name: 'AdminUserManagement',
  components: { Search },
  setup() {
    const router = useRouter()
    const searchKeyword = ref('')
    const roleFilter = ref('all')
    const currentPage = ref(1)
    const pageSize = ref(20)

    const users = ref([
      {
        id: 1,
        name: '张小明',
        email: 'zhang@example.com',
        role: 'student',
        status: 'active',
        createdAt: '2024-01-10',
        lastLogin: '2024-01-15'
      },
      {
        id: 2,
        name: '李老师',
        email: 'li@example.com',
        role: 'teacher',
        status: 'active',
        createdAt: '2024-01-08',
        lastLogin: '2024-01-14'
      }
    ])

    const totalUsers = computed(() => users.value.length)
    
    const filteredUsers = computed(() => {
      let filtered = users.value
      
      if (searchKeyword.value) {
        filtered = filtered.filter(user => 
          user.name.includes(searchKeyword.value) ||
          user.email.includes(searchKeyword.value)
        )
      }
      
      if (roleFilter.value !== 'all') {
        filtered = filtered.filter(user => user.role === roleFilter.value)
      }
      
      return filtered
    })

    const getRoleTagType = (role) => {
      const typeMap = {
        student: 'primary',
        teacher: 'success',
        admin: 'warning'
      }
      return typeMap[role] || 'info'
    }

    const getRoleText = (role) => {
      const textMap = {
        student: '学生',
        teacher: '教师',
        admin: '管理员'
      }
      return textMap[role] || '未知'
    }

    const viewUser = (user) => {
      router.push(`/admin/users/${user.id}`)
    }

    const toggleUserStatus = (user) => {
      user.status = user.status === 'active' ? 'inactive' : 'active'
      ElMessage.success(`用户已${user.status === 'active' ? '启用' : '禁用'}`)
    }

    return {
      searchKeyword,
      roleFilter,
      currentPage,
      pageSize,
      users,
      totalUsers,
      filteredUsers,
      getRoleTagType,
      getRoleText,
      viewUser,
      toggleUserStatus
    }
  }
}
</script>

<style scoped>
.admin-user-management {
  padding: 20px;
}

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
  justify-content: center;
}
</style> 