<template>
  <div class="applications-container">
    <div class="page-header">
      <h2>申请详情</h2>
    </div>

    <!-- 横向时间轴 -->
    <div v-if="selectedApplication" class="horizontal-timeline">
      <div class="timeline-track">
        <div class="timeline-item completed">
          <div class="timeline-dot"></div>
          <div class="timeline-label">任务创建</div>
          <div class="timeline-time">
            <span>创建: {{ formatDate(selectedApplication.task?.created_at || '') }}</span>
          </div>
        </div>
        <div class="timeline-connector completed"></div>
        <div class="timeline-item completed">
          <div class="timeline-dot"></div>
          <div class="timeline-label">申请提交</div>
          <div class="timeline-time">
            <span>提交: {{ formatDate(selectedApplication.created_at) }}</span>
          </div>
        </div>
          <div class="timeline-connector" :class="selectedApplication.status !== 'pending' ? 'completed' : 'pending'"></div>
        <div class="timeline-item" :class="selectedApplication.status !== 'pending' ? 'completed' : 'pending'">
          <div v-if="selectedApplication.status !== 'pending'">
            <div class="timeline-dot"></div>
            <div class="timeline-label">申请审批</div>
            <div class="timeline-time">
              <span>更新: {{ formatDate(selectedApplication.updated_at || '') }}</span>
              <span class="timeline-status">
                {{ selectedApplication.status === 'accepted' ? '已通过' : '已拒绝' }}
              </span>
            </div>
          </div>
          <div v-else>
            <div class="timeline-dot"></div>
            <div class="timeline-label">申请审批</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
            </div>
          </div>
        <div class="timeline-connector pending"></div>
        <div class="timeline-item pending">
            <div class="timeline-dot"></div>
            <div class="timeline-label">邀约面试</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        <div class="timeline-connector pending"></div>
        <div class="timeline-item pending">
            <div class="timeline-dot"></div>
            <div class="timeline-label">面试完成</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        <div class="timeline-connector pending"></div>
        <div class="timeline-item pending">
            <div class="timeline-dot"></div>
            <div class="timeline-label">合作达成</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        <div class="timeline-connector pending"></div>
        <div class="timeline-item pending">
            <div class="timeline-dot"></div>
            <div class="timeline-label">任务开始</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        <div class="timeline-connector pending"></div>
        <div class="timeline-item pending">
            <div class="timeline-dot"></div>
            <div class="timeline-label">执行记录</div>
            <div class="timeline-time">
              <span>待处理</span>
            </div>
          </div>
        <div class="timeline-connector pending"></div>
        <div class="timeline-item pending">
            <div class="timeline-dot"></div>
            <div class="timeline-label">服务评价</div>
            <div class="timeline-time">
              <span>待处理</span>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 加载状态 -->
    <div v-if="loading" class="loading-container">
      <el-loading v-loading="loading" element-loading-text="正在加载申请详情..."></el-loading>
    </div>
    
    <!-- 申请详情内容 -->
    <div v-else-if="selectedApplication" class="application-detail">
      <!-- 基础信息卡片 -->
      <div class="info-card">
        <div class="info-card-header">
          <h3>基础信息</h3>
        </div>
        <div class="info-grid">
          <div class="info-item">
            <p><strong>申请ID：</strong>{{ selectedApplication.id }}</p>
            <p><strong>任务ID：</strong>{{ selectedApplication.task_id }}</p>
            <p><strong>申请时间：</strong>{{ formatDate(selectedApplication.created_at) }}</p>
            <p v-if="selectedApplication.updated_at && selectedApplication.status !== 'pending'">
              <strong>状态更新时间：</strong>{{ formatDate(selectedApplication.updated_at) }}
            </p>
          </div>
          <div class="info-item">
            <p><strong>申请状态：</strong><el-tag :type="getStatusType(selectedApplication.status)">
              {{ formatApplicationStatus(selectedApplication.status) }}
            </el-tag></p>
            <p v-if="selectedApplication.price_offer"><strong>价格报价：</strong>¥{{ selectedApplication.price_offer }}</p>
          </div>
        </div>
      </div>

      <!-- 任务详情卡片 -->
      <div class="info-card">
        <div class="info-card-header">
          <h3>任务详情</h3>
        </div>
        <div class="info-grid">
          <div class="info-item">
            <p><strong>任务标题：</strong>{{ selectedApplication.task?.title || '未知任务' }}</p>
            <p><strong>任务类型：</strong>{{ formatSubject(selectedApplication.task?.subject || '') }} - {{ formatGrade(selectedApplication.task?.grade || '') }}</p>
            <p><strong>发布时间：</strong>{{ formatDate(selectedApplication.task?.created_at || '') }}</p>
          </div>
          <div class="info-item">
            <p><strong>发布人：</strong>{{ selectedApplication.task?.user?.nickname || selectedApplication.task?.user?.username || '未知' }}</p>
            <p><strong>服务周期：</strong>{{ selectedApplication.task?.schedule?.start_date || '待定' }} 至 {{ selectedApplication.task?.schedule?.end_date || '待定' }}</p>
            <p><strong>合作金额：</strong>¥{{ selectedApplication.price_offer || selectedApplication.task?.price?.amount || '待定' }}</p>
          </div>
        </div>
      </div>

      <!-- 任务流程环节卡片 -->
      <div class="process-card-container">
        <!-- 1. 任务创建环节 -->
        <div class="process-card completed">
          <div class="process-header">
            <div class="process-title">
              <h4>任务创建</h4>
            </div>
            <div class="process-status completed">
              <span>已完成</span>
            </div>
          </div>
          <div class="process-content">
            <p>任务已由用户创建并发布到平台，等待合适的申请人提交申请。</p>
            <div class="process-details">
              <p><strong>创建时间：</strong>{{ formatDate(selectedApplication.task?.created_at || '') }}</p>
              <p><strong>任务标题：</strong>{{ selectedApplication.task?.title || '未知任务' }}</p>
            </div>
          </div>
        </div>

        <!-- 2. 申请提交环节 -->
        <div class="process-card completed">
          <div class="process-header">
            <div class="process-title">
              <h4>申请提交</h4>
            </div>
            <div class="process-status completed">
              <span>已完成</span>
            </div>
          </div>
          <div class="process-content">
            <p>申请人已成功提交申请，等待发布人审核。</p>
            <div class="process-details">
              <p><strong>申请时间：</strong>{{ formatDate(selectedApplication.created_at) }}</p>
              <p><strong>申请人：</strong>{{ selectedApplication.applicant?.nickname || selectedApplication.applicant?.username || '未知' }}</p>
              <p><strong>申请留言：</strong>{{ selectedApplication.message || '无留言' }}</p>
              <p v-if="selectedApplication.price_offer"><strong>价格报价：</strong>¥{{ selectedApplication.price_offer }}</p>
            </div>
          </div>
        </div>

        <!-- 3. 申请审批环节 -->
        <div v-if="selectedApplication.status !== 'pending'" class="process-card completed">
          <div class="process-header">
            <div class="process-title">
              <h4>申请审批</h4>
            </div>
            <div class="process-status" :class="selectedApplication.status === 'accepted' ? 'completed' : 'rejected'">
              <span>{{ selectedApplication.status === 'accepted' ? '已通过' : '已拒绝' }}</span>
            </div>
          </div>
          <div class="process-content">
            <p>发布人已完成对申请的审核工作。</p>
            <div class="process-details">
              <p><strong>审批时间：</strong>{{ formatDate(selectedApplication.updated_at || '') }}</p>
              <p><strong>审批结果：</strong>{{ selectedApplication.status === 'accepted' ? '通过' : '拒绝' }}</p>
            </div>
          </div>
        </div>

        <!-- 4. 邀约面试环节 -->
        <div class="process-card" :class="hasInterviews ? 'completed' : 'pending'">
          <div class="process-header">
            <div class="process-title">
              <h4>邀约面试</h4>
            </div>
            <div class="process-status" :class="hasInterviews ? 'completed' : 'pending'">
              <span>{{ hasInterviews ? '已完成' : '待处理' }}</span>
            </div>
          </div>
          <div class="process-content">
            <div v-if="hasInterviews">
              <p>以下是该申请的面试记录：</p>
              <div class="interview-records">
                <div v-for="(interview, index) in interviewList" :key="interview.id" class="interview-record">
                  <div class="interview-header">
                    <span class="interview-index">#{{ index + 1 }}</span>
                    <span class="interview-status">
                      <el-tag :type="getInterviewStatusType(interview.status)">
                        {{ getInterviewStatusText(interview.status) }}
                      </el-tag>
                    </span>
            </div>
                  <div class="interview-content">
                                         <div class="interview-info">
                       <p><strong>面试时间：</strong>{{ formatDate(interview.scheduled_at) }}</p>
                       <p><strong>面试时长：</strong>{{ interview.duration }}分钟</p>
                       <p><strong>面试类型：</strong>{{ getInterviewTypeText(interview.type) }}</p>
                       <p v-if="interview.location"><strong>面试地点：</strong>{{ interview.location }}</p>
                       <p v-if="interview.meeting_link"><strong>会议链接：</strong>
                         <a :href="interview.meeting_link" target="_blank" class="meeting-link">
                           {{ interview.meeting_link }}
                         </a>
                       </p>
                       <p v-if="interview.notes"><strong>备注：</strong>{{ interview.notes }}</p>
                       

                     </div>
                    <div class="interview-actions">
                      <el-button 
                        v-if="interview.status === 'pending'" 
                        type="primary" 
                        size="small"
                        @click="startInterview(interview.id)"
                      >
                        开始面试
                      </el-button>
                      <el-button 
                        v-if="interview.status === 'scheduled'" 
                        type="primary" 
                        size="small"
                        @click="startInterview(interview.id)"
                      >
                        立即进入面试
                      </el-button>
                      <el-button 
                        v-if="interview.status === 'in_progress'" 
                        type="success" 
                        size="small"
                        @click="joinInterview(interview.id)"
                      >
                        继续面试
                      </el-button>
                      <el-button 
                        v-if="interview.status === 'completed'" 
                        type="info" 
                        size="small"
                        @click="viewInterviewResult(interview)"
                      >
                        查看结果
                      </el-button>
                      <el-button 
                        v-if="interview.status === 'confirmed' && interview.type === 'online' && interview.meeting_link && isInterviewTimeNotReached(interview.scheduled_at)" 
                        type="primary" 
                        size="small"
                        @click="enterMeeting(interview.meeting_link)"
                      >
                        进入会议
                      </el-button>
                      <el-button 
                        v-if="interview.status === 'cancelled'" 
                        type="warning" 
                        size="small"
                        @click="rescheduleInterview(interview.id)"
                      >
                        重新安排
                      </el-button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
            <div v-else>
              <p>暂无面试记录，可以申请面试。</p>
            </div>
            
            <!-- 操作按钮区域 -->
            <div class="interview-actions-bottom">
              <div class="button-group">
                <el-button 
                  type="primary" 
                  :disabled="!canSubmitCooperation"
                  @click="submitCooperation"
                >
                  继续提交合作
                </el-button>
                <el-button 
                  type="success" 
                  :disabled="hasInterviews ? !canReapplyInterview : !canRequestInterview"
                  @click="requestInterview"
                >
                  {{ hasInterviews ? '重新申请面试' : '申请面试' }}
                </el-button>
              </div>
            </div>
          </div>
        </div>

        <!-- 5. 面试完成环节 -->
        <div class="process-card" :class="hasCompletedInterviews ? 'completed' : 'pending'">
          <div class="process-header">
            <div class="process-title">
              <h4>面试完成</h4>
            </div>
            <div class="process-status" :class="hasCompletedInterviews ? 'completed' : 'pending'">
              <span>{{ hasCompletedInterviews ? '已完成' : '待处理' }}</span>
            </div>
          </div>
          <div class="process-content">
            <div v-if="hasCompletedInterviews">
              <p>面试已完成，可以查看面试结果和评价。</p>
              <div class="completed-interviews-summary">
                <p><strong>已完成面试数量：</strong>{{ completedInterviewsCount }}次</p>
                <p><strong>平均评分：</strong>{{ averageRating }}分</p>
              </div>
              
              <!-- 面试结果展示区域 -->
              <div class="interview-results-section">
                <h5>面试结果详情</h5>
                <div class="interview-results-list">
                  <div v-for="(interview, index) in completedInterviewsList" :key="interview.id" class="interview-result-item">
                    <div class="result-item-header">
                      <span class="result-item-title">面试 #{{ index + 1 }}</span>
                      <span class="result-item-time">{{ formatDate(interview.completed_at || interview.updated_at) }}</span>
                    </div>
                    <div class="result-item-content">
                      <div v-if="interview.rating" class="result-item-rating">
                        <span class="result-label">评分：</span>
                        <div class="rating-display">
                          <el-rate 
                            :model-value="interview.rating" 
                            :max="5" 
                            disabled 
                            show-score 
                            text-color="#ff9900"
                            score-template="{value}分"
                          />
                        </div>
                      </div>
                      <div v-if="interview.result_notes" class="result-item-comments">
                        <span class="result-label">评价：</span>
                        <span class="result-comments">{{ interview.result_notes }}</span>
                      </div>
                      <div v-if="interview.result" class="result-item-status">
                        <span class="result-label">结果：</span>
                        <el-tag :type="getInterviewResultType(interview.result)">
                          {{ getInterviewResultText(interview.result) }}
                        </el-tag>
                      </div>
                      <div v-if="!interview.rating && !interview.result_notes && !interview.result" class="result-item-placeholder">
                        <span class="result-placeholder">暂无详细结果信息</span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
            <div v-else>
              <p>暂无已完成的面试记录。</p>
            </div>
          </div>
        </div>

                <!-- 6. 合作达成环节 -->
        <div class="process-card" :class="getCooperationStatus()">
          <div class="process-header">
            <div class="process-title">
              <h4>合作达成</h4>
            </div>
            <div class="process-status" :class="getCooperationStatus()">
              <span>{{ getCooperationStatusText() }}</span>
            </div>
          </div>
          <div class="process-content">
            <div v-if="hasTransaction">
              <p>双方已就合作细节达成一致，合作已确认。</p>
              <div class="transaction-info">
                <div class="transaction-details">
                  <p><strong>交易ID：</strong>{{ currentTransaction?.id }}</p>
                  <p><strong>合作状态：</strong>
                    <el-tag :type="getTransactionStatusType(currentTransaction?.status || '')">
                      {{ getTransactionStatusText(currentTransaction?.status || '') }}
                    </el-tag>
                  </p>
                  <p><strong>合作金额：</strong>¥{{ currentTransaction?.price?.amount || '待定' }}</p>
                  <p><strong>开始时间：</strong>{{ formatDate(currentTransaction?.schedule?.start_time || '') }}</p>
                  <p><strong>结束时间：</strong>{{ formatDate(currentTransaction?.schedule?.end_time || '') }}</p>
                  <p><strong>合作地点：</strong>{{ currentTransaction?.schedule?.location?.address || '待定' }}</p>
                </div>
                <div class="transaction-actions">
                  <el-button 
                    v-if="currentTransaction?.status === 'confirmed'" 
                    type="primary" 
                    size="small"
                    @click="startCooperation"
                  >
                    开始合作
                  </el-button>
                  <el-button 
                    v-if="currentTransaction?.status === 'in_progress'" 
                    type="success" 
                    size="small"
                    @click="viewCooperationProgress"
                  >
                    查看进度
                  </el-button>
                  <el-button 
                    v-if="currentTransaction?.status === 'completed'" 
                    type="info" 
                    size="small"
                    @click="viewCooperationResult"
                  >
                    查看结果
                  </el-button>
                  <el-button 
                    v-if="['confirmed', 'in_progress'].includes(currentTransaction?.status || '')" 
                    type="warning" 
                    size="small"
                    @click="cancelCooperation"
                  >
                    取消合作
                  </el-button>
                </div>
              </div>
            </div>
            <div v-else>
              <div v-if="canShowCooperationPrompt()" class="cooperation-prompt">
                <p>暂无合作记录，可以提交合作申请。</p>
                <p class="prompt-detail">面试已通过，可以基于面试结果提交合作申请。</p>
              </div>
              <div v-else class="cooperation-pending">
                <p>等待面试完成后才能提交合作申请。</p>
              </div>
            </div>
            
            <!-- 合作操作按钮区域 -->
            <div class="cooperation-actions-bottom">
              <div class="button-group">
                <el-button 
                  type="primary" 
                  :disabled="!canSubmitCooperation"
                  @click="submitCooperation"
                >
                  继续提交合作
                </el-button>
                <el-button 
                  v-if="hasTransaction && currentTransaction?.status === 'in_progress'"
                  type="success" 
                  @click="completeCooperation"
                >
                  完成合作
                </el-button>
              </div>
            </div>
          </div>
        </div>

        <!-- 7. 任务开始环节 -->
        <div class="process-card pending">
          <div class="process-header">
            <div class="process-title">
              <h4>任务开始</h4>
            </div>
            <div class="process-status pending">
              <span>待处理</span>
            </div>
          </div>
          <div class="process-content">
            <p>任务执行功能暂未开放，请等待后续更新。</p>
          </div>
        </div>

        <!-- 8. 执行记录环节 -->
        <div class="process-card pending">
          <div class="process-header">
            <div class="process-title">
              <h4>执行记录</h4>
            </div>
            <div class="process-status pending">
              <span>待处理</span>
            </div>
          </div>
          <div class="process-content">
            <p>执行记录功能暂未开放，请等待后续更新。</p>
          </div>
        </div>

        <!-- 9. 服务评价环节 -->
        <div class="process-card pending">
          <div class="process-header">
            <div class="process-title">
              <h4>服务评价</h4>
            </div>
            <div class="process-status pending">
              <span>待处理</span>
            </div>
          </div>
          <div class="process-content">
            <p>服务评价功能暂未开放，请等待后续更新。</p>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 无数据提示 -->
    <div v-else class="no-data-container">
      <div class="no-data-content">
        <el-empty description="暂无申请详情数据"></el-empty>
      </div>
    </div>
  </div>

  <!-- 面试申请对话框 -->
  <el-dialog
    v-model="showInterviewDialog"
    title="申请面试"
    width="500px"
    :close-on-click-modal="false"
  >
    <el-form :model="interviewForm" label-width="100px">
              <el-form-item label="面试时间" required>
          <el-date-picker
            v-model="interviewForm.scheduled_at"
            type="datetime"
            placeholder="选择面试时间"
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DDTHH:mm:ssZ"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="面试时长" required>
          <el-input-number
            v-model="interviewForm.duration"
            :min="15"
            :max="180"
            :step="15"
            style="width: 100%"
          />
          <span class="form-tip">分钟</span>
        </el-form-item>
        <el-form-item label="面试类型" required>
          <el-select v-model="interviewForm.type" style="width: 100%">
            <el-option label="在线面试" value="online" />
            <el-option label="线下面试" value="offline" />
            <el-option label="电话面试" value="phone" />
          </el-select>
        </el-form-item>
        <el-form-item label="面试地点">
          <el-input
            v-model="interviewForm.location"
            placeholder="请输入面试地点（线下面试必填）"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="会议链接">
          <el-input
            v-model="interviewForm.meeting_link"
            placeholder="请输入会议链接（在线面试必填）"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="备注">
          <el-input
            v-model="interviewForm.notes"
            type="textarea"
            :rows="3"
            placeholder="请输入面试相关备注信息"
          />
        </el-form-item>
    </el-form>
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="showInterviewDialog = false">取消</el-button>
        <el-button type="primary" @click="submitInterviewRequest">确认申请</el-button>
      </span>
    </template>
  </el-dialog>

  <!-- 合作申请对话框 -->
  <el-dialog
    v-model="showCooperationDialog"
    title="提交合作"
    width="600px"
    :close-on-click-modal="false"
  >
    <el-form :model="cooperationForm" label-width="100px">
              <el-form-item label="开始时间" required>
          <el-date-picker
            v-model="cooperationForm.start_time"
            type="datetime"
            placeholder="选择合作开始时间"
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DDTHH:mm:ssZ"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="结束时间" required>
          <el-date-picker
            v-model="cooperationForm.end_time"
            type="datetime"
            placeholder="选择合作结束时间"
            format="YYYY-MM-DD HH:mm"
            value-format="YYYY-MM-DDTHH:mm:ssZ"
            style="width: 100%"
          />
        </el-form-item>
      <el-form-item label="合作地点" required>
        <el-input
          v-model="cooperationForm.location.address"
          placeholder="请输入合作地点"
          style="width: 100%"
        />
      </el-form-item>
      <el-form-item label="备注">
        <el-input
          v-model="cooperationForm.notes"
          type="textarea"
          :rows="3"
          placeholder="请输入合作相关备注信息"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="showCooperationDialog = false">取消</el-button>
        <el-button type="primary" @click="submitCooperationRequest">确认提交</el-button>
      </span>
    </template>
  </el-dialog>

  <!-- 面试结果弹窗 -->
  <el-dialog
    v-model="showInterviewResultDialog"
    title="面试结果详情"
    width="600px"
    :close-on-click-modal="false"
  >
    <div v-if="selectedInterviewResult" class="interview-result-dialog">
      <!-- 数据来源提示 -->
      <div class="data-source-info">
        <el-alert
          title="数据来源"
          type="info"
          :closable="false"
          show-icon
        >
          <template #default>
            <span>此结果数据通过API接口实时获取，确保信息最新</span>
          </template>
        </el-alert>
      </div>
      <!-- 面试基本信息 -->
      <div class="result-basic-info">
        <h4>面试基本信息</h4>
        <div class="info-grid">
          <div class="info-item">
            <span class="label">面试时间：</span>
            <span class="value">{{ formatDate(selectedInterviewResult.scheduled_at) }}</span>
          </div>
          <div class="info-item">
            <span class="label">面试时长：</span>
            <span class="value">{{ selectedInterviewResult.duration }}分钟</span>
          </div>
          <div class="info-item">
            <span class="label">面试类型：</span>
            <span class="value">{{ getInterviewTypeText(selectedInterviewResult.type) }}</span>
          </div>
          <div class="info-item" v-if="selectedInterviewResult.location">
            <span class="label">面试地点：</span>
            <span class="value">{{ selectedInterviewResult.location }}</span>
          </div>
          <div class="info-item" v-if="selectedInterviewResult.meeting_link">
            <span class="label">会议链接：</span>
            <span class="value">
              <a :href="selectedInterviewResult.meeting_link" target="_blank" class="meeting-link">
                {{ selectedInterviewResult.meeting_link }}
              </a>
            </span>
          </div>
        </div>
      </div>

      <!-- 面试结果信息 -->
      <div class="result-detail-info">
        <h4>面试结果</h4>
        <div class="result-content">
          <div v-if="selectedInterviewResult.rating" class="result-item">
            <span class="result-label">评分：</span>
            <div class="rating-display">
              <el-rate 
                :model-value="selectedInterviewResult.rating" 
                :max="5" 
                disabled 
                show-score 
                text-color="#ff9900"
                score-template="{value}分"
              />
            </div>
          </div>
          <div v-if="selectedInterviewResult.result_notes" class="result-item">
            <span class="result-label">评价：</span>
            <span class="result-comments">{{ selectedInterviewResult.notes }}</span>
          </div>
          <div v-if="selectedInterviewResult.result" class="result-item">
            <span class="result-label">结果：</span>
            <el-tag :type="getInterviewResultType(selectedInterviewResult.result)">
              {{ getInterviewResultText(selectedInterviewResult.result) }}
            </el-tag>
          </div>
          <div v-if="selectedInterviewResult.completed_at" class="result-item">
            <span class="result-label">完成时间：</span>
            <span>{{ formatDate(selectedInterviewResult.completed_at) }}</span>
          </div>
          <div v-if="!selectedInterviewResult.rating && !selectedInterviewResult.result_notes && !selectedInterviewResult.result" class="result-item">
            <span class="result-placeholder">暂无详细结果信息</span>
          </div>
        </div>
      </div>
    </div>
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="refreshInterviewResult" :loading="refreshing">
          <el-icon><Refresh /></el-icon>
          刷新结果
        </el-button>
        <el-button @click="showInterviewResultDialog = false">关闭</el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElEmpty, ElLoading } from 'element-plus'
