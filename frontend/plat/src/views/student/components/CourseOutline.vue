<template>
  <div class="course-outline">
    <h2>课程大纲</h2>
    <el-collapse v-model="activeSection" class="outline-list" v-if="outline.length > 0">
      <el-collapse-item
        v-for="(section, index) in outline"
        :key="section.id || index"
        :title="`第${index + 1}章: ${section.title}`"
        :name="section.id?.toString() || index.toString()"
      >
        <div class="section-content">
          <p class="section-description">{{ section.description }}</p>
          <div v-for="(lesson, lessonIndex) in section.lessons" :key="lesson.id || lessonIndex" class="lesson-item">
            <div class="lesson-info">
              <span class="lesson-title">{{ lesson.title }}</span>
              <span class="lesson-duration">{{ lesson.duration }}</span>
            </div>
            <p class="lesson-description">{{ lesson.description }}</p>
          </div>
        </div>
      </el-collapse-item>
    </el-collapse>
    <div v-else class="no-outline">
      暂无课程大纲信息
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, defineProps } from 'vue';
import { ElCollapse, ElCollapseItem } from 'element-plus';
import type { CourseSection } from '../CourseDetail.vue';

// 定义props
const props = defineProps<{
  outline: CourseSection[];
}>();

// 展开的章节
const activeSection = ref<string[]>([]);

// 切换章节展开/折叠状态
const toggleSection = (sectionId: string) => {
  const index = activeSection.value.indexOf(sectionId);
  if (index > -1) {
    activeSection.value.splice(index, 1);
  } else {
    activeSection.value.push(sectionId);
  }
};
</script>

<style lang="scss" scoped>
.course-outline {
  padding: 20px;

  h2 {
    font-size: 1.3rem;
    font-weight: 600;
    margin-bottom: 15px;
    padding-bottom: 10px;
    border-bottom: 1px solid #f0f0f0;
  }
}

.section-item {
  margin-bottom: 20px;
}

.section-header {
  margin-bottom: 10px;

  h3 {
    font-size: 1.1rem;
    font-weight: 600;
    color: #303133;
    margin-bottom: 5px;
  }

  .section-description {
    font-size: 0.9rem;
    color: #606266;
  }
}

.section-content {
  padding: 10px 0;
}

.lesson-item {
  padding: 10px 0;
  border-bottom: 1px dashed #ebeef5;

  &:last-child {
    border-bottom: none;
  }

  .lesson-info {
    display: flex;
    justify-content: space-between;
    align-items: center;

    .lesson-title {
      color: #303133;
    }

    .lesson-duration {
      font-size: 0.8rem;
      color: #909399;
    }
  }

  .lesson-description {
    font-size: 0.9rem;
    color: #606266;
    margin-top: 5px;
  }
}

.no-outline {
  text-align: center;
  padding: 30px 0;
  color: #909399;
}
</style>