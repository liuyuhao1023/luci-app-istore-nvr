<template>
  <div class="live-layout">
    <!-- 顶部操作栏 (仅保留监控查看与状态指示，严格与布局编辑分离) -->
    <div class="live-toolbar">
      <div class="toolbar-left">
        <span class="toolbar-title">实时视频监控中心</span>
        <el-dropdown trigger="click" @command="handleQuickLayoutSwitch">
          <el-button size="small" type="primary" plain class="layout-switch-btn">
            <el-icon><Grid /></el-icon>
            <span>布局: {{ currentLayoutName }}</span>
            <el-icon class="el-icon--right"><ArrowDown /></el-icon>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu class="layout-dropdown-menu">
              <el-dropdown-item-group title="标准监控分屏">
                <el-dropdown-item command="1x1" :class="{ 'is-active': activeLayoutKey === '1x1' }">单画面 (1×1)</el-dropdown-item>
                <el-dropdown-item command="2x2" :class="{ 'is-active': activeLayoutKey === '2x2' }">4 分屏 (2×2)</el-dropdown-item>
                <el-dropdown-item command="3x3" :class="{ 'is-active': activeLayoutKey === '3x3' }">9 分屏 (3×3)</el-dropdown-item>
                <el-dropdown-item command="4x4" :class="{ 'is-active': activeLayoutKey === '4x4' }">16 分屏 (4×4)</el-dropdown-item>
                <el-dropdown-item command="5x5" :class="{ 'is-active': activeLayoutKey === '5x5' }">25 分屏 (5×5)</el-dropdown-item>
                <el-dropdown-item command="6x6" :class="{ 'is-active': activeLayoutKey === '6x6' }">36 分屏 (6×6)</el-dropdown-item>
                <el-dropdown-item command="8x8" :class="{ 'is-active': activeLayoutKey === '8x8' }">64 分屏 (8×8)</el-dropdown-item>
              </el-dropdown-item-group>
              <el-dropdown-item-group title="自定义 12×12 布局" v-if="customLayouts && customLayouts.length > 0">
                <el-dropdown-item
                  v-for="cl in customLayouts"
                  :key="cl.id"
                  :command="cl.id"
                  :class="{ 'is-active': activeLayoutKey === cl.id }"
                >
                  {{ cl.name }} ({{ cl.slots.length }} 画面)
                </el-dropdown-item>
              </el-dropdown-item-group>
              <el-dropdown-item divided command="__goto_settings">
                <el-icon><Setting /></el-icon>
                <span>布局管理与画布设计...</span>
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-tag size="small" type="success" class="status-badge">
          系统就绪 {{ onlineCamerasCount }} / {{ cameras.length }} 路
        </el-tag>
      </div>

      <div class="toolbar-right">
        <!-- 画面填充模式切换：等比留黑边 vs 裁剪填满 -->
        <div class="fit-mode-wrapper">
          <span class="fit-mode-label">画面比例：</span>
          <el-radio-group v-model="fitMode" size="small" @change="handleFitModeChange">
            <el-radio-button value="contain" title="等比适应：保持真实比例无变形无裁剪，留黑边">
              等比适应
            </el-radio-button>
            <el-radio-button value="cover" title="裁切填满：100%铺满窗口无黑边">
              裁切填满
            </el-radio-button>
          </el-radio-group>
        </div>

        <el-divider direction="vertical" class="toolbar-divider" />

        <!-- 前往独立布局设置页面入口 -->
        <el-button size="small" type="primary" plain @click="$router.push('/settings')">
          <el-icon><Setting /></el-icon>
          <span class="btn-text-desktop">布局与窗口设置</span>
          <span class="btn-text-mobile">设置</span>
        </el-button>

        <el-divider direction="vertical" class="toolbar-divider" />

        <div class="toolbar-actions">
          <el-button size="small" @click="refreshAllStreams">
            <el-icon><Refresh /></el-icon>
            <span class="btn-text-desktop">刷新全部画面</span>
            <span class="btn-text-mobile">刷新</span>
          </el-button>
          <el-button size="small" @click="toggleFullScreen">
            <el-icon><FullScreen /></el-icon>
            <span>全屏</span>
          </el-button>
        </div>
      </div>
    </div>

    <!-- 主监控画面展示区 (100% 满屏网格，严禁拖拽与误触破坏结构) -->
    <div
      class="live-body"
      :class="{ 'is-pseudo-fullscreen': isPseudoFullScreen }"
      ref="fullScreenTarget"
    >
      <!-- 移动端或视口全屏下的退出按钮 -->
      <button
        v-if="isFullScreen || isPseudoFullScreen"
        class="exit-fullscreen-btn"
        @click="exitAllFullScreen"
        title="退出全屏"
      >
        <el-icon><Close /></el-icon>
        <span>退出全屏</span>
      </button>

      <!-- 视频画面宫格 (纯净监视墙：支持标准 Grid 均分与自定义 12x12 绝对坐标布局) -->
      <div
        class="grid-container"
        :class="{ 'is-custom-mode': isCustomLayout }"
        :style="isCustomLayout ? { position: 'relative', width: '100%', height: '100%', padding: '2px', boxSizing: 'border-box' } : gridStyle"
      >
        <div
          v-for="(slot, idx) in slots"
          :key="slot.id || `slot-${idx}`"
          class="grid-cell"
          :class="{
            selected: activeSlotIndex === idx,
            'is-empty': !slot.camera,
            dense: layoutCount >= 25,
            'is-custom-slot': isCustomLayout
          }"
          :style="isCustomLayout ? {
            position: 'absolute',
            left: `calc(${((slot.x || 0) / 12) * 100}% + 2px)`,
            top: `calc(${((slot.y || 0) / 12) * 100}% + 2px)`,
            width: `calc(${((slot.w || 4) / 12) * 100}% - 4px)`,
            height: `calc(${((slot.h || 4) / 12) * 100}% - 4px)`
          } : {}"
          :ref="el => setSlotRef(el as HTMLElement | null, idx)"
          @click="activeSlotIndex = idx"
        >
          <!-- 单元格顶部信息栏 -->
          <div class="cell-header">
            <span class="cell-title">
              #{{ idx + 1 }} {{ slot.camera ? slot.camera.name : '空闲窗口' }}
            </span>

            <div class="cell-actions" v-if="slot.camera">
              <span v-if="slot.camera.is_recording" class="rec-badge">
                <span class="rec-dot"></span> REC
              </span>
              <!-- 码流类型/离线标签 -->
              <el-tag
                size="small"
                :type="slotStatus[idx] === 'offline' ? 'info' : (slot.streamType === 'main' ? 'danger' : 'info')"
                class="stream-tag"
                @click.stop="slotStatus[idx] !== 'offline' && toggleStreamType(slot, idx)"
              >
                {{ slotStatus[idx] === 'offline' ? '离线' : (slot.streamType === 'main' ? '主码流' : '子码流') }}
              </el-tag>
              <!-- 播放状态指示点 -->
              <span class="status-dot" :class="slotStatus[idx]"></span>
              <!-- 单路画面放大/全屏播放按钮 (支持 iOS Safari 原生全屏与 PC DOM 全屏) -->
              <el-button
                circle
                size="small"
                type="primary"
                plain
                icon="FullScreen"
                title="单画面全屏查看"
                @click.stop="toggleSlotFullScreen(idx)"
              />
            </div>
          </div>

          <!-- 播放器区域 (支持双击单路全屏放大) -->
          <div
            class="cell-player"
            @dblclick="slot.camera && toggleSlotFullScreen(idx)"
          >
            <!-- 1. 已加载绑定的摄像头 -->
            <div v-if="slot.camera" class="video-wrapper">
              <video
                :ref="el => setVideoRef(el as HTMLVideoElement | null, idx)"
                class="video-player"
                :style="{ objectFit: fitMode }"
                autoplay
                muted
                playsinline
                webkit-playsinline="true"
                x5-playsinline="true"
                x5-video-player-type="h5"
                x5-video-player-fullscreen="true"
              ></video>

              <!-- 正在连接视频流浮层 -->
              <div v-if="slotStatus[idx] === 'loading' || !slotStatus[idx] || slotStatus[idx] === 'init'" class="video-loading">
                <el-icon class="is-loading" :size="28" color="#3b82f6"><Loading /></el-icon>
                <span>正在连接视频流...</span>
              </div>

              <!-- 设备离线状态层 (离线时直接展示，杜绝无限连接转圈) -->
              <div v-if="slotStatus[idx] === 'offline'" class="video-offline">
                <div class="offline-icon-circle">
                  <el-icon :size="layoutCount >= 25 ? 20 : 36"><VideoCameraFilled /></el-icon>
                </div>
                <div class="offline-text-group">
                  <span class="offline-title">设备离线</span>
                  <span v-if="layoutCount < 25" class="offline-subtitle">
                    {{ slot.camera.ip }}{{ slot.camera.rtsp_port ? `:${slot.camera.rtsp_port}` : '' }} · 暂无信号
                  </span>
                </div>
                <el-button
                  v-if="layoutCount < 36"
                  size="small"
                  type="info"
                  plain
                  class="offline-retry-btn"
                  :loading="testingSlotIdx === idx"
                  @click.stop="handleManualTestSlot(idx)"
                >
                  <el-icon v-if="testingSlotIdx !== idx"><Refresh /></el-icon>
                  <span>{{ layoutCount >= 25 ? '重试' : '检查连接' }}</span>
                </el-button>
              </div>

              <!-- 连接异常状态层 -->
              <div v-if="slotStatus[idx] === 'error'" class="video-error">
                <el-icon :size="32" color="#ef4444"><Warning /></el-icon>
                <span>视频流中断</span>
                <el-button size="small" type="primary" @click.stop="retrySlot(idx)">点击重试</el-button>
              </div>
            </div>

            <!-- 2. 空白监控窗口：居中摄像头图标及「加载摄像头」入口 -->
            <div v-else class="cell-placeholder" @click="openCameraPicker(idx)">
              <div class="empty-icon-circle">
                <el-icon :size="36"><VideoCamera /></el-icon>
              </div>
              <span class="empty-title">当前窗口未配置画面</span>
              <el-button size="small" type="primary" class="load-cam-btn" @click.stop="openCameraPicker(idx)">
                <el-icon><Plus /></el-icon>
                <span>加载摄像头</span>
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 摄像头选择弹窗 (支持搜索、状态筛选、禁用已绑定摄像头) -->
    <el-dialog
      v-model="pickerVisible"
      :title="`为 监控窗口 #${pickerSlotIndex + 1} 加载摄像头`"
      width="640px"
      destroy-on-close
      class="camera-picker-dialog"
    >
      <div class="picker-filter-bar">
        <el-input
          v-model="pickerSearch"
          placeholder="按摄像头名称、IP 地址搜索..."
          clearable
          prefix-icon="Search"
          style="flex: 1;"
        />
        <el-radio-group v-model="pickerStatusFilter" size="default">
          <el-radio-button value="all">全部 ({{ cameras.length }})</el-radio-button>
          <el-radio-button value="online">在线 ({{ onlineCamerasCount }})</el-radio-button>
          <el-radio-button value="offline">离线 ({{ cameras.length - onlineCamerasCount }})</el-radio-button>
        </el-radio-group>
      </div>

      <div class="picker-list" v-if="filteredPickerCameras.length > 0">
        <div
          v-for="cam in filteredPickerCameras"
          :key="cam.id"
          class="picker-item"
          :class="{
            selected: selectedPickerCamId === cam.id,
            disabled: isCameraBoundInOtherSlot(cam.id, pickerSlotIndex)
          }"
          @click="handlePickerSelect(cam)"
        >
          <div class="picker-item-left">
            <span class="online-dot" :class="cam.is_online ? 'online' : 'offline'"></span>
            <div>
              <div class="picker-cam-name">{{ cam.name }}</div>
              <div class="picker-cam-desc">
                {{ cam.ip }}:{{ cam.rtsp_port || 554 }} · {{ cam.brand || 'RTSP' }}
                <span v-if="cam.video_codec" style="margin-left: 6px;">({{ cam.video_codec }})</span>
              </div>
            </div>
          </div>

          <div class="picker-item-right">
            <!-- 已经加载的摄像头不能在其他窗口重复绑定 -->
            <span v-if="getBoundSlotName(cam.id, pickerSlotIndex)" class="already-bound-badge">
              {{ getBoundSlotName(cam.id, pickerSlotIndex) }}
            </span>
            <el-tag v-else-if="cam.is_online" type="success" size="small">就绪在线</el-tag>
            <el-tag v-else type="info" size="small">设备离线</el-tag>

            <el-radio
              :value="cam.id"
              v-model="selectedPickerCamId"
              :disabled="isCameraBoundInOtherSlot(cam.id, pickerSlotIndex)"
              @click.stop
            >
              &nbsp;
            </el-radio>
          </div>
        </div>
      </div>

      <!-- 无可用摄像头空状态 -->
      <div v-else class="picker-empty">
        <el-empty description="暂无可用的摄像头设备">
          <el-button type="primary" @click="$router.push('/cameras')">前往摄像头管理添加</el-button>
        </el-empty>
      </div>

      <template #footer>
        <div class="dialog-footer">
          <el-button @click="pickerVisible = false">取消</el-button>
          <el-button
            type="primary"
            :disabled="!selectedPickerCamId"
            :loading="bindingLoading"
            @click="confirmPickerSelection"
          >
            确认加载至此窗口
          </el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import Hls from 'hls.js'