import { Refresh } from '@element-plus/icons-vue'
import { applicationAPI, ApplicationStatus } from '@/api/application'
import type { Application } from '@/api/application'
import { interviewAPI } from '@/api/interview'
import type { Interview } from '@/api/interview'
import { transactionAPI } from '@/api/transaction'
import type { Transaction } from '@/api/transaction'

// 路由参数
const route = useRoute()

// 加载状态
const loading = ref(false)

// 申请详情数据
const selectedApplication = ref<Application | null>(null)

// 面试记录相关
const interviewList = ref<Interview[]>([])
const hasInterviews = ref(false)

// 交易记录相关
const transactionList = ref<Transaction[]>([])
const hasTransaction = ref(false)
const currentTransaction = ref<Transaction | null>(null)

// 面试完成状态相关
const hasCompletedInterviews = ref(false)
const completedInterviewsCount = ref(0)
const averageRating = ref(0)
const completedInterviewsList = ref<Interview[]>([])

// 格式化函数
const formatDate = (dateString: string) => {
  if (!dateString) return '未知'
  return new Date(dateString).toLocaleString('zh-CN')
}

const formatSubject = (subject: string) => {
  const subjectMap: Record<string, string> = {
    chinese: '语文',
    math: '数学',
    english: '英语',
    physics: '物理',
    chemistry: '化学',
    biology: '生物',
    history: '历史',
    geography: '地理',
    politics: '政治'
  }
  return subjectMap[subject] || subject
}

