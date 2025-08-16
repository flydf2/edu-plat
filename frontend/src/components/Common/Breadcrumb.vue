<template>
  <div class="breadcrumb">
    <el-breadcrumb separator="/">
      <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
      <el-breadcrumb-item 
        v-for="item in breadcrumbs" 
        :key="item.path"
        :to="item.path ? { path: item.path } : null"
      >
        {{ item.title }}
      </el-breadcrumb-item>
    </el-breadcrumb>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

interface BreadcrumbItem {
  title: string
  path?: string
}

const route = useRoute()

const breadcrumbs = computed(() => {
  const matched = route.matched.filter(item => item.meta?.title)
  return matched.map(item => ({
    title: item.meta.title as string,
    path: item.path !== route.path ? item.path : undefined
  }))
})
</script>

<style lang="scss" scoped>
.breadcrumb {
  padding: 15px 0;
  margin-bottom: 20px;
  background-color: #fff;
  border-radius: 4px;
  padding: 15px 20px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);

  :deep(.el-breadcrumb__item) {
    .el-breadcrumb__inner {
      color: #606266;
      
      &.is-link {
        color: #409eff;
        cursor: pointer;
        
        &:hover {
          color: #66b1ff;
        }
      }
    }
    
    &:last-child .el-breadcrumb__inner {
      color: #303133;
      font-weight: 500;
    }
  }
}
</style>