import api from '../api'

// ─── 类型定义 ───────────────────────────────────────
interface Slot {
  id?: string
  camera: any | null
  streamType: 'main' | 'sub'
  hlsUrl?: string
  x?: number
  y?: number
  w?: number
  h?: number
}

type SlotStatusType = 'init' | 'loading' | 'playing' | 'error' | 'offline'

// ─── 状态 ────────────────────────────────────────────
const cameras = ref<any[]>([])
const slots = ref<Slot[]>([])
const customLayouts = ref<any[]>([])
const slotStatus = ref<Record<number, SlotStatusType>>({})
const activeSlotIndex = ref<number>(0)
const testingSlotIdx = ref<number | null>(null)
const isFullScreen = ref(false)
const isPseudoFullScreen = ref(false)
const fullScreenTarget = ref<HTMLElement | null>(null)
const slotRefs = ref<Record<number, HTMLElement | null>>({})
const isMobile = ref(window.innerWidth <= 768)
const fitMode = ref<'contain' | 'cover'>('contain')

const updateIsMobile = () => {
  isMobile.value = window.innerWidth <= 768
}

// 当前激活的布局类型及窗口数量 (由后端持久化读取)
const activeLayoutKey = ref<string>('2x2')
const layoutCount = ref<number>(4)

const isCustomLayout = computed(() => {
  return activeLayoutKey.value.startsWith('custom_')
})