const formatGrade = (grade: string) => {
  const gradeMap: Record<string, string> = {
    primary_school: '小学',
    middle_school: '初中',
    high_school: '高中'
  }
  return gradeMap[grade] || grade
}

const formatApplicationStatus = (status: string) => {
  const statusMap: Record<string, string> = {
    pending: '待处理',
    accepted: '已通过',
    rejected: '已拒绝',
    cancelled: '已取消'
  }
  return statusMap[status] || status
}

const getStatusType = (status: string) => {
  const typeMap: Record<string, string> = {
    pending: 'warning',
    accepted: 'success',
    rejected: 'danger',
    cancelled: 'info'
  }
  return typeMap[status] || 'default'
}

// 获取面试状态文本
const getInterviewStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    pending: '待处理',
    scheduled: '已安排',
    in_progress: '进行中',
    completed: '已完成',
    cancelled: '已取消',
    failed: '面试失败'
  }
  return statusMap[status] || status
}

// 获取面试状态类型
const getInterviewStatusType = (status: string) => {
  const typeMap: Record<string, string> = {
    pending: 'warning',
    scheduled: 'info',
    in_progress: 'success',
    completed: 'success',
    cancelled: 'warning',
    failed: 'danger'
  }
  return typeMap[status] || 'default'
}

