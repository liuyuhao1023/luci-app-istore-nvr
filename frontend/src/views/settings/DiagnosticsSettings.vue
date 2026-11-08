<template>
  <div class="diagnostics-settings">
    <!-- Header -->
    <div class="settings-header">
      <div>
        <h2 class="settings-title">系统运行与诊断</h2>
        <p class="settings-desc">实时硬件与流媒体资源监控、一键自动化四项系统健康体检及运行日志排查分析</p>
      </div>
      <div class="header-actions">
        <button class="btn btn-outline" :disabled="loadingStats" @click="fetchStats">
          <svg viewBox="0 0 24 24" class="icon" :class="{ 'spin': loadingStats }"><path fill="currentColor" d="M17.65 6.35A7.958 7.958 0 0 0 12 4c-4.42 0-7.99 3.58-7.99 8s3.57 8 7.99 8c3.73 0 6.84-2.55 7.73-6h-2.08A5.99 5.99 0 0 1 12 18c-3.31 0-6-2.69-6-6s2.69-6 6-6c1.66 0 3.14.69 4.22 1.78L13 11h7V4l-2.35 2.35z"/></svg>
          刷新指标
        </button>
        <button class="btn btn-primary" :disabled="runningDiag" @click="runFullDiagnostics">
          <svg viewBox="0 0 24 24" class="icon" :class="{ 'spin': runningDiag }"><path fill="currentColor" d="M19.35 10.04C18.67 6.59 15.64 4 12 4 9.11 4 6.6 5.64 5.35 8.04 2.34 8.36 0 10.91 0 14c0 3.31 2.69 6 6 6h13c2.76 0 5-2.24 5-5 0-2.64-2.05-4.78-4.65-4.96zM10 17l-3.5-3.5 1.41-1.41L10 14.17 15.59 8.58 17 10l-7 7z"/></svg>
          {{ runningDiag ? '正在深度体检...' : '一键自动化健康体检' }}
        </button>
      </div>
    </div>

    <!-- Live Resource Cards -->
    <div class="resource-grid">
      <!-- CPU -->
      <div class="metric-card">
        <div class="metric-head">
          <span class="metric-label">CPU 处理器负载</span>
          <span class="metric-val" :class="getCpuColor(stats.cpu_load)">{{ stats.cpu_load ? stats.cpu_load.toFixed(2) : '0.00' }}</span>
        </div>
        <div class="progress-bar">
          <div class="progress-fill" :style="{ width: Math.min((stats.cpu_load || 0) * 25, 100) + '%', background: getCpuBarColor(stats.cpu_load) }"></div>
        </div>
        <div class="metric-sub">{{ stats.cpu_model || '标准 x86/ARM 处理器' }}</div>
      </div>

      <!-- RAM -->
      <div class="metric-card">
        <div class="metric-head">
          <span class="metric-label">物理内存占用</span>
          <span class="metric-val" :class="getMemColor(stats.mem_usage_pct)">{{ stats.mem_usage_pct ? stats.mem_usage_pct.toFixed(1) : '0' }}%</span>
        </div>
        <div class="progress-bar">
          <div class="progress-fill" :style="{ width: (stats.mem_usage_pct || 0) + '%', background: getMemBarColor(stats.mem_usage_pct) }"></div>
        </div>
        <div class="metric-sub">{{ stats.mem_used_mb || 0 }} MB / {{ stats.mem_total_mb || 0 }} MB</div>
      </div>

      <!-- Disk -->
      <div class="metric-card">
        <div class="metric-head">
          <span class="metric-label">数据存储空间</span>
          <span class="metric-val" :class="getDiskColor(stats.disk_usage_pct)">{{ stats.disk_usage_pct ? stats.disk_usage_pct.toFixed(1) : '0' }}%</span>
        </div>
        <div class="progress-bar">
          <div class="progress-fill" :style="{ width: (stats.disk_usage_pct || 0) + '%', background: getDiskBarColor(stats.disk_usage_pct) }"></div>
        </div>
        <div class="metric-sub">剩余 {{ stats.disk_free_gb ? stats.disk_free_gb.toFixed(1) : '0' }} GB / 总量 {{ stats.disk_total_gb ? stats.disk_total_gb.toFixed(1) : '0' }} GB</div>
      </div>

      <!-- Bandwidth -->
      <div class="metric-card">
        <div class="metric-head">
          <span class="metric-label">视频流下行带宽</span>
          <span class="metric-val primary">{{ (stats.video_inbound_mbps || 0).toFixed(2) }} <span class="unit">Mbps</span></span>
        </div>
        <div class="progress-bar">
          <div class="progress-fill" :style="{ width: Math.min(((stats.video_inbound_mbps || 0) / (stats.max_video_inbound_mbps || 160)) * 100, 100) + '%', background: '#3b82f6' }"></div>
        </div>
        <div class="metric-sub">设计额定上限 160 Mbps (已载入 {{ stats.recording_cams || 0 }} 路录像)</div>
      </div>
    </div>

    <!-- Diagnostic Health Check Panel -->
    <div class="section-card">
      <div class="section-title-row">
        <div>
          <h3 class="section-title">四项核心功能自动化诊断</h3>
          <p class="section-sub">实时探测各摄像头物理 TCP 端口握手、MediaMTX 流引擎监听、录像盘写入测试及守护线程工作状态</p>
        </div>
        <div v-if="lastDiagTime" class="diag-time">
          上次体检时间: {{ lastDiagTime }}
        </div>
      </div>

      <div class="diag-list">
        <div v-for="(item, idx) in diagResults" :key="idx" class="diag-item" :class="'status-' + item.status">
          <div class="diag-icon-box">
            <svg v-if="item.status === 'pass'" viewBox="0 0 24 24" class="diag-icon success"><path fill="currentColor" d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 15l-5-5 1.41-1.41L10 14.17l7.59-7.59L19 8l-9 9z"/></svg>
            <svg v-else-if="item.status === 'warning'" viewBox="0 0 24 24" class="diag-icon warning"><path fill="currentColor" d="M1 21h22L12 2 1 21zm12-3h-2v-2h2v2zm0-4h-2v-4h2v4z"/></svg>
            <svg v-else viewBox="0 0 24 24" class="diag-icon danger"><path fill="currentColor" d="M12 2C6.47 2 2 6.48 2 12s4.47 10 10 10 10-4.48 10-10S17.53 2 12 2zm5 13.59L15.59 17 12 13.41 8.41 17 7 15.59 10.59 12 7 8.41 8.41 7 12 10.59 15.59 7 17 8.41 13.41 12 17 15.59z"/></svg>
          </div>
          <div class="diag-content">
            <div class="diag-top">
              <span class="diag-target">{{ item.target }}</span>
              <span class="badge" :class="'badge-' + item.status">{{ getStatusLabel(item.status) }}</span>
            </div>
            <div class="diag-msg">{{ item.message }}</div>
            <div v-if="item.detail" class="diag-detail">{{ item.detail }}</div>
          </div>
        </div>

        <div v-if="diagResults.length === 0" class="empty-diag">
          <p>尚未运行体检，点击上方“一键自动化健康体检”即刻开始测试各组件链路</p>
        </div>
      </div>
    </div>

    <!-- System Event Logs Viewer -->
    <div class="section-card">
      <div class="section-title-row">
        <div>
          <h3 class="section-title">系统实时运行与安全日志</h3>
          <p class="section-sub">记录守护进程启动、通道流接入异常、存储熔断告警与网络状态变迁</p>
        </div>
        <div class="log-controls">
          <div class="filter-group">
            <button 
              v-for="lvl in ['ALL', 'INFO', 'WARN', 'ERROR']" 
              :key="lvl" 
              class="filter-btn" 
              :class="{ active: currentLogLevel === lvl }"
              @click="setLogLevel(lvl)"
            >
              {{ lvl }}
            </button>
          </div>
          <button class="btn btn-sm btn-outline" :disabled="loadingLogs" @click="fetchLogs">
            刷新日志
          </button>
          <button class="btn btn-sm btn-secondary" @click="exportLogsText">
            导出日志
          </button>
        </div>
      </div>

      <div class="log-container">
        <table class="log-table" v-if="logs.length > 0">
          <thead>
            <tr>
              <th width="160">时间戳</th>
              <th width="90">级别</th>
              <th width="140">组件来源</th>
              <th>日志内容</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="log in logs" :key="log.id" :class="'row-lvl-' + (log.level || '').toLowerCase()">
              <td class="font-mono text-muted">{{ log.timestamp }}</td>
              <td>
                <span class="log-level-badge" :class="'lvl-' + (log.level || '').toLowerCase()">
                  {{ log.level }}
                </span>
              </td>
              <td class="font-mono text-source">{{ log.source }}</td>
              <td class="log-msg-cell">{{ log.message }}</td>
            </tr>
          </tbody>
        </table>
        <div v-else class="empty-log">
          暂无匹配日志记录
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import api from '@/api'