const currentLayoutName = computed(() => {
  if (isCustomLayout.value) {
    const cl = customLayouts.value.find((c) => c.id === activeLayoutKey.value)
    return cl ? cl.name : `自定义布局 (${layoutCount.value} 画面)`
  }
  const map: Record<string, string> = {
    '1x1': '单画面 (1×1)',
    '2x2': '四分屏 (2×2)',
    '3x3': '九分屏 (3×3)',
    '4x4': '十六分屏 (4×4)',
    '5x5': '二十五分屏 (5×5)',
    '6x6': '三十六分屏 (6×6)',
    '8x8': '六十四分屏 (8×8)',
  }
  return map[activeLayoutKey.value] || `${layoutCount.value} 画面`
})

const onlineCamerasCount = computed(() => {
  return cameras.value.filter((c) => c.is_online).length
})

// hls 实例映射：slot idx → Hls instance
const hlsInstances = ref<Record<number, Hls>>({})
// video 元素引用：slot idx → HTMLVideoElement
const videoRefs: Record<number, HTMLVideoElement | null> = {}

// ─── 摄像头选择弹窗状态 ────────────────────────────────
const pickerVisible = ref(false)
const pickerSlotIndex = ref<number>(0)
const selectedPickerCamId = ref<number | null>(null)
const pickerSearch = ref('')
const pickerStatusFilter = ref<'all' | 'online' | 'offline'>('all')
const bindingLoading = ref(false)

const setSlotRef = (el: HTMLElement | null, idx: number) => {
  slotRefs.value[idx] = el
}

// ─── video ref 收集 ──────────────────────────────────
const setVideoRef = (el: HTMLVideoElement | null, idx: number) => {
  videoRefs[idx] = el
  if (el) {
    el.addEventListener('webkitbeginfullscreen', () => {
      isFullScreen.value = true
    })
    el.addEventListener('webkitendfullscreen', () => {
      isFullScreen.value = false
    })
  }
}

// ─── 切换画面填充模式 ─────────────────────────────────
const handleFitModeChange = async (val: string | number | boolean | undefined) => {
  const mode = val as 'contain' | 'cover'
  try {
    await api.setLayoutFitMode(mode)
    ElMessage.success(`画面比例已调整为: ${mode === 'cover' ? '裁切填满 (无黑边)' : '等比适应 (原比例)'}`)
  } catch (e: any) {
    ElMessage.error('持久化比例设置失败: ' + e.message)
  }
}

// ─── 检查摄像头是否已被其他窗口绑定 ─────────────────────
const isCameraBoundInOtherSlot = (camId: number, currentSlotIdx: number): boolean => {
  return slots.value.some((s, idx) => idx !== currentSlotIdx && s.camera && s.camera.id === camId)
}

