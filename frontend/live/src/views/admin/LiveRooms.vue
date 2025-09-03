<template>
  <div class="admin-live-rooms">
    <div class="coming-soon">
      <el-icon class="coming-soon-icon"><VideoCamera /></el-icon>
      <h3>直播间管理页面即将上线</h3>
      <p>敬请期待！</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { VideoCamera } from '@element-plus/icons-vue'
</script>

<style lang="scss" scoped>
.admin-live-rooms {
  min-height: calc(100vh - 60px);
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f7fa;

  .coming-soon {
    text-align: center;
    background: white;
    padding: 60px 40px;
    border-radius: 12px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);

    .coming-soon-icon {
      font-size: 64px;
      color: #10b981;
      margin-bottom: 20px;
    }

    h3 {
      font-size: 24px;
      color: #1f2937;
      margin: 0 0 12px;
    }

    p {
      color: #6b7280;
      margin: 0;
    }
  }
}
</style>