<template>
  <div class="course-list-page">
    <div class="container">
      <div class="page-header">
        <h1>课程列表</h1>
        <p>查看您已报名的课程</p>
      </div>

      <!-- 已报名课程表格 -->
      <div class="enrolled-courses">
        <h2>我已报名的课程</h2>
        <el-table v-loading="loadingEnrolledCourses" :data="enrolledCourses" style="width: 100%">
          <el-table-column prop="title" label="课程名称" width="300" />
          <el-table-column prop="teacherName" label="教师" width="180" />
          <el-table-column label="学习进度" width="180">
            <template #default="scope">
              <el-progress :percentage="scope.row.progress"
                :status="scope.row.progress === 100 ? 'success' : 'normal'" />
            </template>
          </el-table-column>
          <el-table-column prop="lastStudyTime" label="最后学习时间" width="180" />
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="continueStudy(scope.row.id)">继续学习</el-button>
              <el-button type="danger" size="small" @click="unEnrollCourse(scope.row.id)"
                v-if="scope.row.progress < 100">取消报名</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div v-if="enrolledCourses.length === 0 && !loadingEnrolledCourses" class="no-data">
          您还没有报名任何课程
        </div>
        <div class="pagination-container" v-if="enrolledPagination.total > 0 && !loadingEnrolledCourses">
          <el-pagination v-model:current-page="enrolledPagination.page" v-model:page-size="enrolledPagination.pageSize"
            :page-sizes="[5, 10, 20]" layout="total, sizes, prev, pager, next, jumper" :total="enrolledPagination.total"
            @size-change="handleEnrolledSizeChange" @current-change="handleEnrolledCurrentChange" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { enrollmentAPI } from '@/api/enrollment'

// 已报名课程接口定义
declare interface EnrolledCourse {
  id: number
  title: string
  teacherName: string
  progress: number
  lastStudyTime: string
}

const router = useRouter()

// 已报名课程数据
const enrolledCourses = ref<EnrolledCourse[]>([])
const loadingEnrolledCourses = ref(false)

// 已报名课程分页
const enrolledPagination = ref<{ page: number; pageSize: number; total: number }>({
  page: 1,
  pageSize: 10,
  total: 0
})

// 已报名课程分页 - 页面大小变化
const handleEnrolledSizeChange = async (size: number) => {
  enrolledPagination.value.pageSize = size
  enrolledPagination.value.page = 1
  await loadEnrolledCourses()
}

// 已报名课程分页 - 当前页码变化
const handleEnrolledCurrentChange = async (current: number) => {
  enrolledPagination.value.page = current
  await loadEnrolledCourses()
}

// 加载已报名课程
const loadEnrolledCourses = async () => {
  try {
    loadingEnrolledCourses.value = true
    // 使用enrollmentAPI获取已报名课程，并添加分页参数
    const response = await enrollmentAPI.fetchUserEnrollments({
      page: enrolledPagination.value.page,
      pageSize: enrolledPagination.value.pageSize
    })

    // 更新总条数
    enrolledPagination.value.total = response.data.total

    // 格式化最后学习时间
    // 注意：根据API文档，课程数据在response.data数组中
    enrolledCourses.value = response.data.list.map((item: any) => ({
      id: item.course.id,
      title: item.course.title,
      teacherName: item.teacher_name || '未知教师',
      progress: item.progress || 0,
      lastStudyTime: item.last_study_time ? new Date(item.last_study_time).toLocaleString() : '未开始学习'
    }))
  } catch (error) {
    ElMessage.error('获取已报名课程失败')
    console.error('获取已报名课程失败:', error)
  } finally {
    loadingEnrolledCourses.value = false
  }
}

// 继续学习
const continueStudy = (courseId: number) => {
  router.push(`/courses/${courseId}/learn`)
}

// 取消报名
const unEnrollCourse = async (courseId: number) => {
  try {
    // 假设使用updateProgress方法并将状态设置为取消
    await enrollmentAPI.unEnrollCourse(courseId)
    ElMessage.success('取消报名成功')
    // 重新加载已报名课程
    await loadEnrolledCourses()
  } catch (error) {
    ElMessage.error('取消报名失败')
    console.error('取消报名失败:', error)
  }
}

// 初始加载数据
onMounted(async () => {
  await loadEnrolledCourses()
})
</script>

<style lang="scss" scoped>
.course-list-page {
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

.enrolled-courses {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  margin-bottom: 30px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);

  h2 {
    font-size: 1.5rem;
    color: #303133;
    margin-bottom: 20px;
    padding-bottom: 10px;
    border-bottom: 1px solid #f0f0f0;
  }

  .no-data {
    text-align: center;
    padding: 30px 0;
    color: #909399;
  }
}

.pagination-container {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  text-align: center;
}

@media (max-width: 768px) {
  .container {
    padding: 0 15px;
  }
}
</style>