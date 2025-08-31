<template>
  <div class="about-page">
    <div class="container">
      <div class="about-header">
        <h1>关于我们</h1>
        <p>连接优秀教师和学生，提供高质量的在线教学服务</p>
      </div>

      <div class="about-content">
        <div class="about-section">
          <h2>平台简介</h2>
          <p>
            家教平台致力于为学生和教师搭建一个高效、便捷的在线教学桥梁。我们拥有严格筛选的专业教师团队，
            提供一对一、小班课等多种教学模式，帮助学生实现个性化学习，提高学习效率。
          </p>
        </div>

        <div class="about-section">
          <h2>我们的使命</h2>
          <p>
            我们的使命是让优质教育资源触手可及，打破地域限制，为每一位学生提供适合自己的学习方案，
            助力他们实现学业目标和个人成长。同时，我们也为教师提供一个展示才华、实现价值的平台。
          </p>
        </div>

        <div class="about-section">
          <h2>核心优势</h2>
          <div class="advantages-grid">
            <div class="advantage-item">
              <div class="advantage-icon">
                <el-icon size="32"><UserFilled /></el-icon>
              </div>
              <h3>专业教师团队</h3>
              <p>严格筛选的认证教师，教学经验丰富</p>
            </div>
            <div class="advantage-item">
              <div class="advantage-icon">
                <el-icon size="32"><User /></el-icon>
              </div>
              <h3>个性化教学</h3>
              <p>根据学生需求定制学习计划，因材施教</p>
            </div>
            <div class="advantage-item">
              <div class="advantage-icon">
                <el-icon size="32"><Monitor /></el-icon>
              </div>
              <h3>灵活学习方式</h3>
              <p>在线直播、录播课程，随时随地学习</p>
            </div>
            <div class="advantage-item">
              <div class="advantage-icon">
                <el-icon size="32"><TrendCharts /></el-icon>
              </div>
              <h3>学习效果追踪</h3>
              <p>实时监控学习进度，提供详细学习报告</p>
            </div>
          </div>
        </div>

        <div class="about-section">
          <h2>发展历程</h2>
          <div class="timeline">
            <div class="timeline-item">
              <div class="timeline-date">2022年</div>
              <div class="timeline-content">
                <h3>平台成立</h3>
                <p>家教平台正式成立，致力于提供优质在线教育服务</p>
              </div>
            </div>
            <div class="timeline-item">
              <div class="timeline-date">2023年</div>
              <div class="timeline-content">
                <h3>用户突破1000</h3>
                <p>注册用户突破1000人，教师团队达到50人</p>
              </div>
            </div>
            <div class="timeline-item">
              <div class="timeline-date">2024年</div>
              <div class="timeline-content">
                <h3>功能升级</h3>
                <p>推出新版本，增加课程直播、学习社区等功能</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { UserFilled, User, Monitor, TrendCharts } from '@element-plus/icons-vue'
</script>

<style lang="scss" scoped>
@use "@/assets/styles/variables" as vars;

.about-page {
  min-height: 100vh;
  background-color: vars.$bg-color-page;
  padding: 60px 0;
}

.container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 20px;
}

.about-header {
  text-align: center;
  margin-bottom: 60px;

  h1 {
    font-size: 2.5rem;
    color: vars.$text-primary;
    margin-bottom: 15px;
  }

  p {
    font-size: 1.2rem;
    color: vars.$text-regular;
    max-width: 800px;
    margin: 0 auto;
  }
}

.about-content {
  background-color: white;
  border-radius: vars.$border-radius-lg;
  box-shadow: vars.$box-shadow-light;
  padding: 40px;
}

.about-section {
  margin-bottom: 40px;
  padding-bottom: 40px;
  border-bottom: 1px solid vars.$border-base;

  &:last-child {
    margin-bottom: 0;
    padding-bottom: 0;
    border-bottom: none;
  }

  h2 {
    font-size: 1.8rem;
    color: #303133;
    margin-bottom: 20px;
    padding-bottom: 10px;
    border-bottom: 2px solid vars.$primary-color;
    display: inline-block;
  }

  p {
    font-size: 1rem;
    color: #606266;
    line-height: 1.8;
    margin-bottom: 15px;
  }
}

.advantages-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 30px;
  margin-top: 30px;
}

.advantage-item {
  padding: 25px;
  background-color: #f9f9f9;
  border-radius: vars.$border-radius-md;
  text-align: center;
  transition: transform 0.3s ease, box-shadow 0.3s ease;

  &:hover {
    transform: translateY(-5px);
    box-shadow: 0 10px 20px rgba(0, 0, 0, 0.05);
  }

  .advantage-icon {
    color: #409eff;
    margin-bottom: 15px;
  }

  h3 {
    font-size: 1.2rem;
    color: #303133;
    margin-bottom: 10px;
  }
}

.timeline {
  position: relative;
  padding-left: 30px;
  margin-top: 30px;
}

.timeline::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 4px;
  background-color: #e0e0e0;
  border-radius: 2px;
}

.timeline-item {
  position: relative;
  margin-bottom: 30px;

  &:last-child {
    margin-bottom: 0;
  }
}

.timeline-date {
  position: absolute;
  left: -40px;
  top: 0;
  background-color: #409eff;
  color: white;
  padding: 4px 10px;
  border-radius: 4px;
  font-size: 0.85rem;
  font-weight: 500;
}

.timeline-content {
  padding: 20px;
  background-color: #f9f9f9;
  border-radius: 8px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);

  h3 {
    font-size: 1.1rem;
    color: #303133;
    margin-bottom: 10px;
  }

  p {
    font-size: 0.95rem;
    color: #606266;
    margin-bottom: 0;
  }
}
</style>