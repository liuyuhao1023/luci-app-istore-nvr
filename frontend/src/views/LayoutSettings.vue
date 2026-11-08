<template>
  <div class="layout-settings-container">
    <!-- 顶部标题与操作栏 -->
    <div class="settings-header">
      <div class="header-left">
        <el-icon :size="24" color="#3b82f6"><Grid /></el-icon>
        <div>
          <h2 class="settings-title">监控画面布局与窗口绑定管理</h2>
          <p class="settings-subtitle">独立配置监控窗口排列与摄像头绑定关系，支持标准多宫格与 12×12 自定义布局独立记忆与断电重启持久化</p>
        </div>
      </div>
      <div class="header-actions">
        <el-button type="info" plain @click="handleCancel">
          <el-icon><RefreshLeft /></el-icon>
          <span>放弃变更</span>
        </el-button>
        <el-button type="warning" plain @click="handleResetDefault">
          <el-icon><Refresh /></el-icon>
          <span>恢复系统默认</span>
        </el-button>
        <el-button type="primary" :loading="saving" @click="handleSave">
          <el-icon><Check /></el-icon>
          <span>保存并应用配置</span>
        </el-button>
        <el-button type="success" plain @click="$router.push('/live')">
          <el-icon><VideoPlay /></el-icon>
          <span>前往监控预览</span>
        </el-button>
      </div>
    </div>

    <!-- 主配置区域 -->
    <div class="settings-body" v-loading="loading">
      <!-- 布局大类选择：标准多宫格 vs 12×12 自定义布局 -->
      <div class="config-card tab-switch-card">
        <div class="tab-switch-header">
          <div class="card-title">
            <el-icon><Monitor /></el-icon>
            <span>布局模式选择</span>
          </div>
          <el-radio-group v-model="layoutMode" size="default" class="layout-mode-selector">
            <el-radio-button value="standard">
              <el-icon><Grid /></el-icon>
              <span>标准多宫格 (1~64路)</span>
            </el-radio-button>
            <el-radio-button value="custom">
              <el-icon><DataBoard /></el-icon>
              <span>自定义画面布局 (自由拖拽设计)</span>
            </el-radio-button>
          </el-radio-group>
        </div>
        <p class="card-desc">
          {{ layoutMode === 'standard' ? '标准网格矩阵：窗口等宽等高均分填满屏幕，支持 1 到 64 画面经典监控墙。' : '12×12 可视化布局设计器：支持主次大屏、异形排列、画中画，窗口可拖拽位置、缩放尺寸并防重叠。' }}
        </p>
      </div>

      <!-- 模式一：标准多宫格布局配置 -->
      <template v-if="layoutMode === 'standard'">
        <!-- 1. 布局选择卡片 -->
        <div class="config-card">
          <div class="card-header-flex">
            <div>
              <div class="card-title">
                <el-icon><Grid /></el-icon>
                <span>第一步：选择标准监控网格规格</span>
              </div>
              <p class="card-desc">切换布局不会丢失其他规格的绑定记忆，各规格独立持久化存储</p>
            </div>
            <el-tag size="small" type="primary">
              当前激活布局: {{ currentStandardLayoutName }}
            </el-tag>
          </div>

          <div class="layout-picker">
            <div
              v-for="opt in layoutOptions"
              :key="opt.key"
              class="layout-option-card"
              :class="{ active: currentStandardLayoutKey === opt.key }"
              @click="switchStandardLayout(opt.key, opt.count)"
            >
              <div class="layout-icon-grid" :class="`grid-${opt.key}`">
                <span v-for="n in opt.count" :key="n" class="mini-cell"></span>
              </div>
              <div class="layout-info">
                <span class="layout-name">{{ opt.name }}</span>
                <span class="layout-badge">{{ opt.count }} 画面</span>
              </div>
              <div v-if="currentStandardLayoutKey === opt.key" class="active-badge">
                <el-icon><Check /></el-icon>
              </div>
            </div>
          </div>
        </div>

        <!-- 2. 标准布局窗口与摄像头绑定矩阵 -->
        <div class="config-card">
          <div class="card-header-flex">
            <div>
              <div class="card-title">
                <el-icon><Connection /></el-icon>
                <span>第二步：配置各窗口绑定的摄像头设备</span>
                <el-tag size="small" type="primary" style="margin-left: 10px;">
                  规格: {{ currentStandardLayoutName }} (共 {{ currentStandardCount }} 个窗口)
                </el-tag>
              </div>
              <p class="card-desc">点击窗口可选择或更换接入的摄像头；已绑定的摄像头不可被其他窗口重复选择</p>
            </div>
            <div class="card-header-tools">
              <el-button size="small" type="primary" plain @click="autoAssignStandardCameras">
                <el-icon><Plus /></el-icon>
                <span>顺序填入可用摄像头</span>
              </el-button>
              <el-button size="small" type="success" plain @click="setAllStandardSlotsStreamType('sub')">
                <el-icon><Operation /></el-icon>
                <span>全设为子码流(流畅推荐)</span>
              </el-button>
              <el-button size="small" type="warning" plain @click="setAllStandardSlotsStreamType('main')">
                <el-icon><VideoCamera /></el-icon>
                <span>全设为主码流(超清)</span>
              </el-button>
              <el-button size="small" type="danger" plain @click="clearAllStandardSlots">
                <el-icon><Delete /></el-icon>
                <span>清空当前绑定</span>
              </el-button>
            </div>
          </div>

          <!-- 窗口网格映射展示 (支持 64 路矩阵卡片) -->
          <div class="slots-grid" :style="standardGridStyle">
            <div
              v-for="(slot, idx) in currentStandardSlots"
              :key="`slot-box-${idx}`"
              class="slot-card"
              :class="{ bound: !!slot.camera_id, dense: currentStandardCount >= 25 }"
            >
              <div class="slot-card-header">
                <span class="slot-index-tag">窗口 #{{ idx + 1 }}</span>
                <div class="slot-header-actions" v-if="slot.camera_id">
                  <el-dropdown trigger="click" @command="(cmd: string) => handleStandardStreamTypeChange(idx, cmd)">
                    <el-tag size="small" :type="slot.stream_type === 'main' ? 'danger' : 'info'" class="cursor-pointer">
                      {{ slot.stream_type === 'main' ? '主码流 (超清)' : '子码流 (流畅)' }}
                      <el-icon><ArrowDown /></el-icon>
                    </el-tag>
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item command="main">主码流 (原始分辨率)</el-dropdown-item>
                        <el-dropdown-item command="sub">子码流 (低带宽流畅)</el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                  <el-button
                    circle
                    size="small"
                    type="danger"
                    icon="Delete"
                    title="解除此窗口绑定"
                    @click.stop="unbindStandardSlot(idx)"
                  />
                </div>
              </div>

              <!-- 已绑定内容展示 -->
              <div v-if="slot.camera_id" class="slot-card-body bound-body">
                <div class="camera-info-block">
                  <div class="cam-main-row">
                    <span class="online-indicator" :class="getCameraById(slot.camera_id)?.is_online ? 'online' : 'offline'"></span>
                    <span class="cam-name" :title="getCameraById(slot.camera_id)?.name">
                      {{ getCameraById(slot.camera_id)?.name || `摄像头 #${slot.camera_id}` }}
                    </span>
                  </div>
                  <div class="cam-sub-row">
                    <span class="cam-ip">{{ getCameraById(slot.camera_id)?.ip }}:{{ getCameraById(slot.camera_id)?.rtsp_port || 554 }}</span>
                    <el-tag size="small" type="success" v-if="getCameraById(slot.camera_id)?.is_online">在线</el-tag>
                    <el-tag size="small" type="info" v-else>离线</el-tag>
                  </div>
                  <div class="cam-meta-row">
                    <span class="meta-item">协议: {{ getCameraById(slot.camera_id)?.brand || '通用 RTSP' }}</span>
                    <span class="meta-item" v-if="getCameraById(slot.camera_id)?.video_codec">
                      编码: {{ getCameraById(slot.camera_id)?.video_codec }}
                    </span>
                  </div>
                </div>

                <div class="slot-card-footer">
                  <el-button size="small" type="primary" plain @click="openStandardCameraPicker(idx)">
                    <el-icon><Switch /></el-icon>
                    <span>更换摄像头</span>
                  </el-button>
                </div>
              </div>

              <!-- 未绑定 (空闲窗口) -->
              <div v-else class="slot-card-body empty-body" @click="openStandardCameraPicker(idx)">
                <div class="empty-icon-wrap">
                  <el-icon :size="36"><VideoCamera /></el-icon>
                </div>
                <span class="empty-label">暂未绑定摄像头</span>
                <el-button size="small" type="primary" @click.stop="openStandardCameraPicker(idx)">
                  <el-icon><Plus /></el-icon>
                  <span>分配摄像头</span>
                </el-button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 模式二：12×12 自定义布局编辑器 -->
      <template v-else>
        <!-- 1. 自定义布局方案列表与管理 -->
        <div class="config-card">
          <div class="card-header-flex">
            <div>
              <div class="card-title">
                <el-icon><Collection /></el-icon>
                <span>自定义布局方案管理</span>
              </div>
              <p class="card-desc">选择要编辑的自定义方案，或新建、复制、重命名布局方案</p>
            </div>
            <div class="card-header-tools">
              <el-button size="small" type="primary" @click="handleCreateCustomLayout">
                <el-icon><Plus /></el-icon>
                <span>新建自定义方案</span>
              </el-button>
            </div>
          </div>

          <!-- 自定义方案选择栏 -->
          <div class="custom-layout-list">
            <div
              v-for="cl in customLayouts"
              :key="cl.id"
              class="custom-layout-item"
              :class="{
                selected: currentCustomLayoutId === cl.id,
                'is-active-app': activeLayoutKey === cl.id
              }"
              @click="currentCustomLayoutId = cl.id"
            >
              <div class="custom-item-top">
                <span class="custom-name">{{ cl.name }}</span>
                <el-tag size="small" type="success" v-if="activeLayoutKey === cl.id">当前使用</el-tag>
              </div>
              <div class="custom-item-meta">
                <span>{{ cl.slots.length }} 个窗口</span>
                <span>12×12 相对网格</span>
              </div>
              <div class="custom-item-actions">
                <el-button
                  v-if="activeLayoutKey !== cl.id"
                  size="small"
                  type="primary"
                  plain
                  @click.stop="setActiveCustomLayout(cl.id)"
                >
                  设为当前使用
                </el-button>
                <el-button
                  size="small"
                  type="info"
                  plain
                  @click.stop="handleRenameCustomLayout(cl)"
                >
                  重命名
                </el-button>
                <el-button
                  size="small"
                  type="warning"
                  plain
                  @click.stop="handleDuplicateCustomLayout(cl)"
                >
                  复制
                </el-button>
                <el-button
                  v-if="customLayouts.length > 1"
                  size="small"
                  type="danger"
                  plain
                  @click.stop="handleDeleteCustomLayout(cl.id)"
                >
                  删除
                </el-button>
              </div>
            </div>
          </div>
        </div>

        <!-- 2. 可视化交互画布 (拖拽移动、缩放尺寸、网格吸附、防重叠碰撞) -->
        <div class="config-card" v-if="selectedCustomLayout">
          <div class="card-header-flex">
            <div>
              <div class="card-title">
                <el-icon><EditPen /></el-icon>
                <span>12×12 可视化画布设计器：{{ selectedCustomLayout.name }}</span>
              </div>
              <p class="card-desc">
                按住卡片头部拖拽位置，拖拽右侧/下侧/右下把手调整尺寸。自动吸附 12×12 网格并严格防重叠
              </p>
            </div>
            <div class="card-header-tools">
              <el-button size="small" type="primary" plain @click="addSlotToCustomLayout">
                <el-icon><Plus /></el-icon>
                <span>添加新窗口</span>
              </el-button>
              <el-dropdown trigger="click" @command="applyQuickTemplate">
                <el-button size="small" type="info" plain>
                  <el-icon><SetUp /></el-icon>
                  <span>套用经典预设模板</span>
                  <el-icon><ArrowDown /></el-icon>
                </el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="1_5">1大5小 (主次模式)</el-dropdown-item>
                    <el-dropdown-item command="1_7">1大7小 (全景环绕)</el-dropdown-item>
                    <el-dropdown-item command="2_2_asym">不对称双主屏 (2大2小)</el-dropdown-item>
                    <el-dropdown-item command="pip">画中画模式 (主屏+右下角浮窗)</el-dropdown-item>
                    <el-dropdown-item command="3_4">3大4小 错落排布</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
              <el-button size="small" type="success" plain @click="autoAssignCustomCameras">
                <el-icon><Connection /></el-icon>
                <span>顺序分配摄像头</span>
              </el-button>
              <el-button size="small" type="warning" plain @click="setAllCustomSlotsStreamType('sub')">
                <el-icon><Operation /></el-icon>
                <span>全设为子码流</span>
              </el-button>
              <el-button size="small" type="danger" plain @click="clearAllCustomSlots">
                <el-icon><Delete /></el-icon>
                <span>清空窗口</span>
              </el-button>
            </div>
          </div>

          <!-- 画布主体容器 -->
          <div class="canvas-outer-wrapper">
            <div
              class="canvas-container"
              ref="canvasRef"
              @mousemove="handleCanvasMouseMove"
              @mouseup="handleCanvasMouseUp"
              @mouseleave="handleCanvasMouseUp"
            >
              <!-- 12x12 网格参考线背景 -->
              <div class="grid-mesh">
                <div v-for="r in 12" :key="`r-${r}`" class="mesh-row">
                  <div v-for="c in 12" :key="`c-${c}`" class="mesh-cell"></div>
                </div>
              </div>

              <!-- 窗口卡片列表 (绝对百分比定位) -->
              <div
                v-for="(slot, idx) in selectedCustomLayout.slots"
                :key="slot.id"
                class="canvas-slot"
                :class="{
                  selected: selectedSlotId === slot.id,
                  'is-dragging': draggingSlotId === slot.id,
                  'is-resizing': resizingSlotId === slot.id,
                  'has-conflict': conflictSlotId === slot.id
                }"
                :style="{
                  left: (slot.x / 12) * 100 + '%',
                  top: (slot.y / 12) * 100 + '%',
                  width: (slot.w / 12) * 100 + '%',
                  height: (slot.h / 12) * 100 + '%'
                }"
                @click.stop="selectedSlotId = slot.id"
              >
                <!-- 卡片顶部拖拽把手区 -->
                <div
                  class="canvas-slot-header"
                  @mousedown.stop="startDrag(slot, $event)"
                >
                  <div class="slot-head-left">
                    <span class="slot-badge-idx">#{{ idx + 1 }}</span>
                    <span class="slot-coord-text">({{ slot.x }},{{ slot.y }}) {{ slot.w }}×{{ slot.h }}</span>
                  </div>
                  <div class="slot-head-right">
                    <el-icon
                      class="slot-remove-btn"
                      title="删除此窗口"
                      @click.stop="removeCustomSlot(idx)"
                    >
                      <Close />
                    </el-icon>
                  </div>
                </div>

                <!-- 卡片内部摄像头绑定信息 -->
                <div class="canvas-slot-body">
                  <div v-if="slot.camera_id" class="canvas-cam-info">
                    <div class="cam-title-row">
                      <span class="online-indicator" :class="getCameraById(slot.camera_id)?.is_online ? 'online' : 'offline'"></span>
                      <span class="cam-text-name" :title="getCameraById(slot.camera_id)?.name">
                        {{ getCameraById(slot.camera_id)?.name }}
                      </span>
                    </div>
                    <div class="cam-info-tags">
                      <el-tag
                        size="small"
                        :type="slot.stream_type === 'main' ? 'danger' : 'info'"
                        class="cursor-pointer"
                        @click.stop="toggleCustomSlotStream(slot)"
                      >
                        {{ slot.stream_type === 'main' ? '主码流' : '子码流' }}
                      </el-tag>
                      <el-button
                        size="small"
                        type="primary"
                        plain
                        class="mini-btn"
                        @click.stop="openCustomCameraPicker(idx)"
                      >
                        更换
                      </el-button>
                    </div>
                  </div>

                  <div v-else class="canvas-unbound-box" @click="openCustomCameraPicker(idx)">
                    <el-icon :size="20"><Plus /></el-icon>
                    <span>分配摄像头</span>
                  </div>
                </div>

                <!-- 8 方向与关键边角拉伸缩放手柄 -->
                <div class="resize-handle handle-br" title="按住拖拽调整宽高" @mousedown.stop="startResize(slot, 'br', $event)"></div>
                <div class="resize-handle handle-r" title="调整宽度" @mousedown.stop="startResize(slot, 'r', $event)"></div>
                <div class="resize-handle handle-b" title="调整高度" @mousedown.stop="startResize(slot, 'b', $event)"></div>
              </div>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- 摄像头选择弹窗 (标准布局与自定义布局公用) -->
    <el-dialog
      v-model="pickerVisible"
      :title="`为 窗口 #${pickerSlotIndex + 1} 选择绑定摄像头`"
      width="680px"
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
              <div class="picker-cam-desc">{{ cam.ip }}:{{ cam.rtsp_port || 554 }} · {{ cam.brand || 'RTSP' }}</div>
            </div>
          </div>

          <div class="picker-item-right">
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

      <div v-else class="picker-empty">
        <el-empty description="未匹配到可用摄像头">
          <el-button type="primary" @click="$router.push('/cameras')">前往摄像头接入管理</el-button>
        </el-empty>
      </div>

      <template #footer>
        <div class="dialog-footer">
          <el-button @click="pickerVisible = false">取消</el-button>
          <el-button
            type="primary"
            :disabled="!selectedPickerCamId"
            @click="confirmPickerSelection"
          >
            确认绑定此摄像头
          </el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'