// 获取面试类型文本
const getInterviewTypeText = (type: string) => {
  const typeMap: Record<string, string> = {
    online: '在线面试',
    offline: '线下面试',
    phone: '电话面试'
  }
  return typeMap[type] || type
}

// 获取面试结果文本
const getInterviewResultText = (result: string) => {
  const resultMap: Record<string, string> = {
    passed: '通过',
    failed: '未通过',
    pending: '待定'
  }
  return resultMap[result] || result
}

// 获取面试结果类型
const getInterviewResultType = (result: string) => {
  const typeMap: Record<string, string> = {
    passed: 'success',
    failed: 'danger',
    pending: 'warning'
  }
  return typeMap[result] || 'default'
}

// 获取交易状态文本
const getTransactionStatusText = (status: string) => {
  const statusMap: Record<string, string> = {
    pending: '待确认',
    confirmed: '已确认',
    in_progress: '进行中',
    completed: '已完成',
    cancelled: '已取消',
    failed: '失败'
  }
  return statusMap[status] || status
}

// 获取交易状态类型
const getTransactionStatusType = (status: string) => {
  const typeMap: Record<string, string> = {
    pending: 'warning',
    confirmed: 'success',
    in_progress: 'info',
    completed: 'success',
    cancelled: 'info',
    failed: 'danger'
  }
  return typeMap[status] || 'default'
}