const getBoundSlotName = (camId: number, currentSlotIdx: number): string => {
  const foundIdx = slots.value.findIndex((s, idx) => idx !== currentSlotIdx && s.camera && s.camera.id === camId)
  if (foundIdx !== -1) {
    return `已在窗口 #${foundIdx + 1} 播放`
  }
  return ''
}

const filteredPickerCameras = computed(() => {
  let list = cameras.value
  if (pickerStatusFilter.value === 'online') {
    list = list.filter((c) => c.is_online)
  } else if (pickerStatusFilter.value === 'offline') {
    list = list.filter((c) => !c.is_online)
  }
  if (pickerSearch.value.trim()) {
    const q = pickerSearch.value.trim().toLowerCase()
    list = list.filter(
      (c) =>
        c.name.toLowerCase().includes(q) ||
        (c.ip && c.ip.toLowerCase().includes(q)) ||
        (c.brand && c.brand.toLowerCase().includes(q))
    )
  }
  return list
})

// ─── 打开摄像头加载选择器 ─────────────────────────────
const openCameraPicker = (slotIdx: number) => {
  pickerSlotIndex.value = slotIdx
  const currentCam = slots.value[slotIdx]?.camera
  selectedPickerCamId.value = currentCam ? currentCam.id : null
  pickerSearch.value = ''
  pickerStatusFilter.value = 'all'
  pickerVisible.value = true
}

const handlePickerSelect = (cam: any) => {
  if (isCameraBoundInOtherSlot(cam.id, pickerSlotIndex.value)) {
    ElMessage.warning(`该摄像头已在窗口 #${getBoundSlotName(cam.id, pickerSlotIndex.value)} 绑定，请勿重复绑定`)
    return
  }
  selectedPickerCamId.value = cam.id
}

// 确认选择并即时绑定持久化到后端数据库
const confirmPickerSelection = async () => {
  if (!selectedPickerCamId.value) return
  const slotIdx = pickerSlotIndex.value
  const targetCam = cameras.value.find((c) => c.id === selectedPickerCamId.value)
  if (!targetCam) return

  bindingLoading.value = true
  try {
    await api.bindLayoutSlot({
      layout: activeLayoutKey.value,
      slot_index: slotIdx,
      camera_id: targetCam.id,
      stream_type: 'main',
    })

    const slot = slots.value[slotIdx]
    if (slot) {
      slot.camera = targetCam
      slot.streamType = 'main'
      pickerVisible.value = false
      ElMessage.success(`窗口 #${slotIdx + 1} 已成功绑定 ${targetCam.name}，正在拉取视频流...`)
      nextTick(() => loadSlotStream(slot, slotIdx))
    }
  } catch (e: any) {
    ElMessage.error('持久化绑定失败: ' + e.message)
  } finally {
    bindingLoading.value = false
  }
}