const loadingStats = ref(false)
const runningDiag = ref(false)
const loadingLogs = ref(false)

const stats = ref<any>({})
const diagResults = ref<any[]>([])
const lastDiagTime = ref('')
const logs = ref<any[]>([])
const currentLogLevel = ref('ALL')
let pollTimer: any = null

const fetchStats = async () => {
  loadingStats.value = true
  try {
    const res = await api.getSystemStats()
    if (res.data) {
      stats.value = res.data
    }
  } catch (err) {
    console.error('获取监控指标失败', err)
  } finally {
    loadingStats.value = false
  }
}

const runFullDiagnostics = async () => {
  runningDiag.value = true
  try {
    const res = await api.runDiagnostics()
    if (res.data) {
      diagResults.value = res.data.results || []
      lastDiagTime.value = new Date().toLocaleTimeString()
    }
  } catch (err) {
    alert('自动化体检执行失败，请检查系统后台服务')
  } finally {
    runningDiag.value = false
  }
}

const fetchLogs = async () => {
  loadingLogs.value = true
  try {
    const res = await api.getSystemLogs({ level: currentLogLevel.value, limit: 100 })
    if (res.data) {
      logs.value = res.data.logs || []
    }
  } catch (err) {
    console.error('拉取系统日志失败', err)
  } finally {
    loadingLogs.value = false
  }
}

