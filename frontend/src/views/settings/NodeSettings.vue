<template>
  <div class="settings-subview">
    <div class="subview-header">
      <div class="header-titles">
        <h3 class="subview-title">服务器与服务节点管理</h3>
        <p class="subview-desc">监控 VMS 核心管理服务、MediaMTX 高性能流分发集群与 NVR 录像引擎子节点的真实运行状态与健康心跳</p>
      </div>
      <div class="header-actions">
        <el-button type="success" plain size="small" @click="loadNodes" :loading="loading">
          <el-icon><Refresh /></el-icon>
          <span>刷新节点状态</span>
        </el-button>
      </div>
    </div>

    <!-- 节点状态卡片网格 -->
    <div class="nodes-grid" v-loading="loading">
      <div v-for="node in nodes" :key="node.id" class="node-card">
        <div class="node-card-head">
          <div class="node-title-group">
            <span class="node-status-dot" :class="node.status"></span>
            <span class="node-name">{{ node.name }}</span>
          </div>
          <el-tag size="small" :type="node.status === 'online' ? 'success' : 'danger'">
            {{ node.status === 'online' ? '运行就绪' : '异常' }}
          </el-tag>
        </div>

        <div class="node-meta-list">
          <div class="node-meta-item">
            <span class="label">节点 ID:</span>
            <span class="val mono-text">{{ node.id }}</span>
          </div>
          <div class="node-meta-item">
            <span class="label">服务角色:</span>
            <span class="val">{{ getNodeRoleLabel(node.service_type) }}</span>
          </div>
          <div class="node-meta-item">
            <span class="label">监听地址:</span>
            <span class="val mono-text">{{ node.listen_addr }}</span>
          </div>
          <div class="node-meta-item">
            <span class="label">运行时间:</span>
            <span class="val">{{ formatUptime(node.uptime_sec) }}</span>
          </div>

          <!-- 流媒体节点专属指标 -->
          <template v-if="node.service_type === 'stream_forwarder'">
            <div class="node-meta-item">
              <span class="label">视频输入吞吐:</span>
              <span class="val highlight-green">{{ (node.inbound_mbps || 0).toFixed(1) }} Mbps / {{ node.max_inbound_mbps }} Mbps</span>
            </div>
            <div class="node-meta-item">
              <span class="label">视频输出流量:</span>
              <span class="val">{{ (node.outbound_mbps || 0).toFixed(1) }} Mbps</span>
            </div>
            <div class="node-meta-item">
              <span class="label">活跃视频流数:</span>
              <span class="val">{{ node.active_streams || 0 }} 路</span>
            </div>
          </template>

          <!-- 录像引擎专属指标 -->
          <template v-if="node.service_type === 'record_engine'">
            <div class="node-meta-item">
              <span class="label">活跃写入任务:</span>
              <span class="val highlight-green">{{ node.active_tasks || 0 }} 个通道切片中</span>
            </div>
          </template>

          <!-- Core 专属指标 -->
          <template v-if="node.service_type === 'core_manager'">
            <div class="node-meta-item">
              <span class="label">内存占用:</span>
              <span class="val">{{ (node.memory_mb || 0).toFixed(1) }} MB (Go runtime)</span>
            </div>
          </template>
        </div>

        <div class="node-card-foot">
          <span class="node-role-tag">{{ node.is_master ? '★ 核心主控' : '服务子节点' }}</span>
          <span class="node-check-time">心跳正常</span>
        </div>
      </div>
    </div>

    <!-- 8.5 分布式节点集群扩展架构说明 -->
    <div class="config-card inner-card" style="margin-top: 14px;">
      <div class="card-title">
        <el-icon><Share /></el-icon>
        <span>8.5 专业 VMS 多节点扩展与负载调度架构</span>
      </div>
      <p class="card-desc">
        系统采用「核心控制」「流媒体转发」「录像落盘」三层逻辑解耦架构。当前单机软路由节点将三者集成一体化部署，后续需要接入几十路至数百路摄像头时，可将流媒体节点与录像工作节点水平外扩至多台独立服务器，接口调度能力已预留就绪。
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../../api'

const loading = ref(false)
const nodes = ref<any[]>([])

const getNodeRoleLabel = (role: string) => {
  const map: Record<string, string> = {
    core_manager: 'VMS 核心管理与配置中心',
    stream_forwarder: 'MediaMTX 视频流媒体分发',
    record_engine: 'NVR 录像调度与存储写入',
  }
  return map[role] || role
}

const formatUptime = (seconds: number) => {
  if (!seconds || seconds <= 0) return '刚启动'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = seconds % 60
  if (h > 0) return `${h}小时 ${m}分钟`
  if (m > 0) return `${m}分钟 ${s}秒`
  return `${s}秒`
}

const loadNodes = async () => {
  loading.value = true
  try {
    const res: any = await api.getServerNodes()
    if (res.code === 0 && res.data?.nodes) {
      nodes.value = res.data.nodes
    }
  } catch (e: any) {
    ElMessage.error('获取节点状态失败: ' + e.message)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadNodes()
})
</script>

<style scoped>
.settings-subview {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.subview-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: var(--panel-bg);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  padding: 16px 20px;
  flex-wrap: wrap;
  gap: 12px;
}

.subview-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--text-main);
}

.subview-desc {
  margin: 4px 0 0 0;
  font-size: 13px;
  color: var(--text-muted);
}

.nodes-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}

.node-card {
  border: 1px solid var(--border-color);
  background: var(--panel-bg);
  border-radius: 8px;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.node-card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.node-title-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.node-status-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
}

.node-status-dot.online {
  background: #22c55e;
  box-shadow: 0 0 8px rgba(34, 197, 94, 0.7);
}

.node-status-dot.warning {
  background: #f59e0b;
}

.node-status-dot.error {
  background: #ef4444;
}

.node-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-main);
}

.node-meta-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 13px;
}

.node-meta-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.node-meta-item .label {
  color: var(--text-muted);
}

.node-meta-item .val {
  color: var(--text-main);
  font-weight: 500;
}

.highlight-green {
  color: #22c55e !important;
}

.mono-text {
  font-family: monospace;
}

.node-card-foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-top: 1px solid var(--border-color);
  padding-top: 10px;
  font-size: 12px;
  color: var(--text-muted);
}

.node-role-tag {
  color: #3b82f6;
  font-weight: 500;
}

.config-card.inner-card {
  background: var(--panel-bg);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  padding: 18px 20px;
}

.card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-main);
}

.card-desc {
  margin: 6px 0 0 0;
  font-size: 13px;
  color: var(--text-muted);
  line-height: 1.6;
}
</style>
