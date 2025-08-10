<template>
  <div class="teacher-profile">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>教师资料设置</span>
        </div>
      </template>
      <el-form
        ref="profileFormRef"
        :model="profileForm"
        :rules="profileRules"
        label-width="120px"
        class="profile-form"
      >
        <el-form-item label="姓名">
          <el-input v-model="profileForm.real_name" placeholder="请输入姓名" />
        </el-form-item>
        <el-form-item label="头像">
          <div class="avatar-uploader">
            <el-upload
              class="avatar-upload"
              action="/api/v1/users/upload-avatar"
              :show-file-list="false"
              :on-success="handleAvatarSuccess"
              :before-upload="beforeAvatarUpload"
            >
              <img v-if="profileForm.avatar_url" :src="profileForm.avatar_url" class="avatar" />
              <div v-else class="avatar-placeholder">
                <i class="el-icon-plus avatar-upload-icon"></i>
              </div>
            </el-upload>
          </div>
        </el-form-item>
        <el-form-item label="教学科目">
          <el-select v-model="profileForm.specialty" placeholder="请选择教学科目">
            <el-option
              v-for="subject in subjects"
              :key="subject.id"
              :label="subject.name"
              :value="subject.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="教学经验">
          <el-input-number
            v-model="profileForm.teaching_experience"
            :min="0"
            :max="50"
            label="年"
            :value="parseInt(profileForm.teaching_experience || '0')"
            @change="(value) => profileForm.teaching_experience = value.toString()"
          />
        </el-form-item>
        <el-form-item label="自我介绍">
          <el-input
            v-model="profileForm.introduction"
            type="textarea"
            placeholder="请输入自我介绍"
            :rows="4"
          />
        </el-form-item>
        <el-form-item label="课时费">
          <el-input-number
            v-model="profileForm.hourly_rate"
            :min="50"
            :max="5000"
            label="元/小时"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="submitForm">保存设置</el-button>
          <el-button @click="resetForm">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElForm, ElMessage } from 'element-plus'
import { useAuthStore } from '@/store/modules/auth'
import { userAPI, type TeacherInfo, type UpdateUserInfoParams } from '@/api/user'

const userStore = useAuthStore()
const profileFormRef = ref<InstanceType<typeof ElForm>>()
const subjects = ref([
  { id: 1, name: '数学' },
  { id: 2, name: '物理' },
  { id: 3, name: '化学' },
  { id: 4, name: '英语' },
  { id: 5, name: '语文' },
  { id: 6, name: '编程' }
])

const profileForm = reactive<Partial<TeacherInfo> & { hourly_rate?: number }>({
    real_name: '',
    avatar_url: '',
    specialty: '',
    teaching_experience: '0',
    introduction: '',
    hourly_rate: 200
  })

const profileRules = reactive({
  real_name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  specialty: [{ required: true, message: '请选择教学科目', trigger: 'change' }],
  teaching_experience: [{ required: true, message: '请输入教学经验', trigger: 'blur' }],
  hourly_rate: [{ required: true, message: '请输入课时费', trigger: 'blur' }]
})

onMounted(async () => {
  try {
    // 获取教师资料
    if (userStore.user?.role === 'teacher') {
      const profileData = await userAPI.getTeacherProfile()
      Object.assign(profileForm, profileData.data)
    }
  } catch (error) {
    console.error('Failed to load profile data:', error)
    ElMessage.error('加载资料失败')
  }
})

const handleAvatarSuccess = (response: any) => {
  if (response.code === 200) {
    profileForm.avatar_url = response.data.avatar_url
    ElMessage.success('头像上传成功')
  } else {
    ElMessage.error('头像上传失败')
  }
}

const beforeAvatarUpload = (file: File) => {
  const isJPG = file.type === 'image/jpeg' || file.type === 'image/png'
  const isLt2M = file.size / 1024 / 1024 < 2

  if (!isJPG) {
    ElMessage.error('上传头像图片只能是 JPG/PNG 格式!')
  }
  if (!isLt2M) {
    ElMessage.error('上传头像图片大小不能超过 2MB!')
  }
  return isJPG && isLt2M
}

const submitForm = async () => {
  try {
    await profileFormRef.value?.validate()
    // 分离用户信息和教师信息
    const userInfo: UpdateUserInfoParams = {
      real_name: profileForm.real_name,
      avatar_url: profileForm.avatar_url
    }
    // 更新用户基本信息
    await userAPI.updateUserProfile(userInfo)
    // 更新教师特定信息
    const teacherInfo = {
      specialty: profileForm.specialty,
      teaching_experience: profileForm.teaching_experience,
      introduction: profileForm.introduction
    }
    await userAPI.updateTeacherProfile(teacherInfo)
    ElMessage.success('资料保存成功')
    // 更新用户信息
    await userStore.fetchUserInfo()
  } catch (error: any) {
    if (error.name === 'ValidationError') {
      return
    }
    ElMessage.error('资料保存失败')
    console.error('Failed to save profile:', error)
  }
}

const resetForm = () => {
  profileFormRef.value?.resetFields()
}
</script>

<style scoped lang="scss">
.teacher-profile {
  padding: 20px;
  .profile-form {
    margin-top: 20px;
  }
  .avatar-uploader {
    .avatar-upload {
      display: block;
      width: 150px;
      height: 150px;
      border-radius: 50%;
      overflow: hidden;
      .avatar {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }
      .avatar-placeholder {
        width: 100%;
        height: 100%;
        background-color: #f0f0f0;
        display: flex;
        align-items: center;
        justify-content: center;
        .avatar-upload-icon {
          font-size: 28px;
          color: #8c939d;
        }
      }
    }
  }
}
</style>