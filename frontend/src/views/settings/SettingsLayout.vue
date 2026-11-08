<template>
  <div class="vms-settings-shell">
    <!-- Left Category Navigation Sidebar -->
    <aside class="settings-sidebar">
      <div class="sidebar-header">
        <div class="header-icon-box">
          <svg viewBox="0 0 24 24" class="header-vms-icon"><path fill="currentColor" d="M19.14 12.94c.04-.3.06-.61.06-.94 0-.32-.02-.64-.07-.94l2.03-1.58c.18-.14.23-.41.12-.61l-1.92-3.32c-.12-.22-.37-.29-.59-.22l-2.39.96c-.5-.38-1.03-.7-1.62-.94l-.36-2.54c-.04-.24-.24-.41-.48-.41h-3.84c-.24 0-.43.17-.47.41l-.36 2.54c-.59.24-1.13.57-1.62.94l-2.39-.96c-.22-.08-.47 0-.59.22L2.74 8.87c-.12.21-.08.47.12.61l2.03 1.58c-.05.3-.09.63-.09.94s.02.64.07.94l-2.03 1.58c-.18.14-.23.41-.12.61l1.92 3.32c.12.22.37.29.59.22l2.39-.96c.5.38 1.03.7 1.62.94l.36 2.54c.05.24.24.41.48.41h3.84c.24 0 .44-.17.47-.41l.36-2.54c.59-.24 1.13-.56 1.62-.94l2.39.96c.22.08.47 0 .59-.22l1.92-3.32c.12-.22.07-.47-.12-.61l-2.01-1.58zM12 15.6c-1.98 0-3.6-1.62-3.6-3.6s1.62-3.6 3.6-3.6 3.6 1.62 3.6 3.6-1.62 3.6-3.6 3.6z"/></svg>
        </div>
        <div>
          <div class="header-main-title">专业 VMS 系统设置</div>
          <div class="header-subtitle">单机管理控制台</div>
        </div>
      </div>

      <nav class="category-menu">
        <button
          v-for="cat in categories"
          :key="cat.key"
          class="menu-item"
          :class="{ active: activeTab === cat.key }"
          @click="switchTab(cat.key)"
        >
          <div class="menu-item-icon">
            <component :is="cat.icon" />
          </div>
          <div class="menu-item-text">
            <div class="item-title">{{ cat.title }}</div>
            <div class="item-desc">{{ cat.desc }}</div>
          </div>
          <div v-if="cat.badge" class="item-badge">{{ cat.badge }}</div>
        </button>
      </nav>
    </aside>

    <!-- Right Content Workspace -->
    <main class="settings-workspace">
      <div class="workspace-inner">
        <component :is="currentViewComponent" />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, watch, h } from 'vue'
import { useRoute, useRouter } from 'vue-router'

// Import all 11 settings subviews
import DeviceSettings from './DeviceSettings.vue'
import LayoutSettingsView from './LayoutSettingsView.vue'
import PlaybackSettings from './PlaybackSettings.vue'
import RecordStorageSettings from './RecordStorageSettings.vue'
import AlarmSettings from './AlarmSettings.vue'
import NodeSettings from './NodeSettings.vue'
import NetworkSettings from './NetworkSettings.vue'
import AppearanceSettings from './AppearanceSettings.vue'
import DataConfigSettings from './DataConfigSettings.vue'
import DiagnosticsSettings from './DiagnosticsSettings.vue'
import SystemInfoSettings from './SystemInfoSettings.vue'

const route = useRoute()
const router = useRouter()

// SVG Icons as Render Functions
const createSvgIcon = (pathD: string) => ({
  render: () => h('svg', { viewBox: '0 0 24 24', class: 'cat-svg' }, [
    h('path', { fill: 'currentColor', d: pathD })
  ])
})

