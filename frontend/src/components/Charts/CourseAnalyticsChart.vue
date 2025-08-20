<template>
  <div class="course-analytics-chart">
    <div ref="chartRef" class="chart"></div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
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
  if (!chartRef.value) return

  chartInstance.value = echarts.init(chartRef.value)

  if (props.chartType === 'progress') {
    chartInstance.value.setOption({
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
          radius: ['40%', '70%'],
          avoidLabelOverlap: false,
          itemStyle: {
            borderRadius: 10,
            borderColor: '#fff',
            borderWidth: 2
          },
          label: {
            show: false,
            position: 'center'
          },
          emphasis: {
            label: {
              show: true,
              fontSize: '18',
              fontWeight: 'bold'
            }
          },
          labelLine: {
            show: false
          },
          data: props.chartData
        }
      ]
    })
  } else if (props.chartType === 'earnings') {
    chartInstance.value.setOption({
      tooltip: {
        trigger: 'axis'
      },
      grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true
      },
      xAxis: [
        {
          type: 'category',
          data: props.chartData.map((item: any) => item.month),
          axisTick: {
            alignWithLabel: true
          }
        }
      ],
      yAxis: [
        {
          type: 'value'
        }
      ],
      series: [
        {
          name: '收入',
          type: 'bar',
          barWidth: '60%',
          data: props.chartData.map((item: any) => item.revenue)
        }
      ]
    })
  }
}

// 窗口大小改变时重绘图表
const handleResize = () => {
  if (chartInstance.value) {
    chartInstance.value.resize()
  }
}

// 监听数据变化重新渲染图表
watch(
  () => props.chartData,
  () => {
    if (chartInstance.value) {
      initChart()
    }
  },
  { deep: true }
)

// 组件挂载时初始化图表
onMounted(() => {
  initChart()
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
</script>

<style scoped>
.course-analytics-chart {
  width: 100%;
  height: 100%;
}

.chart {
  height: 300px;
  background: #F5F7FA;
  border-radius: 8px;
}
</style>