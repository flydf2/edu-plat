<template>
  <div class="news-edit-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ newsId ? '编辑新闻' : '创建新闻' }}</span>
        </div>
      </template>
      
      <!-- 新闻编辑表单 -->
      <el-form
        ref="newsFormRef"
        :model="newsForm"
        :rules="newsFormRules"
        label-width="100px"
        class="news-form"
      >
        <el-form-item label="新闻标题" prop="title">
          <el-input
            v-model="newsForm.title"
            placeholder="请输入新闻标题"
            maxlength="100"
            show-word-limit
          />
        </el-form-item>
        
        <el-form-item label="新闻分类" prop="category">
          <el-select
            v-model="newsForm.category"
            placeholder="请选择新闻分类"
            style="width: 100%"
          >
            <el-option v-for="(category, key) in newsCategoryOptions" :key="key" :label="category" :value="key" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="发布状态" prop="is_published">
          <el-switch v-model="newsForm.is_published" active-text="已发布" inactive-text="未发布" />
        </el-form-item>
        
        <el-form-item label="发布日期" prop="publish_date" v-if="newsForm.is_published">
          <el-date-picker
            v-model="newsForm.publish_date"
            type="datetime"
            placeholder="选择发布日期"
            style="width: 100%"
          />
        </el-form-item>
        
        <el-form-item label="新闻内容" prop="content">
          <div class="editor-container">
            <el-input
              v-model="newsForm.content"
              type="textarea"
              placeholder="请输入新闻内容"
              :rows="15"
              class="content-editor"
            />
            <!-- 实际项目中可以替换为富文本编辑器，如TinyMCE、Quill等 -->
            <div class="editor-tip">
              <small>提示：内容支持HTML格式，可直接输入HTML标签进行格式化。</small>
            </div>
          </div>
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="submitForm" :loading="submitLoading">提交</el-button>
          <el-button @click="cancelForm">取消</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { ElMessage, ElForm, ElFormItem, ElInput, ElSelect, ElOption, ElSwitch, ElDatePicker, ElButton } from 'element-plus';
import { createNews, updateNews, getNewsDetail } from '@/api/news';
import { NewsCategory } from '@/types/news';
import type { News, CreateNewsRequest, UpdateNewsRequest } from '@/types/news';

const router = useRouter();
const route = useRoute();
const newsId = computed(() => {
  const id = route.params.id;
  return id ? Number(id) : null;
});

// 表单引用
const newsFormRef = ref<InstanceType<typeof ElForm>>();

// 提交加载状态
const submitLoading = ref(false);

// 新闻表单数据
const newsForm = reactive<CreateNewsRequest | UpdateNewsRequest>({
  id: newsId.value || 0,
  title: '',
  content: '',
  category: NewsCategory.ANNOUNCEMENT,
  is_published: false,
  publish_date: new Date().toISOString().slice(0, 19).replace('T', ' ')
});

// 新闻分类选项
const newsCategoryOptions = {
  [NewsCategory.FAQ]: '常见问题',
  [NewsCategory.USER_AGREEMENT]: '用户协议',
  [NewsCategory.PRIVACY_POLICY]: '隐私政策',
  [NewsCategory.INDUSTRY_TRENDS]: '行业动态',
  [NewsCategory.HOT_TOPICS]: '实时热点',
  [NewsCategory.ANNOUNCEMENT]: '平台公告',
  [NewsCategory.OTHER]: '其他'
};

// 表单验证规则
const newsFormRules = {
  title: [
    { required: true, message: '请输入新闻标题', trigger: 'blur' },
    { min: 2, max: 100, message: '标题长度应在2-100个字符之间', trigger: 'blur' }
  ],
  category: [
    { required: true, message: '请选择新闻分类', trigger: 'change' }
  ],
  content: [
    { required: true, message: '请输入新闻内容', trigger: 'blur' },
    { min: 10, message: '内容长度至少为10个字符', trigger: 'blur' }
  ],
  publish_date: [
    {
      required: false, // 动态验证由v-if控制，这里设为false
      validator: (rule: any, value: any, callback: any) => {
        if (newsForm.is_published && !value) {
          callback(new Error('请选择发布日期'));
        } else {
          callback();
        }
      },
      trigger: 'change'
    }
  ]
};

// 加载新闻详情
const loadNewsDetail = async () => {
  if (!newsId.value) return;
  
  try {
    const response = await getNewsDetail(newsId.value);
    // 填充表单数据
    Object.assign(newsForm, response);
    // 格式化日期
    if (newsForm.publish_date) {
      // 确保日期格式正确
      try {
        const date = new Date(newsForm.publish_date);
        if (!isNaN(date.getTime())) {
          newsForm.publish_date = date.toISOString().slice(0, 19).replace('T', ' ');
        }
      } catch (error) {
        console.error('日期格式化失败:', error);
        // 保持原样
      }
    }
  } catch (error) {
    ElMessage.error('加载新闻详情失败');
    console.error('加载新闻详情失败:', error);
    // 如果加载失败，返回新闻管理页面
    router.push('/admin/news');
  }
};

// 提交表单
const submitForm = async () => {
  if (!newsFormRef.value) return;
  
  try {
    await newsFormRef.value.validate();
    submitLoading.value = true;
    
    // 准备提交数据
    const submitData = {
      ...newsForm,
      // 确保publish_date格式正确
      publish_date: newsForm.publish_date ? new Date(newsForm.publish_date).toISOString() : undefined
    };
    
    if (newsId.value) {
      // 更新新闻
      await updateNews(submitData as UpdateNewsRequest);
      ElMessage.success('新闻更新成功');
    } else {
      // 创建新闻
      await createNews(submitData as CreateNewsRequest);
      ElMessage.success('新闻创建成功');
    }
    
    // 提交成功后返回新闻管理页面
    router.push('/admin/news');
  } catch (error) {
    if ((error as Error).message !== 'cancel') {
      ElMessage.error(`操作失败: ${(error as Error).message || '未知错误'}`);
    }
  } finally {
    submitLoading.value = false;
  }
};

// 取消表单
const cancelForm = () => {
  router.push('/admin/news');
};

// 组件挂载时，如果是编辑模式，加载新闻详情
onMounted(() => {
  if (newsId.value) {
    loadNewsDetail();
  }
});
</script>

<style lang="scss" scoped>
.news-edit-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.news-form {
  max-width: 800px;
}

.editor-container {
  position: relative;
}

.content-editor {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, 'Open Sans', 'Helvetica Neue', sans-serif;
  font-size: 14px;
}

.editor-tip {
  margin-top: 8px;
  color: #606266;
}
</style>