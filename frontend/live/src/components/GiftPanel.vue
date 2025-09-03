<template>
  <div class="gift-panel">
    <!-- 礼物头部 -->
    <div class="gift-header">
      <h3>🎁 选择礼物</h3>
      <div class="user-balance">
        <el-icon><Coin /></el-icon>
        <span>余额: {{ userBalance }} 金币</span>
      </div>
    </div>

    <!-- 礼物分类 -->
    <div class="gift-categories">
      <div 
        v-for="category in giftCategories" 
        :key="category.id"
        class="category-tab"
        :class="{ active: currentCategory === category.id }"
        @click="currentCategory = category.id"
      >
        <el-icon>
          <component :is="category.icon" />
        </el-icon>
        <span>{{ category.name }}</span>
      </div>
    </div>

    <!-- 礼物列表 -->
    <div class="gift-list">
      <div 
        v-for="gift in filteredGifts" 
        :key="gift.id"
        class="gift-item"
        :class="{ 
          selected: selectedGift?.id === gift.id,
          disabled: gift.price > userBalance 
        }"
        @click="selectGift(gift)"
      >
        <div class="gift-image">
          <img :src="gift.image" :alt="gift.name" />
          <div v-if="gift.isSpecial" class="special-badge">
            <el-icon><Star /></el-icon>
          </div>
        </div>
        <div class="gift-info">
          <div class="gift-name">{{ gift.name }}</div>
          <div class="gift-price">
            <el-icon><Coin /></el-icon>
            {{ gift.price }}
          </div>
        </div>
      </div>
    </div>

    <!-- 数量选择 -->
    <div v-if="selectedGift" class="quantity-section">
      <div class="quantity-label">选择数量:</div>
      <div class="quantity-options">
        <div 
          v-for="qty in quantityOptions" 
          :key="qty"
          class="quantity-item"
          :class="{ active: selectedQuantity === qty }"
          @click="selectedQuantity = qty"
        >
          <span class="qty-num">{{ qty }}</span>
          <span class="qty-price">{{ selectedGift.price * qty }}金币</span>
        </div>
      </div>
    </div>

    <!-- 礼物预览 -->
    <div v-if="selectedGift" class="gift-preview">
      <div class="preview-info">
        <img :src="selectedGift.image" :alt="selectedGift.name" class="preview-image" />
        <div class="preview-details">
          <div class="preview-name">{{ selectedGift.name }} x{{ selectedQuantity }}</div>
          <div class="preview-total">
            总计: {{ selectedGift.price * selectedQuantity }} 金币
          </div>
        </div>
      </div>
    </div>

    <!-- 留言 -->
    <div class="gift-message">
      <el-input
        v-model="giftMessage"
        placeholder="想对主播说点什么... (可选)"
        :maxlength="50"
        show-word-limit
      />
    </div>

    <!-- 操作按钮 -->
    <div class="gift-actions">
      <el-button @click="$emit('close')">取消</el-button>
      <el-button 
        type="primary" 
        @click="sendGift"
        :disabled="!selectedGift || selectedGift.price * selectedQuantity > userBalance"
        :loading="sending"
      >
        赠送礼物
      </el-button>
    </div>

    <!-- 充值提示 -->
    <div v-if="showRechargeHint" class="recharge-hint">
      <div class="hint-content">
        <el-icon><Wallet /></el-icon>
        <span>金币不足，</span>
        <el-button type="primary" text @click="goToRecharge">
          立即充值
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/store/modules/auth'
import { ElMessage } from 'element-plus'
import { 
  Coin, Star, Wallet, StarFilled, Present, Trophy, 
  Key, Magnet, Lightning
} from '@element-plus/icons-vue'

// Props & Emits
interface Props {
  roomId: string
  hostId: string
  hostName: string
}

const props = defineProps<Props>()

const emit = defineEmits<{
  close: []
  giftSent: [gift: GiftRecord]
}>()

const router = useRouter()
const authStore = useAuthStore()

// 礼物接口
interface Gift {
  id: string
  name: string
  image: string
  price: number
  category: string
  isSpecial?: boolean
  animation?: string
}

interface GiftCategory {
  id: string
  name: string
  icon: any
}

interface GiftRecord {
  id: string
  gift: Gift
  quantity: number
  message: string
  user_id: string
  username: string
  user_avatar: string
  host_id: string
  host_name: string
  room_id: string
  total_price: number
  created_at: string
}

// 状态数据
const userBalance = ref(1000) // 用户金币余额
const currentCategory = ref('basic')
const selectedGift = ref<Gift | null>(null)
const selectedQuantity = ref(1)
const giftMessage = ref('')
const sending = ref(false)

// 数量选项
const quantityOptions = [1, 5, 10, 20, 50, 100]

// 礼物分类
const giftCategories: GiftCategory[] = [
  { id: 'basic', name: '基础', icon: StarFilled },
  { id: 'special', name: '特效', icon: Star },
  { id: 'luxury', name: '豪华', icon: Key },
  { id: 'limited', name: '限定', icon: Magnet }
]