const IconCamera = createSvgIcon('M17 10.5V7c0-.55-.45-1-1-1H4c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h12c.55 0 1-.45 1-1v-3.5l4 4v-11l-4 4z')
const IconGrid = createSvgIcon('M4 4h4v4H4zm6 0h4v4h-4zm6 0h4v4h-4zM4 10h4v4H4zm6 0h4v4h-4zm6 0h4v4h-4zM4 16h4v4H4zm6 0h4v4h-4zm6 0h4v4h-4z')
const IconPlayback = createSvgIcon('M18 4l2 4h-3l-2-4h-2l2 4h-3l-2-4H8l2 4H7L5 4H4c-1.1 0-1.99.9-1.99 2L2 18c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V4h-4z')
const IconStorage = createSvgIcon('M2 20h20v-4H2v4zm2-3h2v2H4v-2zM2 4v4h20V4H2zm4 3H4V5h2v2zm-4 7h20v-4H2v4zm2-3h2v2H4v-2z')
const IconAlarm = createSvgIcon('M12 22c1.1 0 2-.9 2-2h-4c0 1.1.89 2 2 2zm6-6v-5c0-3.07-1.64-5.64-4.5-6.32V4c0-.83-.67-1.5-1.5-1.5s-1.5.67-1.5 1.5v.68C7.63 5.36 6 7.92 6 11v5l-2 2v1h16v-1l-2-2z')
const IconNode = createSvgIcon('M20 18c1.1 0 1.99-.9 1.99-2L22 5c0-1.1-.9-2-2-2H4c-1.1 0-2 .9-2 2v11c0 1.1.9 2 2 2H0c0 1.1.9 2 2 2h20c1.1 0 2-.9 2-2h-4zM4 5h16v11H4V5z')
const IconNetwork = createSvgIcon('M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-1 17.93c-3.95-.49-7-3.85-7-7.93 0-.62.08-1.21.21-1.79L9 15v1c0 1.1.9 2 2 2v1.93zm6.9-2.54c-.26-.81-1-1.39-1.9-1.39h-1v-3c0-.55-.45-1-1-1H8v-2h2c.55 0 1-.45 1-1V7h2c1.1 0 2-.9 2-2v-.41c2.93 1.19 5 4.06 5 7.41 0 2.08-.8 3.97-2.1 5.39z')
const IconAppearance = createSvgIcon('M12 3c-4.97 0-9 4.03-9 9 0 2.12.74 4.07 1.97 5.61L4.35 19c-.39.39-.39 1.02 0 1.41.39.39 1.02.39 1.41 0l1.9-1.9C9.22 19.34 10.57 20 12 20c4.97 0 9-4.03 9-9s-4.03-9-9-9zm0 15c-3.31 0-6-2.69-6-6s2.69-6 6-6 6 2.69 6 6-2.69 6-6 6z')
const IconDataConfig = createSvgIcon('M19 9h-4V3H9v6H5l7 7 7-7zM5 18v2h14v-2H5z')
const IconDiagnostics = createSvgIcon('M19 3H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2V5c0-1.1-.9-2-2-2zm-7 14h-2v-2h2v2zm0-4h-2V7h2v6z')
const IconSystem = createSvgIcon('M11 17h2v-6h-2v6zm1-15C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0 18c-4.41 0-8-3.59-8-8s3.59-8 8-8 8 3.59 8 8-3.59 8-8 8zM11 9h2V7h-2v2z')

const categories = [
  { key: 'device', title: '设备与摄像头管理', desc: '发现、分组与流地址配置', icon: IconCamera },
  { key: 'layout', title: '监控画面与布局管理', desc: '1~64标准分屏及12×12画布', icon: IconGrid },
  { key: 'playback', title: '视频播放与解码设置', desc: 'WebRTC/MSE直通与硬解', icon: IconPlayback },
  { key: 'storage', title: '录像与存储管理', desc: '7大录像模式与SMB盘配额', icon: IconStorage },
  { key: 'alarm', title: '事件与告警管理', desc: '离线/满盘告警与通知推送', icon: IconAlarm },
  { key: 'node', title: '服务器与服务节点', desc: 'Core/MediaMTX组件状态', icon: IconNode },
  { key: 'network', title: '网络与流媒体传输', desc: '端口矩阵与TCP延迟握手', icon: IconNetwork },
  { key: 'appearance', title: '外观与界面设置', desc: '浅深主题切换与画面间距', icon: IconAppearance },
  { key: 'dataconfig', title: '配置与数据管理', desc: 'JSON备份恢复与系统快照', icon: IconDataConfig },
  { key: 'diagnostics', title: '系统运行与诊断', desc: '硬件负载与4项自动化体检', icon: IconDiagnostics },
  { key: 'system', title: '系统信息与更新', desc: '版本架构与平滑安全重启', icon: IconSystem },
]

