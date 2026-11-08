<template>
  <el-container class="app-layout">
    <!-- 顶部导航 -->
    <el-header height="56px" class="header-bar">
      <div class="header-left">
        <el-icon :size="22" color="#3b82f6"><VideoCameraFilled /></el-icon>
        <span class="logo-title">NVR 摄像头管理系统</span>
        <el-tag type="info" size="small" class="node-badge">软路由节点: {{ hostNode }}</el-tag>
      </div>

      <div class="header-right">
        <!-- 全局录像总开关 (第7.1节需求) -->
        <div class="global-record-control">
          <span class="switch-label">全局录像：</span>
          <el-switch
            v-model="globalRecord"
            active-color="#ef4444"
            inactive-color="#475569"
            active-text="开"
            inactive-text="关"
            inline-prompt
            :loading="recordSwitchLoading"
            @change="handleGlobalRecordToggle"
          />
        </div>

        <el-divider direction="vertical" class="header-divider" />
        <div class="status-summary">
          <span class="rec-badge" v-if="globalRecord">
            <span class="rec-dot"></span>
            <span class="rec-text-full">REC 录像正常</span>
            <span class="rec-text-short">REC</span>
          </span>
          <el-tag v-else type="warning" size="small">
            <span class="rec-text-full">录像已暂停</span>
            <span class="rec-text-short">暂停</span>
          </el-tag>
        </div>

        <el-divider direction="vertical" class="header-divider" />
        <!-- 视频流实时上下行流量监控胶囊 (160Mbps 输入上限) -->
        <el-tooltip placement="bottom">
          <template #content>
            <div style="font-size: 12px; line-height: 1.6;">
              <div><strong>网络视频流实时上下行吞吐量：</strong></div>
              <div>• 视频流输入 (下行): {{ videoInbound.toFixed(1) }} Mbps / 160.0 Mbps (额定上限)</div>
              <div>• 输入带宽利用率: {{ videoInboundUsage.toFixed(1) }}% (支持最高 16 路输入)</div>
              <div>• 视频流输出 (上行): {{ videoOutbound.toFixed(1) }} Mbps (实时监视与回放)</div>
            </div>
          </template>
          <div class="stream-traffic-pill">
            <span class="pill-traffic-item rx" title="视频输入带宽">
              <el-icon :size="12"><Bottom /></el-icon>
              <span>{{ videoInbound.toFixed(1) }}M</span>
            </span>
            <span class="pill-traffic-divider">/</span>
            <span class="pill-traffic-item tx" title="视频输出带宽">
              <el-icon :size="12"><Top /></el-icon>
              <span>{{ videoOutbound.toFixed(1) }}M</span>
            </span>
            <span class="pill-traffic-cap">/ 160M</span>
          </div>
        </el-tooltip>

        <el-divider direction="vertical" class="header-divider" />
        <!-- 深色/浅色背景切换模块 -->
        <div class="theme-toggle-control">
          <el-tooltip :content="isDark ? '当前为深色模式，点击切换为浅色' : '当前为浅色模式，点击切换为深色'" placement="bottom">
            <button class="theme-btn" type="button" @click="toggleTheme" :title="isDark ? '切换到浅色模式' : '切换到深色模式'">
              <el-icon :size="16" class="theme-icon">
                <Sunny v-if="isDark" />
                <Moon v-else />
              </el-icon>
              <span class="theme-btn-text">{{ isDark ? '深色' : '浅色' }}</span>
            </button>
          </el-tooltip>
        </div>
      </div>
    </el-header>

    <el-container class="body-container">
      <!-- 左侧主菜单 (桌面端显示) -->
      <el-aside width="220px" class="side-nav">
        <el-menu :default-active="$route.path" router class="nvr-menu">
          <el-menu-item-group title="监控中心">
            <el-menu-item index="/">
              <el-icon><DataBoard /></el-icon>
              <span>系统总览</span>
            </el-menu-item>
            <el-menu-item index="/live">
              <el-icon><VideoCamera /></el-icon>
              <span>实时视频预览</span>
            </el-menu-item>
          </el-menu-item-group>

          <el-menu-item-group title="设备与网络">
            <el-menu-item index="/cameras">
              <el-icon><Connection /></el-icon>
              <span>摄像头与网段接入</span>
            </el-menu-item>
          </el-menu-item-group>

          <el-menu-item-group title="录像与存储">
            <el-menu-item index="/playback">
              <el-icon><Film /></el-icon>
              <span>录像管理与多模式回放</span>
            </el-menu-item>
            <el-menu-item index="/storage">
              <el-icon><Coin /></el-icon>
              <span>网络与本地存储 (SMB)</span>
            </el-menu-item>
          </el-menu-item-group>

          <el-menu-item-group title="系统管理">
            <el-menu-item index="/settings">
              <el-icon><Setting /></el-icon>
              <span>系统设置</span>
            </el-menu-item>
          </el-menu-item-group>
        </el-menu>
      </el-aside>

      <!-- 主视图区域 -->
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>

    <!-- 移动端底部快捷导航栏 (<= 768px 显示) -->
    <nav class="mobile-bottom-nav">
      <router-link to="/" class="mobile-nav-item" :class="{ active: $route.path === '/' }">
        <el-icon :size="20"><DataBoard /></el-icon>
        <span>总览</span>
      </router-link>
      <router-link to="/live" class="mobile-nav-item" :class="{ active: $route.path === '/live' }">
        <el-icon :size="20"><VideoCamera /></el-icon>
        <span>实时监控</span>
      </router-link>
      <router-link to="/cameras" class="mobile-nav-item" :class="{ active: $route.path === '/cameras' }">
        <el-icon :size="20"><Connection /></el-icon>
        <span>摄像头</span>
      </router-link>
      <router-link to="/playback" class="mobile-nav-item" :class="{ active: $route.path === '/playback' }">
        <el-icon :size="20"><Film /></el-icon>
        <span>录像回放</span>
      </router-link>
      <router-link to="/storage" class="mobile-nav-item" :class="{ active: $route.path === '/storage' }">
        <el-icon :size="20"><Coin /></el-icon>
        <span>存储设置</span>
      </router-link>
      <router-link to="/settings" class="mobile-nav-item" :class="{ active: $route.path === '/settings' }">
        <el-icon :size="20"><Setting /></el-icon>
        <span>系统设置</span>
      </router-link>
    </nav>
  </el-container>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from './api'