// ─── 类型定义 ───────────────────────────────────────
interface StandardSlotConfig {
  slot_index: number
  camera_id: number | null
  stream_type: 'main' | 'sub'
}

interface CustomSlotConfig {
  id: string
  slot_index: number
  x: number
  y: number
  w: number
  h: number
  camera_id: number | null
  stream_type: 'main' | 'sub'
}

interface CustomLayoutConfig {
  id: string
  name: string
  grid_cols: number
  grid_rows: number
  slots: CustomSlotConfig[]
  is_default?: boolean
  updated_at?: string
}

const layoutOptions = [
  { key: '1x1', name: '单画面 (1×1)', count: 1 },
  { key: '2x2', name: '四分屏 (2×2)', count: 4 },
  { key: '3x3', name: '九分屏 (3×3)', count: 9 },
  { key: '4x4', name: '十六分屏 (4×4)', count: 16 },
  { key: '5x5', name: '二十五分屏 (5×5)', count: 25 },
  { key: '6x6', name: '三十六分屏 (6×6)', count: 36 },
  { key: '8x8', name: '六十四分屏 (8×8)', count: 64 },
]

const loading = ref(false)
const saving = ref(false)
const cameras = ref<any[]>([])

// 页面大类标签：'standard' | 'custom'
const layoutMode = ref<'standard' | 'custom'>('standard')