// ─── NVR 级播放看门狗 (防卡死、防休眠假死、掉线自愈) ────────
interface WatchdogItem {
  lastCurrentTime: number
  stallCount: number
  retryCount: number
  loadingTicks: number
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

// ─── 加载视频流 (HLS 架构与多级自愈) ──────────────────
const loadSlotStream = async (slot: Slot, idx: number) => {
  if (!slot.camera) return

  // 1. 如果摄像头明确离线，立即显示离线状态，杜绝无限连接转圈
  if (slot.camera.is_online === false) {
    destroyHls(idx)
    slotStatus.value[idx] = 'offline'
    return
  }

  destroyHls(idx)
  slotStatus.value[idx] = 'loading'

  try {
    const res: any = await api.requestStream(slot.camera.id, slot.streamType)
    if (res.code !== 0 || !res.data) {
      slotStatus.value[idx] = 'offline'
      return
    }

    if (res.data.is_online === false) {
      slotStatus.value[idx] = 'offline'
      if (slot.camera) slot.camera.is_online = false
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
        backBufferLength: 5,            // NVR 级低内存策略：仅保留 5 秒历史缓冲
        maxBufferLength: 6,             // 前向缓冲 6 秒
        maxMaxBufferLength: 10,         // 最大前向缓冲 10 秒
        maxBufferSize: 30 * 1000 * 1000,// 30MB 内存上限保护
        liveSyncDurationCount: 3,       // 目标延迟保存在 3 个分片
        liveMaxLatencyDurationCount: 6, // 超过 6 个分片自动追帧
        maxLiveSyncPlaybackRate: 1.15,  // 追帧时 1.15 倍速平滑赶上实时画面
        liveDurationInfinity: true,     // 无限时长直播
        highBufferWatchdogPeriod: 2,    // 缓冲区健康自检
        manifestLoadingTimeOut: 8000,
        manifestLoadingMaxRetry: 3,
        manifestLoadingRetryDelay: 1000,
        levelLoadingTimeOut: 8000,
        levelLoadingMaxRetry: 3,
        levelLoadingRetryDelay: 1000,
        fragLoadingTimeOut: 8000,
        fragLoadingMaxRetry: 3,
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
      let manifestFailures = 0

      hls.on(Hls.Events.ERROR, (_event, data) => {
        if (!data.fatal) return

        switch (data.type) {
          case Hls.ErrorTypes.NETWORK_ERROR:
            if (
              data.details === Hls.ErrorDetails.MANIFEST_LOAD_ERROR ||
              data.details === Hls.ErrorDetails.MANIFEST_LOAD_TIMEOUT
            ) {
              manifestFailures++
              if (manifestFailures >= 10) {
                slotStatus.value[idx] = 'error'
                setTimeout(() => {
                  if (slots.value[idx]?.camera?.id === slot.camera?.id) {
                    loadSlotStream(slot, idx)
                  }
                }, 3000)
                return
              }
              setTimeout(() => {
                if (hlsInstances.value[idx] === hls) {
                  hls.loadSource(hlsUrl)
                  hls.startLoad()
                }
              }, 1200)
            } else {
              hls.startLoad()
            }
            break
          case Hls.ErrorTypes.MEDIA_ERROR:
            mediaRecoveryCount++
            if (mediaRecoveryCount <= 2) {
              hls.recoverMediaError()
            } else if (mediaRecoveryCount === 3) {
              hls.swapAudioCodec()
              hls.recoverMediaError()
            } else {
              setTimeout(() => {
                if (slots.value[idx]?.camera?.id === slot.camera?.id) {
                  loadSlotStream(slot, idx)
                }
              }, 2000)
            }
            break
          default:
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
        slotStatus.value[idx] = 'offline'
      }
    } else {
      ElMessage.error('当前浏览器不支持 HLS 播放，请使用现代浏览器')
      slotStatus.value[idx] = 'error'
    }
  } catch (e: any) {
    slotStatus.value[idx] = 'offline'
  }
}

// ─── 运行播放看门狗 (2.5 秒心跳检测，卡死自动逐级自愈) ────────
const runPlaybackWatchdog = () => {
  const count = layoutCount.value
  for (let i = 0; i < count; i++) {
    const slot = slots.value[i]
    if (!slot || !slot.camera) continue

    if (slotStatus.value[i] === 'offline') {
      continue
    }

    const video = videoRefs[i]
    if (!video) continue

    let state = watchdogMap.get(i)
    if (!state) {
      state = { lastCurrentTime: -1, stallCount: 0, retryCount: 0, loadingTicks: 0 }
      watchdogMap.set(i, state)
    }

    if (slotStatus.value[i] === 'error') {
      state.retryCount++
      if (state.retryCount % 4 === 0) {
        loadSlotStream(slot, i)
      }
      continue
    }

    if (slotStatus.value[i] === 'loading' || slotStatus.value[i] === 'init') {
      state.loadingTicks = (state.loadingTicks || 0) + 1
      if (state.loadingTicks >= 5) {
        state.loadingTicks = 0
        loadSlotStream(slot, i)
      }
      continue
    } else {
      state.loadingTicks = 0
    }

    if (slotStatus.value[i] !== 'playing') {
      continue
    }

    if (video.paused && !video.ended) {
      video.play().catch(() => {})
    }

    const cur = video.currentTime

    if (state.lastCurrentTime >= 0 && Math.abs(cur - state.lastCurrentTime) < 0.05) {
      state.stallCount++

      if (state.stallCount === 2) {
        if (video.buffered && video.buffered.length > 0) {
          const bufEnd = video.buffered.end(video.buffered.length - 1)
          if (bufEnd - cur > 0.8) {
            video.currentTime = Math.max(0, bufEnd - 0.2)
            video.play().catch(() => {})
          }
        }
      }

      if (state.stallCount === 4) {
        const hls = hlsInstances.value[i]
        if (hls) {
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

      if (state.stallCount >= 6) {
        state.stallCount = 0
        state.lastCurrentTime = -1
        loadSlotStream(slot, i)
      }
    } else {
      state.lastCurrentTime = cur
      state.stallCount = 0
      state.retryCount = 0
    }
  }
}

// 页面可见性恢复处理 (手机切回/解锁屏/电脑换标签)
const handleVisibilityChange = () => {
  if (document.hidden) return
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

// ─── 手动检测槽位设备连接状态 ─────────────────────────────
const handleManualTestSlot = async (idx: number) => {
  const slot = slots.value[idx]
  if (!slot || !slot.camera) return

  testingSlotIdx.value = idx
  try {
    ElMessage.info(`正在探测 ${slot.camera.name} (${slot.camera.ip}) 连通性...`)
    const res: any = await api.refreshCamera(slot.camera.id)
    if (res.code === 0 && res.data && res.data.is_online) {
      ElMessage.success(`摄像头 ${slot.camera.name} 已成功连接！正在拉取视频流...`)
      slot.camera = res.data
      slotStatus.value[idx] = 'loading'
      await nextTick()
      loadSlotStream(slot, idx)
    } else {
      const reason = res.data?.last_offline_reason || res.message || '网络无法到达或端口未开放'
      ElMessage.warning(`摄像头 ${slot.camera.name} (${slot.camera.ip}) 仍处于离线状态: ${reason}`)
      if (res.data) {
        slot.camera = res.data
      }
      slotStatus.value[idx] = 'offline'
    }
  } catch (e: any) {
    ElMessage.error(`检测失败: ${e.message}`)
    slotStatus.value[idx] = 'offline'
  } finally {
    testingSlotIdx.value = null
  }
}

// ─── 重试单个槽位 ─────────────────────────────────────
const retrySlot = (idx: number) => {
  const slot = slots.value[idx]
  if (!slot?.camera) return
  if (slotStatus.value[idx] === 'offline' || !slot.camera.is_online) {
    handleManualTestSlot(idx)
  } else {
    loadSlotStream(slot, idx)
  }
}

// ─── 布局样式 (支持标准 1 到 64 路自适应 100% 满屏空间利用) ───
const gridStyle = computed(() => {
  const count = layoutCount.value
  if (isMobile.value) {
    const mobileCols = count === 1 ? 1 : (count <= 4 ? 2 : (count <= 16 ? 3 : 4))
    return {
      display: 'grid',
      gridTemplateColumns: `repeat(${mobileCols}, minmax(0, 1fr))`,
      gridAutoRows: 'max-content',
      alignContent: 'start',
      gap: count >= 25 ? '2px' : '4px',
      padding: '2px',
    }
  }
  const cols = Math.ceil(Math.sqrt(count))
  return {
    display: 'grid',
    gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))`,
    gridTemplateRows: `repeat(${cols}, minmax(0, 1fr))`,
    gap: count >= 25 ? '2px' : '3px',
    padding: '2px',
    height: '100%',
    width: '100%',
    boxSizing: 'border-box' as const,
  }
})

// ─── 主/子码流切换 ────────────────────────────────────
const toggleStreamType = (slot: Slot, idx: number) => {
  const nextType = slot.streamType === 'main' ? 'sub' : 'main'
  slot.streamType = nextType
  loadSlotStream(slot, idx)
  api.bindLayoutSlot({
    layout: activeLayoutKey.value,
    slot_index: idx,
    camera_id: slot.camera.id,
    stream_type: nextType,
  }).catch(() => {})
  ElMessage.success(`窗口 #${idx + 1} 已切换为${nextType === 'main' ? '主码流' : '子码流'}`)
}

// ─── 刷新全部流 ───────────────────────────────────────
const refreshAllStreams = () => {
  const stagger = layoutCount.value >= 25 ? 50 : 100
  slots.value.forEach((s, i) => {
    if (s.camera) {
      setTimeout(() => loadSlotStream(s, i), i * stagger)
    }
  })
  ElMessage.success(`正在刷新所有 ${layoutCount.value} 路监控视频流...`)
}

// ─── 全屏控制器 ───────────────────────────────────────
const toggleFullScreen = async () => {
  const el = fullScreenTarget.value
  if (!el) return

  if (isFullScreen.value || isPseudoFullScreen.value) {
    exitAllFullScreen()
    return
  }

  if (layoutCount.value === 1 && slots.value[0]?.camera && videoRefs[0]) {
    const v = videoRefs[0]
    if (typeof (v as any).webkitEnterFullscreen === 'function') {
      try {
        (v as any).webkitEnterFullscreen()
        isFullScreen.value = true
        return
      } catch (e) {
        console.warn('iOS webkitEnterFullscreen failed:', e)
      }
    }
  }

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
      console.warn('Native requestFullscreen failed:', e)
    }
  }

  isFullScreen.value = true
  isPseudoFullScreen.value = true
}

let elevatedSlotIdx = -1

// 单路画面全屏 (智能切换超清主码流)
const toggleSlotFullScreen = (idx: number) => {
  const video = videoRefs[idx]
  const slotEl = slotRefs.value[idx]
  const slot = slots.value[idx]

  if (slot && layoutCount.value > 4 && slot.streamType === 'sub') {
    elevatedSlotIdx = idx
    slot.streamType = 'main'
    loadSlotStream(slot, idx)
  }

  if (video && typeof (video as any).webkitEnterFullscreen === 'function') {
    try {
      (video as any).webkitEnterFullscreen()
      return
    } catch (e) {
      console.warn('webkitEnterFullscreen failed:', e)
    }
  }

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
          isFullScreen.value = true
          isPseudoFullScreen.value = true
        })
      } else {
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

  if (elevatedSlotIdx >= 0) {
    const s = slots.value[elevatedSlotIdx]
    if (s && layoutCount.value > 4) {
      s.streamType = 'sub'
      loadSlotStream(s, elevatedSlotIdx)
    }
    elevatedSlotIdx = -1
  }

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

  Object.values(videoRefs).forEach((v) => {
    if (v && typeof (v as any).webkitExitFullscreen === 'function') {
      try {
        (v as any).webkitExitFullscreen()
      } catch (_) {}
    }
  })
}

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

// ─── 后台设备状态同步 ──────────────────────────────────
let cameraPollTimer: any = null

const syncCameraStatus = async () => {
  try {
    const res: any = await api.getCameras()
    if (res.code === 0 && Array.isArray(res.data)) {
      cameras.value = res.data
      slots.value.forEach((s, idx) => {
        if (!s.camera) return
        const freshCam = res.data.find((c: any) => c.id === s.camera.id)
        if (!freshCam) return

        const wasOnline = s.camera.is_online
        s.camera = freshCam

        if (!wasOnline && freshCam.is_online) {
          loadSlotStream(s, idx)
        } else if (wasOnline && !freshCam.is_online) {
          slotStatus.value[idx] = 'offline'
          destroyHls(idx)
        }
      })
    }
  } catch (_) {}
}

// ─── 初始化系统布局与摄像头绑定 ─────────────────────────

const handleQuickLayoutSwitch = async (key: string) => {
  if (key === '__goto_settings') {
    router.push('/settings?tab=layout')
    return
  }
  await applyAndSaveLayout(key)
}

const applyAndSaveLayout = async (key: string) => {
  activeLayoutKey.value = key
  let count = 4
  let savedSlots: any[] = []

  if (key.startsWith('custom_')) {
    const cl = customLayouts.value.find((c) => c.id === key)
    if (cl && Array.isArray(cl.slots)) {
      count = cl.slots.length
      savedSlots = cl.slots
    }
  } else {
    const standardCountMap: Record<string, number> = {
      '1x1': 1, '2x2': 4, '3x3': 9, '4x4': 16, '5x5': 25, '6x6': 36, '8x8': 64,
    }
    count = standardCountMap[key] || 4
  }

  layoutCount.value = count

  const newSlots: Slot[] = []
  const newStatus: Record<number, SlotStatusType> = {}

  for (let i = 0; i < count; i++) {
    let matchedCam = null
    let streamType: 'main' | 'sub' = count === 1 ? 'main' : 'sub'
    let x = 0, y = 0, w = 4, h = 4, id = `slot_${i}`

    if (savedSlots[i]) {
      if (savedSlots[i].camera_id) {
        matchedCam = cameras.value.find((c) => c.id === savedSlots[i].camera_id) || null
      }
      if (savedSlots[i].stream_type) {
        streamType = savedSlots[i].stream_type
      }
      if (savedSlots[i].x !== undefined) x = savedSlots[i].x
      if (savedSlots[i].y !== undefined) y = savedSlots[i].y
      if (savedSlots[i].w !== undefined) w = savedSlots[i].w
      if (savedSlots[i].h !== undefined) h = savedSlots[i].h
      if (savedSlots[i].id) id = savedSlots[i].id
    } else if (i < cameras.value.length) {
      matchedCam = cameras.value[i]
    }

    newSlots.push({
      camera: matchedCam,
      streamType,
      x,
      y,
      w,
      h,
      id,
    })
    newStatus[i] = matchedCam ? (matchedCam.is_online ? 'init' : 'offline') : 'init'
  }

  slots.value = newSlots
  slotStatus.value = newStatus

  try {
    await api.saveLayout({
      active_layout: key,
      active_count: count,
      custom_layouts: customLayouts.value,
      fit_mode: fitMode.value,
    })
    ElMessage.success(`已切换至: ${currentLayoutName.value}`)
  } catch (e) {
    console.warn('保存布局设置失败', e)
  }

  refreshAllStreams()
}

onMounted(async () => {
  window.addEventListener('resize', updateIsMobile)
  document.addEventListener('visibilitychange', handleVisibilityChange)
  watchdogTimer = setInterval(runPlaybackWatchdog, 2500)

  try {
    const [camRes, layoutRes]: any[] = await Promise.all([
      api.getCameras(),
      api.getLayout(),
    ])

    if (camRes.code === 0) {
      cameras.value = camRes.data || []
    }

    let activeLayout = '2x2'
    let count = 4
    let savedSlots: any[] = []

    if (layoutRes.code === 0 && layoutRes.data) {
      const d = layoutRes.data
      activeLayout = d.active_layout || '2x2'
      count = d.active_count || 4
      customLayouts.value = d.custom_layouts || []
      fitMode.value = d.fit_mode || 'contain'

      if (activeLayout.startsWith('custom_')) {
        const cl = customLayouts.value.find((c) => c.id === activeLayout)
        if (cl && Array.isArray(cl.slots)) {
          count = cl.slots.length
          savedSlots = cl.slots
        }
      } else if (d.presets && d.presets[activeLayout]) {
        savedSlots = d.presets[activeLayout]
      }
    }

    activeLayoutKey.value = activeLayout
    layoutCount.value = count

    // 根据后端读取的绑定配置装载 slots
    const newSlots: Slot[] = []
    const newStatus: Record<number, SlotStatusType> = {}

    for (let i = 0; i < count; i++) {
      let matchedCam = null
      let streamType: 'main' | 'sub' = count === 1 ? 'main' : 'sub'
      let x = 0, y = 0, w = 4, h = 4, id = `slot_${i}`

      if (savedSlots[i]) {
        if (savedSlots[i].camera_id) {
          matchedCam = cameras.value.find((c) => c.id === savedSlots[i].camera_id) || null
        }
        if (savedSlots[i].stream_type) {
          streamType = savedSlots[i].stream_type
        }
        if (savedSlots[i].x !== undefined) x = savedSlots[i].x
        if (savedSlots[i].y !== undefined) y = savedSlots[i].y
        if (savedSlots[i].w !== undefined) w = savedSlots[i].w
        if (savedSlots[i].h !== undefined) h = savedSlots[i].h
        if (savedSlots[i].id) id = savedSlots[i].id
      }

      newSlots.push({
        camera: matchedCam,
        streamType,
        x,
        y,
        w,
        h,
        id,
      })
      newStatus[i] = matchedCam ? (matchedCam.is_online ? 'init' : 'offline') : 'init'
    }

    slots.value = newSlots
    slotStatus.value = newStatus

    const staggerDelay = count >= 25 ? 60 : (count > 4 ? 100 : 150)
    newSlots.forEach((s, i) => {
      if (s.camera) {
        if (s.camera.is_online) {
          setTimeout(() => loadSlotStream(s, i), i * staggerDelay)
        } else {
          slotStatus.value[i] = 'offline'
        }
      }
    })

    cameraPollTimer = setInterval(syncCameraStatus, 15000)
  } catch (e: any) {
    ElMessage.error('加载系统监控布局失败: ' + e.message)
  }
})

// ─── 销毁 ─────────────────────────────────────────────
onBeforeUnmount(() => {
  if (watchdogTimer) {
    clearInterval(watchdogTimer)
    watchdogTimer = null
  }
  if (cameraPollTimer) {
    clearInterval(cameraPollTimer)
    cameraPollTimer = null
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
  width: 100%;
  overflow: hidden;
}

.live-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: var(--monitor-toolbar-bg);
  border: 1px solid var(--monitor-toolbar-border);
  padding: 8px 16px;
  border-radius: 6px;
  margin-bottom: 6px;
  flex-shrink: 0;
  flex-wrap: wrap;
  gap: 8px;
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.toolbar-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-main);
}

.layout-badge {
  font-weight: 500;
}

.toolbar-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.fit-mode-wrapper {
  display: flex;
  align-items: center;
  gap: 6px;
}

.fit-mode-label {
  font-size: 12px;
  color: var(--text-muted);
}

.toolbar-divider {
  height: 18px;
  margin: 0 4px;
}

.toolbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* 主展示区域 (纯净监控墙，撑满全部垂直与水平空间) */
.live-body {
  flex: 1;
  display: flex;
  position: relative;
  overflow: hidden;
  background-color: var(--monitor-wall-bg);
  border-radius: 6px;
  width: 100%;
  height: 100%;
  transition: background-color 0.25s ease;
}

/* 伪全屏视口沉浸模式 */
.live-body.is-pseudo-fullscreen {
  position: fixed !important;
  top: 0 !important;
  left: 0 !important;
  width: 100vw !important;
  height: 100vh !important;
  z-index: 999999 !important;
  border-radius: 0 !important;
  margin: 0 !important;
  padding: 0 !important;
  background-color: #000 !important;
}

.exit-fullscreen-btn {
  position: absolute;
  top: 14px;
  right: 14px;
  z-index: 1000000;
  background: rgba(15, 23, 42, 0.85);
  color: #f1f5f9;
  border: 1px solid rgba(255, 255, 255, 0.25);
  border-radius: 20px;
  padding: 6px 14px;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 6px;
  backdrop-filter: blur(8px);
}

/* 网格监视墙 */
.grid-container {
  flex: 1;
  width: 100%;
  height: 100%;
  box-sizing: border-box;
  position: relative;
}

.grid-cell {
  background-color: var(--monitor-cell-bg);
  border: 1px solid var(--monitor-cell-border);
  border-radius: 4px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  position: relative;
  box-sizing: border-box;
  width: 100%;
  height: 100%;
  min-height: 0;
  min-width: 0;
  transition: border-color 0.2s, background-color 0.2s;
}

.grid-cell.selected {
  border-color: #3b82f6;
  box-shadow: 0 0 0 1px #3b82f6;
}

.grid-cell.is-empty {
  background-color: var(--monitor-empty-cell-bg);
  border: 1px dashed var(--monitor-empty-cell-border);
}

.cell-header {
  height: 30px;
  background: var(--monitor-cell-header-bg);
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 10px;
  flex-shrink: 0;
  z-index: 2;
  border-bottom: 1px solid var(--monitor-cell-header-border);
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.cell-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--monitor-cell-title-color);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cell-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.stream-tag {
  cursor: pointer;
  user-select: none;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #64748b;
}

.status-dot.playing {
  background: #22c55e;
  box-shadow: 0 0 6px rgba(34, 197, 94, 0.8);
}

.status-dot.loading,
.status-dot.init {
  background: #eab308;
}

.status-dot.error {
  background: #ef4444;
}

.status-dot.offline {
  background: #64748b;
  box-shadow: none;
}

.rec-badge {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  background: rgba(239, 68, 68, 0.15);
  color: #ef4444;
  border: 1px solid rgba(239, 68, 68, 0.4);
  padding: 1px 6px;
  border-radius: 4px;
  font-size: 10px;
  font-weight: 600;
}

.rec-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #ef4444;
  animation: blink 1.2s infinite;
}

@keyframes blink {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.3; }
}

