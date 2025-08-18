<template>
  <div class="admin-logs">
    <h2>系统日志</h2>
    <el-card>
      <div class="logs-filter">
        <el-form :inline="true" size="small">
          <el-form-item label="日志级别">
            <el-select v-model="logLevel" placeholder="全部">
              <el-option label="全部" value=""></el-option>
              <el-option label="DEBUG" value="debug"></el-option>
              <el-option label="INFO" value="info"></el-option>
              <el-option label="WARN" value="warn"></el-option>
              <el-option label="ERROR" value="error"></el-option>
              <el-option label="FATAL" value="fatal"></el-option>
            </el-select>
          </el-form-item>
          <el-form-item label="服务">
            <el-select v-model="service" placeholder="全部">
              <el-option label="全部" value=""></el-option>
              <el-option label="认证服务" value="auth-service"></el-option>
              <el-option label="用户服务" value="user-service"></el-option>
              <el-option label="课程服务" value="course-service"></el-option>
              <el-option label="订单服务" value="order-service"></el-option>
              <el-option label="支付服务" value="payment-service"></el-option>
            </el-select>
          </el-form-item>
          <el-form-item label="时间范围">
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
            ></el-date-picker>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="fetchLogs">查询</el-button>
            <el-button @click="resetFilters">重置</el-button>
          </el-form-item>
        </el-form>
      </div>
      <el-table
        v-loading="loading"
        :data="logsData"
        style="width: 100%"
        height="500px"
        border
      >
        <el-table-column prop="timestamp" label="时间" width="180"></el-table-column>
        <el-table-column prop="level" label="级别" width="80">
          <template #default="scope">
            {{ formatLogLevel(scope.row) }}
          </template>
        </el-table-column>
        <el-table-column prop="service" label="服务" width="120"></el-table-column>
        <el-table-column prop="message" label="消息" width="300"></el-table-column>
        <el-table-column prop="file" label="文件" width="200"></el-table-column>
        <el-table-column prop="line" label="行号" width="60"></el-table-column>
        <el-table-column label="操作" width="80" fixed="right">
          <template #default="scope">
            <el-button @click="viewLogDetail(scope.row)" size="small" type="primary">详情</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <el-dialog v-model="dialogVisible" title="日志详情" width="800px">
      <pre class="log-detail-content">{{ selectedLog | prettyJson }}</pre>
      <template #footer>
        <el-button @click="dialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script lang="jsx">
import { Document, Search, Refresh, InfoFilled, AlertFilled, ErrorFilled, FatalErrorFilled, DebugFilled } from '@element-plus/icons-vue'
import { ref, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import * as logAPI from '../../api/log';

// 响应式数据
export default {
  name: 'AdminLogs',
  data() {
    return {
      logsData: [],
      loading: false,
      currentPage: 1,
      pageSize: 20,
      total: 0,
      logLevel: '',
      service: '',
      dateRange: null,
      dialogVisible: false,
      selectedLog: null
    }
  },
  methods: {
    // 格式化日志级别显示
    formatLogLevel(row) {
      const levelMap = {
        debug: { text: 'DEBUG', icon: <DebugFilled size={16} />, color: '#909399' },
        info: { text: 'INFO', icon: <InfoFilled size={16} />, color: '#4096ff' },
        warn: { text: 'WARN', icon: <AlertFilled size={16} />, color: '#e6a23c' },
        error: { text: 'ERROR', icon: <ErrorFilled size={16} />, color: '#f56c6c' },
        fatal: { text: 'FATAL', icon: <FatalErrorFilled size={16} />, color: '#ff4d4f' }
      }
      const levelInfo = levelMap[row.level] || { text: row.level.toUpperCase(), color: '#606266' }
      return (
        <span style={{ color: levelInfo.color, display: 'flex', alignItems: 'center' }}>
          {levelInfo.icon}
          <span style={{ marginLeft: '4px' }}>{levelInfo.text}</span>
        </span>
      )
    },

    // 获取日志数据
    async fetchLogs() {
      this.loading = true

      // 构建查询参数
      const params = {
        page: this.currentPage,
        pageSize: this.pageSize
      }

      if (this.logLevel) {
        params.level = this.logLevel
      }

      if (this.service) {
        params.service = this.service
      }

      if (this.dateRange && this.dateRange.length === 2) {
        params.startDate = this.dateRange[0]
        params.endDate = this.dateRange[1]
      }

      try {
        const response = await logAPI.getAdminLogs(params);
        this.logsData = response.items || [];
        this.total = response.total || 0;
      } catch (error) {
        ElMessage.error('获取日志失败: ' + (error.message || '未知错误'));
        // 使用模拟数据作为后备
        this.generateMockData();
      } finally {
        this.loading = false;
      }
    },

    // 生成模拟数据（作为API不可用时的后备）
    generateMockData() {
      const mockData = Array.from({ length: this.pageSize }, (_, index) => ({
        id: (this.currentPage - 1) * this.pageSize + index + 1,
        timestamp: new Date(Date.now() - Math.random() * 86400000 * 7).toISOString(),
        level: ['debug', 'info', 'warn', 'error', 'fatal'][Math.floor(Math.random() * 5)],
        service: ['auth-service', 'user-service', 'course-service', 'order-service', 'payment-service'][Math.floor(Math.random() * 5)],
        message: `这是一条${['调试', '信息', '警告', '错误', '致命'][Math.floor(Math.random() * 5)]}日志消息 ${index + 1}`,
        file: `service/${['auth', 'user', 'course', 'order', 'payment'][Math.floor(Math.random() * 5)]}/main.go`,
        line: Math.floor(Math.random() * 1000) + 1,
        details: {
          trace: `stack trace ${index + 1}`,
          context: `请求上下文信息 ${index + 1}`,
          user: `用户ID: ${Math.floor(Math.random() * 10000)}`
        }
      }));
      this.logsData = mockData;
      this.total = 100; // 模拟总数据量
    },

    // 查看日志详情
    viewLogDetail(log) {
      this.selectedLog = log;
      this.dialogVisible = true;
    },

    // 重置筛选条件
    resetFilters() {
      this.logLevel = '';
      this.service = '';
      this.dateRange = null;
      this.currentPage = 1;
      this.fetchLogs();
    },

    // 分页大小变化
    handleSizeChange(size) {
      this.pageSize = size;
      this.fetchLogs();
    },

    // 当前页码变化
    handleCurrentChange(current) {
      this.currentPage = current;
      this.fetchLogs();
    }
  },
  // 自定义过滤器
  filters: {
    prettyJson(value) {
      if (!value) return '';
      try {
        return JSON.stringify(value, null, 2);
      } catch (e) {
        return String(value);
      }
    }
  },
  // 页面加载时获取日志
  mounted() {
    this.fetchLogs();
  }
}
</script>

<style scoped>
.admin-logs {
  padding: 20px;
}

.logs-filter {
  margin-bottom: 16px;
}

.pagination-container {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

.log-detail-content {
  width: 100%;
  max-height: 500px;
  overflow: auto;
  white-space: pre-wrap;
  word-break: break-all;
  font-family: monospace;
  padding: 10px;
  background-color: #f5f5f5;
  border-radius: 4px;
}
</style>