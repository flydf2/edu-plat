<template>
  <div class="course-description">
    <h2>课程介绍</h2>
    <div v-html="course.description"></div>

    <h3>适合人群</h3>
    <p>{{ course.targetStudents }}</p>

    <h3>课程要求</h3>
    <p>{{ course.requirements }}</p>

    <h3>学习目标</h3>
    <p>{{ course.learningObjectives || '暂无详细学习目标' }}</p>
  </div>
</template>

<script lang="ts" setup>
import { defineProps } from 'vue'
import type { ExtendedCourse } from '../CourseDetail.vue'

const props = defineProps<{
  course: ExtendedCourse
}>()
</script>

<style lang="scss" scoped>
.course-description {
  padding: 20px;
  line-height: 1.6;
  color: #303133;

  h2 {
    font-size: 1.3rem;
    font-weight: 600;
    margin-bottom: 15px;
    padding-bottom: 10px;
    border-bottom: 1px solid #f0f0f0;
  }

  h3 {
    font-size: 1.1rem;
    font-weight: 600;
    margin: 20px 0 10px;
  }

  p {
    margin-bottom: 15px;
  }
}
</style>