.cell-player {
  flex: 1;
  position: relative;
  background: #000;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 0;
  min-width: 0;
}

.video-wrapper {
  width: 100%;
  height: 100%;
  position: relative;
  background: #000;
}

.video-player {
  width: 100%;
  height: 100%;
  display: block;
}

.video-loading,
.video-error {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  gap: 10px;
  background: var(--monitor-overlay-bg);
  color: var(--monitor-overlay-text);
  font-size: 13px;
  z-index: 5;
}

/* 离线设备专属展示层 (杜绝一直显示正在连接视频流) */
.video-offline {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  gap: 8px;
  background: var(--monitor-offline-bg);
  color: var(--monitor-offline-subtitle);
  font-size: 13px;
  z-index: 5;
  text-align: center;
  padding: 8px;
  box-sizing: border-box;
}

.offline-icon-circle {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  background: var(--monitor-offline-icon-bg);
  border: 1px solid var(--monitor-offline-icon-border);
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-muted);
  margin-bottom: 2px;
}

.grid-cell.dense .offline-icon-circle {
  width: 28px;
  height: 28px;
  margin-bottom: 0;
}

.offline-text-group {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
}

.offline-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--monitor-offline-title);
}

.grid-cell.dense .offline-title {
  font-size: 11px;
}

.offline-subtitle {
  font-size: 11px;
  color: var(--monitor-offline-subtitle);
  font-family: monospace;
}