const globalRecord = ref(true)
const recordSwitchLoading = ref(false)
const hostNode = ref(window.location.hostname || '软路由')
const isDark = ref(true)
const videoInbound = ref(0.0)
const videoOutbound = ref(0.0)
const videoInboundUsage = ref(0.0)
let trafficTimer: any = null

const loadTrafficStats = async () => {
  try {
    const res: any = await api.getSystemStats()
    if (res.code === 0 && res.data) {
      videoInbound.value = res.data.video_inbound_mbps || 0.0
      videoOutbound.value = res.data.video_outbound_mbps || 0.0
      videoInboundUsage.value = res.data.video_inbound_usage_pct || 0.0
    }
  } catch (e) {
    // 轮询静默
  }
}

const syncTheme = () => {
  try {
    const saved = localStorage.getItem('nvr-theme')
    if (saved === 'light') {
      isDark.value = false
      document.documentElement.classList.remove('dark')
      document.documentElement.classList.add('light')
    } else {
      isDark.value = true
      document.documentElement.classList.add('dark')
      document.documentElement.classList.remove('light')
    }
  } catch (e) {
    console.error('读取主题设置失败', e)
  }
}

const toggleTheme = () => {
  isDark.value = !isDark.value
  if (isDark.value) {
    document.documentElement.classList.add('dark')
    document.documentElement.classList.remove('light')
    localStorage.setItem('nvr-theme', 'dark')
    ElMessage.success('已切换为深色监控模式')
  } else {
    document.documentElement.classList.remove('dark')
    document.documentElement.classList.add('light')
    localStorage.setItem('nvr-theme', 'light')
    ElMessage.success('已切换为浅色办公模式')
  }
}

const loadGlobalSwitch = async () => {
  try {
    const res: any = await api.getGlobalRecord()
    if (res.code === 0) {
      globalRecord.value = res.enabled
    }
  } catch (e: any) {
    console.error('获取全局录像状态失败', e)
  }
}

const handleGlobalRecordToggle = (val: boolean) => {
  const actionText = val ? '开启' : '关闭'
  ElMessageBox.confirm(
    `确定要${actionText}【全局录像】功能吗？${val ? '开启后符合独立开关的摄像头将继续录制。' : '关闭后所有录像任务将立即正常收尾并停止写入，但不影响实时预览。'}`,
    '系统全局录像开关提示',
    {
      confirmButtonText: '确定变更',
      cancelButtonText: '取消',
      type: val ? 'warning' : 'info',
    }
  ).then(async () => {
    recordSwitchLoading.value = true
    try {
      await api.setGlobalRecord(val)
      ElMessage.success(`已成功${actionText}全局录像功能`)
    } catch (e: any) {
      globalRecord.value = !val
      ElMessage.error(e.message)
    } finally {
      recordSwitchLoading.value = false
    }
  }).catch(() => {
    globalRecord.value = !val
  })
}