// 获取面试记录
const getInterviewRecords = async () => {
  if (!selectedApplication.value?.id) return
  try {
    const response = await interviewAPI.getMyInterviews({
      page: 1,
      pageSize: 100,
      application_id: selectedApplication.value.id
    })
    interviewList.value = response.data.list
    hasInterviews.value = response.data.list.length > 0
    
    // 计算面试完成状态
    updateInterviewCompletionStatus()
  } catch (error) {
    ElMessage.error('获取面试记录失败')
    console.error('获取面试记录失败:', error)
  }
}

// 更新面试完成状态
const updateInterviewCompletionStatus = () => {
  const completedInterviews = interviewList.value.filter(interview => 
    interview.status === 'completed'
  )
  
  hasCompletedInterviews.value = completedInterviews.length > 0
  completedInterviewsCount.value = completedInterviews.length
  
  // 只显示最新的一条已完成面试数据
  if (completedInterviews.length > 0) {
    // 按完成时间排序，取最新的
    const sortedInterviews = completedInterviews.sort((a, b) => {
      const timeA = a.completed_at || a.updated_at
      const timeB = b.completed_at || b.updated_at
      return new Date(timeB).getTime() - new Date(timeA).getTime()
    })
    completedInterviewsList.value = [sortedInterviews[0]]
  } else {
    completedInterviewsList.value = []
  }
  
  // 计算平均评分
  const interviewsWithRating = completedInterviews.filter(interview => 
    interview.rating && interview.rating > 0
  )
  
  if (interviewsWithRating.length > 0) {
    const totalRating = interviewsWithRating.reduce((sum, interview) => 
      sum + (interview.rating || 0), 0
    )
    averageRating.value = Math.round((totalRating / interviewsWithRating.length) * 10) / 10
  } else {
    averageRating.value = 0
  }
}

// 开始面试
const startInterview = async (interviewId: number) => {
  try {
    await interviewAPI.startInterview(interviewId)
    ElMessage.success('面试已开始')
    await getInterviewRecords() // 刷新面试记录
  } catch (error) {
    ElMessage.error('开始面试失败')
    console.error('开始面试失败:', error)
  }
}

// 加入面试
const joinInterview = async (interviewId: number) => {
  try {
    await interviewAPI.continueInterview(interviewId)
    ElMessage.success('已加入面试')
    await getInterviewRecords() // 刷新面试记录
  } catch (error) {
    ElMessage.error('加入面试失败')
    console.error('加入面试失败:', error)
  }
}

// 查看面试结果
const viewInterviewResult = async (interview: Interview) => {
  let loadingInstance: any = null
  
  try {
    // 显示加载状态
    loadingInstance = ElLoading.service({
      lock: true,
      text: '正在获取面试结果...',
      background: 'rgba(0, 0, 0, 0.7)'
    })
    
    // 调用API获取最新的面试结果
    const response = await interviewAPI.getInterviewResult(interview.id)
    
    // 更新面试数据，合并API返回的结果
    const updatedInterview = {
      ...interview,
      ...response.data
    }
    
    // 设置当前选中的面试结果
    selectedInterviewResult.value = updatedInterview
    // 显示面试结果弹窗
    showInterviewResultDialog.value = true
    
    // 如果面试状态是已完成，刷新面试完成模块的数据
    if (updatedInterview.status === 'completed') {
      // 更新本地面试列表中的对应面试数据
      const index = interviewList.value.findIndex(item => item.id === updatedInterview.id)
      if (index !== -1) {
        interviewList.value[index] = updatedInterview
        // 重新计算面试完成状态
        updateInterviewCompletionStatus()
      }
    }
    
    ElMessage.success('面试结果获取成功')
  } catch (error) {
    ElMessage.error('获取面试结果失败')
    console.error('获取面试结果失败:', error)
    
    // 如果API调用失败，仍然显示弹窗，但使用本地数据
    selectedInterviewResult.value = interview
    showInterviewResultDialog.value = true
  } finally {
    // 确保加载状态被关闭
    if (loadingInstance) {
      loadingInstance.close()
    }
  }
}

// 刷新面试结果
const refreshInterviewResult = async () => {
  if (!selectedInterviewResult.value?.id) return
  
  refreshing.value = true
  
  try {
    // 调用API获取最新的面试结果
    const response = await interviewAPI.getInterviewResult(selectedInterviewResult.value.id)
    
    // 更新面试数据，合并API返回的结果
    const updatedInterview = {
      ...selectedInterviewResult.value,
      ...response.data
    }
    
    // 更新当前选中的面试结果
    selectedInterviewResult.value = updatedInterview
    
    // 如果面试状态是已完成，刷新面试完成模块的数据
    if (updatedInterview.status === 'completed') {
      // 更新本地面试列表中的对应面试数据
      const index = interviewList.value.findIndex(item => item.id === updatedInterview.id)
      if (index !== -1) {
        interviewList.value[index] = updatedInterview
        // 重新计算面试完成状态
        updateInterviewCompletionStatus()
      }
    }
    
    ElMessage.success('面试结果已刷新')
  } catch (error) {
    ElMessage.error('刷新面试结果失败')
    console.error('刷新面试结果失败:', error)
  } finally {
    refreshing.value = false
  }
}

// 获取合作状态
const getCooperationStatus = () => {
  if (hasTransaction.value) {
    return 'completed'
  }
  // 如果有已完成的面试，显示为可操作状态
  if (hasCompletedInterviews.value) {
    return 'in-progress'
  }
  return 'pending'
}

// 获取合作状态文本
const getCooperationStatusText = () => {
  if (hasTransaction.value) {
    return '已确认'
  }
  if (hasCompletedInterviews.value) {
    return '可操作'
  }
  return '待处理'
}

// 判断是否显示合作提示
const canShowCooperationPrompt = () => {
  // 只有在面试通过的情况下才显示合作提示
  return hasCompletedInterviews.value
}

// 重新安排面试 - 使用申请面试流程
const rescheduleInterview = async (interviewId: number) => {
  try {
    // 重新安排面试实际上就是重新申请面试
    await requestInterview()
    ElMessage.success('面试已重新安排')
  } catch (error) {
    ElMessage.error('重新安排面试失败')
    console.error('重新安排面试失败:', error)
  }
}

// 提交合作
const submitCooperation = async () => {
  if (!selectedApplication.value?.id) return
  
  // 显示合作申请对话框
  showCooperationDialog.value = true
}

