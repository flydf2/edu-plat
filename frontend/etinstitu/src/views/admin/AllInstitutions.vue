<template>
  <div class="institutions-management">
    <div class="page-header">
      <h1 class="page-title">机构管理</h1>
      <button class="add-institution-btn">添加机构</button>
    </div>
    
    <div class="institutions-table">
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>机构名称</th>
            <th>地址</th>
            <th>状态</th>
            <th>创建时间</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="institution in institutions" :key="institution.id">
            <td>{{ institution.id }}</td>
            <td>{{ institution.name }}</td>
            <td>{{ institution.address }}</td>
            <td>
              <span :class="['status-badge', institution.status]">
                {{ institution.status === 'active' ? '活跃' : '待审核' }}
              </span>
            </td>
            <td>{{ institution.createdAt }}</td>
            <td>
              <button class="action-btn edit">编辑</button>
              <button class="action-btn delete">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const institutions = ref([
  {
    id: 1,
    name: 'ABC教育',
    address: '北京市朝阳区',
    status: 'active',
    createdAt: '2024-01-01'
  },
  {
    id: 2,
    name: 'XYZ培训',
    address: '上海市浦东新区',
    status: 'pending',
    createdAt: '2024-01-02'
  }
])
</script>

<style scoped>
.institutions-management {
  padding: 24px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.page-title {
  font-size: 24px;
  font-weight: 600;
  color: #1a202c;
  margin: 0;
}

.add-institution-btn {
  background: #667eea;
  color: white;
  border: none;
  padding: 10px 20px;
  border-radius: 6px;
  cursor: pointer;
}

.institutions-table {
  background: white;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

table {
  width: 100%;
  border-collapse: collapse;
}

th, td {
  padding: 12px;
  text-align: left;
  border-bottom: 1px solid #e5e7eb;
}

th {
  background: #f9fafb;
  font-weight: 600;
  color: #374151;
}

.status-badge {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.status-badge.active {
  background: #d1fae5;
  color: #065f46;
}

.status-badge.pending {
  background: #fef3c7;
  color: #92400e;
}

.action-btn {
  padding: 6px 12px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  margin-right: 8px;
  font-size: 12px;
}

.action-btn.edit {
  background: #dbeafe;
  color: #1e40af;
}

.action-btn.delete {
  background: #fee2e2;
  color: #991b1b;
}
</style>