.offline-retry-btn {
  margin-top: 4px;
}

/* 空白窗口占位展示 */
.cell-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: var(--monitor-empty-title-color);
  cursor: pointer;
  transition: all 0.2s;
  background: var(--monitor-placeholder-bg);
}

.cell-placeholder:hover {
  background: var(--monitor-placeholder-hover-bg);
}

.empty-icon-circle {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background: var(--monitor-empty-icon-bg);
  color: var(--monitor-empty-icon-color);
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
}

.cell-placeholder:hover .empty-icon-circle {
  background: rgba(59, 130, 246, 0.15);
  color: #3b82f6;
}

.empty-title {
  font-size: 13px;
  color: var(--monitor-empty-title-color);
}

.load-cam-btn {
  padding: 6px 16px;
}

/* 25 / 36 / 64 路高密矩阵监视墙专属精简样式 */
.grid-cell.dense .cell-header {
  height: 22px;
  padding: 0 4px;
}

.grid-cell.dense .cell-title {
  font-size: 11px;
}

.grid-cell.dense .rec-badge {
  display: none;
}

.grid-cell.dense .stream-tag {
  font-size: 10px;
  height: 18px;
  line-height: 16px;
  padding: 0 4px;
}

.grid-cell.dense .empty-icon-circle {
  width: 32px;
  height: 32px;
}

