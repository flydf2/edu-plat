<template>
  <div class="course-tabs">
    <el-tabs v-model="activeTab" @tab-change="handleTabChange">
      <el-tab-pane label="课程介绍" name="description"></el-tab-pane>
      <el-tab-pane label="课程大纲" name="outline"></el-tab-pane>
      <el-tab-pane label="学员评价" name="reviews"></el-tab-pane>
    </el-tabs>

    <div class="tab-content">
      <CourseDescription v-if="activeTab === 'description'" :course="course" />
      <CourseOutline v-if="activeTab === 'outline'" :outline="course.outline" />
      <CourseReviews v-if="activeTab === 'reviews'" :courseId="course.id" />
    </div>
  </div>
</template>

<script lang="ts" setup>
import { defineProps, ref, defineAsyncComponent } from 'vue'
import { ElTabs, ElTabPane } from 'element-plus'

// 定义ExtendedCourse接口以匹配CourseDetail.vue中的定义
interface ExtendedCourse {
  id: number
  title: string
  category: string
  image: string
  price: number
  originalPrice?: number
  detail?: string
  teacherId: number
  teacherName: string
  teacherAvatar: string
  teacherTitle: string
  teacherEducation: string
  teacherExperience: string
  description: string
  outline: CourseSection[]
  targetStudents: string
  requirements: string
  duration: number
  chapters: CourseSection[]
  reviews: any[]
  reviewCount: number
  teacherUniversity?: string
  teacherMajor?: string
  teacherSubjects?: string[]
  teacherStudents?: number
  teacherRating?: number
  teacherIntroduction?: string
  rating: number
  studentCount: number
}

interface CourseSection {
  id?: number
  title: string
  description: string
  lessons: CourseLesson[]
}

interface CourseLesson {
  id?: number
  title: string
  description: string
  duration: string
  videoUrl?: string
}

// 动态导入组件以实现分块加载
const CourseDescription = defineAsyncComponent(() => import('./CourseDescription.vue'))
const CourseOutline = defineAsyncComponent(() => import('./CourseOutline.vue'))
const CourseReviews = defineAsyncComponent(() => import('./CourseReviews.vue'))

const props = defineProps<{
  course: ExtendedCourse
  reviewFilter?: string
  isCommentVisible?: boolean
  commentForm?: any
  submitLoading?: boolean
  reviewPagination?: any
}>()

const activeTab = ref('description')

const handleTabChange = (tabName: string | number) => {
  activeTab.value = String(tabName)
  // 可以在这里添加标签切换的额外逻辑
}
</script>

<style lang="scss" scoped>
.course-tabs {
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
  margin-bottom: 30px;
}

.tab-content {
  padding: 20px;
}
</style>