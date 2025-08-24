<template>
  <div class="course-analytics-chart">
    <div ref="chartRef" class="chart"></div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, nextTick } from 'vue'
import * as echarts from 'echarts'

// 定义props
const props = defineProps({
  chartType: {
    type: String,
    required: true,
    validator: (value: string) => {
      return ['progress', 'earnings'].includes(value)
    }
  },
  chartData: {
    type: Array as () => Array<{ month?: string; revenue?: number; [key: string]: any }>,
    required: true
  }
})

// 图表相关变量
const chartRef = ref<HTMLDivElement | null>(null)
const chartInstance = ref<echarts.ECharts | null>(null)

// 初始化图表
const initChart = () => {
  if (!chartRef.value) {
    return
  }

  // 验证数据
  if (!props.chartData || props.chartData.length === 0) {
    return
  }

  // 验证数据是否有效
  if (props.chartType === 'progress') {
    const hasValidData = props.chartData.some(item => item.value > 0)
    if (!hasValidData) {
      return
    }
    // 确保所有数据项都有正确的格式
    const isValidFormat = props.chartData.every(item => 
      item && typeof item === 'object' && 
      typeof item.name === 'string' && 
      typeof item.value === 'number' && 
      !isNaN(item.value)
    )
    if (!isValidFormat) {
      return
    }
  } else if (props.chartType === 'earnings') {
    const hasValidData = props.chartData.some((item: any) => item.revenue > 0)
    if (!hasValidData) {
      return
    }
    // 确保所有数据项都有正确的格式
    const isValidFormat = props.chartData.every((item: any) => 
      item && typeof item === 'object' && 
      typeof item.month === 'string' && 
      typeof item.revenue === 'number' && 
      !isNaN(item.revenue)
    )
    if (!isValidFormat) {
      return
    }
  }

  // 销毁之前的图表实例
  if (chartInstance.value) {
    chartInstance.value.dispose()
    chartInstance.value = null
  }

  // 确保容器有正确的尺寸
  const container = chartRef.value
  if (container.offsetWidth === 0 || container.offsetHeight === 0) {
    // 如果容器尺寸为0，延迟初始化
    setTimeout(() => {
      initChart()
    }, 100)
    return
  }

  // 创建新的图表实例
  try {
    chartInstance.value = echarts.init(chartRef.value, undefined, {
      renderer: 'canvas',
      useDirtyRect: true
    })
    
    if (props.chartType === 'progress') {
      const option = {
        tooltip: {
          trigger: 'item'
        },
        legend: {
          top: '5%',
          left: 'center'
        },
        series: [
          {
            name: '学习进度',
            type: 'pie',
            radius: '50%',
            center: ['50%', '50%'],
            data: props.chartData,
            emphasis: {
              itemStyle: {
                shadowBlur: 10,
                shadowOffsetX: 0,
                shadowColor: 'rgba(0, 0, 0, 0.5)'
              }
            }
          }
        ]
      }
      chartInstance.value.setOption(option)
      
    } else if (props.chartType === 'earnings') {
      const xAxisData = props.chartData.map((item: any) => item.month)
      const seriesData = props.chartData.map((item: any) => item.revenue)
      
      const option = {
        tooltip: {
          trigger: 'axis'
        },
        xAxis: {
          type: 'category',
          data: xAxisData
        },
        yAxis: {
          type: 'value'
        },
        series: [
          {
            name: '收入',
            type: 'bar',
            data: seriesData
          }
        ]
      }
      chartInstance.value.setOption(option)
    }

    // 强制重绘以确保尺寸正确
    setTimeout(() => {
      if (chartInstance.value) {
        chartInstance.value.resize()
      }
    }, 50)

  } catch (error) {
    console.error('图表初始化失败:', error)
    if (chartInstance.value) {
      chartInstance.value.dispose()
      chartInstance.value = null
    }
  }
}

// 窗口大小改变时重绘图表
const handleResize = () => {
  if (chartInstance.value) {
    chartInstance.value.resize()
  }
}

// 组件挂载时初始化图表
onMounted(() => {
  // 延迟初始化，确保DOM完全渲染
  nextTick(() => {
    // 等待容器尺寸计算完成
    const checkContainerSize = () => {
      if (chartRef.value && chartRef.value.offsetWidth > 0 && chartRef.value.offsetHeight > 0) {
        initChart()
      } else {
        setTimeout(checkContainerSize, 50)
      }
    }
    checkContainerSize()
  })
  window.addEventListener('resize', handleResize)
})

// 组件卸载时销毁图表
onUnmounted(() => {
  if (chartInstance.value) {
    chartInstance.value.dispose()
    chartInstance.value = null
  }
  window.removeEventListener('resize', handleResize)
})

// 监听数据变化重新渲染图表
watch(
  () => props.chartData,
  (newData, oldData) => {
    if (newData && newData.length > 0 && JSON.stringify(newData) !== JSON.stringify(oldData)) {
      nextTick(() => {
        initChart()
      })
    }
  },
  { deep: true }
)
</script>

<style scoped>
.course-analytics-chart {
  width: 100%;
  height: 100%;
  min-height: 400px;
  position: relative;
}

.chart {
  height: 400px;
  width: 100%;
  min-width: 300px;
  background: #F5F7FA;
  border-radius: 8px;
  border: 1px solid #e4e7ed;
  position: relative;
  overflow: hidden;
}

.chart canvas {
  width: 100% !important;
  height: 100% !important;
}
</style>