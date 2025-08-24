<template>
  <div class="course-description">
    <!-- 课程介绍 -->
    <div class="description-section" v-if="course.description">
      <h2>课程介绍</h2>
      <div class="description-content" v-html="course.description"></div>
    </div>

    <!-- 课程详情 -->
    <div class="description-section" v-if="course.detail">
      <h3>课程详情</h3>
      <div class="description-content" v-html="parseQuillContent(course.detail)"></div>
    </div>

    <!-- 适合人群 -->
    <div class="description-section" v-if="course.targetStudents">
      <h3>适合人群</h3>
      <div class="target-audience">
        <div class="audience-item" v-for="(target, index) in parseTargetStudents(course.targetStudents)" :key="index">
          <el-icon><User /></el-icon>
          <span>{{ target }}</span>
        </div>
      </div>
    </div>

    <!-- 课程要求 -->
    <div class="description-section" v-if="course.requirements">
      <h3>课程要求</h3>
      <div class="requirements-list">
        <div class="requirement-item" v-for="(req, index) in parseRequirements(course.requirements)" :key="index">
          <el-icon><InfoFilled /></el-icon>
          <span>{{ req }}</span>
        </div>
      </div>
    </div>

    <!-- 学习目标 -->
    <div class="description-section" v-if="course.learningObjectives">
      <h3>学习目标</h3>
      <div class="objectives-list">
        <div class="objective-item" v-for="(objective, index) in parseLearningObjectives(course.learningObjectives)" :key="index">
          <el-icon><Aim /></el-icon>
          <span>{{ objective }}</span>
        </div>
      </div>
    </div>

    <!-- 课程亮点 -->
    <div class="description-section" v-if="course.courseHighlights && course.courseHighlights.length > 0">
      <h3>课程亮点</h3>
      <div class="highlights-grid">
        <div class="highlight-card" v-for="highlight in course.courseHighlights" :key="highlight">
          <el-icon><Star /></el-icon>
          <span>{{ highlight }}</span>
        </div>
      </div>
    </div>

    <!-- 教学方法 -->
    <div class="description-section" v-if="course.teachingMethods && course.teachingMethods.length > 0">
      <h3>教学方法</h3>
      <div class="methods-list">
        <div class="method-item" v-for="method in course.teachingMethods" :key="method">
          <el-icon><VideoPlay /></el-icon>
          <span>{{ method }}</span>
        </div>
      </div>
    </div>

    <!-- 学习证书 -->
    <div class="description-section" v-if="course.certificate">
      <h3>学习证书</h3>
      <div class="certificate-info">
        <el-icon><Trophy /></el-icon>
        <span>{{ course.certificate }}</span>
      </div>
    </div>
    
    <!-- 学习支持 -->
    <div class="description-section" v-if="course.supportServices && course.supportServices.length > 0">
      <h3>学习支持</h3>
      <div class="support-services">
        <div class="service-item" v-for="service in course.supportServices" :key="service">
          <el-icon><Service /></el-icon>
          <span>{{ service }}</span>
        </div>
      </div>
    </div>

    <!-- 职业前景 -->
    <div class="description-section" v-if="course.careerProspects && course.careerProspects.length > 0">
      <h3>职业前景</h3>
      <div class="career-prospects">
        <div class="prospect-item" v-for="(prospect, index) in course.careerProspects" :key="index">
          <el-icon><TrendCharts /></el-icon>
          <span>{{ prospect }}</span>
        </div>
      </div>
    </div>

    <!-- 如果没有任何内容显示，显示提示信息 -->
    <div v-if="!hasAnyContent" class="no-content">
      <el-empty description="暂无课程详细信息">
        <el-button type="primary" size="small">联系客服获取详情</el-button>
      </el-empty>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { defineProps, computed } from 'vue'
import { ElIcon, ElEmpty, ElButton } from 'element-plus'
import { User, InfoFilled, Aim, Star, VideoPlay, Trophy, Service, TrendCharts } from '@element-plus/icons-vue'

// 定义课程接口
interface ExtendedCourse {
  id: number
  title: string
  description?: string
  detail?: string
  targetStudents?: string
  requirements?: string
  learningObjectives?: string
  courseHighlights?: string[]
  teachingMethods?: string[]
  certificate?: string
  supportServices?: string[]
  careerProspects?: string[]
  [key: string]: any
}

const props = defineProps<{
  course: ExtendedCourse
}>()

// 检查是否有任何内容可以显示
const hasAnyContent = computed(() => {
  return !!(
    props.course.description ||
    props.course.detail ||
    props.course.targetStudents ||
    props.course.requirements ||
    props.course.learningObjectives ||
    (props.course.courseHighlights && props.course.courseHighlights.length > 0) ||
    (props.course.teachingMethods && props.course.teachingMethods.length > 0) ||
    props.course.certificate ||
    (props.course.supportServices && props.course.supportServices.length > 0) ||
    (props.course.careerProspects && props.course.careerProspects.length > 0)
  )
})