// 全局活动布局标识 (如 '2x2' 或 'custom_1')
const activeLayoutKey = ref<string>('2x2')
const fitMode = ref<string>('contain')

// ─── 标准多宫格状态 ──────────────────────────────────
const currentStandardLayoutKey = ref<string>('2x2')
const currentStandardCount = ref<number>(4)
const presetsMap = ref<Record<string, StandardSlotConfig[]>>({
  '1x1': [],
  '2x2': [],
  '3x3': [],
  '4x4': [],
  '5x5': [],
  '6x6': [],
  '8x8': [],
})

// ─── 自定义布局状态 ──────────────────────────────────
const customLayouts = ref<CustomLayoutConfig[]>([])
const currentCustomLayoutId = ref<string>('custom_1')
const selectedSlotId = ref<string | null>(null)
const conflictSlotId = ref<string | null>(null)

// 拖拽与缩放运行态
const canvasRef = ref<HTMLElement | null>(null)
const draggingSlotId = ref<string | null>(null)
const resizingSlotId = ref<string | null>(null)
const resizeDirection = ref<'br' | 'r' | 'b'>('br')

let dragStartMouseX = 0
let dragStartMouseY = 0
let dragOriginalX = 0
let dragOriginalY = 0
let dragOriginalW = 0
let dragOriginalH = 0