// 礼物数据
const gifts: Gift[] = [
  // 基础礼物
  {
    id: 'heart',
    name: '小心心',
    image: '/images/gifts/heart.png',
    price: 1,
    category: 'basic'
  },
  {
    id: 'flower',
    name: '鲜花',
    image: '/images/gifts/flower.png',
    price: 5,
    category: 'basic'
  },
  {
    id: 'coffee',
    name: '咖啡',
    image: '/images/gifts/coffee.png',
    price: 10,
    category: 'basic'
  },
  {
    id: 'cake',
    name: '蛋糕',
    image: '/images/gifts/cake.png',
    price: 20,
    category: 'basic'
  },
  
  // 特效礼物
  {
    id: 'fireworks',
    name: '烟花',
    image: '/images/gifts/fireworks.png',
    price: 50,
    category: 'special',
    isSpecial: true,
    animation: 'fireworks'
  },
  {
    id: 'rainbow',
    name: '彩虹',
    image: '/images/gifts/rainbow.png',
    price: 100,
    category: 'special',
    isSpecial: true,
    animation: 'rainbow'
  },
  {
    id: 'meteor',
    name: '流星',
    image: '/images/gifts/meteor.png',
    price: 200,
    category: 'special',
    isSpecial: true,
    animation: 'meteor'
  },
  
  // 豪华礼物
  {
    id: 'sports_car',
    name: '跑车',
    image: '/images/gifts/sports_car.png',
    price: 500,
    category: 'luxury',
    isSpecial: true,
    animation: 'sports_car'
  },
  {
    id: 'yacht',
    name: '游艇',
    image: '/images/gifts/yacht.png',
    price: 1000,
    category: 'luxury',
    isSpecial: true,
    animation: 'yacht'
  },
  {
    id: 'castle',
    name: '城堡',
    image: '/images/gifts/castle.png',
    price: 2000,
    category: 'luxury',
    isSpecial: true,
    animation: 'castle'
  },
  
  // 限定礼物
  {
    id: 'dragon',
    name: '金龙',
    image: '/images/gifts/dragon.png',
    price: 5000,
    category: 'limited',
    isSpecial: true,
    animation: 'dragon'
  },
  {
    id: 'phoenix',
    name: '凤凰',
    image: '/images/gifts/phoenix.png',
    price: 8000,
    category: 'limited',
    isSpecial: true,
    animation: 'phoenix'
  }
]

// 计算属性
const filteredGifts = computed(() => {
  return gifts.filter(gift => gift.category === currentCategory.value)
})

const showRechargeHint = computed(() => {
  return selectedGift.value && 
         selectedGift.value.price * selectedQuantity.value > userBalance.value
})

// 选择礼物
const selectGift = (gift: Gift) => {
  if (gift.price > userBalance.value) {
    ElMessage.warning('金币不足，无法选择此礼物')
    return
  }
  
  selectedGift.value = gift
  selectedQuantity.value = 1
}

// 发送礼物
const sendGift = async () => {
  if (!selectedGift.value) return
  
  const totalPrice = selectedGift.value.price * selectedQuantity.value
  if (totalPrice > userBalance.value) {
    ElMessage.error('金币不足')
    return
  }
  
  sending.value = true
  try {
    // 模拟发送礼物
    await new Promise(resolve => setTimeout(resolve, 1000))
    
    const giftRecord: GiftRecord = {
      id: `gift_${Date.now()}`,
      gift: selectedGift.value,
      quantity: selectedQuantity.value,
      message: giftMessage.value,
      user_id: String(authStore.user?.id || ''),
      username: authStore.user?.username || '匿名用户',
      user_avatar: authStore.user?.avatar || '',
      host_id: props.hostId,
      host_name: props.hostName,
      room_id: props.roomId,
      total_price: totalPrice,
      created_at: new Date().toISOString()
    }
    
    // 扣除金币
    userBalance.value -= totalPrice
    
    // 触发事件
    emit('giftSent', giftRecord)
    
    ElMessage.success(`成功赠送 ${selectedGift.value.name} x${selectedQuantity.value}！`)
    
    // 重置选择
    selectedGift.value = null
    selectedQuantity.value = 1
    giftMessage.value = ''
    
    // 播放特效动画
    if (giftRecord.gift.isSpecial && giftRecord.gift.animation) {
      playGiftAnimation(giftRecord.gift.animation)
    }
    
  } catch (error) {
    ElMessage.error('礼物发送失败，请重试')
  } finally {
    sending.value = false
  }
}

// 播放礼物动画
const playGiftAnimation = (animation: string) => {
  // 这里可以触发全屏礼物特效动画
  console.log(`播放礼物动画: ${animation}`)
}

// 前往充值
const goToRecharge = () => {
  router.push('/user/recharge')
  emit('close')
}

// 页面初始化
onMounted(() => {
  // 获取用户金币余额
  // 在实际项目中这里会调用API
  userBalance.value = Math.floor(Math.random() * 2000) + 500
})
</script>

