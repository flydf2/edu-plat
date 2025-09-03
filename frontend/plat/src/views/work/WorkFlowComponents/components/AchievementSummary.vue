<template>
  <div class="achievement-summary">
    <div class="section-header">
      <h4>🎯 成就总结</h4>
      <div class="section-actions">
        <el-button size="small" @click="refreshAchievements" :loading="refreshing">
          <el-icon><Refresh /></el-icon>
          刷新
        </el-button>
        <el-button size="small" @click="exportAchievements">
          <el-icon><Download /></el-icon>
          导出
        </el-button>
      </div>
    </div>
    
    <div v-if="loading" class="loading-container">
      <el-skeleton :rows="3" animated />
    </div>
    
    <div v-else-if="achievements.length === 0" class="empty-container">
      <el-empty description="暂无成就记录">
        <el-button type="primary" @click="refreshAchievements">重新加载</el-button>
      </el-empty>
    </div>
    
    <div v-else class="achievement-content">
      <!-- 成就统计 -->
      <div class="achievement-stats">
        <div class="stat-item">
          <div class="stat-number">{{ totalAchievements }}</div>
          <div class="stat-label">总成就数</div>
        </div>
        <div class="stat-item">
          <div class="stat-number">{{ completedAchievements }}</div>
          <div class="stat-label">已完成</div>
        </div>
        <div class="stat-item">
          <div class="stat-number">{{ completionRate }}%</div>
          <div class="stat-label">完成率</div>
        </div>
        <div class="stat-item highlight">
          <div class="stat-number">{{ recentAchievements }}</div>
          <div class="stat-label">本月获得</div>
        </div>
      </div>
      
      <!-- 成就卡片 -->
      <div class="achievement-cards">
        <div 
          v-for="(achievement, index) in achievements" 
          :key="achievement.id || index"
          class="achievement-card"
          :class="{ 'completed': achievement.completed, 'locked': !achievement.completed }"
          @click="viewAchievementDetail(achievement)"
        >
          <div class="achievement-icon">
            <el-icon v-if="achievement.completed" class="completed-icon">
              <Check />
            </el-icon>
            <span v-else>{{ achievement.icon }}</span>
          </div>
          <div class="achievement-title">{{ achievement.title }}</div>
          <div class="achievement-desc">{{ achievement.description }}</div>
          <div class="achievement-progress" v-if="achievement.progress">
            <el-progress 
              :percentage="achievement.progress" 
              :stroke-width="6"
              :show-text="false"
            />
            <span class="progress-text">{{ achievement.progress }}%</span>
          </div>
          <div class="achievement-date" v-if="achievement.completed_at">
            获得时间: {{ formatDate(achievement.completed_at) }}
          </div>
        </div>
      </div>
      
      <!-- 分页 -->
      <div v-if="total > pageSize" class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[12, 24, 48]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>
    
    <!-- 成就详情对话框 -->
    <el-dialog
      v-model="detailDialogVisible"
      :title="selectedAchievement?.title"
      width="600px"
      :close-on-click-modal="false"
    >
      <div v-if="selectedAchievement" class="achievement-detail">
        <div class="detail-header">
          <div class="detail-icon">{{ selectedAchievement.icon }}</div>
          <div class="detail-info">
            <h3>{{ selectedAchievement.title }}</h3>
            <p class="detail-desc">{{ selectedAchievement.description }}</p>
          </div>
        </div>
        
        <div class="detail-content">
          <div class="detail-item">
            <span class="label">成就类型:</span>
            <span class="value">{{ getAchievementTypeText(selectedAchievement.type) }}</span>
          </div>
          <div class="detail-item">
            <span class="label">完成条件:</span>
            <span class="value">{{ selectedAchievement.requirements }}</span>
          </div>
          <div class="detail-item" v-if="selectedAchievement.progress">
            <span class="label">当前进度:</span>
            <span class="value">{{ selectedAchievement.progress }}%</span>
          </div>
          <div class="detail-item" v-if="selectedAchievement.completed_at">
            <span class="label">完成时间:</span>
            <span class="value">{{ formatDate(selectedAchievement.completed_at) }}</span>
          </div>
          <div class="detail-item" v-if="selectedAchievement.rewards">
            <span class="label">奖励内容:</span>
            <span class="value">{{ selectedAchievement.rewards }}</span>
          </div>
        </div>
        
        <div class="detail-actions">
          <el-button @click="shareAchievement" v-if="selectedAchievement.completed">
            分享成就
          </el-button>
          <el-button type="primary" @click="viewRelatedTasks" v-if="selectedAchievement.related_tasks">
            查看相关任务
          </el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue';
import { Refresh, Download, Check } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';

