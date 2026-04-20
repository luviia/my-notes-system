<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import * as echarts from 'echarts'

import { getGraph, type GraphEdge, type GraphNode } from '../api/graph'

const router = useRouter()
const chartRef = ref<HTMLDivElement | null>(null)
const loading = ref(false)
let chart: echarts.ECharts | null = null

function buildOption(nodes: GraphNode[], edges: GraphEdge[]): echarts.EChartsCoreOption {
  return {
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      formatter(params: any) {
        if (params.dataType === 'edge') {
          return `引用：${params.data.label}`
        }
        return `笔记：${params.data.name}`
      },
    },
    series: [
      {
        type: 'graph',
        layout: 'force',
        roam: true,
        draggable: true,
        symbolSize: 56,
        edgeSymbol: ['none', 'arrow'],
        edgeSymbolSize: 8,
        label: {
          show: true,
          color: '#0f172a',
          fontSize: 14,
        },
        force: {
          repulsion: 280,
          edgeLength: 180,
          gravity: 0.08,
        },
        lineStyle: {
          color: '#94a3b8',
          width: 1.6,
          curveness: 0.12,
          opacity: 0.9,
        },
        edgeLabel: {
          show: true,
          formatter: '{c}',
          color: '#475569',
          fontSize: 11,
        },
        itemStyle: {
          color: '#60a5fa',
          borderColor: '#2563eb',
          borderWidth: 1.5,
          shadowBlur: 18,
          shadowColor: 'rgba(37, 99, 235, 0.22)',
        },
        data: nodes.map((node) => ({
          id: String(node.id),
          name: node.title,
          value: node.title,
          noteId: node.id,
        })),
        links: edges
          .filter((edge) => edge.target !== null)
          .map((edge) => ({
            source: String(edge.source),
            target: String(edge.target),
            value: edge.label,
            label: edge.label,
          })),
      },
    ],
  }
}

async function loadGraph() {
  loading.value = true
  try {
    const response = await getGraph()
    if (!chartRef.value) {
      return
    }

    chart ??= echarts.init(chartRef.value)
    chart.setOption(buildOption(response.data.nodes, response.data.edges))
    chart.off('click')
    chart.on('click', (params: any) => {
      if (params.dataType === 'node' && params.data?.noteId) {
        router.push({
          path: '/workspace',
          query: { noteId: String(params.data.noteId) },
        })
      }
    })
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '获取知识图谱失败')
  } finally {
    loading.value = false
  }
}

function handleResize() {
  chart?.resize()
}

onMounted(async () => {
  window.addEventListener('resize', handleResize)
  await loadGraph()
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', handleResize)
  chart?.dispose()
  chart = null
})
</script>

<template>
  <main class="graph-page">
    <header class="graph-header">
      <div>
        <p class="eyebrow">Knowledge Graph</p>
        <h1>笔记知识图谱</h1>
        <p class="subtitle">节点表示笔记，连线表示 `[[...]]` 解析出的引用关系。</p>
      </div>

      <div class="header-actions">
        <el-button @click="router.push('/workspace')">返回工作台</el-button>
        <el-button type="primary" :loading="loading" @click="loadGraph">刷新图谱</el-button>
      </div>
    </header>

    <section class="graph-shell">
      <div ref="chartRef" class="graph-canvas" />
    </section>
  </main>
</template>

<style scoped>
.graph-page {
  min-height: 100vh;
  padding: 24px;
  background:
    radial-gradient(circle at top, rgba(14, 165, 233, 0.16), transparent 30%),
    linear-gradient(180deg, #f8fafc 0%, #eff6ff 100%);
}

.graph-header {
  max-width: 1600px;
  margin: 0 auto 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
}

.eyebrow {
  margin: 0 0 8px;
  font-size: 12px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: #0284c7;
}

.graph-header h1 {
  margin: 0;
  font-size: clamp(30px, 3vw, 42px);
  color: #0f172a;
}

.subtitle {
  margin: 10px 0 0;
  color: #475569;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.graph-shell {
  max-width: 1600px;
  margin: 0 auto;
  min-height: calc(100vh - 160px);
  border-radius: 28px;
  background: rgba(255, 255, 255, 0.9);
  box-shadow: 0 20px 45px rgba(15, 23, 42, 0.08);
  overflow: hidden;
}

.graph-canvas {
  width: 100%;
  height: calc(100vh - 160px);
  min-height: 640px;
}

@media (max-width: 900px) {
  .graph-page {
    padding: 16px;
  }

  .graph-header {
    flex-direction: column;
    align-items: flex-start;
  }

  .header-actions {
    width: 100%;
    flex-wrap: wrap;
  }

  .graph-canvas {
    min-height: 520px;
  }
}
</style>
