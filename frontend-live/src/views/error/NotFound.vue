<template>
  <div class="not-found-container">
    <div class="not-found-content">
      <div class="error-icon">
        <el-icon><Warning /></el-icon>
      </div>
      <h1>404</h1>
      <h2>页面未找到</h2>
      <p>抱歉，您访问的页面不存在或已被移除。</p>
      
      <div class="action-buttons">
        <el-button type="primary" @click="goHome">
          <el-icon><House /></el-icon>
          返回首页
        </el-button>
        <el-button @click="goBack">
          <el-icon><Back /></el-icon>
          返回上页
        </el-button>
      </div>
    </div>
    
    <div class="suggestions">
      <h3>您可以尝试：</h3>
      <ul>
        <li>检查网址拼写是否正确</li>
        <li>返回上一页重新操作</li>
        <li>访问<router-link to="/live/home">直播首页</router-link></li>
        <li>联系管理员获取帮助</li>
      </ul>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { Warning, House, Back } from '@element-plus/icons-vue'

const router = useRouter()

const goHome = () => {
  router.push('/live/home')
}

const goBack = () => {
  router.go(-1)
}
</script>

<style lang="scss" scoped>
.not-found-container {
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  gap: 40px;
  color: white;

  .not-found-content {
    text-align: center;
    max-width: 400px;

    .error-icon {
      font-size: 120px;
      margin-bottom: 20px;
      opacity: 0.8;
    }

    h1 {
      font-size: 72px;
      margin: 0 0 10px;
      font-weight: 700;
      text-shadow: 0 4px 8px rgba(0,0,0,0.3);
    }

    h2 {
      font-size: 32px;
      margin: 0 0 20px;
      font-weight: 500;
    }

    p {
      font-size: 16px;
      margin-bottom: 30px;
      opacity: 0.9;
      line-height: 1.6;
    }

    .action-buttons {
      display: flex;
      gap: 15px;
      justify-content: center;
      flex-wrap: wrap;
    }
  }

  .suggestions {
    max-width: 300px;
    background: rgba(255, 255, 255, 0.1);
    padding: 30px;
    border-radius: 16px;
    backdrop-filter: blur(10px);

    h3 {
      margin: 0 0 20px;
      font-size: 18px;
    }

    ul {
      list-style: none;
      padding: 0;
      margin: 0;

      li {
        margin-bottom: 12px;
        padding-left: 20px;
        position: relative;
        font-size: 14px;
        line-height: 1.5;

        &::before {
          content: '•';
          position: absolute;
          left: 0;
          color: rgba(255, 255, 255, 0.7);
        }

        a {
          color: #fbbf24;
          text-decoration: none;

          &:hover {
            text-decoration: underline;
          }
        }
      }
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .not-found-container {
    flex-direction: column;
    
    .not-found-content {
      .error-icon {
        font-size: 80px;
      }

      h1 {
        font-size: 48px;
      }

      h2 {
        font-size: 24px;
      }

      .action-buttons {
        flex-direction: column;
        align-items: center;
      }
    }

    .suggestions {
      width: 100%;
      max-width: 400px;
    }
  }
}
</style>