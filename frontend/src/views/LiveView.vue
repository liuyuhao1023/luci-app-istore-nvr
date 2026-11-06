<template>
  <div class="live-layout">
    <!-- 顶部操作栏 -->
    <div class="live-toolbar">
      <div class="toolbar-left">
        <span class="toolbar-title">实时视频监控中心</span>
        <el-tag size="small" type="success">已连接 {{ cameras.length }} 路</el-tag>
      </div>

      <div class="toolbar-right">
        <span class="control-label">宫格布局：</span>
        <el-radio-group v-model="layoutCount" size="small" @change="handleLayoutChange">
          <el-radio-button :value="1">1</el-radio-button>
          <el-radio-button :value="4">4</el-radio-button>
          <el-radio-button :value="9">9</el-radio-button>
          <el-radio-button :value="16">16</el-radio-button>
          <el-radio-button :value="25">25</el-radio-button>
          <el-radio-button :value="36">36</el-radio-button>
        </el-radio-group>

        <el-divider direction="vertical" class="toolbar-divider" />
        <div class="toolbar-actions">
          <el-button size="small" type="primary" plain @click="autoArrangeSlots">
            <el-icon><Grid /></el-icon>
            <span class="btn-text-desktop">一键顺序排列</span>
            <span class="btn-text-mobile">排布</span>
          </el-button>
          <el-button size="small" @click="refreshAllStreams">
            <el-icon><Refresh /></el-icon>
            <span class="btn-text-desktop">刷新全部</span>
            <span class="btn-text-mobile">刷新</span>
          </el-button>
          <el-button size="small" @click="toggleFullScreen">
            <el-icon><FullScreen /></el-icon>
            <span>全屏</span>
          </el-button>
        </div>
      </div>
    </div>

    <!-- 主展示区 -->
    <div
      class="live-body"
      :class="{ 'is-pseudo-fullscreen': isPseudoFullScreen }"
      ref="fullScreenTarget"
    >
      <!-- 手机端或伪全屏下浮动退出按钮 -->
      <button
        v-if="isFullScreen || isPseudoFullScreen"
        class="exit-fullscreen-btn"
        @click="exitAllFullScreen"
        title="退出全屏"
      >
        <el-icon><Close /></el-icon>
        <span>退出全屏</span>
      </button>

      <!-- 左侧摄像头列表 (手机端自动变为顶部横向滑动条) -->
      <div class="channel-sidebar" v-if="!isFullScreen && !isPseudoFullScreen">
        <div class="sidebar-header-row" @click="isMobile && (mobileSidebarCollapsed = !mobileSidebarCollapsed)">
          <div>
            <span class="sidebar-title">摄像头列表</span>
            <span class="sidebar-hint"> (点击载入窗口 #{{ activeSlotIndex + 1 }})</span>
          </div>
          <span v-if="isMobile" class="collapse-toggle">
            {{ mobileSidebarCollapsed ? '展开 ▼' : '收起 ▲' }}
          </span>
        </div>
        <div class="cam-list" v-show="!isMobile || !mobileSidebarCollapsed">
          <div
            v-for="cam in cameras"
            :key="cam.id"
            class="cam-item"
            :class="{ active: selectedCamId === cam.id }"
            @click="selectCamera(cam)"
          >
            <div class="cam-item-main">
              <span class="dot" :class="cam.is_online ? 'online' : 'offline'"></span>
              <span class="name">{{ cam.name }}</span>
            </div>
            <div class="cam-item-right">
              <span v-if="cam.video_codec" class="codec-badge" :class="cam.video_codec?.includes('265') ? 'h265' : 'h264'">
                {{ cam.video_codec?.includes('265') ? 'H.265' : 'H.264' }}
              </span>
              <span v-if="cam.is_recording" class="rec-badge mini"><span class="rec-dot"></span>REC</span>
            </div>
          </div>
          <div v-if="cameras.length === 0" class="empty-text">
            暂无设备，请先在设备管理添加
          </div>
        </div>
      </div>

      <!-- 视频宫格 -->
      <div class="grid-container" :style="gridStyle">
        <div
          v-for="(slot, idx) in slots"
          :key="`slot-${idx}`"
          class="grid-cell"
          :class="{ selected: activeSlotIndex === idx }"
          :ref="el => setSlotRef(el as HTMLElement | null, idx)"
          @click="activeSlotIndex = idx"
        >
          <!-- 单元格顶栏 -->
          <div class="cell-header">
            <span class="cell-title">
              #{{ idx + 1 }} {{ slot.camera ? slot.camera.name : '空闲窗口' }}
            </span>
            <div class="cell-actions" v-if="slot.camera">
              <span v-if="slot.camera.is_recording" class="rec-badge">
                <span class="rec-dot"></span> REC
              </span>
              <el-tag
                size="small"
                :type="slot.streamType === 'main' ? 'danger' : 'info'"
                class="stream-tag"
                @click.stop="toggleStreamType(slot, idx)"
              >
                {{ slot.streamType === 'main' ? '主码流' : '子码流' }}
              </el-tag>
              <!-- 状态指示 -->
              <span class="status-dot" :class="slotStatus[idx]"></span>
              <!-- 单路全屏按钮 (支持 iOS Safari 原生 QuickTime 全屏) -->
              <el-button
                circle
                size="small"
                type="primary"
                plain
                icon="FullScreen"
                title="全屏播放"
                @click.stop="toggleSlotFullScreen(idx)"
              />
              <el-button
                circle
                size="small"
                type="danger"
                icon="Close"
                title="关闭画面"
                @click.stop="removeSlotCamera(idx)"
              />
            </div>
          </div>

          <!-- 播放器区域 (支持双击全屏) -->
          <div
            class="cell-player"
            @dblclick="slot.camera && toggleSlotFullScreen(idx)"
          >
            <div v-if="slot.camera" class="video-wrapper">
              <!-- HLS 视频播放器 (添加 webkit-playsinline 与 x5 属性以完美兼容 iOS Safari 与移动端) -->
              <video
                :ref="el => setVideoRef(el as HTMLVideoElement | null, idx)"
                class="video-player"
                autoplay
                muted
                playsinline
                webkit-playsinline="true"
                x5-playsinline="true"
                x5-video-player-type="h5"
                x5-video-player-fullscreen="true"
              ></video>

              <!-- 正在连接视频流状态层 (浮层遮罩) -->
              <div v-if="slotStatus[idx] === 'loading' || !slotStatus[idx] || slotStatus[idx] === 'init'" class="video-loading">
                <el-icon class="is-loading" :size="28" color="#3b82f6"><Loading /></el-icon>
                <span>正在连接视频流...</span>
              </div>

              <!-- 错误状态层 -->
              <div v-if="slotStatus[idx] === 'error'" class="video-error">
                <el-icon :size="32" color="#ef4444"><Warning /></el-icon>
                <span>视频流连接失败</span>
                <el-button size="small" type="primary" @click.stop="retrySlot(idx)">重试</el-button>
              </div>
            </div>
            <div v-else class="cell-placeholder" @click="assignSelectedToSlot(idx)">
              <el-icon :size="32" color="#334155"><Plus /></el-icon>
              <span>点击载入选中摄像头</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import Hls from 'hls.js'
import api from '../api'

// ─── 类型定义 ───────────────────────────────────────
interface Slot {
  camera: any | null
  streamType: 'main' | 'sub'
  hlsUrl?: string
}

interface SavedSlotConfig {
  camId: number | null
  streamType: 'main' | 'sub'
}

type SlotStatusType = 'init' | 'loading' | 'playing' | 'error'

// ─── 状态 ────────────────────────────────────────────
const cameras = ref<any[]>([])
const slots = ref<Slot[]>([])
const slotStatus = ref<Record<number, SlotStatusType>>({})
const activeSlotIndex = ref<number>(0)
const selectedCamId = ref<number | null>(null)
const isFullScreen = ref(false)
const isPseudoFullScreen = ref(false)
const fullScreenTarget = ref<HTMLElement | null>(null)
const slotRefs = ref<Record<number, HTMLElement | null>>({})
const setSlotRef = (el: HTMLElement | null, idx: number) => {
  slotRefs.value[idx] = el
}
const isMobile = ref(window.innerWidth <= 768)
const mobileSidebarCollapsed = ref(false)
const updateIsMobile = () => {
  isMobile.value = window.innerWidth <= 768
}

// 从 localStorage 恢复布局
const savedLayout = Number(localStorage.getItem('nvr_live_layout'))
const layoutCount = ref<number>(
  savedLayout && [1, 4, 9, 16, 25, 36].includes(savedLayout) ? savedLayout : 4
)

// hls 实例映射：slot idx → Hls instance
const hlsInstances = ref<Record<number, Hls>>({})
// video 元素引用：slot idx → HTMLVideoElement
const videoRefs: Record<number, HTMLVideoElement | null> = {}

// ─── video ref 收集 ──────────────────────────────────
const setVideoRef = (el: HTMLVideoElement | null, idx: number) => {
  videoRefs[idx] = el
  if (el) {
    // 监听 iOS WebKit 原生全屏进入与退出事件，保持 UI 状态同步
    el.addEventListener('webkitbeginfullscreen', () => {
      isFullScreen.value = true
    })
    el.addEventListener('webkitendfullscreen', () => {
      isFullScreen.value = false
    })
  }
}

// ─── 持久化 ──────────────────────────────────────────
const saveSlotState = () => {
  try {
    const state: SavedSlotConfig[] = slots.value.map((s) => ({
      camId: s.camera ? s.camera.id : null,
      streamType: s.streamType,
    }))
    localStorage.setItem('nvr_live_slots', JSON.stringify(state))
  } catch (e) {
    console.error('保存槽位状态失败:', e)
  }
}

// ─── NVR 级播放看门狗 (防卡死、防休眠假死、掉线自愈) ────────
interface WatchdogItem {
  lastCurrentTime: number
  stallCount: number
  retryCount: number
}
const watchdogMap = new Map<number, WatchdogItem>()
let watchdogTimer: any = null

// ─── 销毁单个 hls 实例 ────────────────────────────────
const destroyHls = (idx: number) => {
  watchdogMap.delete(idx)
  const hls = hlsInstances.value[idx]
  if (hls) {
    try {
      hls.destroy()
    } catch (_) {}
    delete hlsInstances.value[idx]
  }
  const video = videoRefs[idx]
  if (video) {
    try {
      video.pause()
      video.removeAttribute('src')
      video.load()
    } catch (_) {}
  }
}

// ─── 加载视频流 (HLS 架构) ───────────────────────────
const loadSlotStream = async (slot: Slot, idx: number) => {
  if (!slot.camera) return

  destroyHls(idx)
  slotStatus.value[idx] = 'loading'

  try {
    const res: any = await api.requestStream(slot.camera.id, slot.streamType)
    if (res.code !== 0 || !res.data) {
      slotStatus.value[idx] = 'error'
      return
    }

    const hlsUrl: string = res.data.hls_url
    slot.hlsUrl = hlsUrl

    await nextTick()
    const video = videoRefs[idx]
    if (!video) {
      slotStatus.value[idx] = 'error'
      return
    }

    if (Hls.isSupported()) {
      const hls = new Hls({
        enableWorker: true,
        lowLatencyMode: true,
        backBufferLength: 5,            // NVR 级别：只保留 5 秒历史缓冲，杜绝长时间挂机导致的内存爆满与 MSE 溢出卡死
        maxBufferLength: 6,             // 前向缓冲 6 秒，保持超低延迟与稳定性的最佳平衡
        maxMaxBufferLength: 10,         // 最大前向缓冲 10 秒
        maxBufferSize: 30 * 1000 * 1000,// 单路缓冲上限 30MB，防止多路挂机时显存/内存无限增长
        liveSyncDurationCount: 3,       // 目标延迟保存在 3 个切片左右
        liveMaxLatencyDurationCount: 6, // 超过 6 个切片立即触发平滑追帧
        maxLiveSyncPlaybackRate: 1.15,  // 追帧时以 1.15 倍速平滑赶上实时画面，避免卡死或突兀跳跃
        liveDurationInfinity: true,     // 明确告知为无限时长直播流
        highBufferWatchdogPeriod: 2,    // 内部缓冲区健康自检周期
        manifestLoadingTimeOut: 10000,
        manifestLoadingMaxRetry: 8,
        manifestLoadingRetryDelay: 1000,
        levelLoadingTimeOut: 10000,
        levelLoadingMaxRetry: 8,
        levelLoadingRetryDelay: 1000,
        fragLoadingTimeOut: 10000,
        fragLoadingMaxRetry: 8,
        fragLoadingRetryDelay: 1000,
      })

      hlsInstances.value[idx] = hls
      hls.loadSource(hlsUrl)
      hls.attachMedia(video)

      hls.on(Hls.Events.MANIFEST_PARSED, () => {
        video.play().catch(() => {})
      })

      const markPlaying = () => {
        slotStatus.value[idx] = 'playing'
      }

      video.onplaying = markPlaying
      video.onloadeddata = markPlaying
      video.ontimeupdate = () => {
        if (video.currentTime > 0) {
          slotStatus.value[idx] = 'playing'
        }
      }

      let mediaRecoveryCount = 0
      hls.on(Hls.Events.ERROR, (_event, data) => {
        if (!data.fatal) return

        switch (data.type) {
          case Hls.ErrorTypes.NETWORK_ERROR:
            console.warn(`[slot ${idx}] 网络中断，执行 startLoad() 自动重连...`, data.details)
            hls.startLoad()
            break
          case Hls.ErrorTypes.MEDIA_ERROR:
            mediaRecoveryCount++
            console.warn(`[slot ${idx}] 媒体解码异常 (尝试恢复 ${mediaRecoveryCount}/3):`, data.details)
            if (mediaRecoveryCount <= 2) {
              hls.recoverMediaError()
            } else if (mediaRecoveryCount === 3) {
              hls.swapAudioCodec()
              hls.recoverMediaError()
            } else {
              // 无法软恢复时，延迟 2 秒自愈重建视频流
              console.warn(`[slot ${idx}] 媒体错误软恢复达上限，2 秒后自动重新载入...`)
              setTimeout(() => {
                if (slots.value[idx]?.camera?.id === slot.camera?.id) {
                  loadSlotStream(slot, idx)
                }
              }, 2000)
            }
            break
          default:
            console.error(`[slot ${idx}] 致命异常，3 秒后自动重试自愈:`, data.details)
            slotStatus.value[idx] = 'error'
            setTimeout(() => {
              if (slots.value[idx]?.camera?.id === slot.camera?.id) {
                loadSlotStream(slot, idx)
              }
            }, 3000)
            break
        }
      })
    } else if (video.canPlayType('application/vnd.apple.mpegurl')) {
      video.src = hlsUrl
      const markPlaying = () => {
        slotStatus.value[idx] = 'playing'
      }
      video.onloadedmetadata = () => video.play().catch(() => {})
      video.onplaying = markPlaying
      video.ontimeupdate = () => {
        if (video.currentTime > 0) slotStatus.value[idx] = 'playing'
      }
      video.onerror = () => {
        console.warn(`[slot ${idx}] iOS 原生视频播放错误，3 秒后自愈重试...`)
        slotStatus.value[idx] = 'error'
        setTimeout(() => {
          if (slots.value[idx]?.camera?.id === slot.camera?.id) {
            loadSlotStream(slot, idx)
          }
        }, 3000)
      }
    } else {
      ElMessage.error('当前浏览器不支持 HLS 播放，请使用现代浏览器')
      slotStatus.value[idx] = 'error'
    }
  } catch (e: any) {
    console.error(`[slot ${idx}] 加载视频流失败:`, e)
    slotStatus.value[idx] = 'error'
  }
}

// ─── 运行播放看门狗 (2.5 秒心跳检测，卡死自动逐级自愈) ────────
const runPlaybackWatchdog = () => {
  const count = layoutCount.value
  for (let i = 0; i < count; i++) {
    const slot = slots.value[i]
    if (!slot || !slot.camera) continue

    const video = videoRefs[i]
    if (!video) continue

    let state = watchdogMap.get(i)
    if (!state) {
      state = { lastCurrentTime: -1, stallCount: 0, retryCount: 0 }
      watchdogMap.set(i, state)
    }

    // 1. 处于 error 状态的槽位，后台定期尝试自愈拉流（约每 7.5 秒尝试一次）
    if (slotStatus.value[i] === 'error') {
      state.retryCount++
      if (state.retryCount % 3 === 0) {
        console.warn(`[NVR Watchdog] Slot ${i} 离线中，执行自动重试拉流...`)
        loadSlotStream(slot, i)
      }
      continue
    }

    if (slotStatus.value[i] !== 'playing') {
      continue
    }

    // 2. 检查视频是否因系统节能/切屏而意外 pause
    if (video.paused && !video.ended) {
      video.play().catch(() => {})
    }

    const cur = video.currentTime

    // 3. 画面停滞检测 (currentTime 在心跳周期内无任何推进)
    if (state.lastCurrentTime >= 0 && Math.abs(cur - state.lastCurrentTime) < 0.05) {
      state.stallCount++

      // 阶段 1 (卡顿 5 秒)：检查 forward buffer 并跳跃至缓冲边缘 (追帧)
      if (state.stallCount === 2) {
        if (video.buffered && video.buffered.length > 0) {
          const bufEnd = video.buffered.end(video.buffered.length - 1)
          if (bufEnd - cur > 0.8) {
            console.warn(`[NVR Watchdog] Slot ${i} 画面停滞在 ${cur.toFixed(2)}s，自动跳跃追赶至 ${bufEnd.toFixed(2)}s`)
            video.currentTime = Math.max(0, bufEnd - 0.2)
            video.play().catch(() => {})
          }
        }
      }

      // 阶段 2 (卡顿 10 秒)：触发 Hls 软自愈 (recoverMediaError / startLoad) 或 iOS 原生重载
      if (state.stallCount === 4) {
        const hls = hlsInstances.value[i]
        if (hls) {
          console.warn(`[NVR Watchdog] Slot ${i} 停滞达 10 秒，触发 HLS 软恢复与重载...`)
          try {
            hls.recoverMediaError()
            hls.startLoad()
            video.play().catch(() => {})
          } catch (_) {}
        } else if (video.canPlayType('application/vnd.apple.mpegurl') && slot.hlsUrl) {
          const sep = slot.hlsUrl.includes('?') ? '&' : '?'
          video.src = `${slot.hlsUrl}${sep}_t=${Date.now()}`
          video.load()
          video.play().catch(() => {})
        }
      }

      // 阶段 3 (卡顿 15 秒)：彻底无缝自愈重构该视频流
      if (state.stallCount >= 6) {
        console.warn(`[NVR Watchdog] Slot ${i} 严重卡死(停滞超 15 秒)，执行无缝自愈重新拉流...`)
        state.stallCount = 0
        state.lastCurrentTime = -1
        loadSlotStream(slot, i)
      }
    } else {
      // 画面正常播放推进
      state.lastCurrentTime = cur
      state.stallCount = 0
      state.retryCount = 0
    }
  }
}

// 页面可见性恢复处理 (手机切回/解锁屏/电脑换标签)
const handleVisibilityChange = () => {
  if (document.hidden) return
  console.log('[NVR Live] 页面恢复可见，检查并唤醒所有画面流...')
  const count = layoutCount.value
  for (let i = 0; i < count; i++) {
    const slot = slots.value[i]
    const video = videoRefs[i]
    if (!slot?.camera || !video) continue

    if (video.paused) {
      video.play().catch(() => {})
    }

    if (video.buffered && video.buffered.length > 0) {
      const bufEnd = video.buffered.end(video.buffered.length - 1)
      if (bufEnd - video.currentTime > 2.0) {
        video.currentTime = Math.max(0, bufEnd - 0.2)
      }
    }

    const state = watchdogMap.get(i)
    if (state) {
      state.lastCurrentTime = -1
      state.stallCount = 0
    }
  }
}

// ─── 重试 ────────────────────────────────────────────
const retrySlot = (idx: number) => {
  const slot = slots.value[idx]
  if (slot?.camera) {
    loadSlotStream(slot, idx)
  }
}

// ─── 切换布局 ─────────────────────────────────────────
const handleLayoutChange = (count: number) => {
  layoutCount.value = count
  localStorage.setItem('nvr_live_layout', String(count))

  const currentSlots = [...slots.value]
  const newSlots: Slot[] = []
  const usedCamIds = new Set<number>()

  // 销毁超出范围的 hls 实例
  for (let i = count; i < currentSlots.length; i++) {
    destroyHls(i)
  }

  for (let i = 0; i < count; i++) {
    if (i < currentSlots.length && currentSlots[i]) {
      const existing = currentSlots[i]
      existing.streamType = 'main' // 确保切换布局时也全部保持超清主码流
      if (existing.camera) usedCamIds.add(existing.camera.id)
      newSlots.push(existing)
    } else {
      const unusedCam = cameras.value.find((c) => !usedCamIds.has(c.id)) || null
      if (unusedCam) usedCamIds.add(unusedCam.id)
      const s: Slot = {
        camera: unusedCam,
        streamType: 'main', // 默认超清主码流！
      }
      newSlots.push(s)
      if (unusedCam) {
        nextTick(() => loadSlotStream(s, i))
      }
    }
  }

  if (activeSlotIndex.value >= count) {
    activeSlotIndex.value = 0
  }

  slots.value = newSlots
  saveSlotState()
}

// ─── 布局样式 ─────────────────────────────────────────
const gridStyle = computed(() => {
  const count = layoutCount.value
  if (isMobile.value) {
    const mobileCols = count === 1 ? 1 : 2
    return {
      display: 'grid',
      gridTemplateColumns: `repeat(${mobileCols}, 1fr)`,
      gridAutoRows: 'max-content',
      alignContent: 'start',
      gap: '4px',
    }
  }
  const cols = Math.ceil(Math.sqrt(count))
  return {
    display: 'grid',
    gridTemplateColumns: `repeat(${cols}, 1fr)`,
    gridTemplateRows: `repeat(${cols}, 1fr)`,
    gap: '2px',
  }
})

// ─── 选择摄像头（左侧列表点击，支持单画面秒切）────────
const selectCamera = (cam: any) => {
  selectedCamId.value = cam.id
  if (activeSlotIndex.value < 0 || activeSlotIndex.value >= slots.value.length) {
    activeSlotIndex.value = 0
  }
  const idx = activeSlotIndex.value
  const s = slots.value[idx]
  if (s) {
    s.camera = cam
    s.streamType = 'main' // 始终默认主码流，超清画质！
    loadSlotStream(s, idx)
    saveSlotState()

    // 多宫格模式下才自动跳到下一个空闲窗口；单画面模式下固定为当前窗口，便于用户连续点击任意摄像头秒切！
    if (slots.value.length > 1) {
      const nextEmpty = slots.value.findIndex((slot, i) => i > idx && !slot.camera)
      if (nextEmpty !== -1) {
        activeSlotIndex.value = nextEmpty
      } else if (idx < slots.value.length - 1) {
        activeSlotIndex.value++
      }
    }
  }
}

// ─── 点击空窗口分配 ───────────────────────────────────
const assignSelectedToSlot = (idx: number) => {
  activeSlotIndex.value = idx
  if (selectedCamId.value) {
    const cam = cameras.value.find((c) => c.id === selectedCamId.value)
    if (cam) {
      slots.value[idx].camera = cam
      slots.value[idx].streamType = 'main' // 默认超清主码流
      loadSlotStream(slots.value[idx], idx)
      saveSlotState()
      return
    }
  }
  ElMessage.info('请在左侧列表中点击选择要载入的摄像头')
}

// ─── 移除单个画面 ─────────────────────────────────────
const removeSlotCamera = (idx: number) => {
  destroyHls(idx)
  slots.value[idx].camera = null
  slots.value[idx].hlsUrl = undefined
  slotStatus.value[idx] = 'init'
  saveSlotState()
}

// ─── 一键顺序排列 ─────────────────────────────────────
const autoArrangeSlots = () => {
  Object.keys(hlsInstances.value).forEach((k) => destroyHls(Number(k)))

  const count = layoutCount.value
  const newSlots: Slot[] = []
  const newStatus: Record<number, SlotStatusType> = {}

  for (let i = 0; i < count; i++) {
    const cam = cameras.value[i] || null
    const s: Slot = {
      camera: cam,
      streamType: 'main', // 顺序排列一律默认超清主码流！
    }
    newSlots.push(s)
    newStatus[i] = cam ? 'init' : 'init'
  }

  slots.value = newSlots
  slotStatus.value = newStatus
  saveSlotState()

  newSlots.forEach((s, i) => {
    if (s.camera) {
      setTimeout(() => loadSlotStream(s, i), i * 200)
    }
  })

  ElMessage.success(`已按顺序分配前 ${Math.min(count, cameras.value.length)} 路摄像头`)
}

// ─── 主/子码流切换 ────────────────────────────────────
const toggleStreamType = (slot: Slot, idx: number) => {
  const nextType = slot.streamType === 'main' ? 'sub' : 'main'
  slot.streamType = nextType
  loadSlotStream(slot, idx)
  saveSlotState()
  ElMessage.success(`已切换为${nextType === 'main' ? '主码流' : '子码流'}`)
}

// ─── 刷新全部流 ───────────────────────────────────────
const refreshAllStreams = () => {
  slots.value.forEach((s, i) => {
    if (s.camera) {
      setTimeout(() => loadSlotStream(s, i), i * 150)
    }
  })
  ElMessage.success('正在刷新所有视频流...')
}

// ─── 全屏控制器 (兼容 iOS Safari / iPhone / iPad / Android / PC) ───
const toggleFullScreen = async () => {
  const el = fullScreenTarget.value
  if (!el) return

  // 若当前已在全屏状态，则退出
  if (isFullScreen.value || isPseudoFullScreen.value) {
    exitAllFullScreen()
    return
  }

  // 1. 如果当前是单画面且在 iOS iPhone Safari 上，优先唤起原生全屏
  if (layoutCount.value === 1 && slots.value[0]?.camera && videoRefs[0]) {
    const v = videoRefs[0]
    if (typeof (v as any).webkitEnterFullscreen === 'function') {
      try {
        (v as any).webkitEnterFullscreen()
        isFullScreen.value = true
        return
      } catch (e) {
        console.warn('iOS webkitEnterFullscreen failed, fallback to pseudo fullscreen:', e)
      }
    }
  }

  // 2. 尝试标准/厂商前缀的原生 DOM 全屏 (PC / iPadOS / Android)
  const reqFn = el.requestFullscreen ||
    (el as any).webkitRequestFullscreen ||
    (el as any).mozRequestFullScreen ||
    (el as any).msRequestFullscreen

  if (typeof reqFn === 'function') {
    try {
      await reqFn.call(el)
      isFullScreen.value = true
      isPseudoFullScreen.value = false
      return
    } catch (e) {
      console.warn('Native requestFullscreen failed or blocked, fallback to pseudo fullscreen:', e)
    }
  }

  // 3. 针对 iOS iPhone Safari 等不支持 DOM 全屏的移动端浏览器，启用满屏视口全屏模式
  isFullScreen.value = true
  isPseudoFullScreen.value = true
}

// 单路画面全屏 (支持 iOS 原生 QuickTime 全屏与双击全屏)
const toggleSlotFullScreen = (idx: number) => {
  const video = videoRefs[idx]
  const slotEl = slotRefs.value[idx]

  // 1. 优先调用 iOS Safari 原生全屏 (iPhone WebKit 专属机制，具备系统级横屏旋转与硬件加速)
  if (video && typeof (video as any).webkitEnterFullscreen === 'function') {
    try {
      (video as any).webkitEnterFullscreen()
      return
    } catch (e) {
      console.warn('webkitEnterFullscreen failed, fallback to element fullscreen:', e)
    }
  }

  // 2. 标准 HTML5 Element 全屏 (iPad / Android / PC)
  const target = slotEl || video
  if (target) {
    const isFull = !!(document.fullscreenElement || (document as any).webkitFullscreenElement)
    if (isFull) {
      exitAllFullScreen()
    } else {
      const reqFn = target.requestFullscreen ||
        (target as any).webkitRequestFullscreen ||
        (target as any).mozRequestFullScreen ||
        (target as any).msRequestFullscreen

      if (typeof reqFn === 'function') {
        reqFn.call(target).catch(() => {
          // 降级：切换为单画面并启用视口全屏
          activeSlotIndex.value = idx
          handleLayoutChange(1)
          isFullScreen.value = true
          isPseudoFullScreen.value = true
        })
      } else {
        // iOS 降级：切换为单画面并开启视口全屏
        activeSlotIndex.value = idx
        handleLayoutChange(1)
        isFullScreen.value = true
        isPseudoFullScreen.value = true
      }
    }
  }
}

// 退出所有形式的全屏
const exitAllFullScreen = () => {
  isFullScreen.value = false
  isPseudoFullScreen.value = false

  const exitFn = document.exitFullscreen ||
    (document as any).webkitExitFullscreen ||
    (document as any).mozCancelFullScreen ||
    (document as any).msExitFullscreen

  if (document.fullscreenElement || (document as any).webkitFullscreenElement) {
    if (typeof exitFn === 'function') {
      try {
        exitFn.call(document)
      } catch (_) {}
    }
  }

  // 确保退出所有 iOS 原生视频全屏
  Object.values(videoRefs).forEach((v) => {
    if (v && typeof (v as any).webkitExitFullscreen === 'function') {
      try {
        (v as any).webkitExitFullscreen()
      } catch (_) {}
    }
  })
}

// 监听标准与前缀全屏变化事件
const handleNativeFullScreenChange = () => {
  const isFull = !!(
    document.fullscreenElement ||
    (document as any).webkitFullscreenElement ||
    (document as any).mozFullScreenElement ||
    (document as any).msFullscreenElement
  )
  if (!isFull && !isPseudoFullScreen.value) {
    isFullScreen.value = false
  }
}

document.addEventListener('fullscreenchange', handleNativeFullScreenChange)
document.addEventListener('webkitfullscreenchange', handleNativeFullScreenChange)

// ─── 初始化 ───────────────────────────────────────────
onMounted(async () => {
  window.addEventListener('resize', updateIsMobile)
  document.addEventListener('visibilitychange', handleVisibilityChange)

  // 启动 NVR 级心跳看门狗定时器 (每 2.5 秒自检并自愈卡死)
  watchdogTimer = setInterval(runPlaybackWatchdog, 2500)

  try {
    const res: any = await api.getCameras()
    if (res.code === 0) {
      cameras.value = res.data || []
    }
  } catch (e) {
    console.error('获取摄像头列表失败:', e)
  }

  let savedSlots: SavedSlotConfig[] = []
  try {
    const raw = localStorage.getItem('nvr_live_slots')
    if (raw) {
      savedSlots = JSON.parse(raw)
      // 强制升级旧缓存：将所有历史记录中的 sub 码流彻底重置为主码流
      savedSlots.forEach((s) => {
        s.streamType = 'main'
      })
    }
  } catch (e) {
    console.error('解析缓存槽位失败:', e)
  }

  const count = layoutCount.value
  const newSlots: Slot[] = []
  const usedCamIds = new Set<number>()

  for (let i = 0; i < count; i++) {
    let cam = null
    const streamType: 'main' | 'sub' = 'main' // 一律超清主码流！

    if (savedSlots[i] && savedSlots[i].camId) {
      const candidate = cameras.value.find((c) => c.id === savedSlots[i].camId)
      if (candidate && !usedCamIds.has(candidate.id)) {
        cam = candidate
      }
    }

    if (!cam) {
      const unused = cameras.value.find((c) => !usedCamIds.has(c.id))
      if (unused) {
        cam = unused
      }
    }

    if (cam) usedCamIds.add(cam.id)

    const s: Slot = { camera: cam, streamType }
    newSlots.push(s)
  }

  slots.value = newSlots
  saveSlotState()

  newSlots.forEach((s, i) => {
    if (s.camera) {
      setTimeout(() => loadSlotStream(s, i), i * 250)
    }
  })
})

// ─── 销毁 ─────────────────────────────────────────────
onBeforeUnmount(() => {
  if (watchdogTimer) {
    clearInterval(watchdogTimer)
    watchdogTimer = null
  }
  watchdogMap.clear()
  window.removeEventListener('resize', updateIsMobile)
  document.removeEventListener('visibilitychange', handleVisibilityChange)
  document.removeEventListener('fullscreenchange', handleNativeFullScreenChange)
  document.removeEventListener('webkitfullscreenchange', handleNativeFullScreenChange)
  Object.keys(hlsInstances.value).forEach((k) => destroyHls(Number(k)))
})
</script>

<style scoped>
.live-layout {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.live-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: var(--panel-bg);
  padding: 8px 16px;
  border-radius: 6px;
  margin-bottom: 8px;
  flex-shrink: 0;
  flex-wrap: wrap;
  gap: 8px;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.toolbar-title {
  font-size: 14px;
  font-weight: bold;
}

.control-label {
  font-size: 12px;
  color: #94a3b8;
  margin-right: 4px;
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.toolbar-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.btn-text-mobile {
  display: none;
}

.live-body {
  display: flex;
  flex: 1;
  gap: 8px;
  min-height: 0;
  overflow: hidden;
}

/* ── 侧边栏 ── */
.channel-sidebar {
  width: 200px;
  flex-shrink: 0;
  background-color: var(--panel-bg);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  padding: 10px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.sidebar-header-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.sidebar-title {
  font-size: 13px;
  font-weight: bold;
  color: #cbd5e1;
}

.sidebar-hint {
  font-size: 11px;
  color: #64748b;
}

.collapse-toggle {
  font-size: 11px;
  color: #3b82f6;
  cursor: pointer;
}

.cam-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
  overflow-y: auto;
  flex: 1;
}

.cam-item {
  padding: 7px 8px;
  background-color: #0f172a;
  border: 1px solid #1e293b;
  border-radius: 4px;
  cursor: pointer;
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
  transition: all 0.2s;
}

.cam-item:hover,
.cam-item.active {
  background-color: #1e293b;
  border-color: #3b82f6;
}

.cam-item-main {
  display: flex;
  align-items: center;
  gap: 6px;
  overflow: hidden;
}

.cam-item-main .name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 100px;
}

.cam-item-right {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

.dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}

.dot.online {
  background-color: #10b981;
}

.dot.offline {
  background-color: #ef4444;
}

.codec-badge {
  font-size: 9px;
  padding: 1px 3px;
  border-radius: 2px;
  font-weight: bold;
}

.codec-badge.h264 {
  background-color: #1d4ed8;
  color: #fff;
}

.codec-badge.h265 {
  background-color: #7c3aed;
  color: #fff;
}

/* ── 宫格 ── */
.grid-container {
  flex: 1;
  background-color: #000;
  border: 1px solid #111827;
  border-radius: 2px;
  padding: 1px;
  min-height: 0;
  overflow: hidden;
}

.grid-cell {
  background-color: #050811;
  border: 1px solid #0f172a;
  border-radius: 0;
  display: flex;
  overflow: hidden;
  position: relative;
  transition: all 0.15s;
}

.grid-cell.selected {
  outline: 2px solid #3b82f6;
  outline-offset: -2px;
  z-index: 5;
}

/* ── 单元格浮动 OSD 顶栏（专业监控 NVR 风格） ── */
.cell-header {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  padding: 4px 8px;
  background: linear-gradient(180deg, rgba(0, 0, 0, 0.85) 0%, rgba(0, 0, 0, 0.35) 65%, transparent 100%);
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 11px;
  z-index: 10;
  opacity: 0.85;
  transition: opacity 0.2s;
  pointer-events: auto;
}

.grid-cell:hover .cell-header {
  opacity: 1;
}

.cell-title {
  color: #fff;
  font-weight: 500;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.9);
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cell-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.stream-tag {
  cursor: pointer;
  font-size: 10px;
}

/* 状态小圆点 */
.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}

.status-dot.playing {
  background-color: #10b981;
}

.status-dot.loading,
.status-dot.init {
  background-color: #f59e0b;
  animation: blink 1s infinite;
}

.status-dot.error {
  background-color: #ef4444;
}

@keyframes blink {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.3; }
}

