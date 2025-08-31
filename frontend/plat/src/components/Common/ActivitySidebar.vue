<template>
  <div class="activity-sidebar" :class="{ 'collapsed': isCollapsed }">
    <!-- 收缩/展开按钮 -->
    <div class="sidebar-toggle" @click="toggleSidebar">
      <el-icon v-if="!isCollapsed">
        <ArrowRight />
      </el-icon>
      <div v-else class="expand-content">
        <div class="expand-button">
          <span class="expand-text">点摊开</span>
        </div>
      </div>
    </div>

    <!-- 活动内容区域 -->
    <div class="sidebar-content" v-show="!isCollapsed">
      <!-- 活动标题 -->
      <div class="activity-header">
        <h3>🎯 活动推荐</h3>
      </div>

      <!-- 活动卡片 -->
      <div class="activity-card">
        <div class="activity-title">找家教/学生</div>
        <div class="activity-description">
          快速找到合适的家教老师或学生，开启您的教学之旅
        </div>
        <button class="activity-button" @click="navigateToOfflineTutoring">
          找一找
        </button>
      </div>

      <!-- 更多活动占位 -->
      <div class="more-activities">
        <p>更多精彩活动即将上线...</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowRight } from '@element-plus/icons-vue'

const router = useRouter()
const isCollapsed = ref(false)

// 切换侧边栏显示状态
const toggleSidebar = () => {
  isCollapsed.value = !isCollapsed.value
}

// 跳转到线下家教平台预约页面
const navigateToOfflineTutoring = () => {
  // 根据文档中的路由配置，跳转到任务广场页面
  router.push('/tasks')
}
</script>

<style lang="scss" scoped>
.activity-sidebar {
  position: fixed;
  right: 0;
  min-height: 30px;
  top: 50%;
  transform: translateY(-50%);
  width: 280px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 16px 0 0 16px;
  box-shadow: -4px 0 20px rgba(0, 0, 0, 0.15);
  z-index: 1000;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  overflow: hidden;

  &.collapsed {
    width: 50px;
    
    .sidebar-content {
      opacity: 0;
      transform: translateX(20px);
    }
    
    .sidebar-toggle {
      background: transparent;
      border-radius: 0 25px 25px 0;
      
      .expand-content {
        .expand-button {
          background: rgba(255, 255, 255, 0.9);
          border-radius: 20px;
          padding: 8px 12px;
          box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
          transition: all 0.3s ease;
          
          &:hover {
            background: white;
            transform: scale(1.05);
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
          }
          
          .expand-text {
            color: #667eea;
            font-size: 12px;
            font-weight: 600;
            white-space: nowrap;
            line-height: 1;
          }
        }
      }
    }
  }
}

.sidebar-toggle {
  position: absolute;
  left: 0;
  top: 50%;
  transform: translateY(-50%);
  width: 50px;
  height: 50px;
  background: rgba(255, 255, 255, 0.2);
  backdrop-filter: blur(10px);
  border-radius: 0 25px 25px 0;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.3s ease;
  z-index: 1001;

  &:hover {
    background: rgba(255, 255, 255, 0.3);
    transform: translateY(-50%) scale(1.05);
  }

  .el-icon {
    color: white;
    font-size: 18px;
    font-weight: bold;
  }
  
  .expand-icon {
    font-size: 20px !important;
  }
  
  .expand-content {
    display: flex;
    align-items: center;
    justify-content: center;
    
    .expand-button {
      background: rgba(255, 255, 255, 0.9);
      border-radius: 20px;
      padding: 8px 12px;
      box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
      transition: all 0.3s ease;
      
      &:hover {
        background: white;
        transform: scale(1.05);
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
      }
      
      .expand-text {
        color: #667eea;
        font-size: 12px;
        font-weight: 600;
        white-space: nowrap;
        line-height: 1;
      }
    }
  }
}

.sidebar-content {
  padding: 30px 20px 20px 70px;
  color: white;
  transition: all 0.3s ease;
}

.activity-header {
  margin-bottom: 25px;
  text-align: center;

  h3 {
    margin: 0;
    font-size: 18px;
    font-weight: 600;
    color: white;
    text-shadow: 0 2px 4px rgba(0, 0, 0, 0.3);
  }
}

.activity-card {
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(10px);
  border-radius: 12px;
  padding: 20px;
  margin-bottom: 20px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  transition: all 0.3s ease;

  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 8px 25px rgba(0, 0, 0, 0.2);
  }
}

.activity-title {
  font-size: 16px;
  font-weight: 600;
  margin-bottom: 12px;
  color: white;
  text-align: center;
}

.activity-description {
  font-size: 14px;
  line-height: 1.5;
  margin-bottom: 18px;
  color: rgba(255, 255, 255, 0.9);
  text-align: center;
}

.activity-button {
  width: 100%;
  padding: 12px 20px;
  background: linear-gradient(45deg, #ff6b6b, #ee5a24);
  border: none;
  border-radius: 8px;
  color: white;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  box-shadow: 0 4px 15px rgba(238, 90, 36, 0.3);

  &:hover {
    background: linear-gradient(45deg, #ee5a24, #ff6b6b);
    transform: translateY(-1px);
    box-shadow: 0 6px 20px rgba(238, 90, 36, 0.4);
  }

  &:active {
    transform: translateY(0);
  }
}

.more-activities {
  text-align: center;
  padding: 15px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.1);

  p {
    margin: 0;
    font-size: 12px;
    color: rgba(255, 255, 255, 0.7);
    font-style: italic;
  }
}

/* 响应式设计 */
@media (max-width: 768px) {
  .activity-sidebar {
    width: 250px;
    
    &.collapsed {
      width: 40px;
    }
  }

  .sidebar-content {
    padding: 25px 15px 15px 55px;
  }

  .activity-card {
    padding: 15px;
  }
}

@media (max-width: 480px) {
  .activity-sidebar {
    width: 220px;
    
    &.collapsed {
      width: 35px;
    }
  }

  .sidebar-content {
    padding: 20px 12px 12px 47px;
  }

  .activity-title {
    font-size: 15px;
  }

  .activity-description {
    font-size: 13px;
  }
}
</style>