const activeTab = ref('device')

const currentViewComponent = computed(() => {
  switch (activeTab.value) {
    case 'device': return DeviceSettings
    case 'layout': return LayoutSettingsView
    case 'playback': return PlaybackSettings
    case 'storage': return RecordStorageSettings
    case 'alarm': return AlarmSettings
    case 'node': return NodeSettings
    case 'network': return NetworkSettings
    case 'appearance': return AppearanceSettings
    case 'dataconfig': return DataConfigSettings
    case 'diagnostics': return DiagnosticsSettings
    case 'system': return SystemInfoSettings
    default: return DeviceSettings
  }
})

const switchTab = (key: string) => {
  activeTab.value = key
  router.replace({ query: { ...route.query, tab: key } })
}

onMounted(() => {
  const queryTab = route.query.tab as string
  if (queryTab && categories.some(c => c.key === queryTab)) {
    activeTab.value = queryTab
  }
})

watch(() => route.query.tab, (newTab) => {
  if (newTab && typeof newTab === 'string' && categories.some(c => c.key === newTab)) {
    activeTab.value = newTab
  }
})
</script>

<style scoped>
.vms-settings-shell {
  display: flex;
  height: 100%;
  width: 100%;
  background: var(--color-bg, #f8fafc);
  overflow: hidden;
}

/* Left Sidebar */
.settings-sidebar {
  width: 270px;
  flex-shrink: 0;
  background: var(--color-bg-card, #ffffff);
  border-right: 1px solid var(--color-border, #e2e8f0);
  display: flex;
  flex-direction: column;
  overflow-y: auto;
}

.sidebar-header {
  padding: 20px 18px 16px 18px;
  border-bottom: 1px solid var(--color-border, #e2e8f0);
  display: flex;
  align-items: center;
  gap: 12px;
}
.header-icon-box {
  width: 38px;
  height: 38px;
  border-radius: 8px;
  background: rgba(59, 130, 246, 0.1);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}
.header-vms-icon {
  width: 22px;
  height: 22px;
  color: #3b82f6;
}
.header-main-title {
  font-size: 15px;
  font-weight: 700;
  color: var(--color-text, #0f172a);
}
.header-subtitle {
  font-size: 11px;
  color: var(--color-text-muted, #64748b);
  margin-top: 2px;
}

.category-menu {
  padding: 12px 10px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.menu-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 6px;
  border: 1px solid transparent;
  background: transparent;
  text-align: left;
  cursor: pointer;
  transition: all 0.18s ease;
  width: 100%;
  position: relative;
}

.menu-item:hover {
  background: var(--color-bg-secondary, #f1f5f9);
}

.menu-item.active {
  background: #eff6ff;
  border-color: #bfdbfe;
}
:root.dark .menu-item.active {
  background: rgba(59, 130, 246, 0.15);
  border-color: rgba(59, 130, 246, 0.3);
}

.menu-item-icon {
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--color-text-muted, #64748b);
}
:deep(.cat-svg) {
  width: 18px;
  height: 18px;
}
.menu-item.active .menu-item-icon {
  color: #3b82f6;
}

.menu-item-text {
  flex: 1;
  overflow: hidden;
}
.item-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--color-text, #0f172a);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.menu-item.active .item-title {
  color: #1d4ed8;
}
:root.dark .menu-item.active .item-title {
  color: #60a5fa;
}

.item-desc {
  font-size: 11px;
  color: var(--color-text-muted, #94a3b8);
  margin-top: 2px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.item-badge {
  font-size: 10px;
  background: #e2e8f0;
  color: #475569;
  padding: 1px 6px;
  border-radius: 10px;
}

/* Right Content Workspace */
.settings-workspace {
  flex: 1;
  height: 100%;
  overflow-y: auto;
  padding: 24px 32px;
}

.workspace-inner {
  max-width: 1200px;
  margin: 0 auto;
  padding-bottom: 40px;
}
</style>