/* ── 播放器区域（占满整个单元格） ── */
.cell-player {
  width: 100%;
  height: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
  position: relative;
  background-color: #000;
  min-height: 0;
}

.video-wrapper {
  width: 100%;
  height: 100%;
  position: relative;
}

.video-player {
  width: 100%;
  height: 100%;
  object-fit: fill; /* 紧凑满屏无黑边，完全还原普通录像机监视屏输出效果 */
  background-color: #000;
  display: block;
}

.video-loading,
.video-error {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: #94a3b8;
  font-size: 12px;
  gap: 8px;
  background-color: #000;
  z-index: 2;
}

.cell-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  color: #475569;
  font-size: 11px;
  cursor: pointer;
  width: 100%;
  height: 100%;
  justify-content: center;
}

.cell-placeholder:hover {
  color: #64748b;
}

/* REC 徽章 */
.rec-badge {
  display: flex;
  align-items: center;
  gap: 3px;
  background-color: #dc2626;
  color: #fff;
  font-size: 9px;
  font-weight: bold;
  padding: 1px 4px;
  border-radius: 2px;
}

.rec-badge.mini {
  font-size: 9px;
}

.rec-dot {
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background-color: #fff;
  animation: blink 1s infinite;
}

.empty-text {
  text-align: center;
  color: #64748b;
  font-size: 12px;
  padding: 20px 0;
}