// 合作申请对话框相关
const showCooperationDialog = ref(false)
const cooperationForm = ref({
  start_time: '',
  end_time: '',
      location: {
    address: '',
    latitude: 39.9042, // 默认北京坐标
        longitude: 116.4074
      },
  notes: ''
})

// 提交合作申请
const submitCooperationRequest = async () => {
  if (!selectedApplication.value?.id) return
  
  try {
    // 获取已完成的面试ID
    let interviewId = undefined
    if (hasCompletedInterviews.value && completedInterviewsList.value.length > 0) {
      interviewId = completedInterviewsList.value[0].id
    }
    
    // 使用 transactionAPI.createTransaction 创建交易
    await transactionAPI.createTransaction({
      task_id: selectedApplication.value.task_id,
      partner_id: selectedApplication.value.applicant_id,
      interview_id: interviewId, // 关联面试ID
      interview_required: false, // 如果已经通过面试，则不需要面试
      schedule: {
        start_time: cooperationForm.value.start_time,
        end_time: cooperationForm.value.end_time,
        location: cooperationForm.value.location
      }
    })
    
    ElMessage.success('合作申请已提交')
    showCooperationDialog.value = false
    
    // 重置表单
    cooperationForm.value = {
      start_time: '',
      end_time: '',
      location: {
        address: '',
        latitude: 39.9042,
        longitude: 116.4074
      },
      notes: ''
    }
    
    // 刷新交易记录
    await getTransactionRecords()
  } catch (error) {
    ElMessage.error('提交合作失败')
    console.error('提交合作失败:', error)
  }
}

// 申请面试
const requestInterview = async () => {
  if (!selectedApplication.value?.id) return
  
  // 显示面试申请对话框
  showInterviewDialog.value = true
}

// 面试申请对话框相关
const showInterviewDialog = ref(false)
const interviewForm = ref({
  task_id: 0,
  application_id: 0,
  scheduled_at: '',
  duration: 30,
  type: 'online',
  location: '',
  meeting_link: '',
  notes: ''
})

// 面试结果弹窗相关
const showInterviewResultDialog = ref(false)
const selectedInterviewResult = ref<Interview | null>(null)
const refreshing = ref(false)

// 提交面试申请
const submitInterviewRequest = async () => {
  if (!selectedApplication.value?.id) return
  
  try {
    // 根据后端CreateInterviewRequest结构提交面试申请
    await interviewAPI.createInterview({
      task_id: selectedApplication.value.task_id,
      application_id: selectedApplication.value.id,
      scheduled_at: interviewForm.value.scheduled_at,
      duration: interviewForm.value.duration,
      type: interviewForm.value.type as any,
      location: interviewForm.value.location,
      meeting_link: interviewForm.value.meeting_link,
      notes: interviewForm.value.notes
    })
    
    ElMessage.success('面试申请已提交')
    showInterviewDialog.value = false
    
    // 重置表单
    interviewForm.value = {
      task_id: 0,
      application_id: 0,
      scheduled_at: '',
      duration: 30,
      type: 'online',
      location: '',
      meeting_link: '',
      notes: ''
    }
    
    // 刷新面试记录
    await getInterviewRecords()
  } catch (error) {
    ElMessage.error('申请面试失败')
    console.error('申请面试失败:', error)
  }
}

// 获取交易记录
const getTransactionRecords = async () => {
  if (!selectedApplication.value?.id) return
  try {
    // 根据任务ID和面试ID获取交易记录
    const response = await transactionAPI.getMyTransactions({
      page: 1,
      pageSize: 100
    })
    
    // 过滤出与当前申请相关的交易
    let relatedTransactions = response.data.list.filter(transaction => 
      transaction.task_id === selectedApplication.value?.task_id
    )
    
    // 如果有已完成的面试，进一步过滤包含面试ID的交易
    if (hasCompletedInterviews.value && completedInterviewsList.value.length > 0) {
      const completedInterview = completedInterviewsList.value[0]
      relatedTransactions = relatedTransactions.filter(transaction => 
        transaction.interview_id === completedInterview.id
      )
    }
    
    transactionList.value = relatedTransactions
    hasTransaction.value = relatedTransactions.length > 0
    if (hasTransaction.value) {
      currentTransaction.value = relatedTransactions[0] // 假设第一个交易是当前交易
    } else {
      currentTransaction.value = null
    }
  } catch (error) {
    ElMessage.error('获取交易记录失败')
    console.error('获取交易记录失败:', error)
  }
}

// 开始合作
const startCooperation = async () => {
  if (!currentTransaction.value?.id) return
  try {
    // 使用 updateTransactionStatus 更新状态为进行中
    await transactionAPI.updateTransactionStatus(currentTransaction.value.id, {
      status: 'in_progress' as any
    })
    ElMessage.success('合作已开始')
    await getTransactionRecords() // 刷新交易记录
  } catch (error) {
    ElMessage.error('开始合作失败')
    console.error('开始合作失败:', error)
  }
}

// 查看合作进度
const viewCooperationProgress = async () => {
  if (!currentTransaction.value?.id) return
  try {
    // 获取交易详情来查看进度
    const response = await transactionAPI.getTransactionDetail(currentTransaction.value.id)
    ElMessage.success('合作进度已查看')
    console.log('合作进度:', response.data)
    // 可以在这里弹出对话框或跳转到合作进度详情页面
  } catch (error) {
    ElMessage.error('查看合作进度失败')
    console.error('查看合作进度失败:', error)
  }
}

// 查看合作结果
const viewCooperationResult = async () => {
  if (!currentTransaction.value?.id) return
  try {
    // 获取交易详情来查看结果
    const response = await transactionAPI.getTransactionDetail(currentTransaction.value.id)
    ElMessage.success('合作结果已查看')
    console.log('合作结果:', response.data)
    // 可以在这里弹出对话框或跳转到合作结果详情页面
  } catch (error) {
    ElMessage.error('查看合作结果失败')
    console.error('查看合作结果失败:', error)
  }
}

// 取消合作
const cancelCooperation = async () => {
  if (!currentTransaction.value?.id) return
  try {
    await transactionAPI.cancelTransaction(currentTransaction.value.id, {
      reason: '用户主动取消合作'
    })
    ElMessage.success('合作已取消')
    await getTransactionRecords() // 刷新交易记录
  } catch (error) {
    ElMessage.error('取消合作失败')
    console.error('取消合作失败:', error)
  }
}

// 完成合作
const completeCooperation = async () => {
  if (!currentTransaction.value?.id) return
  try {
    // 使用 updateTransactionStatus 更新状态为已完成
    await transactionAPI.updateTransactionStatus(currentTransaction.value.id, {
      status: 'completed' as any
    })
    ElMessage.success('合作已完成')
    await getTransactionRecords() // 刷新交易记录
  } catch (error) {
    ElMessage.error('完成合作失败')
    console.error('完成合作失败:', error)
  }
}