// 解析Quill编辑器数据为HTML
const parseQuillContent = (quillData: string): string => {
  if (!quillData) return ''
  
  try {
    // 尝试解析JSON
    const parsed = JSON.parse(quillData)
    
    // 检查是否是Quill格式
    if (parsed && parsed.ops && Array.isArray(parsed.ops)) {
      let html = ''
      
      parsed.ops.forEach((op: any) => {
        if (op.insert) {
          // 处理文本插入
          let text = op.insert
          
          // 处理换行符
          if (typeof text === 'string' && text.includes('\n')) {
            text = text.replace(/\n/g, '<br>')
          }
          
          // 处理格式
          if (op.attributes) {
            const attrs = op.attributes
            
            if (attrs.bold) text = `<strong>${text}</strong>`
            if (attrs.italic) text = `<em>${text}</em>`
            if (attrs.underline) text = `<u>${text}</u>`
            if (attrs.link) text = `<a href="${attrs.link}" target="_blank">${text}</a>`
            
            // 处理标题
            if (attrs.header === 1) text = `<h1>${text}</h1>`
            else if (attrs.header === 2) text = `<h2>${text}</h2>`
            else if (attrs.header === 3) text = `<h3>${text}</h3>`
            else if (attrs.header === 4) text = `<h4>${text}</h4>`
            else if (attrs.header === 5) text = `<h5>${text}</h5>`
            else if (attrs.header === 6) text = `<h6>${text}</h6>`
            
            // 处理列表
            if (attrs.list === 'ordered') text = `<li>${text}</li>`
            else if (attrs.list === 'bullet') text = `<li>${text}</li>`
            
            // 处理代码块
            if (attrs.code) text = `<code>${text}</code>`
            if (attrs['code-block']) text = `<pre><code>${text}</code></pre>`
          }
          
          html += text
        }
      })
      
      // 处理列表包装
      if (html.includes('<li>')) {
        html = html.replace(/<li>/g, '<ul><li>').replace(/<\/li>/g, '</li></ul>')
        // 清理多余的ul标签
        html = html.replace(/<\/ul><ul>/g, '')
      }
      
      return html
    }
    
    // 如果不是Quill格式，直接返回原始数据
    return quillData
    
  } catch (error) {
    console.warn('解析Quill数据失败:', error)
    // 如果解析失败，直接返回原始数据
    return quillData
  }
}

// 解析适合人群字符串为数组
const parseTargetStudents = (targetStudents: string) => {
  if (!targetStudents) return []
  return targetStudents.split(/[,，;；]/).map(item => item.trim()).filter(item => item)
}

// 解析课程要求字符串为数组
const parseRequirements = (requirements: string) => {
  if (!requirements) return []
  return requirements.split(/[,，;；]/).map(item => item.trim()).filter(item => item)
}

// 解析学习目标字符串为数组
const parseLearningObjectives = (objectives: string) => {
  if (!objectives) return []
  return objectives.split(/[,，;；]/).map(item => item.trim()).filter(item => item)
}
</script>

<style lang="scss" scoped>
.course-description {
  padding: 20px;
  line-height: 1.6;
  color: #303133;
}

.description-section {
  margin-bottom: 30px;
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;

  &:last-child {
    border-bottom: none;
    margin-bottom: 0;
  }

  h2 {
    font-size: 1.3rem;
    font-weight: 600;
    margin-bottom: 15px;
    padding-bottom: 10px;
    border-bottom: 1px solid #f0f0f0;
    color: #303133;
  }

  h3 {
    font-size: 1.1rem;
    font-weight: 600;
    margin: 20px 0 15px;
    color: #303133;
  }

  .description-content {
    line-height: 1.8;
    color: #606266;
    
    :deep(p) {
      margin-bottom: 15px;
    }
    
    :deep(img) {
      max-width: 100%;
      height: auto;
      border-radius: 6px;
      margin: 10px 0;
    }
  }
}

.target-audience,
.requirements-list,
.objectives-list,
.highlights-grid,
.methods-list,
.support-services,
.career-prospects {
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
}

.audience-item,
.requirement-item,
.objective-item,
.highlight-card,
.method-item,
.service-item,
.prospect-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 15px;
  background-color: #f5f7fa;
  border-radius: 6px;
  border: 1px solid #e4e7ed;
  font-size: 0.9rem;
  color: #606266;
  transition: all 0.3s ease;

  &:hover {
    background-color: #ecf5ff;
    border-color: #409eff;
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(64, 158, 255, 0.15);
  }

  .el-icon {
    color: #409eff;
    font-size: 1rem;
  }
}

.highlights-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 15px;
}

.certificate-info {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 15px;
  background-color: #f0f9ff;
  border-radius: 8px;
  border: 1px solid #b3d8ff;

  .el-icon {
    color: #409eff;
    font-size: 1.2rem;
  }

  span {
    font-size: 1rem;
    color: #303133;
    font-weight: 500;
  }
}

.no-content {
  text-align: center;
  padding: 40px 20px;
}

@media (max-width: 768px) {
  .course-description {
    padding: 15px;
  }

  .description-section {
    margin-bottom: 20px;
    padding-bottom: 15px;
  }

  .highlights-grid {
    grid-template-columns: 1fr;
  }

  .audience-item,
  .requirement-item,
  .objective-item,
  .highlight-card,
  .method-item,
  .service-item,
  .prospect-item {
    padding: 8px 12px;
    font-size: 0.85rem;
  }
}
</style>