/* ── 移动端适配 (<= 768px) ── */
@media (max-width: 768px) {
  .live-toolbar {
    padding: 8px 10px;
    gap: 6px;
  }

  .toolbar-left {
    width: 100%;
    justify-content: space-between;
  }

  .toolbar-right {
    width: 100%;
    justify-content: space-between;
  }

  .control-label,
  .toolbar-divider,
  .btn-text-desktop {
    display: none !important;
  }

  .btn-text-mobile {
    display: inline;
  }

  .live-body {
    flex-direction: column;
    overflow: hidden;
  }

  .channel-sidebar {
    width: 100%;
    padding: 8px 10px;
    box-sizing: border-box;
    max-height: 92px;
  }

  .sidebar-header-row {
    margin-bottom: 6px;
  }

  .cam-list {
    flex-direction: row;
    overflow-x: auto;
    overflow-y: hidden;
    gap: 6px;
    padding-bottom: 2px;
  }

  .cam-item {
    flex-shrink: 0;
    padding: 5px 10px;
    gap: 6px;
  }

  .cam-item-main .name {
    max-width: 110px;
  }

  .grid-container {
    overflow-y: auto;
    padding: 2px;
  }

  .grid-cell {
    aspect-ratio: 16 / 9;
    min-height: 105px;
    border-radius: 4px;
  }

  .cell-title {
    max-width: 90px;
    font-size: 10px;
  }
}

