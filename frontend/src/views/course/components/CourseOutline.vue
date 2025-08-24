<template>
  <div class="course-outline">
    <div class="outline-header">
      <h2>课程大纲</h2>
      <div class="outline-summary" v-if="outline.length > 0">
        <div class="summary-item">
          <el-icon><Collection /></el-icon>
          <span>共 {{ outline.length }} 个章节</span>
        </div>
        <div class="summary-item">
          <el-icon><VideoPlay /></el-icon>
          <span>共 {{ totalLessons }} 个课时</span>
        </div>
        <div class="summary-item">
          <el-icon><Clock /></el-icon>
          <span>总时长 {{ totalDuration }}</span>
        </div>
      </div>
    </div>

    <el-collapse v-model="activeSection" class="outline-list" v-if="outline.length > 0">
      <el-collapse-item
        v-for="(section, index) in outline"
        :key="section.id || index"
        :title="`第${index + 1}章: ${section.title}`"
        :name="section.id?.toString() || index.toString()"
      >
        <template #title>
          <div class="section-header">
            <div class="section-title">
              <span class="chapter-number">第{{ index + 1 }}章</span>
              <span class="section-name">{{ section.title }}</span>
            </div>
            <div class="section-meta">
              <span class="lesson-count">{{ section.lessons?.length || 0 }} 课时</span>
              <span class="section-duration" v-if="section.duration">{{ section.duration }}</span>
            </div>
          </div>
        </template>
        
        <div class="section-content">
          <div class="section-description" v-if="section.description">
            <h4>章节介绍</h4>
            <p>{{ section.description }}</p>
          </div>
          
          <div class="lessons-container">
            <h4>课时列表</h4>
            <div class="lessons-list">
              <div 
                v-for="(lesson, lessonIndex) in section.lessons" 
                :key="lesson.id || lessonIndex" 
                class="lesson-item"
              >
                <div class="lesson-header">
                  <div class="lesson-info">
                    <span class="lesson-number">{{ lessonIndex + 1 }}</span>
                    <span class="lesson-title">{{ lesson.title }}</span>
                    <span class="lesson-duration" v-if="lesson.duration">
                      <el-icon><Clock /></el-icon>
                      {{ lesson.duration }}
                    </span>
                  </div>
                  <div class="lesson-badges">
                    <el-tag v-if="lesson.isFree" size="small" type="success">免费</el-tag>
                    <el-tag v-if="lesson.type" size="small" :type="getLessonTypeColor(lesson.type)">
                      {{ getLessonTypeName(lesson.type) }}
                    </el-tag>
                  </div>
                </div>
                <div class="lesson-description" v-if="lesson.description">
                  {{ lesson.description }}
                </div>
                <div class="lesson-resources" v-if="lesson.resources && lesson.resources.length > 0">
                  <div class="resource-item" v-for="resource in lesson.resources" :key="resource.name">
                    <el-icon><Document /></el-icon>
                    <span>{{ resource.name }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </el-collapse-item>
    </el-collapse>
    
    <div v-else class="no-outline">
      <el-empty description="暂无课程大纲信息">
        <el-button type="primary">联系客服获取详情</el-button>
      </el-empty>
    </div>

    <div class="outline-footer" v-if="outline.length > 0">
      <div class="learning-path">
        <h3>学习路径</h3>
        <div class="path-timeline">
          <div class="path-step" v-for="(step, index) in learningSteps" :key="index">
            <div class="step-number">{{ index + 1 }}</div>
            <div class="step-content">
              <h4>{{ step.title }}</h4>
              <p>{{ step.description }}</p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, computed, defineProps } from 'vue';
import { ElCollapse, ElCollapseItem, ElIcon, ElTag, ElEmpty, ElButton } from 'element-plus';
import { Collection, VideoPlay, Clock, Document } from '@element-plus/icons-vue';

// 定义课时接口
interface CourseLesson {
  id?: number;
  title: string;
  description?: string;
  duration?: string;
  type?: string;
  isFree?: boolean;
  resources?: Array<{ name: string; url?: string }>;
}

// 定义章节接口
interface CourseSection {
  id?: number;
  title: string;
  description?: string;
  lessons?: CourseLesson[];
  duration?: string;
}

// 定义props
const props = defineProps<{
  outline: CourseSection[];
}>();

// 展开的章节
const activeSection = ref<string[]>([]);

// 计算总课时数
const totalLessons = computed(() => {
  return props.outline.reduce((total, section) => total + (section.lessons?.length || 0), 0);
});

// 计算总时长
const totalDuration = computed(() => {
  const totalSeconds = props.outline.reduce((total, section) => {
    return total + (section.lessons?.reduce((lessonTotal: number, lesson: CourseLesson) => {
      return lessonTotal + (parseInt(lesson.duration || '0') || 0);
    }, 0) || 0);
  }, 0);
  
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);
  
  if (hours > 0) {
    return `${hours}小时${minutes}分钟`;
  } else {
    return `${minutes}分钟`;
  }
});

