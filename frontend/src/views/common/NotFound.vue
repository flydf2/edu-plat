<template>
  <div class="not-found-page">
    <div class="container">
      <div class="not-found-content">
        <div class="error-code">404</div>
        <div class="error-title">页面未找到</div>
        <div class="error-message">
          抱歉，您访问的页面不存在或已被移除
        </div>
        <div class="error-actions">
          <el-button type="primary" @click="goHome">
            返回首页
          </el-button>
          <el-button @click="goBack">
            返回上页
          </el-button>
        </div>
      </div>
      <div class="error-illustration">
        <img src="/images/404-illustration.svg" alt="页面未找到" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

const goHome = () => {
  router.push('/')
}

const goBack = () => {
  router.go(-1)
}
</script>

<style lang="scss" scoped>
.not-found-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
}

.container {
  max-width: 1000px;
  margin: 0 auto;
  padding: 40px 20px;
  display: flex;
  align-items: center;
  gap: 60px;
}

.not-found-content {
  flex: 1;
  text-align: center;
  
  .error-code {
    font-size: 8rem;
    font-weight: 900;
    color: $primary-color;
    line-height: 1;
    margin-bottom: 20px;
  }
  
  .error-title {
    font-size: 2rem;
    font-weight: 600;
    color: $text-primary;
    margin-bottom: 15px;
  }
  
  .error-message {
    font-size: 1.1rem;
    color: $text-regular;
    margin-bottom: 40px;
    line-height: 1.6;
  }
  
  .error-actions {
    display: flex;
    gap: 20px;
    justify-content: center;
  }
}

.error-illustration {
  flex: 1;
  text-align: center;
  
  img {
    max-width: 100%;
    height: auto;
  }
}

@media (max-width: 768px) {
  .container {
    flex-direction: column;
    text-align: center;
  }
  
  .not-found-content {
    .error-code {
      font-size: 6rem;
    }
    
    .error-title {
      font-size: 1.5rem;
    }
    
    .error-actions {
      flex-direction: column;
      align-items: center;
    }
  }
}
</style> 