<template>
  <div class="common-layout">
    <!-- 顶部导航栏 -->
    <header class="navbar">
      <div class="logo">
        <router-link to="/">家教平台</router-link>
      </div>
      <nav class="main-nav">
        <ul>
          <li><router-link to="/">首页</router-link></li>
          <li><router-link to="/news">新闻动态</router-link></li>
          <li><router-link to="/about">关于我们</router-link></li>
          <li><router-link to="/contact">联系我们</router-link></li>
          <li><router-link to="/teachers">教师列表</router-link></li>
          <li><router-link to="/tasks">任务广场</router-link></li>
        </ul>
      </nav>
      <div class="auth-buttons">
        <router-link to="/login" class="login-btn">登录</router-link>
        <router-link to="/register" class="register-btn">注册</router-link>
      </div>
    </header>

    <!-- 主内容区域 -->
    <main class="content">
      <router-view />
    </main>

    <!-- 页脚 -->
    <footer class="footer">
      <div class="footer-content">
        <div class="footer-links">
          <div class="footer-column">
            <h4>平台介绍</h4>
            <ul>
              <li><router-link to="/about">关于我们</router-link></li>
              <li><router-link to="/contact">联系我们</router-link></li>
              <li><a href="#">加入我们</a></li>
            </ul>
          </div>
          <div class="footer-column">
            <h4>学习资源</h4>
            <ul>
              <li><router-link to="/tasks">任务广场</router-link></li>
              <li><router-link to="/teachers">教师列表</router-link></li>
              <li><a href="#">学习攻略</a></li>
            </ul>
          </div>
          <div class="footer-column">
            <h4>帮助中心</h4>
            <ul>
              <li><a href="#">常见问题</a></li>
              <li><a href="#">用户协议</a></li>
              <li><a href="#">隐私政策</a></li>
            </ul>
          </div>
        </div>
        <div class="copyright">
          <p>&copy; 2023 家教平台. 保留所有权利.</p>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup>
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '@/store/modules/auth';

const router = useRouter();
const authStore = useAuthStore();
</script>

<style lang="scss" scoped>
.common-layout {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
}

.navbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: #409eff;
  color: white;
  padding: 0 40px;
  height: 60px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);

  .logo {
    font-size: 1.5rem;
    font-weight: bold;

    a {
      color: white;
      text-decoration: none;
    }
  }

  .main-nav {
    ul {
      display: flex;
      list-style: none;
      gap: 25px;
      margin: 0;
      padding: 0;

      li {
        a {
          color: white;
          text-decoration: none;
          padding: 8px 12px;
          border-radius: 4px;
          transition: background-color 0.3s;
          font-size: 0.95rem;
          white-space: nowrap;

          &:hover {
            background-color: rgba(255, 255, 255, 0.2);
          }
        }
      }
    }
  }

  .auth-buttons {
    display: flex;
    gap: 10px;

    .login-btn,
    .register-btn {
      padding: 6px 16px;
      border-radius: 4px;
      text-decoration: none;
      font-size: 0.9rem;
      transition: all 0.3s;
    }

    .login-btn {
      background-color: transparent;
      color: white;
      border: 1px solid white;

      &:hover {
        background-color: rgba(255, 255, 255, 0.1);
      }
    }

    .register-btn {
      background-color: white;
      color: #409eff;
      border: 1px solid white;

      &:hover {
        background-color: rgba(255, 255, 255, 0.9);
      }
    }
  }
}

.content {
  flex: 1;
  padding: 40px;
  background-color: #f5f7fa;
}

.footer {
  background-color: #303133;
  color: #909399;
  padding: 40px 0;

  .footer-content {
    max-width: 1200px;
    margin: 0 auto;
    padding: 0 40px;
  }

  .footer-links {
    display: flex;
    justify-content: space-between;
    margin-bottom: 30px;
    flex-wrap: wrap;

    .footer-column {
      flex: 0 0 calc(33.333% - 20px);
      margin-bottom: 20px;

      h4 {
        color: white;
        margin-bottom: 15px;
        font-size: 16px;
        font-weight: 500;
      }

      ul {
        list-style: none;
        padding: 0;
        margin: 0;

        li {
          margin-bottom: 10px;

          a {
            color: #909399;
            text-decoration: none;
            transition: color 0.3s;

            &:hover {
              color: white;
            }
          }
        }
      }
    }
  }

  .copyright {
    text-align: center;
    padding-top: 20px;
    border-top: 1px solid #48494B;
    font-size: 14px;
  }
}

/* 响应式设计 */
@media (max-width: 1024px) {
  .navbar {
    padding: 0 20px;

    .main-nav ul {
      gap: 15px;
    }
  }

  .content {
    padding: 30px 20px;
  }
}

@media (max-width: 768px) {
  .navbar {
    padding: 0 15px;
    height: auto;
    min-height: 60px;
    flex-wrap: wrap;

    .logo {
      order: 1;
      font-size: 1.3rem;
    }

    .auth-buttons {
      order: 2;
    }

    .main-nav {
      order: 3;
      width: 100%;
      padding: 10px 0;

      ul {
        justify-content: center;
        gap: 10px;
      }
    }
  }

  .footer-links {
    flex-direction: column;

    .footer-column {
      flex: 0 0 100%;
    }
  }
}
</style>