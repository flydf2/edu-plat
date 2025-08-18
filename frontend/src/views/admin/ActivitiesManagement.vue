<template>
  <div class="admin-content">
    <div class="content-header">
      <h1>活动管理</h1>
      <div class="header-actions">
        <el-button type="primary" @click="createActivity">
          <i class="el-icon-plus"></i> 创建活动
        </el-button>
      </div>
    </div>

    <div class="content-body">
      <el-card shadow="never" class="filter-card">
        <el-form :inline="true" :model="searchForm" class="search-form">
          <el-form-item label="活动名称">
            <el-input v-model="searchForm.name" placeholder="请输入活动名称"></el-input>
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="searchForm.status" placeholder="请选择状态">
              <el-option label="全部" value=""></el-option>
              <el-option label="进行中" value="1"></el-option>
              <el-option label="已结束" value="0"></el-option>
            </el-select>
          </el-form-item>
          <el-form-item label="活动时间">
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
        <el-table :data="activitiesList" style="width: 100%">
          <el-table-column prop="id" label="ID" width="80"></el-table-column>
          <el-table-column prop="name" label="活动名称"></el-table-column>
          <el-table-column prop="startTime" label="开始时间" width="180"></el-table-column>
          <el-table-column prop="endTime" label="结束时间" width="180"></el-table-column>
          <el-table-column prop="participantCount" label="参与人数" width="120"></el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template slot-scope="scope">
              <span :class="{ 
                'status-active': scope.row.status === 1,
                'status-inactive': scope.row.status === 0 
              }">
                {{ scope.row.status === 1 ? '进行中' : '已结束' }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="180" fixed="right">
            <template slot-scope="scope">
              <el-button type="text" @click="viewActivity(scope.row)">查看</el-button>
              <el-button type="text" @click="editActivity(scope.row)">编辑</el-button>
              <el-button type="text" danger @click="deleteActivity(scope.row.id)">删除</el-button>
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

    <!-- 创建/编辑活动弹窗 -->
    <el-dialog
      :title="dialogTitle"
      :visible.sync="dialogVisible"
      width="60%"
      :close-on-click-modal="false"
    >
      <el-form :model="activityForm" :rules="activityRules" ref="activityForm">
        <el-form-item label="活动名称" prop="name">
          <el-input v-model="activityForm.name" placeholder="请输入活动名称"></el-input>
        </el-form-item>
        <el-form-item label="活动描述" prop="description">
          <el-input type="textarea" v-model="activityForm.description" placeholder="请输入活动描述"></el-input>
        </el-form-item>
        <el-form-item label="开始时间" prop="startTime">
          <el-date-picker
            v-model="activityForm.startTime"
            type="datetime"
            placeholder="选择开始时间"
            value-format="yyyy-MM-dd HH:mm:ss"
          ></el-date-picker>
        </el-form-item>
        <el-form-item label="结束时间" prop="endTime">
          <el-date-picker
            v-model="activityForm.endTime"
            type="datetime"
            placeholder="选择结束时间"
            value-format="yyyy-MM-dd HH:mm:ss"
          ></el-date-picker>
        </el-form-item>
        <el-form-item label="活动图片">
          <el-upload
            class="avatar-uploader"
            action="#"
            :show-file-list="true"
            :on-preview="handlePreview"
            :on-remove="handleRemove"
            :before-upload="beforeUpload"
            :auto-upload="false"
          >
            <img v-if="activityForm.imageUrl" :src="activityForm.imageUrl" class="avatar">
            <i v-else class="el-icon-plus avatar-uploader-icon"></i>
          </el-upload>
        </el-form-item>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="dialogVisible = false">取 消</el-button>
        <el-button type="primary" @click="submitForm">确 定</el-button>
      </div>
    </el-dialog>

    <!-- 查看活动弹窗 -->
    <el-dialog
      title="活动详情"
      :visible.sync="viewDialogVisible"
      width="70%"
      :close-on-click-modal="false"
    >
      <div class="activity-detail">
        <div v-if="currentActivity">
          <h3>{{ currentActivity.name }}</h3>
          <div class="detail-info">
            <p><strong>开始时间：</strong>{{ currentActivity.startTime }}</p>
            <p><strong>结束时间：</strong>{{ currentActivity.endTime }}</p>
            <p><strong>参与人数：</strong>{{ currentActivity.participantCount }}人</p>
            <p><strong>活动状态：</strong>
              <span :class="{
                'status-active': currentActivity.status === 1,
                'status-inactive': currentActivity.status === 0
              }">
                {{ currentActivity.status === 1 ? '进行中' : '已结束' }}
              </span>
            </p>
          </div>
          <div class="detail-image">
            <img v-if="currentActivity.imageUrl" :src="currentActivity.imageUrl" alt="活动图片">
          </div>
          <div class="detail-description">
            <h4>活动描述</h4>
            <p>{{ currentActivity.description }}</p>
          </div>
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
        name: '',
        status: '',
        dateRange: []
      },
      activitiesList: [
        {
          id: 1,
          name: '技术分享会：前端性能优化',
          description: '探讨现代前端应用的性能优化策略和实践技巧，包括资源加载优化、渲染性能优化等内容',
          imageUrl: 'https://example.com/activity1.jpg',
          startTime: '2023-07-15 19:00:00',
          endTime: '2023-07-15 21:30:00',
          participantCount: 45,
          status: 1
        },
        {
          id: 2,
          name: '编程马拉松大赛',
          description: '24小时不间断编程挑战，以团队形式参加，完成指定项目任务，赢取丰厚奖品',
          imageUrl: 'https://example.com/activity2.jpg',
          startTime: '2023-07-22 09:00:00',
          endTime: '2023-07-23 09:00:00',
          participantCount: 88,
          status: 1
        },
        {
          id: 3,
          name: '产品设计工作坊',
          description: '从用户体验出发，学习如何设计出优秀的产品界面和交互流程',
          imageUrl: 'https://example.com/activity3.jpg',
          startTime: '2023-06-10 14:00:00',
          endTime: '2023-06-10 17:00:00',
          participantCount: 32,
          status: 0
        }
      ],
      pagination: {
        currentPage: 1,
        pageSize: 10,
        total: 3
      },
      dialogVisible: false,
      viewDialogVisible: false,
      dialogTitle: '创建活动',
      activityForm: {
        id: '',
        name: '',
        description: '',
        imageUrl: '',
        startTime: '',
        endTime: ''
      },
      currentActivity: null,
      activityRules: {
        name: [{ required: true, message: '请输入活动名称', trigger: 'blur' }],
        description: [{ required: true, message: '请输入活动描述', trigger: 'blur' }],
        startTime: [{ required: true, message: '请选择开始时间', trigger: 'change' }],
        endTime: [{ required: true, message: '请选择结束时间', trigger: 'change' }]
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
        name: '',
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
    createActivity() {
      this.dialogTitle = '创建活动';
      this.activityForm = {
        id: '',
        name: '',
        description: '',
        imageUrl: '',
        startTime: '',
        endTime: ''
      };
      this.dialogVisible = true;
    },
    editActivity(row) {
      this.dialogTitle = '编辑活动';
      this.activityForm = { ...row };
      this.dialogVisible = true;
    },
    viewActivity(row) {
      this.currentActivity = { ...row };
      this.viewDialogVisible = true;
    },
    deleteActivity(id) {
      this.$confirm('确定要删除该活动吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        // 模拟删除操作
        const index = this.activitiesList.findIndex(item => item.id === id);
        if (index !== -1) {
          this.activitiesList.splice(index, 1);
          this.pagination.total--;
        }
        this.$message({ type: 'success', message: '删除成功' });
      }).catch(() => {
        this.$message({ type: 'info', message: '已取消删除' });
      });
    },
    handlePreview(file) {
      console.log('预览文件:', file);
    },
    handleRemove(file, fileList) {
      console.log('移除文件:', file, fileList);
      this.activityForm.imageUrl = '';
    },
    beforeUpload(file) {
      // 这里应该有文件类型和大小的验证逻辑
      // 实际项目中，应该上传文件到服务器，然后获取文件URL
      // 这里仅做模拟
      const url = URL.createObjectURL(file);
      this.activityForm.imageUrl = url;
      return false; // 阻止自动上传
    },
    submitForm() {
      this.$refs.activityForm.validate((valid) => {
        if (valid) {
          // 检查开始时间是否早于结束时间
          if (new Date(this.activityForm.startTime) >= new Date(this.activityForm.endTime)) {
            this.$message({ type: 'error', message: '开始时间必须早于结束时间' });
            return;
          }
          
          if (this.activityForm.id) {
            // 编辑操作
            const index = this.activitiesList.findIndex(item => item.id === this.activityForm.id);
            if (index !== -1) {
              // 更新状态
              const now = new Date();
              const startTime = new Date(this.activityForm.startTime);
              const endTime = new Date(this.activityForm.endTime);
              const status = now >= startTime && now <= endTime ? 1 : 0;
              
              this.activitiesList[index] = {
                ...this.activityForm,
                status: status
              };
            }
          } else {
            // 创建操作
            const now = new Date();
            const startTime = new Date(this.activityForm.startTime);
            const endTime = new Date(this.activityForm.endTime);
            const status = now >= startTime && now <= endTime ? 1 : 0;
            
            const newActivity = {
              ...this.activityForm,
              id: Date.now(),
              participantCount: 0,
              status: status
            };
            this.activitiesList.unshift(newActivity);
            this.pagination.total++;
          }
          this.dialogVisible = false;
          this.$message({ type: 'success', message: this.activityForm.id ? '编辑成功' : '创建成功' });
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
  color: #ff4949;
}
.avatar-uploader .el-upload {
  border: 1px dashed #d9d9d9;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
}
.avatar-uploader .el-upload:hover {
  border-color: #409eff;
}
.avatar-uploader-icon {
  font-size: 28px;
  color: #8c939d;
  width: 178px;
  height: 178px;
  line-height: 178px;
  text-align: center;
}
.avatar {
  width: 178px;
  height: 178px;
  display: block;
}
.activity-detail h3 {
  margin-top: 0;
  margin-bottom: 20px;
}
.detail-info {
  margin-bottom: 20px;
}
.detail-info p {
  margin: 10px 0;
}
.detail-image {
  margin-bottom: 20px;
}
.detail-image img {
  max-width: 100%;
  max-height: 400px;
}
.detail-description {
  margin-top: 20px;
}
.detail-description h4 {
  margin-top: 0;
  margin-bottom: 10px;
}
</style>