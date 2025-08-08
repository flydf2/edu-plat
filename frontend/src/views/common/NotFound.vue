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
            <el-icon><House /></el-icon>
            返回首页
          </el-button>
          <el-button @click="goBack">
            <el-icon><Back /></el-icon>
            返回上页
          </el-button>
        </div>
      </div>
      <div class="error-illustration">
        <div class="illustration-icon">
          <el-icon size="200"><DocumentDelete /></el-icon>
        </div>
        <p class="illustration-text">找不到您要访问的页面</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { House, Back, DocumentDelete } from '@element-plus/icons-vue'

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
    color: #409eff; // 直接使用颜色值，避免SCSS变量问题
    line-height: 1;
    margin-bottom: 20px;
    text-shadow: 2px 2px 4px rgba(0, 0, 0, 0.1);
  }
  
  .error-title {
    font-size: 2rem;
    font-weight: 600;
    color: #303133;
    margin-bottom: 15px;
  }
  
  .error-message {
    font-size: 1.1rem;
    color: #606266;
    margin-bottom: 40px;
    line-height: 1.6;
  }
  
  .error-actions {
    display: flex;
    gap: 20px;
    justify-content: center;
    
    .el-button {
      display: flex;
      align-items: center;
      gap: 8px;
    }
  }
}

.error-illustration {
  flex: 1;
  text-align: center;
  
  .illustration-icon {
    color: #c0c4cc;
    margin-bottom: 20px;
    opacity: 0.8;
  }
  
  .illustration-text {
    font-size: 1rem;
    color: #909399;
    margin: 0;
  }
}

@media (max-width: 768px) {
  .container {
    flex-direction: column;
    text-align: center;
    gap: 40px;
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
      gap: 15px;
      
      .el-button {
        width: 200px;
      }
    }
  }
  
  .error-illustration {
    .illustration-icon {
      .el-icon {
        font-size: 120px !important;
      }
    }
  }
}
</style> 