// ─── 摄像头选择弹窗状态 ────────────────────────────────
const pickerVisible = ref(false)
const pickerSlotIndex = ref<number>(0)
const pickerIsCustom = ref<boolean>(false)
const selectedPickerCamId = ref<number | null>(null)
const pickerSearch = ref('')
const pickerStatusFilter = ref<'all' | 'online' | 'offline'>('all')

const currentStandardLayoutName = computed(() => {
  const opt = layoutOptions.find((o) => o.key === currentStandardLayoutKey.value)
  return opt ? opt.name : currentStandardLayoutKey.value
})

const currentStandardSlots = computed(() => {
  return presetsMap.value[currentStandardLayoutKey.value] || []
})

const selectedCustomLayout = computed(() => {
  return customLayouts.value.find((cl) => cl.id === currentCustomLayoutId.value) || null
})

const onlineCamerasCount = computed(() => {
  return cameras.value.filter((c) => c.is_online).length
})

const standardGridStyle = computed(() => {
  const count = currentStandardCount.value
  const cols = Math.ceil(Math.sqrt(count))
  return {
    display: 'grid',
    gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))`,
    gap: count >= 25 ? '8px' : '12px',
  }
})

const getCameraById = (id: number | null) => {
  if (!id) return null
  return cameras.value.find((c) => c.id === id) || null
}

// 检查摄像头是否已被其他窗口绑定
const isCameraBoundInOtherSlot = (camId: number, currentEditingSlotIdx: number): boolean => {
  if (pickerIsCustom.value) {
    if (!selectedCustomLayout.value) return false
    return selectedCustomLayout.value.slots.some(
      (s, idx) => idx !== currentEditingSlotIdx && s.camera_id === camId
    )
  }
  const slots = currentStandardSlots.value
  return slots.some((s, idx) => idx !== currentEditingSlotIdx && s.camera_id === camId)
}

const getBoundSlotName = (camId: number, currentEditingSlotIdx: number): string => {
  if (pickerIsCustom.value) {
    if (!selectedCustomLayout.value) return ''
    const foundIdx = selectedCustomLayout.value.slots.findIndex(
      (s, idx) => idx !== currentEditingSlotIdx && s.camera_id === camId
    )
    if (foundIdx !== -1) return `已绑定在窗口 #${foundIdx + 1}`
    return ''
  }
  const slots = currentStandardSlots.value
  const foundIdx = slots.findIndex((s, idx) => idx !== currentEditingSlotIdx && s.camera_id === camId)
  if (foundIdx !== -1) return `已绑定在窗口 #${foundIdx + 1}`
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

// ─── 标准布局方法 ─────────────────────────────────────
const ensureStandardSlotsLength = (key: string, count: number) => {
  if (!presetsMap.value[key]) {
    presetsMap.value[key] = []
  }
  const list = presetsMap.value[key]
  while (list.length < count) {
    list.push({
      slot_index: list.length,
      camera_id: null,
      stream_type: 'main',
    })
  }
  if (list.length > count) {
    presetsMap.value[key] = list.slice(0, count)
  }
}

const switchStandardLayout = (key: string, count: number) => {
  currentStandardLayoutKey.value = key
  currentStandardCount.value = count
  activeLayoutKey.value = key
  ensureStandardSlotsLength(key, count)
}

const openStandardCameraPicker = (slotIdx: number) => {
  pickerIsCustom.value = false
  pickerSlotIndex.value = slotIdx
  const currentBoundCamId = currentStandardSlots.value[slotIdx]?.camera_id
  selectedPickerCamId.value = currentBoundCamId || null
  pickerSearch.value = ''
  pickerStatusFilter.value = 'all'
  pickerVisible.value = true
}

const unbindStandardSlot = (slotIdx: number) => {
  if (currentStandardSlots.value[slotIdx]) {
    currentStandardSlots.value[slotIdx].camera_id = null
    ElMessage.info(`已解除 窗口 #${slotIdx + 1} 的摄像头绑定`)
  }
}

const handleStandardStreamTypeChange = (slotIdx: number, type: string) => {
  if (currentStandardSlots.value[slotIdx]) {
    currentStandardSlots.value[slotIdx].stream_type = type as 'main' | 'sub'
    ElMessage.success(`窗口 #${slotIdx + 1} 码流已设为: ${type === 'main' ? '主码流' : '子码流'}`)
  }
}

const setAllStandardSlotsStreamType = (type: 'main' | 'sub') => {
  const slots = currentStandardSlots.value
  let count = 0
  slots.forEach((s) => {
    if (s.camera_id) {
      s.stream_type = type
      count++
    }
  })
  ElMessage.success(`已将标准布局中绑定的 ${count} 个窗口统一设置为: ${type === 'main' ? '超清主码流' : '流畅子码流'}`)
}

const autoAssignStandardCameras = () => {
  const slots = currentStandardSlots.value
  const availableCams = [...cameras.value]
  let assignedCount = 0
  const isMultiGrid = currentStandardCount.value > 4

  slots.forEach((s, idx) => {
    if (availableCams[idx]) {
      s.camera_id = availableCams[idx].id
      s.stream_type = isMultiGrid ? 'sub' : 'main'
      assignedCount++
    }
  })
  ElMessage.success(`已自动顺序分配 ${assignedCount} 路摄像头${isMultiGrid ? ' (多画面默认子码流)' : ''}`)
}

const clearAllStandardSlots = () => {
  ElMessageBox.confirm('确定要清空当前标准布局的所有摄像头绑定吗？', '提示', {
    type: 'warning',
  }).then(() => {
    currentStandardSlots.value.forEach((s) => {
      s.camera_id = null
    })
    ElMessage.info('已清空当前布局所有窗口绑定')
  })
}

// ─── 自定义布局方法 ───────────────────────────────────
const setActiveCustomLayout = (id: string) => {
  activeLayoutKey.value = id
  ElMessage.success('已设为实时监控的激活布局！')
}