// 学习路径步骤
const learningSteps = computed(() => [
  {
    title: '基础入门',
    description: '掌握课程基本概念和基础知识'
  },
  {
    title: '深入学习',
    description: '通过实践项目巩固所学知识'
  },
  {
    title: '技能提升',
    description: '学习高级技巧和实际应用'
  },
  {
    title: '项目实战',
    description: '完成综合项目，检验学习成果'
  }
]);

// 获取课时类型颜色
const getLessonTypeColor = (type: string): 'primary' | 'success' | 'warning' | 'info' => {
  const colorMap: Record<string, 'primary' | 'success' | 'warning' | 'info'> = {
    'video': 'primary',
    'document': 'success',
    'quiz': 'warning',
    'assignment': 'info'
  };
  return colorMap[type] || 'primary';
};

// 获取课时类型名称
const getLessonTypeName = (type: string) => {
  const nameMap: Record<string, string> = {
    'video': '视频',
    'document': '文档',
    'quiz': '测验',
    'assignment': '作业'
  };
  return nameMap[type] || type;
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

.outline-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #f0f0f0;

  h2 {
    font-size: 1.3rem;
    font-weight: 600;
    margin-bottom: 0;
    padding-bottom: 0;
    border-bottom: none;
  }

  .outline-summary {
    display: flex;
    gap: 20px;
    font-size: 0.9rem;
    color: #606266;

    .summary-item {
      display: flex;
      align-items: center;
      gap: 5px;
    }
  }
}

.outline-list {
  .el-collapse-item__header {
    padding-left: 0;
    padding-right: 0;
    background-color: #f5f7fa;
    border-bottom: 1px solid #ebeef5;

    .el-collapse-item__header-wrapper {
      padding-left: 20px;
      padding-right: 20px;
    }
  }

  .el-collapse-item__content {
    padding: 0 20px 20px;
  }
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;

  .section-title {
    display: flex;
    align-items: center;
    gap: 10px;

    .chapter-number {
      font-size: 0.9rem;
      color: #909399;
    }

    .section-name {
      font-size: 1.1rem;
      font-weight: 600;
      color: #303133;
    }
  }

  .section-meta {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 0.9rem;
    color: #909399;

    .lesson-count {
      display: flex;
      align-items: center;
      gap: 5px;
    }

    .section-duration {
      display: flex;
      align-items: center;
      gap: 5px;
    }
  }
}

.section-content {
  padding: 10px 0;
}

.section-description {
  margin-bottom: 15px;

  h4 {
    font-size: 1rem;
    font-weight: 600;
    color: #303133;
    margin-bottom: 5px;
  }

  p {
    font-size: 0.9rem;
    color: #606266;
    line-height: 1.6;
  }
}

.lessons-container {
  h4 {
    font-size: 1rem;
    font-weight: 600;
    color: #303133;
    margin-bottom: 10px;
  }
}

.lessons-list {
  .lesson-item {
    padding: 10px 0;
    border-bottom: 1px dashed #ebeef5;

    &:last-child {
      border-bottom: none;
    }

    .lesson-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 5px;

      .lesson-info {
        display: flex;
        align-items: center;
        gap: 10px;

        .lesson-number {
          font-size: 0.9rem;
          color: #909399;
        }

        .lesson-title {
          font-size: 1rem;
          font-weight: 600;
          color: #303133;
        }

        .lesson-duration {
          font-size: 0.8rem;
          color: #909399;
          display: flex;
          align-items: center;
          gap: 5px;
        }
      }

      .lesson-badges {
        display: flex;
        gap: 5px;
      }
    }

    .lesson-description {
      font-size: 0.9rem;
      color: #606266;
      margin-top: 5px;
      margin-bottom: 10px;
    }

    .lesson-resources {
      .resource-item {
        display: flex;
        align-items: center;
        gap: 5px;
        font-size: 0.9rem;
        color: #606266;
        margin-top: 5px;
      }
    }
  }
}

.no-outline {
  text-align: center;
  padding: 30px 0;
  color: #909399;
}

.outline-footer {
  margin-top: 30px;
  padding-top: 20px;
  border-top: 1px solid #f0f0f0;

  h3 {
    font-size: 1.1rem;
    font-weight: 600;
    color: #303133;
    margin-bottom: 10px;
  }

  .path-timeline {
    display: flex;
    gap: 20px;

    .path-step {
      display: flex;
      align-items: center;
      gap: 10px;

      .step-number {
        font-size: 1.2rem;
        font-weight: 600;
        color: #409eff;
        width: 30px;
        text-align: center;
      }

      .step-content {
        h4 {
          font-size: 1rem;
          font-weight: 600;
          color: #303133;
          margin-bottom: 5px;
        }

        p {
          font-size: 0.9rem;
          color: #606266;
          line-height: 1.5;
        }
      }
    }
  }
}
</style>