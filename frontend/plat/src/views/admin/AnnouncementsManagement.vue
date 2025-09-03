<template>
  <div class="admin-content">
    <div class="content-header">
      <h1>公告管理</h1>
      <div class="header-actions">
        <el-button type="primary" @click="createAnnouncement">
          <i class="el-icon-plus"></i> 发布公告
        </el-button>
      </div>
    </div>

    <div class="content-body">
      <el-card shadow="never" class="filter-card">
        <el-form :inline="true" :model="searchForm" class="search-form">
          <el-form-item label="公告标题">
            <el-input v-model="searchForm.title" placeholder="请输入公告标题"></el-input>
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="searchForm.status" placeholder="请选择状态">
              <el-option label="全部" value=""></el-option>
              <el-option label="已发布" value="1"></el-option>
              <el-option label="草稿" value="0"></el-option>
            </el-select>
          </el-form-item>
          <el-form-item label="发布时间">
            <el-date-picker
              v-model="searchForm.dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
            ></el-date-picker>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="search">查询</el-button>
            <el-button @click="resetSearch">重置</el-button>
          </el-form-item>
        </el-form>
      </el-card>

      <el-card shadow="never" class="data-card">
        <el-table :data="announcementsList" style="width: 100%">
          <el-table-column prop="id" label="ID" width="80"></el-table-column>
          <el-table-column prop="title" label="公告标题" show-overflow-tooltip></el-table-column>
          <el-table-column prop="author" label="发布人" width="120"></el-table-column>
          <el-table-column prop="publishTime" label="发布时间" width="180"></el-table-column>
          <el-table-column prop="viewCount" label="浏览量" width="100"></el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template slot-scope="scope">
              <span :class="{ 
                'status-active': scope.row.status === 1,
                'status-inactive': scope.row.status === 0 
              }">
                {{ scope.row.status === 1 ? '已发布' : '草稿' }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200" fixed="right">
            <template slot-scope="scope">
              <el-button type="text" @click="viewAnnouncement(scope.row)">查看</el-button>
              <el-button type="text" @click="editAnnouncement(scope.row)">编辑</el-button>
              <el-button type="text" danger @click="deleteAnnouncement(scope.row.id)">删除</el-button>
              <el-button 
                v-if="scope.row.status === 0" 
                type="text" 
                @click="publishAnnouncement(scope.row.id)"
                style="color: #13ce66;">
                发布
              </el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="pagination-container">
          <el-pagination
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
            :current-page="pagination.currentPage"
            :page-sizes="[10, 20, 50, 100]"
            :page-size="pagination.pageSize"
            layout="total, sizes, prev, pager, next, jumper"
            :total="pagination.total"
          ></el-pagination>
        </div>
      </el-card>
    </div>

    <!-- 创建/编辑公告弹窗 -->
    <el-dialog
      :title="dialogTitle"
      :visible.sync="dialogVisible"
      width="70%"
      :close-on-click-modal="false"
    >
      <el-form :model="announcementForm" :rules="announcementRules" ref="announcementForm">
        <el-form-item label="公告标题" prop="title">
          <el-input v-model="announcementForm.title" placeholder="请输入公告标题"></el-input>
        </el-form-item>
        <el-form-item label="公告内容" prop="content">
          <el-input type="textarea" v-model="announcementForm.content" placeholder="请输入公告内容" rows="8"></el-input>
        </el-form-item>
        <el-form-item label="是否置顶" prop="isTop">
          <el-switch
            v-model="announcementForm.isTop"
            active-color="#13ce66"
            inactive-color="#dcdfe6"
            :active-value="1"
            :inactive-value="0"
          ></el-switch>
        </el-form-item>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="dialogVisible = false">取 消</el-button>
        <el-button type="primary" @click="saveAsDraft">保存草稿</el-button>
        <el-button type="primary" @click="publishNow">立即发布</el-button>
      </div>
    </el-dialog>

    <!-- 查看公告弹窗 -->
    <el-dialog
      title="公告详情"
      :visible.sync="viewDialogVisible"
      width="70%"
      :close-on-click-modal="false"
    >
      <div class="announcement-detail" v-if="currentAnnouncement">
        <div class="detail-header">
          <h3>{{ currentAnnouncement.title }}</h3>
          <div class="header-meta">
            <span class="author">发布人：{{ currentAnnouncement.author }}</span>
            <span class="time">发布时间：{{ currentAnnouncement.publishTime }}</span>
            <span class="views">浏览量：{{ currentAnnouncement.viewCount }}</span>
            <span v-if="currentAnnouncement.isTop === 1" class="top-tag">置顶</span>
          </div>
        </div>
        <div class="detail-content">
          <p>{{ currentAnnouncement.content }}</p>
        </div>
      </div>
      <div slot="footer" class="dialog-footer">
        <el-button @click="viewDialogVisible = false">关 闭</el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script>
export default {
  data() {
    return {
      searchForm: {
        title: '',
        status: '',
        dateRange: []
      },
      announcementsList: [
        {
          id: 1,
          title: '系统升级通知',
          content: '尊敬的用户，我们将于2023年7月20日凌晨2:00-4:00进行系统升级维护，期间部分服务可能无法正常使用。给您带来的不便，敬请谅解！',
          author: '系统管理员',
          publishTime: '2023-07-18 10:00:00',
          viewCount: 328,
          status: 1,
          isTop: 1
        },
        {
          id: 2,
          title: '新功能上线公告',
          content: '我们很高兴地宣布，平台新增了任务市场功能，用户可以在任务市场发布和接受各类技术任务，欢迎大家体验！',
          author: '产品经理',
          publishTime: '2023-07-10 14:30:00',
          viewCount: 562,
          status: 1,
          isTop: 0
        },
        {
          id: 3,
          title: '关于举办编程大赛的通知',
          content: '为了提高用户的编程能力，我们计划于8月份举办编程大赛，具体详情请关注后续公告。',
          author: '活动负责人',
          publishTime: '',
          viewCount: 0,
          status: 0,
          isTop: 0
        }
      ],
      pagination: {
        currentPage: 1,
        pageSize: 10,
        total: 3
      },
      dialogVisible: false,
      viewDialogVisible: false,
      dialogTitle: '发布公告',
      announcementForm: {
        id: '',
        title: '',
        content: '',
        author: '系统管理员',
        publishTime: '',
        viewCount: 0,
        status: 0,
        isTop: 0
      },
      currentAnnouncement: null,
      announcementRules: {
        title: [{ required: true, message: '请输入公告标题', trigger: 'blur' }],
        content: [{ required: true, message: '请输入公告内容', trigger: 'blur' }]
      }
    };
  },
  methods: {
    search() {
      // 模拟搜索功能
      console.log('搜索条件:', this.searchForm);
      // 实际项目中这里应该调用API进行搜索
    },
    resetSearch() {
      this.searchForm = {
        title: '',
        status: '',
        dateRange: []
      };
    },
    handleSizeChange(size) {
      this.pagination.pageSize = size;
    },
    handleCurrentChange(current) {
      this.pagination.currentPage = current;
    },
    createAnnouncement() {
      this.dialogTitle = '发布公告';
      this.announcementForm = {
        id: '',
        title: '',
        content: '',
        author: '系统管理员',
        publishTime: '',
        viewCount: 0,
        status: 0,
        isTop: 0
      };
      this.dialogVisible = true;
    },
    editAnnouncement(row) {
      this.dialogTitle = '编辑公告';
      this.announcementForm = { ...row };
      this.dialogVisible = true;
    },
    viewAnnouncement(row) {
      this.currentAnnouncement = { ...row };
      this.viewDialogVisible = true;
      
      // 模拟增加浏览量
      const index = this.announcementsList.findIndex(item => item.id === row.id);
      if (index !== -1 && this.announcementsList[index].status === 1) {
        this.announcementsList[index].viewCount++;
      }
    },
    deleteAnnouncement(id) {
      this.$confirm('确定要删除该公告吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        // 模拟删除操作
        const index = this.announcementsList.findIndex(item => item.id === id);
        if (index !== -1) {
          this.announcementsList.splice(index, 1);
          this.pagination.total--;
        }
        this.$message({ type: 'success', message: '删除成功' });
      }).catch(() => {
        this.$message({ type: 'info', message: '已取消删除' });
      });
    },
    publishAnnouncement(id) {
      this.$confirm('确定要发布该公告吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'info'
      }).then(() => {
        // 模拟发布操作
        const index = this.announcementsList.findIndex(item => item.id === id);
        if (index !== -1) {
          this.announcementsList[index].status = 1;
          this.announcementsList[index].publishTime = new Date().toLocaleString('zh-CN');
        }
        this.$message({ type: 'success', message: '发布成功' });
      }).catch(() => {
        this.$message({ type: 'info', message: '已取消发布' });
      });
    },
    saveAsDraft() {
      this.$refs.announcementForm.validate((valid) => {
        if (valid) {
          if (this.announcementForm.id) {
            // 编辑草稿
            const index = this.announcementsList.findIndex(item => item.id === this.announcementForm.id);
            if (index !== -1) {
              this.announcementsList[index] = { ...this.announcementForm };
            }
          } else {
            // 新建草稿
            const newAnnouncement = {
              ...this.announcementForm,
              id: Date.now(),
              viewCount: 0
            };
            this.announcementsList.unshift(newAnnouncement);
            this.pagination.total++;
          }
          this.dialogVisible = false;
          this.$message({ type: 'success', message: '草稿保存成功' });
        }
      });
    },
    publishNow() {
      this.$refs.announcementForm.validate((valid) => {
        if (valid) {
          const now = new Date().toLocaleString('zh-CN');
          
          if (this.announcementForm.id) {
            // 编辑并发布
            const index = this.announcementsList.findIndex(item => item.id === this.announcementForm.id);
            if (index !== -1) {
              this.announcementsList[index] = {
                ...this.announcementForm,
                status: 1,
                publishTime: now
              };
            }
          } else {
            // 新建并发布
            const newAnnouncement = {
              ...this.announcementForm,
              id: Date.now(),
              status: 1,
              publishTime: now,
              viewCount: 0
            };
            this.announcementsList.unshift(newAnnouncement);
            this.pagination.total++;
          }
          this.dialogVisible = false;
          this.$message({ type: 'success', message: '公告发布成功' });
        }
      });
    }
  }
};
</script>

<style scoped>
.admin-content {
  padding: 20px;
}
.content-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.content-header h1 {
  margin: 0;
  font-size: 20px;
}
.filter-card,
.data-card {
  margin-bottom: 20px;
}
.search-form {
  margin-bottom: 0;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
.status-active {
  color: #13ce66;
}
.status-inactive {
  color: #8c939d;
}
.announcement-detail .detail-header {
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #eee;
}
.detail-header h3 {
  margin-top: 0;
  margin-bottom: 10px;
}
.header-meta {
  font-size: 14px;
  color: #8c939d;
}
.header-meta span {
  margin-right: 20px;
}
.top-tag {
  background-color: #ff4949;
  color: white;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
}
.detail-content {
  line-height: 1.8;
}
</style>