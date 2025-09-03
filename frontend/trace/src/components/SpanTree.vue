<template>
  <div class="span-tree">
    <!-- 搜索栏 -->
    <div class="search-bar">
      <el-input
        v-model="searchText"
        placeholder="搜索Span..."
        clearable
        prefix-icon="Search"
        @input="handleSearch"
      />
      <el-button @click="expandAll" size="small">展开全部</el-button>
      <el-button @click="collapseAll" size="small">折叠全部</el-button>
    </div>
    
    <!-- 树形结构 -->
    <div class="tree-container" v-if="filteredTreeData.length > 0">
      <div
        v-for="node in filteredTreeData"
        :key="node.span.spanId"
        class="tree-node"
        :class="{ 'highlighted': isHighlighted(node.span.spanId) }"
      >
        <TreeNode
          :node="node"
          :level="0"
          :search-text="searchText"
          @span-click="handleSpanClick"
          @expand="handleExpand"
          @collapse="handleCollapse"
        />
      </div>
    </div>
    
    <!-- 空状态 -->
    <div v-else class="empty-state">
      <el-empty description="暂无Span数据" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import TreeNode from './TreeNode.vue';
import type { Span, SpanTreeNode } from '@/types';

// Props
interface Props {
  spans: Span[];
  trace: any;
}

const props = defineProps<Props>();

// Emits
const emit = defineEmits<{
  'span-click': [span: Span];
}>();

// 响应式数据
const searchText = ref('');
const expandedNodes = ref<Set<string>>(new Set());
const highlightedNodes = ref<Set<string>>(new Set());

// 计算属性
const treeData = computed(() => {
  return buildSpanTree(props.spans);
});

const filteredTreeData = computed(() => {
  if (!searchText.value) {
    return treeData.value;
  }
  
  return filterTreeData(treeData.value, searchText.value.toLowerCase());
});

// 方法
const handleSearch = () => {
  // 高亮搜索结果
  highlightedNodes.value.clear();
  if (searchText.value) {
    const matchingSpans = findMatchingSpans(treeData.value, searchText.value.toLowerCase());
    matchingSpans.forEach(spanId => highlightedNodes.value.add(spanId));
  }
};

const handleSpanClick = (span: Span) => {
  emit('span-click', span);
};

const handleExpand = (spanId: string) => {
  expandedNodes.value.add(spanId);
};

const handleCollapse = (spanId: string) => {
  expandedNodes.value.delete(spanId);
};

const expandAll = () => {
  const allSpanIds = getAllSpanIds(treeData.value);
  allSpanIds.forEach(id => expandedNodes.value.add(id));
};

const collapseAll = () => {
  expandedNodes.value.clear();
};

const isHighlighted = (spanId: string) => {
  return highlightedNodes.value.has(spanId);
};

// 工具方法
const buildSpanTree = (spans: Span[]): SpanTreeNode[] => {
  if (!spans || spans.length === 0) return [];
  
  // 创建Span映射
  const spanMap = new Map<string, Span>();
  spans.forEach(span => spanMap.set(span.spanId, span));
  
  // 构建树形结构
  const rootNodes: SpanTreeNode[] = [];
  const childrenMap = new Map<string, SpanTreeNode[]>();
  
  spans.forEach(span => {
    const node: SpanTreeNode = { span, children: [] };
    
    if (span.parentSpanId && spanMap.has(span.parentSpanId)) {
      // 有父节点
      if (!childrenMap.has(span.parentSpanId)) {
        childrenMap.set(span.parentSpanId, []);
      }
      childrenMap.get(span.parentSpanId)!.push(node);
    } else {
      // 根节点
      rootNodes.push(node);
    }
  });
  
  // 递归设置子节点
  const setChildren = (node: SpanTreeNode) => {
    const children = childrenMap.get(node.span.spanId) || [];
    node.children = children.sort((a, b) => a.span.startTime - b.span.startTime);
    children.forEach(setChildren);
  };
  
  rootNodes.forEach(setChildren);
  
  // 按开始时间排序
  return rootNodes.sort((a, b) => a.span.startTime - b.span.startTime);
};

const filterTreeData = (nodes: SpanTreeNode[], searchText: string): SpanTreeNode[] => {
  const result: SpanTreeNode[] = [];
  
  const filterNode = (node: SpanTreeNode): boolean => {
    // 检查当前节点是否匹配
    const isMatch = node.span.serviceName.toLowerCase().includes(searchText) ||
                   node.span.operationName.toLowerCase().includes(searchText) ||
                   node.span.spanId.toLowerCase().includes(searchText);
    
    // 递归检查子节点
    const matchingChildren = node.children
      ?.map(child => ({ ...child, children: [] }))
      .filter(filterNode) || [];
    
    if (isMatch || matchingChildren.length > 0) {
      result.push({
        ...node,
        children: matchingChildren
      });
      return true;
    }
    
    return false;
  };
  
  nodes.forEach(filterNode);
  return result;
};

const findMatchingSpans = (nodes: SpanTreeNode[], searchText: string): string[] => {
  const result: string[] = [];
  
  const searchNode = (node: SpanTreeNode) => {
    if (node.span.serviceName.toLowerCase().includes(searchText) ||
        node.span.operationName.toLowerCase().includes(searchText) ||
        node.span.spanId.toLowerCase().includes(searchText)) {
      result.push(node.span.spanId);
    }
    
    node.children?.forEach(searchNode);
  };
  
  nodes.forEach(searchNode);
  return result;
};

const getAllSpanIds = (nodes: SpanTreeNode[]): string[] => {
  const result: string[] = [];
  
  const collectIds = (node: SpanTreeNode) => {
    result.push(node.span.spanId);
    node.children?.forEach(collectIds);
  };
  
  nodes.forEach(collectIds);
  return result;
};

// 暴露方法给父组件
defineExpose({
  expandAll,
  collapseAll
});
</script>

<style scoped>
.span-tree {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.search-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
  align-items: center;
}

.search-bar .el-input {
  flex: 1;
}

.tree-container {
  flex: 1;
  overflow-y: auto;
  border: 1px solid #EBEEF5;
  border-radius: 4px;
  padding: 16px;
}

.tree-node {
  margin-bottom: 8px;
}

.tree-node.highlighted {
  background-color: #f0f9ff;
  border-radius: 4px;
  padding: 8px;
}

.empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
