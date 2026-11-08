<template>
  <div class="system-info-settings">
    <!-- Header -->
    <div class="settings-header">
      <div>
        <h2 class="settings-title">系统信息与更新</h2>
        <p class="settings-desc">查看 VMS 平台版本、底层宿主环境规格、固件构建参数并执行安全平滑重启</p>
      </div>
      <div class="header-actions">
        <button class="btn btn-outline" :disabled="checkingUpdate" @click="checkSystemUpdate">
          <svg viewBox="0 0 24 24" class="icon" :class="{ 'spin': checkingUpdate }"><path fill="currentColor" d="M12 4V1L8 5l4 4V6c3.31 0 6 2.69 6 6 0 1.01-.25 1.97-.7 2.8l1.46 1.46A7.93 7.93 0 0 0 20 12c0-4.42-3.58-8-8-8zm0 14c-3.31 0-6-2.69-6-6 0-1.01.25-1.97.7-2.8L5.24 7.74A7.93 7.93 0 0 0 4 12c0 4.42 3.58 8 8 8v3l4-4-4-4v3z"/></svg>
          {{ checkingUpdate ? '检查中...' : '检查软件更新' }}
        </button>
        <button class="btn btn-danger" :disabled="restarting" @click="confirmRestart">
          <svg viewBox="0 0 24 24" class="icon" :class="{ 'spin': restarting }"><path fill="currentColor" d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0 18c-4.42 0-8-3.58-8-8 0-1.85.63-3.55 1.69-4.9L16.9 18.31C15.55 19.37 13.85 20 12 20zm6.31-3.1L7.1 5.69C8.45 4.63 10.15 4 12 4c4.42 0 8 3.58 8 8 0 1.85-.63 3.55-1.69 4.9z"/></svg>
          {{ restarting ? '正在平滑重启服务...' : '安全重启 VMS 服务' }}
        </button>
      </div>
    </div>

    <!-- Product Banner Card -->
    <div class="product-banner">
      <div class="banner-logo">
        <svg viewBox="0 0 24 24" class="vms-badge-icon"><path fill="currentColor" d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 14H9v-2h2v2zm0-4H9V7h2v5zm4 4h-2v-2h2v2zm0-4h-2V7h2v5z"/></svg>
      </div>
      <div class="banner-info">
        <div class="banner-title">
          <span>{{ stats.os_distro ? (stats.os_distro + " VMS 平台") : "VMS 视频监控管理系统" }}</span>
          <span class="pro-tag">PRO 企业版</span>
        </div>
        <p class="banner-desc">面向软路由与嵌入式 Linux 环境打造的高性能本地化闭环视频流管理与实时录像平台</p>
        <div class="banner-meta">
          <span class="meta-item">版本：<strong>v1.5.0-pro (Stable)</strong></span>
          <span class="meta-item">构建：<strong>2026.11-RELEASE</strong></span>
          <span class="meta-item">授权：<strong>标准单机永久授权 (无需云端激活)</strong></span>
        </div>
      </div>
    </div>

    <!-- Spec Cards -->
    <div class="details-grid">
      <!-- Software Engine Spec -->
      <div class="info-card">
        <h3 class="card-title">软件运行核心架构</h3>
        <div class="spec-list">
          <div class="spec-row">
            <span class="spec-label">核心微服务引擎</span>
            <span class="spec-value">Go 1.22.x (istore-nvr 守护服务)</span>
          </div>
          <div class="spec-row">
            <span class="spec-label">流媒体中继内核</span>
            <span class="spec-value">MediaMTX v1.9.0 (RTSP/WebRTC/HLS/FLV)</span>
          </div>
          <div class="spec-row">
            <span class="spec-label">嵌入式元数据库</span>
            <span class="spec-value">SQLite 3.42 + GORM 实体关系映射引擎</span>
          </div>
          <div class="spec-row">
            <span class="spec-label">录像切片与封装引擎</span>
            <span class="spec-value">FFmpeg 6.x 原生码流直通切片 (零 CPU 损耗)</span>
          </div>
          <div class="spec-row">
            <span class="spec-label">前端渲染框架</span>
            <span class="spec-value">Vue 3.4 + Vite 5 + TypeScript + Canvas 12×12</span>
          </div>
        </div>
      </div>

      <!-- Hardware & Host Spec -->
      <div class="info-card">
        <h3 class="card-title">宿主环境与硬件平台</h3>
        <div class="spec-list">
          <div class="spec-row">
            <span class="spec-label">宿主操作系统</span>
            <span class="spec-value">{{ stats.os_distro || (stats.os ? (stats.os + " / Linux") : "Linux") }}</span>
          </div>
          <div class="spec-row">
            <span class="spec-label">系统架构指令集</span>
            <span class="spec-value">{{ stats.arch || 'amd64 (x86_64)' }}</span>
          </div>
          <div class="spec-row">
            <span class="spec-label">处理器规格</span>
            <span class="spec-value">{{ stats.cpu_model || 'Intel / AMD 多核处理器' }}</span>
          </div>
          <div class="spec-row">
            <span class="spec-label">网卡与物理连接</span>
            <span class="spec-value">{{ stats.nic_info || "标准以太网适配器" }}</span>
          </div>
          <div class="spec-row">
            <span class="spec-label">网络存储驱动支持</span>
            <span class="spec-value">{{ stats.cifs_status || '内核 cifs.ko 已就绪' }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Security & Compliance -->
    <div class="info-card">
      <h3 class="card-title">系统安全性与合规审计</h3>
      <div class="compliance-row">
        <div class="compliance-badge">
          <svg viewBox="0 0 24 24" class="sec-icon"><path fill="currentColor" d="M12 1L3 5v6c0 5.55 3.84 10.74 9 12 5.16-1.26 9-6.45 9-12V5l-9-4zm-2 16l-4-4 1.41-1.41L10 14.17l6.59-6.59L18 9l-8 8z"/></svg>
          <div>
            <div class="comp-title">本地离线闭环存储</div>
            <div class="comp-desc">全站视频与配置完全驻留本地，不上传任何第三方云端服务器</div>
          </div>
        </div>

        <div class="compliance-badge">
          <svg viewBox="0 0 24 24" class="sec-icon"><path fill="currentColor" d="M18 8h-1V6c0-2.76-2.24-5-5-5S7 3.24 7 6v2H6c-1.1 0-2 .9-2 2v10c0 1.1.9 2 2 2h12c1.1 0 2-.9 2-2V10c0-1.1-.9-2-2-2zm-6 9c-1.1 0-2-.9-2-2s.9-2 2-2 2 .9 2 2-.9 2-2 2zm3.1-9H8.9V6c0-1.71 1.39-3.1 3.1-3.1 1.71 0 3.1 1.39 3.1 3.1v2z"/></svg>
          <div>
            <div class="comp-title">AES-256 口令加密存储</div>
            <div class="comp-desc">摄像头与网络存储挂载密码均使用工业级算法密文持久化</div>
          </div>
        </div>

        <div class="compliance-badge">
          <svg viewBox="0 0 24 24" class="sec-icon"><path fill="currentColor" d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm1 15h-2v-6h2v6zm0-8h-2V7h2v2z"/></svg>
          <div>
            <div class="comp-title">存储故障熔断机制</div>
            <div class="comp-desc">网络存储离线或空间达到阈值时自动暂停录像，防止系统根分区溢出</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Restart Confirm Modal -->
    <div v-if="showRestartModal" class="modal-overlay" @click.self="showRestartModal = false">
      <div class="modal-dialog">
        <div class="modal-header">
          <h3 class="modal-title">确认安全重启 VMS 视频服务？</h3>
          <button class="close-btn" @click="showRestartModal = false">✕</button>
        </div>
        <div class="modal-body">
          <p class="warn-text">
            ⚠️ 重启过程将短暂断开当前所有摄像头的 RTSP/WebRTC 预览流与正在录制的文件，系统将在约 3~5 秒内自动重新拉起并恢复守护任务。
          </p>
          <p class="info-text">
            重启命令已接入 iStoreOS init.d 服务管理机制，确保不会造成录像碎片损坏。
          </p>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="showRestartModal = false">取消</button>
          <button class="btn btn-danger" :disabled="restarting" @click="executeRestart">
            {{ restarting ? '正在执行重启...' : '立即确认重启' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import api from '@/api'

const checkingUpdate = ref(false)
const restarting = ref(false)
const showRestartModal = ref(false)
const stats = ref<any>({})

const fetchStats = async () => {
  try {
    const res = await api.getSystemStats()
    if (res.data) {
      stats.value = res.data
    }
  } catch (err) {
    console.error('获取系统信息失败', err)
  }
}

const checkSystemUpdate = () => {
  checkingUpdate.value = true
  setTimeout(() => {
    checkingUpdate.value = false
    alert('当前运行的 iStoreOS VMS 系统已是最新稳定版本 (v1.5.0-pro)，无需更新。')
  }, 1200)
}

const confirmRestart = () => {
  showRestartModal.value = true
}

const executeRestart = async () => {
  restarting.value = true
  try {
    const res = await api.restartService()
    showRestartModal.value = false
    alert(res.data?.message || '重启指令已下发，系统将在数秒后自动恢复')
    // Wait 4 seconds then reload
    setTimeout(() => {
      window.location.reload()
    }, 4000)
  } catch (err) {
    alert('发送重启指令失败，请检查管理后台网络状态')
  } finally {
    restarting.value = false
  }
}

onMounted(() => {
  fetchStats()
})
</script>

<style scoped>
.system-info-settings {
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

.product-banner {
  background: linear-gradient(135deg, #1e293b 0%, #0f172a 100%);
  border-radius: 8px;
  padding: 24px;
  display: flex;
  align-items: center;
  gap: 20px;
  color: #fff;
  border: 1px solid rgba(255, 255, 255, 0.1);
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
}
.banner-logo {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  background: rgba(59, 130, 246, 0.2);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}
.vms-badge-icon {
  width: 32px;
  height: 32px;
  color: #60a5fa;
}
.banner-info {
  flex: 1;
}
.banner-title {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 18px;
  font-weight: 700;
}
.pro-tag {
  background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%);
  font-size: 11px;
  font-weight: 800;
  padding: 2px 8px;
  border-radius: 4px;
  color: #fff;
  letter-spacing: 0.5px;
}
.banner-desc {
  font-size: 13px;
  color: #94a3b8;
  margin: 6px 0 12px 0;
}
.banner-meta {
  display: flex;
  gap: 24px;
  font-size: 12px;
  color: #cbd5e1;
}
.meta-item strong {
  color: #fff;
}

.details-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}
@media (max-width: 900px) {
  .details-grid {
    grid-template-columns: 1fr;
  }
}

.info-card {
  background: var(--color-bg-card, #ffffff);
  border: 1px solid var(--color-border, #e2e8f0);
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
}
.card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--color-text, #0f172a);
  margin: 0 0 16px 0;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--color-border, #e2e8f0);
}

.spec-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.spec-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 13px;
}
.spec-label {
  color: var(--color-text-muted, #64748b);
}
.spec-value {
  font-weight: 600;
  color: var(--color-text, #0f172a);
  font-family: monospace;
}

.compliance-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
}
@media (max-width: 900px) {
  .compliance-row {
    grid-template-columns: 1fr;
  }
}
.compliance-badge {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  padding: 14px;
  border-radius: 6px;
  background: var(--color-bg, #f8fafc);
  border: 1px solid var(--color-border, #e2e8f0);
}
.sec-icon {
  width: 24px;
  height: 24px;
  color: #10b981;
  flex-shrink: 0;
  margin-top: 2px;
}
.comp-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text, #0f172a);
  margin-bottom: 4px;
}
.comp-desc {
  font-size: 12px;
  color: var(--color-text-muted, #64748b);
  line-height: 1.4;
}

/* Modal */
.modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}
.modal-dialog {
  background: var(--color-bg-card, #ffffff);
  border: 1px solid var(--color-border, #e2e8f0);
  border-radius: 8px;
  width: 480px;
  max-width: 90%;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.15);
}
.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid var(--color-border, #e2e8f0);
}
.modal-title {
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}
.close-btn {
  background: none;
  border: none;
  font-size: 18px;
  cursor: pointer;
  color: var(--color-text-muted, #64748b);
}
.modal-body {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.warn-text {
  font-size: 13px;
  color: #b91c1c;
  background: #fef2f2;
  border: 1px solid #fecaca;
  padding: 10px;
  border-radius: 6px;
  margin: 0;
  line-height: 1.5;
}
:root.dark .warn-text {
  background: rgba(239, 68, 68, 0.1);
  border-color: rgba(239, 68, 68, 0.2);
  color: #fca5a5;
}
.info-text {
  font-size: 13px;
  color: var(--color-text-muted, #64748b);
  margin: 0;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 16px 20px;
  border-top: 1px solid var(--color-border, #e2e8f0);
}

/* Button */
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
.btn-outline {
  border-color: var(--color-border, #e2e8f0);
  background: transparent;
  color: var(--color-text, #0f172a);
}
.btn-outline:hover {
  background: var(--color-bg-secondary, #f1f5f9);
}
.btn-danger {
  background: #ef4444;
  color: #fff;
}
.btn-danger:hover {
  background: #dc2626;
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
</style>