<style lang="scss" scoped>
.gift-panel {
  width: 400px;
  max-height: 600px;
  background: white;
  border-radius: 12px;
  overflow: hidden;
  display: flex;
  flex-direction: column;

  .gift-header {
    padding: 16px 20px;
    border-bottom: 1px solid #e5e7eb;
    display: flex;
    justify-content: space-between;
    align-items: center;
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    color: white;

    h3 {
      margin: 0;
      font-size: 18px;
      font-weight: 600;
    }

    .user-balance {
      display: flex;
      align-items: center;
      gap: 4px;
      font-size: 14px;
      background: rgba(255, 255, 255, 0.2);
      padding: 4px 8px;
      border-radius: 16px;
    }
  }

  .gift-categories {
    display: flex;
    padding: 16px 20px 0;
    gap: 8px;

    .category-tab {
      flex: 1;
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 4px;
      padding: 8px 4px;
      border-radius: 8px;
      cursor: pointer;
      transition: all 0.2s;
      font-size: 12px;
      color: #6b7280;

      &:hover {
        background: #f3f4f6;
      }

      &.active {
        background: #dbeafe;
        color: #3b82f6;
      }

      .el-icon {
        font-size: 20px;
      }
    }
  }

  .gift-list {
    flex: 1;
    padding: 20px;
    overflow-y: auto;
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 12px;
    max-height: 300px;

    .gift-item {
      display: flex;
      flex-direction: column;
      align-items: center;
      padding: 12px 8px;
      border: 2px solid transparent;
      border-radius: 8px;
      cursor: pointer;
      transition: all 0.2s;
      background: #fafafa;

      &:hover {
        background: #f3f4f6;
        transform: translateY(-2px);
      }

      &.selected {
        border-color: #3b82f6;
        background: #dbeafe;
      }

      &.disabled {
        opacity: 0.5;
        cursor: not-allowed;

        &:hover {
          transform: none;
        }
      }

      .gift-image {
        position: relative;
        width: 48px;
        height: 48px;
        margin-bottom: 8px;

        img {
          width: 100%;
          height: 100%;
          object-fit: contain;
        }

        .special-badge {
          position: absolute;
          top: -4px;
          right: -4px;
          width: 16px;
          height: 16px;
          background: #f59e0b;
          color: white;
          border-radius: 50%;
          display: flex;
          align-items: center;
          justify-content: center;
          font-size: 10px;
        }
      }

      .gift-info {
        text-align: center;

        .gift-name {
          font-size: 12px;
          font-weight: 500;
          color: #1f2937;
          margin-bottom: 4px;
        }

        .gift-price {
          display: flex;
          align-items: center;
          justify-content: center;
          gap: 2px;
          font-size: 11px;
          color: #f59e0b;
          font-weight: 600;

          .el-icon {
            font-size: 12px;
          }
        }
      }
    }
  }

  .quantity-section {
    padding: 0 20px 16px;

    .quantity-label {
      font-size: 14px;
      font-weight: 500;
      color: #1f2937;
      margin-bottom: 12px;
    }

    .quantity-options {
      display: grid;
      grid-template-columns: repeat(3, 1fr);
      gap: 8px;

      .quantity-item {
        display: flex;
        flex-direction: column;
        align-items: center;
        padding: 8px 4px;
        border: 1px solid #e5e7eb;
        border-radius: 6px;
        cursor: pointer;
        transition: all 0.2s;
        background: white;

        &:hover {
          border-color: #3b82f6;
        }

        &.active {
          border-color: #3b82f6;
          background: #dbeafe;
        }

        .qty-num {
          font-size: 16px;
          font-weight: 600;
          color: #1f2937;
        }

        .qty-price {
          font-size: 11px;
          color: #6b7280;
        }
      }
    }
  }

  .gift-preview {
    padding: 0 20px 16px;

    .preview-info {
      display: flex;
      align-items: center;
      gap: 12px;
      padding: 12px;
      background: #f9fafb;
      border-radius: 8px;
      border: 1px solid #e5e7eb;

      .preview-image {
        width: 40px;
        height: 40px;
        object-fit: contain;
      }

      .preview-details {
        flex: 1;

        .preview-name {
          font-size: 14px;
          font-weight: 500;
          color: #1f2937;
          margin-bottom: 4px;
        }

        .preview-total {
          font-size: 13px;
          color: #f59e0b;
          font-weight: 600;
        }
      }
    }
  }

  .gift-message {
    padding: 0 20px 16px;
  }

  .gift-actions {
    padding: 16px 20px;
    border-top: 1px solid #e5e7eb;
    display: flex;
    gap: 12px;
    justify-content: flex-end;
  }

  .recharge-hint {
    padding: 12px 20px;
    background: #fef3c7;
    border-top: 1px solid #f59e0b;

    .hint-content {
      display: flex;
      align-items: center;
      justify-content: center;
      gap: 4px;
      font-size: 13px;
      color: #92400e;

      .el-icon {
        color: #f59e0b;
      }
    }
  }
}

// 滚动条样式
.gift-list::-webkit-scrollbar {
  width: 4px;
}

.gift-list::-webkit-scrollbar-track {
  background: #f1f1f1;
}

.gift-list::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 2px;
}

.gift-list::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}
</style>