const handleCreateCustomLayout = () => {
  ElMessageBox.prompt('请输入新自定义布局名称：', '新建自定义监控布局', {
    confirmButtonText: '创建',
    cancelButtonText: '取消',
    inputValue: `自定义布局 ${customLayouts.value.length + 1}`,
    inputPattern: /\S+/,
    inputErrorMessage: '名称不能为空',
  }).then(({ value }) => {
    const newId = `custom_${Date.now()}`
    const newLayout: CustomLayoutConfig = {
      id: newId,
      name: value.trim(),
      grid_cols: 12,
      grid_rows: 12,
      slots: [
        { id: `${newId}_s0`, slot_index: 0, x: 0, y: 0, w: 8, h: 8, camera_id: null, stream_type: 'main' },
        { id: `${newId}_s1`, slot_index: 1, x: 8, y: 0, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${newId}_s2`, slot_index: 2, x: 8, y: 4, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${newId}_s3`, slot_index: 3, x: 0, y: 8, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${newId}_s4`, slot_index: 4, x: 4, y: 8, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${newId}_s5`, slot_index: 5, x: 8, y: 8, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
      ],
      updated_at: new Date().toLocaleString(),
    }
    customLayouts.value.push(newLayout)
    currentCustomLayoutId.value = newId
    ElMessage.success(`已成功创建自定义布局：${value}`)
  })
}

const handleRenameCustomLayout = (cl: CustomLayoutConfig) => {
  ElMessageBox.prompt('请输入新的布局名称：', '重命名自定义布局', {
    confirmButtonText: '保存',
    cancelButtonText: '取消',
    inputValue: cl.name,
    inputPattern: /\S+/,
    inputErrorMessage: '名称不能为空',
  }).then(({ value }) => {
    cl.name = value.trim()
    ElMessage.success('重命名成功')
  })
}

const handleDuplicateCustomLayout = (cl: CustomLayoutConfig) => {
  const newId = `custom_${Date.now()}`
  const copiedSlots = cl.slots.map((s, idx) => ({
    ...s,
    id: `${newId}_s${idx}`,
  }))
  const newLayout: CustomLayoutConfig = {
    id: newId,
    name: `${cl.name} (副本)`,
    grid_cols: 12,
    grid_rows: 12,
    slots: copiedSlots,
    updated_at: new Date().toLocaleString(),
  }
  customLayouts.value.push(newLayout)
  currentCustomLayoutId.value = newId
  ElMessage.success(`已复制生成新布局：${newLayout.name}`)
}

const handleDeleteCustomLayout = (id: string) => {
  ElMessageBox.confirm('确定要删除此自定义监控布局吗？', '确认删除', {
    type: 'warning',
  }).then(() => {
    customLayouts.value = customLayouts.value.filter((cl) => cl.id !== id)
    if (activeLayoutKey.value === id) {
      activeLayoutKey.value = '2x2'
    }
    if (customLayouts.value.length > 0) {
      currentCustomLayoutId.value = customLayouts.value[0].id
    }
    ElMessage.success('已删除该自定义布局')
  })
}

// ─── 12×12 碰撞检测与防重叠引擎 ───────────────────────
const checkCollision = (slotId: string, x: number, y: number, w: number, h: number): boolean => {
  if (!selectedCustomLayout.value) return false
  return selectedCustomLayout.value.slots.some((s) => {
    if (s.id === slotId) return false
    return !(x + w <= s.x || x >= s.x + s.w || y + h <= s.y || y >= s.y + s.h)
  })
}

// 自动寻找 12x12 网格可用空间并添加窗口
const addSlotToCustomLayout = () => {
  if (!selectedCustomLayout.value) return
  const slots = selectedCustomLayout.value.slots

  // 尝试放置一个 4x4 或 3x3 或 2x2 窗口
  const trySizes = [
    { w: 4, h: 4 },
    { w: 4, h: 2 },
    { w: 3, h: 3 },
    { w: 2, h: 2 },
  ]

  let placed = false
  for (const sz of trySizes) {
    for (let y = 0; y <= 12 - sz.h; y++) {
      for (let x = 0; x <= 12 - sz.w; x++) {
        if (!checkCollision('', x, y, sz.w, sz.h)) {
          const newSlot: CustomSlotConfig = {
            id: `${selectedCustomLayout.value.id}_s${Date.now()}_${slots.length}`,
            slot_index: slots.length,
            x,
            y,
            w: sz.w,
            h: sz.h,
            camera_id: null,
            stream_type: 'main',
          }
          slots.push(newSlot)
          selectedSlotId.value = newSlot.id
          ElMessage.success(`已在坐标 (${x}, ${y}) 添加新窗口 #${slots.length}`)
          placed = true
          return
        }
      }
    }
  }

  if (!placed) {
    ElMessage.warning('当前 12×12 画布已被占满，无多余未占用空间放置新窗口，请调整现有窗口尺寸或位置')
  }
}

const removeCustomSlot = (idx: number) => {
  if (!selectedCustomLayout.value) return
  if (selectedCustomLayout.value.slots.length <= 1) {
    ElMessage.warning('自定义布局至少保留 1 个监控窗口')
    return
  }
  selectedCustomLayout.value.slots.splice(idx, 1)
  // 重新对 slot_index 编号
  selectedCustomLayout.value.slots.forEach((s, i) => {
    s.slot_index = i
  })
  ElMessage.info('已移除该窗口')
}

// 经典预设快速套用
const applyQuickTemplate = (templateKey: string | number | object) => {
  if (!selectedCustomLayout.value) return
  const layout = selectedCustomLayout.value
  const id = layout.id

  switch (templateKey) {
    case '1_5': // 1大5小
      layout.slots = [
        { id: `${id}_s0`, slot_index: 0, x: 0, y: 0, w: 8, h: 8, camera_id: null, stream_type: 'main' },
        { id: `${id}_s1`, slot_index: 1, x: 8, y: 0, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s2`, slot_index: 2, x: 8, y: 4, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s3`, slot_index: 3, x: 0, y: 8, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s4`, slot_index: 4, x: 4, y: 8, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s5`, slot_index: 5, x: 8, y: 8, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
      ]
      break
    case '1_7': // 1大7小
      layout.slots = [
        { id: `${id}_s0`, slot_index: 0, x: 0, y: 0, w: 8, h: 8, camera_id: null, stream_type: 'main' },
        { id: `${id}_s1`, slot_index: 1, x: 8, y: 0, w: 4, h: 2, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s2`, slot_index: 2, x: 8, y: 2, w: 4, h: 2, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s3`, slot_index: 3, x: 8, y: 4, w: 4, h: 2, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s4`, slot_index: 4, x: 8, y: 6, w: 4, h: 2, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s5`, slot_index: 5, x: 0, y: 8, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s6`, slot_index: 6, x: 4, y: 8, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s7`, slot_index: 7, x: 8, y: 8, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
      ]
      break
    case '2_2_asym': // 不对称双主屏
      layout.slots = [
        { id: `${id}_s0`, slot_index: 0, x: 0, y: 0, w: 6, h: 8, camera_id: null, stream_type: 'main' },
        { id: `${id}_s1`, slot_index: 1, x: 6, y: 0, w: 6, h: 8, camera_id: null, stream_type: 'main' },
        { id: `${id}_s2`, slot_index: 2, x: 0, y: 8, w: 6, h: 4, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s3`, slot_index: 3, x: 6, y: 8, w: 6, h: 4, camera_id: null, stream_type: 'sub' },
      ]
      break
    case 'pip': // 画中画
      layout.slots = [
        { id: `${id}_s0`, slot_index: 0, x: 0, y: 0, w: 12, h: 12, camera_id: null, stream_type: 'main' },
        { id: `${id}_s1`, slot_index: 1, x: 8, y: 8, w: 4, h: 4, camera_id: null, stream_type: 'sub' },
      ]
      break
    case '3_4': // 3大4小
      layout.slots = [
        { id: `${id}_s0`, slot_index: 0, x: 0, y: 0, w: 4, h: 6, camera_id: null, stream_type: 'main' },
        { id: `${id}_s1`, slot_index: 1, x: 4, y: 0, w: 4, h: 6, camera_id: null, stream_type: 'main' },
        { id: `${id}_s2`, slot_index: 2, x: 8, y: 0, w: 4, h: 6, camera_id: null, stream_type: 'main' },
        { id: `${id}_s3`, slot_index: 3, x: 0, y: 6, w: 3, h: 6, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s4`, slot_index: 4, x: 3, y: 6, w: 3, h: 6, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s5`, slot_index: 5, x: 6, y: 6, w: 3, h: 6, camera_id: null, stream_type: 'sub' },
        { id: `${id}_s6`, slot_index: 6, x: 9, y: 6, w: 3, h: 6, camera_id: null, stream_type: 'sub' },
      ]
      break
  }
  ElMessage.success('已套用经典布局模板')
}

const openCustomCameraPicker = (slotIdx: number) => {
  pickerIsCustom.value = true
  pickerSlotIndex.value = slotIdx
  const slot = selectedCustomLayout.value?.slots[slotIdx]
  selectedPickerCamId.value = slot?.camera_id || null
  pickerSearch.value = ''
  pickerStatusFilter.value = 'all'
  pickerVisible.value = true
}

const toggleCustomSlotStream = (slot: CustomSlotConfig) => {
  slot.stream_type = slot.stream_type === 'main' ? 'sub' : 'main'
  ElMessage.success(`窗口已切换为: ${slot.stream_type === 'main' ? '主码流' : '子码流'}`)
}

const autoAssignCustomCameras = () => {
  if (!selectedCustomLayout.value) return
  const slots = selectedCustomLayout.value.slots
  const availableCams = [...cameras.value]
  let count = 0
  slots.forEach((s, idx) => {
    if (availableCams[idx]) {
      s.camera_id = availableCams[idx].id
      s.stream_type = s.w >= 6 && s.h >= 6 ? 'main' : 'sub'
      count++
    }
  })
  ElMessage.success(`已自动为 ${count} 个窗口分配摄像头`)
}

const setAllCustomSlotsStreamType = (type: 'main' | 'sub') => {
  if (!selectedCustomLayout.value) return
  selectedCustomLayout.value.slots.forEach((s) => {
    s.stream_type = type
  })
  ElMessage.success(`已全部统一为: ${type === 'main' ? '主码流' : '子码流'}`)
}

const clearAllCustomSlots = () => {
  ElMessageBox.confirm('确定要清空画布中所有窗口吗？', '提示', { type: 'warning' }).then(() => {
    if (selectedCustomLayout.value) {
      selectedCustomLayout.value.slots = []
      ElMessage.info('画布已清空，可点击「添加新窗口」自由绘制')
    }
  })
}

// ─── 拖拽与缩放逻辑 ───────────────────────────────────
const startDrag = (slot: CustomSlotConfig, e: MouseEvent) => {
  draggingSlotId.value = slot.id
  resizingSlotId.value = null
  selectedSlotId.value = slot.id
  conflictSlotId.value = null
  dragStartMouseX = e.clientX
  dragStartMouseY = e.clientY
  dragOriginalX = slot.x
  dragOriginalY = slot.y
  dragOriginalW = slot.w
  dragOriginalH = slot.h
}

const startResize = (slot: CustomSlotConfig, dir: 'br' | 'r' | 'b', e: MouseEvent) => {
  resizingSlotId.value = slot.id
  resizeDirection.value = dir
  draggingSlotId.value = null
  selectedSlotId.value = slot.id
  conflictSlotId.value = null
  dragStartMouseX = e.clientX
  dragStartMouseY = e.clientY
  dragOriginalX = slot.x
  dragOriginalY = slot.y
  dragOriginalW = slot.w
  dragOriginalH = slot.h
}

const handleCanvasMouseMove = (e: MouseEvent) => {
  if (!canvasRef.value) return
  const rect = canvasRef.value.getBoundingClientRect()
  const cellWidth = rect.width / 12
  const cellHeight = rect.height / 12

  // 1. 拖拽移动
  if (draggingSlotId.value && selectedCustomLayout.value) {
    const slot = selectedCustomLayout.value.slots.find((s) => s.id === draggingSlotId.value)
    if (!slot) return

    const deltaX = Math.round((e.clientX - dragStartMouseX) / cellWidth)
    const deltaY = Math.round((e.clientY - dragStartMouseY) / cellHeight)

    let targetX = Math.max(0, Math.min(12 - slot.w, dragOriginalX + deltaX))
    let targetY = Math.max(0, Math.min(12 - slot.h, dragOriginalY + deltaY))

    const isConflict = checkCollision(slot.id, targetX, targetY, slot.w, slot.h)
    conflictSlotId.value = isConflict ? slot.id : null

    slot.x = targetX
    slot.y = targetY
  }

  // 2. 拖拽拉伸缩放
  if (resizingSlotId.value && selectedCustomLayout.value) {
    const slot = selectedCustomLayout.value.slots.find((s) => s.id === resizingSlotId.value)
    if (!slot) return

    const deltaW = Math.round((e.clientX - dragStartMouseX) / cellWidth)
    const deltaH = Math.round((e.clientY - dragStartMouseY) / cellHeight)

    let targetW = slot.w
    let targetH = slot.h

    if (resizeDirection.value === 'br' || resizeDirection.value === 'r') {
      targetW = Math.max(1, Math.min(12 - slot.x, dragOriginalW + deltaW))
    }
    if (resizeDirection.value === 'br' || resizeDirection.value === 'b') {
      targetH = Math.max(1, Math.min(12 - slot.y, dragOriginalH + deltaH))
    }

    const isConflict = checkCollision(slot.id, slot.x, slot.y, targetW, targetH)
    conflictSlotId.value = isConflict ? slot.id : null

    slot.w = targetW
    slot.h = targetH
  }
}

const handleCanvasMouseUp = () => {
  // 如果释放时存在重叠冲突，立即恢复原始尺寸和坐标
  if (draggingSlotId.value && selectedCustomLayout.value) {
    const slot = selectedCustomLayout.value.slots.find((s) => s.id === draggingSlotId.value)
    if (slot && conflictSlotId.value === slot.id) {
      slot.x = dragOriginalX
      slot.y = dragOriginalY
      ElMessage.warning('目标位置存在窗口重叠，已自动复位')
    }
  }

  if (resizingSlotId.value && selectedCustomLayout.value) {
    const slot = selectedCustomLayout.value.slots.find((s) => s.id === resizingSlotId.value)
    if (slot && conflictSlotId.value === slot.id) {
      slot.w = dragOriginalW
      slot.h = dragOriginalH
      ElMessage.warning('调整后尺寸与相邻窗口重叠，已自动复位')
    }
  }

  draggingSlotId.value = null
  resizingSlotId.value = null
  conflictSlotId.value = null
}

// ─── 弹窗选择确认 ─────────────────────────────────────
const handlePickerSelect = (cam: any) => {
  if (isCameraBoundInOtherSlot(cam.id, pickerSlotIndex.value)) {
    ElMessage.warning(`该摄像头已在其他窗口绑定，请勿重复绑定`)
    return
  }
  selectedPickerCamId.value = cam.id
}

const confirmPickerSelection = () => {
  if (!selectedPickerCamId.value) return
  const slotIdx = pickerSlotIndex.value

  if (pickerIsCustom.value) {
    if (selectedCustomLayout.value?.slots[slotIdx]) {
      selectedCustomLayout.value.slots[slotIdx].camera_id = selectedPickerCamId.value
      selectedCustomLayout.value.slots[slotIdx].stream_type =
        (selectedCustomLayout.value.slots[slotIdx].w >= 6 && selectedCustomLayout.value.slots[slotIdx].h >= 6) ? 'main' : 'sub'
    }
  } else {
    if (currentStandardSlots.value[slotIdx]) {
      currentStandardSlots.value[slotIdx].camera_id = selectedPickerCamId.value
      currentStandardSlots.value[slotIdx].stream_type = currentStandardCount.value > 4 ? 'sub' : 'main'
    }
  }

  pickerVisible.value = false
  ElMessage.success(`已成功绑定摄像头`)
}

// ─── 保存并持久化全部配置 ─────────────────────────────
const handleSave = async () => {
  saving.value = true
  try {
    const payload = {
      active_layout: activeLayoutKey.value,
      active_count: activeLayoutKey.value.startsWith('custom_')
        ? (selectedCustomLayout.value?.slots.length || 4)
        : currentStandardCount.value,
      presets: presetsMap.value,
      custom_layouts: customLayouts.value,
      fit_mode: fitMode.value,
    }

    const res: any = await api.saveLayout(payload)
    if (res.code === 0) {
      ElMessage.success('监控布局与窗口配置已成功持久化保存！重启或刷新将自动恢复。')
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (e: any) {
    ElMessage.error('保存布局配置失败: ' + e.message)
  } finally {
    saving.value = false
  }
}

// 放弃变更
const handleCancel = () => {
  loadData()
  ElMessage.info('已放弃未保存的修改，恢复至上次保存的配置')
}

// 恢复系统默认
const handleResetDefault = () => {
  ElMessageBox.confirm('确定要恢复系统默认的四分屏布局与预设模板吗？', '确认重置', {
    type: 'warning',
  }).then(async () => {
    try {
      const res: any = await api.resetLayout()
      if (res.code === 0) {
        ElMessage.success('已恢复系统默认配置')
        loadData()
      }
    } catch (e: any) {
      ElMessage.error('重置失败: ' + e.message)
    }
  })
}

// 加载初始数据
const loadData = async () => {
  loading.value = true
  try {
    const [camRes, layoutRes]: any[] = await Promise.all([
      api.getCameras(),
      api.getLayout(),
    ])

    if (camRes.code === 0) {
      cameras.value = camRes.data || []
    }

    if (layoutRes.code === 0 && layoutRes.data) {
      const d = layoutRes.data
      activeLayoutKey.value = d.active_layout || '2x2'
      fitMode.value = d.fit_mode || 'contain'

      if (d.presets) {
        presetsMap.value = d.presets
      }

      if (d.custom_layouts && Array.isArray(d.custom_layouts) && d.custom_layouts.length > 0) {
        customLayouts.value = d.custom_layouts
      }

      // 确定初次打开展示的模式与布局
      if (activeLayoutKey.value.startsWith('custom_')) {
        layoutMode.value = 'custom'
        currentCustomLayoutId.value = activeLayoutKey.value
      } else {
        layoutMode.value = 'standard'
        currentStandardLayoutKey.value = activeLayoutKey.value
        currentStandardCount.value = d.active_count || 4
      }
    }

    layoutOptions.forEach((opt) => {
      ensureStandardSlotsLength(opt.key, opt.count)
    })
  } catch (e: any) {
    ElMessage.error('加载系统布局配置失败: ' + e.message)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.layout-settings-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
  height: 100%;
  overflow-y: auto;
  padding-bottom: 24px;
}

.settings-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: var(--panel-bg);
  padding: 16px 20px;
  border-radius: 8px;
  border: 1px solid var(--border-color);
  flex-wrap: wrap;
  gap: 12px;
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.settings-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: var(--text-main);
}

.settings-subtitle {
  margin: 4px 0 0 0;
  font-size: 13px;
  color: var(--text-muted);
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.settings-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.config-card {
  background-color: var(--panel-bg);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  padding: 16px 20px;
  transition: background-color 0.25s ease, border-color 0.25s ease;
}

.tab-switch-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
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
  margin: 6px 0 14px 0;
  font-size: 13px;
  color: var(--text-muted);
}

.card-header-flex {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 12px;
}

.card-header-tools {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

/* 布局卡片选择器 */
.layout-picker {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(130px, 1fr));
  gap: 12px;
}

.layout-option-card {
  border: 1px solid var(--border-color);
  border-radius: 8px;
  background: var(--card-inner-bg);
  padding: 12px 10px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  position: relative;
  transition: all 0.2s ease;
}

.layout-option-card:hover {
  border-color: #3b82f6;
  background: var(--menu-hover-bg);
}

.layout-option-card.active {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.12);
  box-shadow: 0 0 0 1px #3b82f6;
}

.layout-icon-grid {
  width: 60px;
  height: 60px;
  background: var(--panel-header);
  border: 1px solid var(--border-color);
  border-radius: 4px;
  padding: 3px;
  display: grid;
  gap: 2px;
}

.grid-1x1 { grid-template-columns: 1fr; grid-template-rows: 1fr; }
.grid-2x2 { grid-template-columns: repeat(2, 1fr); grid-template-rows: repeat(2, 1fr); }
.grid-3x3 { grid-template-columns: repeat(3, 1fr); grid-template-rows: repeat(3, 1fr); }
.grid-4x4 { grid-template-columns: repeat(4, 1fr); grid-template-rows: repeat(4, 1fr); }
.grid-5x5 { grid-template-columns: repeat(5, 1fr); grid-template-rows: repeat(5, 1fr); gap: 1px; }
.grid-6x6 { grid-template-columns: repeat(6, 1fr); grid-template-rows: repeat(6, 1fr); gap: 1px; }
.grid-8x8 { grid-template-columns: repeat(8, 1fr); grid-template-rows: repeat(8, 1fr); gap: 1px; }

.mini-cell {
  background: var(--card-inner-border);
  border-radius: 1px;
}

.layout-option-card.active .mini-cell {
  background: #3b82f6;
}

.layout-info {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
}

.layout-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-main);
}

.layout-badge {
  font-size: 11px;
  color: var(--text-muted);
}

.active-badge {
  position: absolute;
  top: 6px;
  right: 6px;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #3b82f6;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
}

/* 窗口矩阵卡片 (标准多宫格) */
.slots-grid {
  margin-top: 8px;
}

.slot-card {
  border: 1px solid var(--border-color);
  border-radius: 8px;
  background: var(--card-inner-bg);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  min-height: 170px;
  transition: border-color 0.2s;
}

.slot-card.dense {
  min-height: 110px;
}

.slot-card.bound {
  border-color: #3b82f6;
}

.slot-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: var(--panel-header);
  padding: 8px 12px;
  border-bottom: 1px solid var(--border-color);
}

.slot-index-tag {
  font-size: 13px;
  font-weight: 600;
  color: #3b82f6;
}

.slot-header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.slot-card-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 12px;
}

.empty-body {
  align-items: center;
  justify-content: center;
  cursor: pointer;
  gap: 8px;
  background: var(--panel-header);
  border: 1px dashed var(--border-color);
  margin: 10px;
  border-radius: 6px;
  transition: all 0.2s;
}

.empty-body:hover {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.05);
}

.empty-icon-wrap {
  width: 44px;
  height: 44px;
  border-radius: 50%;
  background: var(--card-inner-bg);
  color: var(--text-muted);
  display: flex;
  align-items: center;
  justify-content: center;
}

.empty-label {
  font-size: 13px;
  color: var(--text-muted);
}

.bound-body {
  justify-content: space-between;
}

.camera-info-block {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.cam-main-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.online-indicator {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.online-indicator.online {
  background: #22c55e;
  box-shadow: 0 0 6px rgba(34, 197, 94, 0.6);
}

.online-indicator.offline {
  background: #64748b;
}

.cam-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cam-sub-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.cam-ip {
  font-family: monospace;
  font-size: 12px;
  color: var(--text-muted);
}

.cam-meta-row {
  display: flex;
  gap: 12px;
  font-size: 12px;
  color: var(--text-muted);
}

.slot-card-footer {
  margin-top: 10px;
  display: flex;
  justify-content: flex-end;
}

/* ─── 自定义布局列表 ─── */
.custom-layout-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 12px;
  margin-top: 6px;
}

.custom-layout-item {
  border: 1px solid var(--border-color);
  background: var(--card-inner-bg);
  border-radius: 8px;
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.custom-layout-item:hover {
  border-color: #3b82f6;
}

.custom-layout-item.selected {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.08);
}

.custom-layout-item.is-active-app {
  box-shadow: 0 0 0 1px #22c55e;
}

.custom-item-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.custom-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
}

.custom-item-meta {
  display: flex;
  gap: 10px;
  font-size: 12px;
  color: var(--text-muted);
}

.custom-item-actions {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 4px;
}

/* ─── 12×12 可视化交互画布 ─── */
.canvas-outer-wrapper {
  margin-top: 10px;
  background: var(--monitor-wall-bg);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  padding: 8px;
}

.canvas-container {
  width: 100%;
  aspect-ratio: 16 / 9;
  max-height: 540px;
  position: relative;
  border-radius: 6px;
  overflow: hidden;
  user-select: none;
  background: var(--card-inner-bg);
}

.grid-mesh {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  pointer-events: none;
}

.mesh-row {
  flex: 1;
  display: flex;
  border-bottom: 1px dashed rgba(148, 163, 184, 0.15);
}

.mesh-row:last-child {
  border-bottom: none;
}

.mesh-cell {
  flex: 1;
  border-right: 1px dashed rgba(148, 163, 184, 0.15);
}

.mesh-cell:last-child {
  border-right: none;
}

/* 自定义画布窗口卡片 */
.canvas-slot {
  position: absolute;
  box-sizing: border-box;
  padding: 2px;
  display: flex;
  flex-direction: column;
  transition: box-shadow 0.15s, border-color 0.15s;
}

.canvas-slot.selected {
  z-index: 10;
}

.canvas-slot.is-dragging {
  opacity: 0.88;
  z-index: 20;
}

.canvas-slot.has-conflict .canvas-slot-header,
.canvas-slot.has-conflict {
  border-color: #ef4444 !important;
  box-shadow: 0 0 10px rgba(239, 68, 68, 0.6) !important;
}

.canvas-slot-header {
  height: 26px;
  background: var(--panel-header);
  border: 1px solid var(--border-color);
  border-bottom: none;
  border-radius: 4px 4px 0 0;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 8px;
  cursor: move;
  flex-shrink: 0;
}

.canvas-slot.selected .canvas-slot-header {
  background: #3b82f6;
  border-color: #3b82f6;
}

.canvas-slot.selected .slot-badge-idx,
.canvas-slot.selected .slot-coord-text,
.canvas-slot.selected .slot-remove-btn {
  color: #fff !important;
}

.slot-head-left {
  display: flex;
  align-items: center;
  gap: 6px;
}

.slot-badge-idx {
  font-size: 11px;
  font-weight: 700;
  color: #3b82f6;
}

.slot-coord-text {
  font-size: 10px;
  color: var(--text-muted);
  font-family: monospace;
}

.slot-remove-btn {
  font-size: 12px;
  color: var(--text-muted);
  cursor: pointer;
}

.slot-remove-btn:hover {
  color: #ef4444 !important;
}

.canvas-slot-body {
  flex: 1;
  background: var(--panel-bg);
  border: 1px solid var(--border-color);
  border-radius: 0 0 4px 4px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  padding: 4px 8px;
  overflow: hidden;
  position: relative;
}

.canvas-slot.selected .canvas-slot-body {
  border-color: #3b82f6;
}

.canvas-cam-info {
  width: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.cam-title-row {
  display: flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
}

.cam-text-name {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-main);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cam-info-tags {
  display: flex;
  align-items: center;
  gap: 6px;
}

.mini-btn {
  padding: 2px 6px;
  font-size: 11px;
}

.canvas-unbound-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  color: var(--text-muted);
  font-size: 11px;
  cursor: pointer;
  padding: 6px;
}

.canvas-unbound-box:hover {
  color: #3b82f6;
}

/* 缩放手柄 */
.resize-handle {
  position: absolute;
  z-index: 15;
}

.handle-br {
  right: 2px;
  bottom: 2px;
  width: 12px;
  height: 12px;
  cursor: nwse-resize;
  background: #3b82f6;
  border-radius: 2px 0 2px 0;
}

.handle-r {
  right: 2px;
  top: 28px;
  bottom: 12px;
  width: 5px;
  cursor: ew-resize;
}

.handle-b {
  left: 2px;
  right: 12px;
  bottom: 2px;
  height: 5px;
  cursor: ns-resize;
}

/* 弹窗通用样式 */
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

.cursor-pointer {
  cursor: pointer;
}
</style>