interface Achievement {
  id: number;
  icon: string;
  title: string;
  description: string;
  type: 'task' | 'course' | 'student' | 'system';
  requirements: string;
  progress?: number;
  completed: boolean;
  completed_at?: string;
  rewards?: string;
  related_tasks?: number[];
}

interface Props {
  userId?: number;
  autoLoad?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  autoLoad: true
});

const emit = defineEmits([
  'achievement-clicked',
  'achievement-completed',
  'share-achievement'
]);

// 响应式数据
const loading = ref(false);
const refreshing = ref(false);
const currentPage = ref(1);
const pageSize = ref(12);
const total = ref(0);
const detailDialogVisible = ref(false);
const selectedAchievement = ref<Achievement | null>(null);

const achievements = ref<Achievement[]>([]);

// 模拟成就数据
const mockAchievements: Achievement[] = [
  {
    id: 1,
    icon: '🎓',
    title: '教学新手',
    description: '完成第一个教学任务',
    type: 'task',
    requirements: '完成1个教学任务',
    progress: 100,
    completed: true,
    completed_at: '2024-01-15',
    rewards: '新手徽章 + 100积分'
  },
  {
    id: 2,
    icon: '⭐',
    title: '五星教师',
    description: '获得5次五星评价',
    type: 'student',
    requirements: '获得5次五星评价',
    progress: 60,
    completed: false,
    rewards: '优秀教师徽章 + 500积分'
  },
  {
    id: 3,
    icon: '📚',
    title: '课程达人',
    description: '完成10门课程',
    type: 'course',
    requirements: '完成10门课程',
    progress: 30,
    completed: false,
    rewards: '课程达人徽章 + 1000积分'
  },
  {
    id: 4,
    icon: '🔥',
    title: '连续教学',
    description: '连续7天进行教学',
    type: 'system',
    requirements: '连续7天进行教学',
    progress: 0,
    completed: false,
    rewards: '坚持徽章 + 200积分'
  }
];

// 计算属性
const totalAchievements = computed(() => achievements.value.length);
const completedAchievements = computed(() => achievements.value.filter(a => a.completed).length);
const completionRate = computed(() => {
  if (totalAchievements.value === 0) return 0;
  return Math.round((completedAchievements.value / totalAchievements.value) * 100);
});
const recentAchievements = computed(() => {
  const now = new Date();
  const thisMonth = now.getMonth();
  const thisYear = now.getFullYear();
  
  return achievements.value.filter(a => {
    if (!a.completed_at) return false;
    const completedDate = new Date(a.completed_at);
    return completedDate.getMonth() === thisMonth && completedDate.getFullYear() === thisYear;
  }).length;
});

// 组件挂载时加载数据
onMounted(() => {
  if (props.autoLoad) {
    loadAchievements();
  }
});

// 加载成就数据
const loadAchievements = async () => {
  try {
    loading.value = true;
    
    // 模拟API调用
    await new Promise(resolve => setTimeout(resolve, 1000));
    
    // 这里应该调用实际的API
    // const response = await achievementAPI.getUserAchievements({
    //   userId: props.userId,
    //   page: currentPage.value,
    //   pageSize: pageSize.value
    // });
    
    achievements.value = mockAchievements;
    total.value = mockAchievements.length;
    
  } catch (error) {
    console.error('加载成就数据失败:', error);
    ElMessage.error('加载成就数据失败，请重试');
  } finally {
    loading.value = false;
  }
};

// 刷新成就数据
const refreshAchievements = async () => {
  refreshing.value = true;
  await loadAchievements();
  refreshing.value = false;
  ElMessage.success('成就数据已刷新');
};

// 导出成就数据
const exportAchievements = () => {
  try {
    // 这里应该调用实际的导出API
    ElMessage.info('导出功能开发中...');
  } catch (error) {
    console.error('导出失败:', error);
    ElMessage.error('导出失败，请重试');
  }
};

// 查看成就详情
const viewAchievementDetail = (achievement: Achievement) => {
  selectedAchievement.value = achievement;
  detailDialogVisible.value = true;
  emit('achievement-clicked', achievement);
};

// 分享成就
const shareAchievement = () => {
  if (!selectedAchievement.value) return;
  
  try {
    // 这里可以实现分享功能
    const shareText = `我获得了成就：${selectedAchievement.value.title}！${selectedAchievement.value.description}`;
    
    if (navigator.share) {
      navigator.share({
        title: '我的成就',
        text: shareText
      });
    } else {
      // 复制到剪贴板
      navigator.clipboard.writeText(shareText);
      ElMessage.success('成就内容已复制到剪贴板');
    }
    
    emit('share-achievement', selectedAchievement.value);
    
  } catch (error) {
    console.error('分享失败:', error);
    ElMessage.error('分享失败，请重试');
  }
};