onMounted(() => {
  syncTheme()
  loadGlobalSwitch()
  loadTrafficStats()
  trafficTimer = setInterval(loadTrafficStats, 3000)
})

onUnmounted(() => {
  if (trafficTimer) clearInterval(trafficTimer)
})
</script>

<style scoped>
.app-layout {
  min-height: 100vh;
  background-color: var(--bg-color);
  display: flex;
  flex-direction: column;
}

.header-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 20px;
  background-color: var(--panel-bg);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.logo-title {
  font-size: 16px;
  font-weight: bold;
  letter-spacing: 0.5px;
  color: var(--text-main);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  transition: color 0.25s ease;
}

.node-badge {
  background-color: var(--card-inner-bg);
  border-color: var(--border-color);
  color: var(--text-muted);
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-shrink: 0;
}

.global-record-control {
  display: flex;
  align-items: center;
  gap: 6px;
}

.switch-label {
  font-size: 13px;
  color: var(--text-main);
  transition: color 0.25s ease;
}

.rec-text-short {
  display: none;
}

.stream-traffic-pill {
  display: flex;
  align-items: center;
  gap: 4px;
  background: var(--card-inner-bg);
  border: 1px solid var(--border-color);
  padding: 4px 8px;
  border-radius: 6px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
  cursor: pointer;
  user-select: none;
  transition: all 0.2s ease;
}

.stream-traffic-pill:hover {
  border-color: #3b82f6;
}

.pill-traffic-item {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  font-weight: 600;
}

.pill-traffic-item.rx {
  color: #3b82f6;
}

.pill-traffic-item.tx {
  color: #10b981;
}

.pill-traffic-divider {
  color: var(--text-muted);
  opacity: 0.6;
}

.pill-traffic-cap {
  color: var(--text-muted);
  font-size: 10px;
}

.theme-toggle-control {
  display: flex;
  align-items: center;
}

.theme-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 10px;
  border-radius: 6px;
  background: var(--card-inner-bg);
  border: 1px solid var(--border-color);
  color: var(--text-main);
  cursor: pointer;
  font-size: 12px;
  font-weight: 500;
  transition: all 0.2s ease;
  user-select: none;
}

.theme-btn:hover {
  border-color: #3b82f6;
  color: #3b82f6;
  background: var(--menu-hover-bg);
}

.theme-icon {
  font-size: 15px;
}

.body-container {
  flex: 1;
  min-height: 0;
}

.side-nav {
  background-color: var(--aside-bg);
  border-right: 1px solid var(--border-color);
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.main-content {
  padding: 18px;
  background-color: var(--main-bg);
  overflow-y: auto;
  height: calc(100vh - 56px);
  transition: background-color 0.25s ease;
}

/* 移动端底部导航默认隐藏 */
.mobile-bottom-nav {
  display: none;
}

@media (max-width: 768px) {
  .header-bar {
    height: 48px !important;
    padding: 0 12px;
  }

  .logo-title {
    font-size: 14px;
  }

  .node-badge,
  .switch-label,
  .header-divider,
  .rec-text-full,
  .theme-btn-text,
  .pill-traffic-cap {
    display: none !important;
  }

  .stream-traffic-pill {
    padding: 3px 5px;
    font-size: 10px;
  }

  .theme-btn {
    padding: 5px 6px;
  }

  .rec-text-short {
    display: inline;
  }

  .header-right {
    gap: 8px;
  }

  .side-nav {
    display: none !important;
  }

  .main-content {
    padding: 10px 10px 70px 10px;
    height: calc(100vh - 48px);
  }

  .mobile-bottom-nav {
    display: flex;
    position: fixed;
    bottom: 0;
    left: 0;
    right: 0;
    height: 58px;
    background-color: var(--panel-bg);
    border-top: 1px solid var(--border-color);
    z-index: 1000;
    justify-content: space-around;
    align-items: center;
    padding-bottom: env(safe-area-inset-bottom, 0px);
    box-shadow: 0 -2px 10px rgba(0, 0, 0, 0.15);
  }

  .mobile-nav-item {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 3px;
    color: var(--text-muted);
    text-decoration: none;
    font-size: 11px;
    height: 100%;
    transition: color 0.15s, background-color 0.15s;
  }

  .mobile-nav-item.active {
    color: #3b82f6;
    font-weight: 600;
  }
}
</style>
