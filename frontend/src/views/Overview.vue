<template>
  <div class="overview-container">
    <!-- 顶部状态卡片 -->
    <el-row :gutter="12" class="stats-row">
      <el-col :xs="12" :sm="12" :md="6" class="stat-col">
        <el-card shadow="never" class="stat-card">
          <div class="stat-header">
            <span class="stat-title">摄像头管理</span>
            <el-icon color="#3b82f6" :size="20"><VideoCamera /></el-icon>
          </div>
          <div class="stat-value">{{ stats.online_cameras }} <span class="stat-sub">/ {{ stats.total_cameras }} 在线</span></div>
          <div class="stat-footer">
            <span class="online-tag">● 在线: {{ stats.online_cameras }}</span>
            <span class="offline-tag">● 离线: {{ stats.total_cameras - stats.online_cameras }}</span>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="12" :sm="12" :md="6" class="stat-col">
        <el-card shadow="never" class="stat-card">
          <div class="stat-header">
            <span class="stat-title">录像任务</span>
            <el-icon color="#ef4444" :size="20"><Film /></el-icon>
          </div>
          <div class="stat-value text-red">{{ stats.recording_cams }} <span class="stat-sub">路正在录制</span></div>
          <div class="stat-footer">
            <span v-if="stats.global_record" class="rec-badge"><span class="rec-dot"></span> 全局录像中</span>
            <el-tag v-else size="small" type="info">全局已暂停</el-tag>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="12" :sm="12" :md="6" class="stat-col">
        <el-card shadow="never" class="stat-card">
          <div class="stat-header">
            <span class="stat-title">软路由硬件负载</span>
            <el-icon color="#10b981" :size="20"><Cpu /></el-icon>
          </div>
          <div class="stat-value">{{ stats.cpu_load.toFixed(2) }} <span class="stat-sub">CPU 负载</span></div>
          <div class="stat-footer">
            <span>内存: {{ stats.mem_usage_pct.toFixed(1) }}% ({{ stats.mem_used_mb }}MB)</span>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="12" :sm="12" :md="6" class="stat-col">
        <el-card shadow="never" class="stat-card">
          <div class="stat-header">
            <span class="stat-title">存储数据盘</span>
            <el-icon color="#f59e0b" :size="20"><Coin /></el-icon>
          </div>
          <div class="stat-value">{{ stats.disk_free_gb.toFixed(1) }} <span class="stat-sub">GB 可用</span></div>
          <div class="stat-footer">
            <span>总计 {{ stats.disk_total_gb.toFixed(1) }} GB ({{ stats.disk_usage_pct.toFixed(1) }}%)</span>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 快捷预览与近期状态 -->
    <el-row :gutter="12" class="mt-16">
      <el-col :xs="24" :sm="24" :md="16" class="panel-col">
        <el-card shadow="never">
          <template #header>
            <div class="card-header-flex">
              <span>快捷监控概览 (前 4 路)</span>
              <el-button type="primary" link @click="$router.push('/live')">完整多画面 &gt;</el-button>
            </div>
          </template>
          <div class="quick-grid">
            <div v-for="cam in quickCameras" :key="cam.id" class="quick-item" @click="$router.push('/live')">
              <div class="quick-header">
                <span class="cam-title">{{ cam.name }} ({{ cam.ip }})</span>
                <span v-if="cam.is_recording" class="rec-badge"><span class="rec-dot"></span> REC</span>
              </div>
              <div class="screen-box">
                <el-icon :size="40" color="#475569"><VideoCamera /></el-icon>
                <div class="screen-tip">点击进入实时画面</div>
              </div>
            </div>
            <div v-if="quickCameras.length === 0" class="empty-tip">
              暂未添加摄像头，请前往【摄像头与网段接入】添加或扫描设备
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="24" :md="8" class="panel-col">
        <el-card shadow="never">
          <template #header>
            <span>系统信息与存储策略</span>
          </template>
          <div class="info-list">
            <div class="info-item">
              <span class="info-k">设备型号：</span>
              <span class="info-v" :title="stats.device_model || stats.cpu_model">
                {{ stats.device_model && stats.device_model !== stats.cpu_model ? stats.device_model : (stats.cpu_model || '通用硬件平台') }}
              </span>
            </div>
            <div class="info-item" v-if="stats.cpu_model && stats.device_model && stats.device_model !== stats.cpu_model">
              <span class="info-k">处理器规格：</span>
              <span class="info-v">{{ stats.cpu_model }}</span>
            </div>
            <div class="info-item">
              <span class="info-k">网卡规格：</span>
              <span class="info-v">{{ stats.nic_info || '标准物理网卡' }}</span>
            </div>
            <div class="info-item">
              <span class="info-k">网络存储：</span>
              <span class="info-v">{{ stats.cifs_status || '内核 SMB/CIFS 模块已加载' }}</span>
            </div>
            <div class="info-item">
              <span class="info-k">码流录制策略：</span>
              <span class="info-v">{{ stats.record_strategy || '原始码流直通复制 (零重编码)' }}</span>
            </div>
            <div class="info-item">
              <span class="info-k">防误写安全机制：</span>
              <span class="info-v text-green">{{ stats.guard_status || '已启用挂载点熔断保护与空间循环回收' }}</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import api from '../api'