// 查看相关任务
const viewRelatedTasks = () => {
  if (!selectedAchievement.value?.related_tasks) return;
  
  ElMessage.info('相关任务功能开发中...');
  // 这里可以跳转到任务列表页面
};

// 分页处理
const handleSizeChange = (newSize: number) => {
  pageSize.value = newSize;
  currentPage.value = 1;
  loadAchievements();
};

const handleCurrentChange = (newPage: number) => {
  currentPage.value = newPage;
  loadAchievements();
};

// 获取成就类型文本
const getAchievementTypeText = (type: string) => {
  const typeMap = {
    'task': '任务成就',
    'course': '课程成就',
    'student': '学生评价成就',
    'system': '系统成就'
  };
  return typeMap[type as keyof typeof typeMap] || type;
};

// 格式化日期
const formatDate = (date: string) => {
  if (!date) return '';
  const d = new Date(date);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};
</script>

<style scoped>
.achievement-summary {
  background-color: #f8f9fa;
  border-radius: 8px;
  padding: 25px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.section-header h4 {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin: 0;
}

.section-actions {
  display: flex;
  gap: 10px;
}

.loading-container {
  padding: 20px;
  text-align: center;
}

.empty-container {
  padding: 40px 20px;
  text-align: center;
}

.achievement-content {
  display: flex;
  flex-direction: column;
  gap: 25px;
}

.achievement-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 20px;
}

.stat-item {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
  border: 1px solid #e9ecef;
  transition: transform 0.2s ease;
}

.stat-item:hover {
  transform: translateY(-2px);
}

.stat-number {
  font-size: 28px;
  font-weight: bold;
  color: #1890ff;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.stat-item.highlight .stat-number {
  color: #52c41a;
  font-size: 32px;
}

.achievement-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.achievement-card {
  background-color: white;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
  border: 1px solid #e9ecef;
  transition: all 0.3s ease;
  cursor: pointer;
  position: relative;
  overflow: hidden;
}

.achievement-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 25px rgba(0,0,0,0.15);
}

.achievement-card.completed {
  border-color: #52c41a;
  background: linear-gradient(135deg, #f6ffed 0%, #ffffff 100%);
}

.achievement-card.locked {
  opacity: 0.7;
  filter: grayscale(30%);
}

.achievement-icon {
  font-size: 48px;
  margin-bottom: 15px;
  position: relative;
}

.completed-icon {
  font-size: 24px;
  color: #52c41a;
  position: absolute;
  top: -5px;
  right: -5px;
  background-color: white;
  border-radius: 50%;
  padding: 2px;
}

.achievement-title {
  font-size: 18px;
  font-weight: bold;
  color: #333;
  margin-bottom: 10px;
}

.achievement-desc {
  font-size: 14px;
  color: #666;
  line-height: 1.5;
  margin-bottom: 15px;
}

.achievement-progress {
  margin-bottom: 15px;
}

.progress-text {
  font-size: 12px;
  color: #1890ff;
  font-weight: bold;
  margin-top: 5px;
  display: block;
}

.achievement-date {
  font-size: 12px;
  color: #999;
  font-style: italic;
}

.pagination-container {
  text-align: center;
  margin-top: 20px;
}

/* 成就详情对话框样式 */
.achievement-detail {
  padding: 20px 0;
}

.detail-header {
  display: flex;
  align-items: center;
  margin-bottom: 25px;
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.detail-icon {
  font-size: 48px;
  margin-right: 20px;
}

.detail-info h3 {
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin: 0 0 10px 0;
}

.detail-desc {
  font-size: 16px;
  color: #666;
  line-height: 1.6;
  margin: 0;
}

.detail-content {
  margin-bottom: 25px;
}

.detail-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid #f5f5f5;
}

.detail-item:last-child {
  border-bottom: none;
}

.detail-item .label {
  font-weight: bold;
  color: #333;
}

.detail-item .value {
  color: #666;
}

.detail-actions {
  text-align: center;
  padding-top: 20px;
  border-top: 1px solid #f0f0f0;
}

@media (max-width: 768px) {
  .achievement-summary {
    padding: 20px;
  }
  
  .section-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 15px;
  }
  
  .achievement-stats {
    grid-template-columns: repeat(2, 1fr);
    gap: 15px;
  }
  
  .achievement-cards {
    grid-template-columns: 1fr;
    gap: 15px;
  }
  
  .achievement-card {
    padding: 15px;
  }
  
  .achievement-icon {
    font-size: 36px;
  }
  
  .detail-header {
    flex-direction: column;
    text-align: center;
  }
  
  .detail-icon {
    margin-right: 0;
    margin-bottom: 15px;
  }
}
</style>