// 检查面试时间是否未到
const isInterviewTimeNotReached = (scheduledAt: string) => {
  if (!scheduledAt) return false
  try {
    const interviewTime = new Date(scheduledAt)
    const now = new Date()
    return interviewTime > now
  } catch {
    return false
  }
}

// 进入会议
const enterMeeting = (meetingLink: string) => {
  if (meetingLink) {
    window.open(meetingLink, '_blank')
  } else {
    ElMessage.warning('会议链接无效')
  }
}

// 判断是否可以提交合作
const canSubmitCooperation = ref(false)
const checkCanSubmitCooperation = () => {
  // 只有在申请被接受且有已完成面试的情况下才能提交合作
  canSubmitCooperation.value = selectedApplication.value?.status === 'accepted' && hasCompletedInterviews.value
}

// 判断是否可以申请面试
const canRequestInterview = ref(false)
const checkCanRequestInterview = () => {
  // 只有在申请被接受且没有面试记录时才能申请面试
  canRequestInterview.value = selectedApplication.value?.status === 'accepted' && !hasInterviews.value
}

// 判断是否可以重新申请面试
const canReapplyInterview = ref(false)
const checkCanReapplyInterview = () => {
  // 只有在申请被接受且有面试记录，且面试状态不是待面试、进行中、已完成时才能重新申请
  if (!selectedApplication.value || selectedApplication.value.status !== 'accepted' || !hasInterviews.value) {
    canReapplyInterview.value = false
    return
  }
  
  const hasActiveInterview = interviewList.value.some(interview => 
    ['scheduled', 'in_progress', 'completed'].includes(interview.status)
  )
  canReapplyInterview.value = !hasActiveInterview
}

// 查看申请详情
const viewApplicationDetail = async () => {
  loading.value = true
  try {
    // 从路由参数获取申请ID
    const applicationId = Number(route.params.id)
    if (!applicationId) {
      ElMessage.error('申请ID无效')
      return
    }
    
    // 调用现有接口获取申请详情
    const response = await applicationAPI.getApplicationDetail(applicationId)
    selectedApplication.value = response.data
  } catch (error) {
    ElMessage.error('获取申请详情失败')
    console.error('获取申请详情失败:', error)
  } finally {
    loading.value = false
  }
}

// 初始加载
onMounted(() => {
  viewApplicationDetail()
})

// 监听 selectedApplication 变化，重新检查按钮状态
watch(selectedApplication, () => {
  checkCanSubmitCooperation()
  checkCanRequestInterview()
  checkCanReapplyInterview()
  getInterviewRecords() // 每次 selectedApplication 变化时都重新获取面试记录
  getTransactionRecords() // 每次 selectedApplication 变化时都重新获取交易记录
}, { immediate: true }) // immediate: true 确保在组件挂载时也检查一次

// 监听面试记录变化，重新检查按钮状态
watch(interviewList, () => {
  checkCanSubmitCooperation()
  checkCanRequestInterview()
  checkCanReapplyInterview()
}, { immediate: true })

// 监听交易记录变化，重新检查按钮状态
watch(transactionList, () => {
  checkCanSubmitCooperation()
  // 合作达成环节的按钮状态依赖于 hasTransaction 和 currentTransaction 的值
  // 这里不需要额外的 watch，因为 hasTransaction 和 currentTransaction 的值会随着 transactionList 变化而变化
}, { immediate: true })
</script>