const stats = ref({
  os: 'linux',
  arch: 'amd64',
  cpu_load: 0.25,
  mem_total_mb: 7977,
  mem_used_mb: 298,
  mem_free_mb: 7551,
  mem_usage_pct: 3.7,
  disk_total_gb: 114.5,
  disk_free_gb: 108.6,
  disk_usage_pct: 2.1,
  total_cameras: 0,
  online_cameras: 0,
  recording_cams: 0,
  global_record: true,
  device_model: '',
  cpu_model: '',
  nic_info: '',
  cifs_status: '',
  record_strategy: '原始码流直通复制 (零重编码)',
  guard_status: '已启用挂载点熔断保护与空间循环回收',
})

const quickCameras = ref<any[]>([])
let pollTimer: any = null

const loadStats = async () => {
  try {
    const res: any = await api.getSystemStats()
    if (res.code === 0) {
      stats.value = res.data
    }
  } catch (e) {
    console.error(e)
  }
}

const loadCameras = async () => {
  try {
    const res: any = await api.getCameras()
    if (res.code === 0) {
      quickCameras.value = res.data.slice(0, 4)
    }
  } catch (e) {
    console.error(e)
  }
}

onMounted(() => {
  loadStats()
  loadCameras()
  pollTimer = setInterval(() => {
    loadStats()
  }, 5000)
})

onUnmounted(() => {
  if (pollTimer) clearInterval(pollTimer)
})
</script>

<style scoped>
.stats-row {
  margin-bottom: 4px;
}

.stat-col {
  margin-bottom: 12px;
}

.panel-col {
  margin-bottom: 12px;
}

.stat-card {
  border-radius: 8px;
  height: 100%;
}

.stat-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.stat-title {
  font-size: 13px;
  color: var(--text-muted);
}

.stat-value {
  font-size: 26px;
  font-weight: bold;
  margin: 10px 0 6px 0;
  color: var(--text-main);
}

.text-red {
  color: #f87171;
}

.text-green {
  color: #34d399;
}

.stat-sub {
  font-size: 13px;
  color: var(--text-muted);
  font-weight: normal;
}

.stat-footer {
  font-size: 12px;
  color: var(--text-muted);
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.online-tag {
  color: #10b981;
}

.offline-tag {
  color: #ef4444;
}

.mt-16 {
  margin-top: 4px;
}

.card-header-flex {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.quick-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
}

.quick-item {
  background-color: var(--card-inner-bg);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  overflow: hidden;
  cursor: pointer;
}

.quick-header {
  padding: 8px 12px;
  background-color: var(--panel-header);
  color: var(--text-main);
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
  gap: 6px;
}

.cam-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.screen-box {
  height: 130px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  background-color: #020617;
  color: #475569;
}

.screen-tip {
  font-size: 11px;
  margin-top: 6px;
}

.empty-tip {
  grid-column: span 2;
  text-align: center;
  padding: 40px 16px;
  color: var(--text-muted);
  font-size: 13px;
}

.info-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.info-item {
  display: flex;
  justify-content: space-between;
  font-size: 13px;
  border-bottom: 1px solid var(--border-color);
  padding-bottom: 8px;
  gap: 8px;
}

.info-k {
  color: var(--text-muted);
  flex-shrink: 0;
}

.info-v {
  color: var(--text-main);
  font-weight: 500;
  text-align: right;
}

@media (max-width: 768px) {
  .stat-value {
    font-size: 20px;
    margin: 6px 0 4px 0;
  }

  .stat-sub {
    font-size: 11px;
  }

  .stat-footer {
    font-size: 11px;
    gap: 6px;
  }

  .quick-grid {
    grid-template-columns: 1fr;
    gap: 10px;
  }

  .empty-tip {
    grid-column: span 1;
  }

  .screen-box {
    height: 110px;
  }
}
</style>