/* ── 视口全屏 (专为 iOS iPhone 与不支持 DOM 全屏的移动端浏览器设计) ── */
.live-body.is-pseudo-fullscreen {
  position: fixed !important;
  top: 0 !important;
  left: 0 !important;
  right: 0 !important;
  bottom: 0 !important;
  width: 100vw !important;
  height: 100vh !important;
  height: 100dvh !important; /* 支持 iOS 15.4+ 动态视口高度，避开 Safari 地址栏 */
  z-index: 99999 !important;
  background-color: #000 !important;
  margin: 0 !important;
  padding: 0 !important;
  border-radius: 0 !important;
  display: flex !important;
  flex-direction: column !important;
}

.live-body.is-pseudo-fullscreen .grid-container {
  border: none !important;
  padding: 0 !important;
  height: 100% !important;
  width: 100% !important;
  background-color: #000 !important;
}

.live-body.is-pseudo-fullscreen .grid-cell {
  border-radius: 0 !important;
}

/* 浮动退出全屏按钮 (支持 iPhone 灵动岛与刘海屏安全区避让) */
.exit-fullscreen-btn {
  position: fixed;
  top: calc(env(safe-area-inset-top, 10px) + 12px);
  right: calc(env(safe-area-inset-right, 10px) + 12px);
  z-index: 100000;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 16px;
  background: rgba(15, 23, 42, 0.85);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  color: #fff;
  border: 1px solid rgba(255, 255, 255, 0.25);
  border-radius: 9999px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.6);
  transition: all 0.2s ease;
  user-select: none;
  -webkit-user-select: none;
}

.exit-fullscreen-btn:hover,
.exit-fullscreen-btn:active {
  background: rgba(37, 99, 235, 0.95);
  border-color: #3b82f6;
  transform: scale(1.02);
}
</style>