const setLogLevel = (lvl: string) => {
  currentLogLevel.value = lvl
  fetchLogs()
}

const exportLogsText = () => {
  if (logs.value.length === 0) {
    alert('暂无日志可导出')
    return
  }
  const text = logs.value.map(l => `[${l.timestamp}] [${l.level}] [${l.source}] ${l.message}`).join('\n')
  const blob = new Blob([text], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `vms-system-logs-${new Date().toISOString().slice(0, 10)}.log`
  a.click()
  URL.revokeObjectURL(url)
}

const getStatusLabel = (s: string) => {
  if (s === 'pass') return '正常通行'
  if (s === 'warning') return '注意警告'
  return '故障异常'
}

const getCpuColor = (load: number) => {
  if (!load) return 'text-success'
  if (load < 1.5) return 'text-success'
  if (load < 3.0) return 'text-warning'
  return 'text-danger'
}
const getCpuBarColor = (load: number) => {
  if (!load || load < 1.5) return '#10b981'
  if (load < 3.0) return '#f59e0b'
  return '#ef4444'
}

const getMemColor = (pct: number) => {
  if (!pct || pct < 70) return 'text-success'
  if (pct < 85) return 'text-warning'
  return 'text-danger'
}
const getMemBarColor = (pct: number) => {
  if (!pct || pct < 70) return '#10b981'
  if (pct < 85) return '#f59e0b'
  return '#ef4444'
}

const getDiskColor = (pct: number) => {
  if (!pct || pct < 80) return 'text-success'
  if (pct < 90) return 'text-warning'
  return 'text-danger'
}
const getDiskBarColor = (pct: number) => {
  if (!pct || pct < 80) return '#10b981'
  if (pct < 90) return '#f59e0b'
  return '#ef4444'
}

onMounted(() => {
  fetchStats()
  fetchLogs()
  runFullDiagnostics()
  pollTimer = setInterval(fetchStats, 5000)
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<style scoped>
.diagnostics-settings {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.settings-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}
.settings-title {
  font-size: 20px;
  font-weight: 700;
  color: var(--color-text, #0f172a);
  margin: 0 0 6px 0;
}
.settings-desc {
  font-size: 13px;
  color: var(--color-text-muted, #64748b);
  margin: 0;
}
.header-actions {
  display: flex;
  gap: 10px;
}

.resource-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}
@media (max-width: 1024px) {
  .resource-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

.metric-card {
  background: var(--color-bg-card, #ffffff);
  border: 1px solid var(--color-border, #e2e8f0);
  border-radius: 8px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
}
.metric-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
}
.metric-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text-muted, #64748b);
}
.metric-val {
  font-size: 22px;
  font-weight: 700;
  font-family: monospace;
}
.metric-val .unit {
  font-size: 12px;
  font-weight: normal;
  color: var(--color-text-muted, #64748b);
}
.metric-val.primary {
  color: #3b82f6;
}
.progress-bar {
  width: 100%;
  height: 8px;
  background: var(--color-bg-secondary, #f1f5f9);
  border-radius: 4px;
  overflow: hidden;
}
.progress-fill {
  height: 100%;
  transition: width 0.4s ease, background 0.4s ease;
}
.metric-sub {
  font-size: 11px;
  color: var(--color-text-muted, #64748b);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.section-card {
  background: var(--color-bg-card, #ffffff);
  border: 1px solid var(--color-border, #e2e8f0);
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
}
.section-title-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--color-border, #e2e8f0);
}
.section-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text, #0f172a);
  margin: 0 0 4px 0;
}
.section-sub {
  font-size: 12px;
  color: var(--color-text-muted, #64748b);
  margin: 0;
}
.diag-time {
  font-size: 12px;
  color: var(--color-text-muted, #64748b);
  background: var(--color-bg-secondary, #f1f5f9);
  padding: 4px 10px;
  border-radius: 4px;
}

.diag-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.diag-item {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding: 14px 16px;
  border-radius: 6px;
  border: 1px solid var(--color-border, #e2e8f0);
  background: var(--color-bg, #f8fafc);
}
.diag-item.status-pass {
  border-color: #bbf7d0;
  background: #f0fdf4;
}
.diag-item.status-warning {
  border-color: #fed7aa;
  background: #fffbeb;
}
.diag-item.status-error {
  border-color: #fecaca;
  background: #fef2f2;
}
:root.dark .diag-item.status-pass {
  background: rgba(16, 185, 129, 0.08);
  border-color: rgba(16, 185, 129, 0.2);
}
:root.dark .diag-item.status-warning {
  background: rgba(245, 158, 11, 0.08);
  border-color: rgba(245, 158, 11, 0.2);
}
:root.dark .diag-item.status-error {
  background: rgba(239, 68, 68, 0.08);
  border-color: rgba(239, 68, 68, 0.2);
}

.diag-icon-box {
  flex-shrink: 0;
  margin-top: 2px;
}
.diag-icon {
  width: 22px;
  height: 22px;
}
.diag-icon.success { color: #10b981; }
.diag-icon.warning { color: #f59e0b; }
.diag-icon.danger { color: #ef4444; }

.diag-content {
  flex: 1;
}
.diag-top {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 4px;
}
.diag-target {
  font-size: 14px;
  font-weight: 600;
  color: var(--color-text, #0f172a);
}
.diag-msg {
  font-size: 13px;
  color: var(--color-text, #0f172a);
}
.diag-detail {
  font-size: 12px;
  color: var(--color-text-muted, #64748b);
  margin-top: 4px;
  font-family: monospace;
}

.badge {
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 4px;
  font-weight: 600;
}
.badge-pass { background: #dcfce7; color: #15803d; }
.badge-warning { background: #fef3c7; color: #b45309; }
.badge-error { background: #fee2e2; color: #b91c1c; }
:root.dark .badge-pass { background: #064e3b; color: #6ee7b7; }
:root.dark .badge-warning { background: #78350f; color: #fde68a; }
:root.dark .badge-error { background: #7f1d1d; color: #fca5a5; }

.log-controls {
  display: flex;
  align-items: center;
  gap: 10px;
}
.filter-group {
  display: flex;
  background: var(--color-bg-secondary, #f1f5f9);
  padding: 2px;
  border-radius: 6px;
}
.filter-btn {
  border: none;
  background: transparent;
  padding: 4px 10px;
  font-size: 11px;
  font-weight: 600;
  color: var(--color-text-muted, #64748b);
  cursor: pointer;
  border-radius: 4px;
  transition: all 0.2s;
}
.filter-btn.active {
  background: var(--color-bg-card, #ffffff);
  color: var(--color-primary, #3b82f6);
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
}

.log-container {
  max-height: 380px;
  overflow-y: auto;
  border: 1px solid var(--color-border, #e2e8f0);
  border-radius: 6px;
  background: var(--color-bg, #0f172a);
}
.log-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.log-table th {
  background: #1e293b;
  color: #94a3b8;
  text-align: left;
  padding: 8px 12px;
  font-weight: 600;
  position: sticky;
  top: 0;
  z-index: 1;
}
.log-table td {
  padding: 8px 12px;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
  color: #cbd5e1;
}
.row-lvl-error td {
  background: rgba(239, 68, 68, 0.08);
}
.row-lvl-warn td {
  background: rgba(245, 158, 11, 0.05);
}
.font-mono {
  font-family: monospace;
}
.text-source {
  color: #38bdf8;
}
.log-msg-cell {
  word-break: break-all;
}

.log-level-badge {
  font-size: 10px;
  font-weight: 700;
  padding: 2px 6px;
  border-radius: 3px;
  font-family: monospace;
}
.lvl-info { background: #0369a1; color: #bae6fd; }
.lvl-warn { background: #a16207; color: #fef08a; }
.lvl-error { background: #b91c1c; color: #fecaca; }

.empty-diag, .empty-log {
  text-align: center;
  padding: 30px;
  color: var(--color-text-muted, #64748b);
  font-size: 13px;
}

/* Button & generic */
.btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 16px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  border: 1px solid transparent;
  transition: all 0.2s;
}
.btn-sm {
  padding: 5px 10px;
  font-size: 12px;
}
.btn-primary {
  background: #3b82f6;
  color: #fff;
}
.btn-primary:hover {
  background: #2563eb;
}
.btn-outline {
  border-color: var(--color-border, #e2e8f0);
  background: transparent;
  color: var(--color-text, #0f172a);
}
.btn-outline:hover {
  background: var(--color-bg-secondary, #f1f5f9);
}
.btn-secondary {
  background: var(--color-bg-secondary, #e2e8f0);
  color: var(--color-text, #0f172a);
}
.icon {
  width: 16px;
  height: 16px;
}
.spin {
  animation: spin 1s linear infinite;
}
@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.text-success { color: #10b981; }
.text-warning { color: #f59e0b; }
.text-danger { color: #ef4444; }
</style>