.grid-cell.dense .empty-title {
  display: none;
}

.grid-cell.dense .load-cam-btn {
  padding: 2px 6px;
  font-size: 11px;
}

/* 弹窗样式 */
.picker-filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 14px;
  flex-wrap: wrap;
}

.picker-list {
  max-height: 380px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.picker-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 14px;
  background: var(--card-inner-bg);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
}

.picker-item:hover:not(.disabled) {
  border-color: #3b82f6;
  background: var(--menu-hover-bg);
}

.picker-item.selected {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.12);
}

.picker-item.disabled {
  opacity: 0.55;
  cursor: not-allowed;
  background: var(--menu-hover-bg);
}

.picker-item-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.online-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.online-dot.online {
  background: #22c55e;
}

.online-dot.offline {
  background: #64748b;
}

.picker-cam-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-main);
}

.picker-cam-desc {
  font-size: 12px;
  color: var(--text-muted);
  margin-top: 2px;
}

.picker-item-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.already-bound-badge {
  font-size: 12px;
  color: #f59e0b;
  background: rgba(245, 158, 11, 0.1);
  padding: 2px 8px;
  border-radius: 4px;
  border: 1px solid rgba(245, 158, 11, 0.3);
}

@media (max-width: 768px) {
  .btn-text-desktop {
    display: none;
  }
  .btn-text-mobile {
    display: inline;
  }
  .grid-container {
    padding: 2px;
    gap: 4px;
  }
}
@media (min-width: 769px) {
  .btn-text-mobile {
    display: none;
  }
}
</style>
