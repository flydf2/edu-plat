<template>
  <div class="admin-content">
    <div class="content-header">
      <h1>专题管理</h1>
      <div class="header-actions">
        <el-button type="primary" @click="createSpecial">
          <i class="el-icon-plus"></i> 创建专题
        </el-button>
      </div>
    </div>

    <div class="content-body">
      <el-card shadow="never" class="filter-card">
        <el-form :inline="true" :model="searchForm" class="search-form">
          <el-form-item label="专题名称">
            <el-input v-model="searchForm.name" placeholder="请输入专题名称"></el-input>
          </el-form-item>
          <el-form-item label="状态">
            <el-select v-model="searchForm.status" placeholder="请选择状态">
              <el-option label="全部" value=""></el-option>
              <el-option label="启用" value="1"></el-option>
              <el-option label="禁用" value="0"></el-option>
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="search">查询</el-button>
            <el-button @click="resetSearch">重置</el-button>
          </el-form-item>
        </el-form>
      </el-card>

      <el-card shadow="never" class="data-card">
        <el-table :data="specialsList" style="width: 100%">
          <el-table-column prop="id" label="ID" width="80"></el-table-column>
          <el-table-column prop="name" label="专题名称"></el-table-column>
          <el-table-column prop="description" label="描述" show-overflow-tooltip></el-table-column>
          <el-table-column prop="createTime" label="创建时间" width="180"></el-table-column>
          <el-table-column prop="updateTime" label="更新时间" width="180"></el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template slot-scope="scope">
              <el-switch
                v-model="scope.row.status"
                active-color="#13ce66"
                inactive-color="#ff4949"
                :active-value="1"
                :inactive-value="0"
                @change="handleStatusChange(scope.row)"
              ></el-switch>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="150" fixed="right">
            <template slot-scope="scope">
              <el-button type="text" @click="editSpecial(scope.row)">编辑</el-button>
              <el-button type="text" danger @click="deleteSpecial(scope.row.id)">删除</el-button>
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

    <!-- 创建/编辑专题弹窗 -->
    <el-dialog
      :title="dialogTitle"
      :visible.sync="dialogVisible"
      width="50%"
      :close-on-click-modal="false"
    >
      <el-form :model="specialForm" :rules="specialRules" ref="specialForm">
        <el-form-item label="专题名称" prop="name">
          <el-input v-model="specialForm.name" placeholder="请输入专题名称"></el-input>
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input type="textarea" v-model="specialForm.description" placeholder="请输入专题描述"></el-input>
        </el-form-item>
        <el-form-item label="封面图">
          <el-upload
            class="avatar-uploader"
            action="#"
            :show-file-list="true"
            :on-preview="handlePreview"
            :on-remove="handleRemove"
            :before-upload="beforeUpload"
            :auto-upload="false"
          >
            <img v-if="specialForm.coverUrl" :src="specialForm.coverUrl" class="avatar">
            <i v-else class="el-icon-plus avatar-uploader-icon"></i>
          </el-upload>
        </el-form-item>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="dialogVisible = false">取 消</el-button>
        <el-button type="primary" @click="submitForm">确 定</el-button>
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
        status: ''
      },
      specialsList: [
        {
          id: 1,
          name: '前端开发进阶',
          description: '包含React、Vue等前端框架的高级技巧和实践',
          coverUrl: 'https://example.com/cover1.jpg',
          createTime: '2023-06-15 10:30:00',
          updateTime: '2023-06-20 15:45:00',
          status: 1
        },
        {
          id: 2,
          name: '后端架构设计',
          description: '探讨微服务、分布式系统等后端架构设计原则',
          coverUrl: 'https://example.com/cover2.jpg',
          createTime: '2023-06-10 09:15:00',
          updateTime: '2023-06-18 14:20:00',
          status: 1
        },
        {
          id: 3,
          name: '数据分析实战',
          description: '使用Python进行数据分析和可视化的实战教程',
          coverUrl: 'https://example.com/cover3.jpg',
          createTime: '2023-06-05 16:20:00',
          updateTime: '2023-06-05 16:20:00',
          status: 0
        }
      ],
      pagination: {
        currentPage: 1,
        pageSize: 10,
        total: 3
      },
      dialogVisible: false,
      dialogTitle: '创建专题',
      specialForm: {
        id: '',
        name: '',
        description: '',
        coverUrl: ''
      },
      specialRules: {
        name: [{ required: true, message: '请输入专题名称', trigger: 'blur' }],
        description: [{ required: true, message: '请输入专题描述', trigger: 'blur' }]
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
        status: ''
      };
    },
    handleSizeChange(size) {
      this.pagination.pageSize = size;
    },
    handleCurrentChange(current) {
      this.pagination.currentPage = current;
    },
    createSpecial() {
      this.dialogTitle = '创建专题';
      this.specialForm = {
        id: '',
        name: '',
        description: '',
        coverUrl: ''
      };
      this.dialogVisible = true;
    },
    editSpecial(row) {
      this.dialogTitle = '编辑专题';
      this.specialForm = { ...row };
      this.dialogVisible = true;
    },
    deleteSpecial(id) {
      this.$confirm('确定要删除该专题吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        // 模拟删除操作
        const index = this.specialsList.findIndex(item => item.id === id);
        if (index !== -1) {
          this.specialsList.splice(index, 1);
          this.pagination.total--;
        }
        this.$message({ type: 'success', message: '删除成功' });
      }).catch(() => {
        this.$message({ type: 'info', message: '已取消删除' });
      });
    },
    handleStatusChange(row) {
      console.log('状态变更:', row);
      this.$message({ 
        type: 'success', 
        message: `专题${row.status ? '已启用' : '已禁用'}` 
      });
    },
    handlePreview(file) {
      console.log('预览文件:', file);
    },
    handleRemove(file, fileList) {
      console.log('移除文件:', file, fileList);
      this.specialForm.coverUrl = '';
    },
    beforeUpload(file) {
      // 这里应该有文件类型和大小的验证逻辑
      // 实际项目中，应该上传文件到服务器，然后获取文件URL
      // 这里仅做模拟
      const url = URL.createObjectURL(file);
      this.specialForm.coverUrl = url;
      return false; // 阻止自动上传
    },
    submitForm() {
      this.$refs.specialForm.validate((valid) => {
        if (valid) {
          if (this.specialForm.id) {
            // 编辑操作
            const index = this.specialsList.findIndex(item => item.id === this.specialForm.id);
            if (index !== -1) {
              this.specialsList[index] = { ...this.specialForm, updateTime: new Date().toLocaleString('zh-CN') };
            }
          } else {
            // 创建操作
            const newSpecial = {
              ...this.specialForm,
              id: Date.now(),
              createTime: new Date().toLocaleString('zh-CN'),
              updateTime: new Date().toLocaleString('zh-CN'),
              status: 1
            };
            this.specialsList.unshift(newSpecial);
            this.pagination.total++;
          }
          this.dialogVisible = false;
          this.$message({ type: 'success', message: this.specialForm.id ? '编辑成功' : '创建成功' });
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
</style>