<style scoped>
.applications-container {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.application-detail {
  padding: 20px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.loading-container,
.no-data-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 400px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

/* 基础信息卡片样式 */
.info-card {
  margin-bottom: 20px;
  padding: 16px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.info-card-header h3 {
  margin-bottom: 12px;
  color: #333;
  font-size: 16px;
  border-bottom: 1px solid #e9ecef;
  padding-bottom: 8px;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 16px;
}

.info-item p {
  margin-bottom: 8px;
  color: #666;
  font-size: 14px;
}

/* 横向时间轴样式 */
.horizontal-timeline {
  margin: 20px 0;
  padding: 16px;
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  overflow-x: auto;
}

.timeline-track {
  display: flex;
  align-items: center;
  padding: 10px 0;
  min-width: max-content;
}

.timeline-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  min-width: 120px;
}

.timeline-dot {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background-color: #ced4da;
  position: relative;
  z-index: 2;
}

.timeline-connector {
  width: 40px;
  height: 2px;
  background-color: #ced4da;
  margin: 0 8px;
  flex-shrink: 0;
}

.timeline-label {
  margin: 8px 0;
  font-size: 12px;
  color: #666;
  text-align: center;
  white-space: nowrap;
}

.timeline-time {
  font-size: 11px;
  color: #999;
  text-align: center;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.timeline-status {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 10px;
  margin-top: 2px;
}

/* 已完成状态 */
.timeline-item.completed .timeline-dot {
  background-color: #28a745;
  border: 2px solid #28a745;
}

.timeline-item.completed .timeline-label {
  color: #28a745;
  font-weight: 500;
}

.timeline-connector.completed {
  background-color: #28a745;
}

/* 进行中状态 */
.timeline-item.in-progress .timeline-dot {
  background-color: #ffc107;
  border: 2px solid #ffc107;
}

.timeline-item.in-progress .timeline-label {
  color: #ffc107;
  font-weight: 500;
}

/* 待处理状态 */
.timeline-item.pending .timeline-dot {
  background-color: #6c757d;
  border: 2px solid #6c757d;
}

.timeline-item.pending .timeline-label {
  color: #6c757d;
}

.timeline-connector.pending {
  background-color: #6c757d;
}

/* 状态标签样式 */
.timeline-status {
  background-color: #28a745;
  color: white;
}

.timeline-item.completed .timeline-status {
  background-color: #28a745;
}

.timeline-item.in-progress .timeline-status {
  background-color: #ffc107;
}

/* 流程卡片容器 */
.process-card-container {
  margin-top: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* 流程卡片基础样式 */
.process-card {
  padding: 16px;
  border-radius: 8px;
  border-left: 4px solid #dee2e6;
  background-color: #f8f9fa;
}

/* 已完成状态 */
.process-card.completed {
  border-left-color: #28a745;
  background-color: #f0fdf4;
}

/* 进行中状态 */
.process-card.in-progress {
  border-left-color: #ffc107;
  background-color: #fffbeb;
}

/* 未完成/去完成状态 */
.process-card.pending {
  border-left-color: #17a2b8;
  background-color: #e3f2fd;
}

/* 流程卡片头部 */
.process-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.process-title h4 {
  margin: 0;
  font-size: 16px;
  color: #333;
}

/* 状态标签 */
.process-status {
  padding: 4px 12px;
  border-radius: 16px;
  font-size: 12px;
  font-weight: 500;
  text-align: center;
}

.process-status.completed {
  background-color: #28a745;
  color: white;
}

.process-status.in-progress {
  background-color: #ffc107;
  color: #856404;
}

.process-status.pending {
  background-color: #17a2b8;
  color: white;
}

.process-status.rejected {
  background-color: #dc3545;
  color: white;
}

/* 流程内容 */
.process-content {
  margin-top: 8px;
}

.process-content p {
  margin: 0 0 12px 0;
  color: #666;
  font-size: 14px;
}

/* 流程详情 */
.process-details p {
  margin: 8px 0;
  color: #555;
  font-size: 13px;
}

/* 面试记录 */
.interview-records {
  margin-top: 12px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

/* 面试结果展示区域 */
.interview-result {
  margin-top: 12px;
  padding: 12px;
  background-color: #f8f9fa;
  border-radius: 6px;
  border: 1px solid #e9ecef;
}

.result-header h5 {
  margin: 0 0 8px 0;
  color: #333;
  font-size: 14px;
  font-weight: 600;
}

.result-content {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.result-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.result-label {
  font-weight: 500;
  color: #555;
  font-size: 13px;
  min-width: 60px;
}

.result-comments {
  color: #666;
  font-size: 13px;
  line-height: 1.4;
}

.rating-display {
  display: flex;
  align-items: center;
}

.result-placeholder {
  color: #999;
  font-size: 13px;
  font-style: italic;
}

/* 面试结果详情区域 */
.interview-results-section {
  margin-top: 16px;
  padding: 16px;
  background-color: #f8f9fa;
  border-radius: 8px;
  border: 1px solid #e9ecef;
}

.interview-results-section h5 {
  margin: 0 0 12px 0;
  color: #333;
  font-size: 15px;
  font-weight: 600;
  border-bottom: 1px solid #dee2e6;
  padding-bottom: 8px;
}

.interview-results-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.interview-result-item {
  padding: 12px;
  background-color: white;
  border-radius: 6px;
  border: 1px solid #e9ecef;
}

.result-item-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
  padding-bottom: 8px;
  border-bottom: 1px solid #f1f3f4;
}

.result-item-title {
  font-weight: 600;
  color: #333;
  font-size: 14px;
}

.result-item-time {
  color: #666;
  font-size: 12px;
}

.result-item-content {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.result-item-rating,
.result-item-comments,
.result-item-status {
  display: flex;
  align-items: center;
  gap: 8px;
}

.result-item-placeholder {
  text-align: center;
  padding: 8px;
  color: #999;
  font-style: italic;
  font-size: 13px;
}

/* 已完成面试摘要 */
.completed-interviews-summary {
  margin-top: 12px;
  padding: 12px;
  background-color: #e8f5e8;
  border-radius: 6px;
  border: 1px solid #c3e6c3;
}

.completed-interviews-summary p {
  margin: 4px 0;
  color: #2d5a2d;
  font-size: 13px;
}

/* 合作提示样式 */
.cooperation-prompt {
  padding: 16px;
  background-color: #e3f2fd;
  border-radius: 6px;
  border: 1px solid #bbdefb;
}

.cooperation-prompt p {
  margin: 8px 0;
  color: #1565c0;
  font-size: 14px;
}

.cooperation-prompt .prompt-detail {
  color: #42a5f5;
  font-size: 13px;
  font-style: italic;
}

.cooperation-pending {
  padding: 16px;
  background-color: #fff3e0;
  border-radius: 6px;
  border: 1px solid #ffcc02;
}

.cooperation-pending p {
  margin: 8px 0;
  color: #e65100;
  font-size: 14px;
  text-align: center;
}

/* 面试结果弹窗样式 */
.interview-result-dialog {
  padding: 16px 0;
}

.data-source-info {
  margin-bottom: 20px;
}

.result-basic-info,
.result-detail-info {
  margin-bottom: 24px;
}

.result-basic-info h4,
.result-detail-info h4 {
  margin: 0 0 16px 0;
  color: #333;
  font-size: 16px;
  font-weight: 600;
  border-bottom: 2px solid #409eff;
  padding-bottom: 8px;
}

.result-basic-info .info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 12px;
}

.result-basic-info .info-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.result-basic-info .label {
  font-weight: 500;
  color: #555;
  font-size: 14px;
  min-width: 80px;
}

.result-basic-info .value {
  color: #333;
  font-size: 14px;
}

.result-detail-info .result-content {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.result-detail-info .result-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
}

.result-detail-info .result-label {
  font-weight: 500;
  color: #555;
  font-size: 14px;
  min-width: 80px;
}

.result-detail-info .result-comments {
  color: #333;
  font-size: 14px;
  line-height: 1.5;
  flex: 1;
}

.result-detail-info .result-placeholder {
  color: #999;
  font-style: italic;
  font-size: 14px;
  text-align: center;
  padding: 16px;
  background-color: #f8f9fa;
  border-radius: 6px;
  border: 1px dashed #dee2e6;
}

.interview-record {
  padding: 12px;
  background-color: rgba(255, 255, 255, 0.6);
  border-radius: 6px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.interview-header {
  display: flex;
  align-items: center;
  gap: 10px;
}

.interview-index {
  font-weight: bold;
  color: #333;
  font-size: 12px;
}

.interview-status {
  display: flex;
  align-items: center;
  gap: 5px;
}

.interview-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-grow: 1;
  margin-left: 15px;
}

.interview-info {
  flex-grow: 1;
}

.interview-info p {
  margin: 4px 0;
  color: #666;
  font-size: 13px;
}

.interview-actions {
  display: flex;
  gap: 8px;
  margin-left: 15px;
  justify-content: flex-start;
}

.interview-actions-bottom {
  margin-top: 15px;
  display: flex;
  justify-content: flex-start;
  gap: 10px;
}

.button-group {
  display: flex;
  gap: 10px;
  justify-content: flex-start;
}

.meeting-link {
  color: #007bff;
  text-decoration: none;
}

.meeting-link:hover {
  text-decoration: underline;
}

/* 合作达成环节 */
.transaction-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 12px;
  padding: 12px;
  background-color: #f0fdf4;
  border-radius: 6px;
  border: 1px solid #e9ecef;
}

.transaction-details {
  flex-grow: 1;
}

.transaction-details p {
  margin: 4px 0;
  color: #555;
  font-size: 13px;
}

.transaction-actions {
  display: flex;
  gap: 8px;
}

.cooperation-actions-bottom {
  margin-top: 15px;
  display: flex;
  justify-content: flex-start;
  gap: 10px;
}

/* 面试申请对话框样式 */
.form-tip {
  margin-left: 8px;
  color: #999;
  font-size: 12px;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

/* 执行记录 */
.execution-records {
  margin-top: 8px;
}

.execution-record {
  padding: 12px;
  background-color: rgba(255, 255, 255, 0.6);
  border-radius: 6px;
  margin-bottom: 8px;
}

.record-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.record-index {
  font-weight: bold;
  color: #333;
  font-size: 12px;
}

.record-time {
  color: #999;
  font-size: 11px;
}

.record-content p {
  margin: 6px 0;
  color: #666;
  font-size: 13px;
}

/* 评价内容 */
.evaluations p {
  margin: 8px 0;
  padding: 8px;
  background-color: rgba(255, 255, 255, 0.6);
  border-radius: 4px;
  color: #555;
  font-size: 13px;
}
</style>