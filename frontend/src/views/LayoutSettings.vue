<template>
  <div class="layout-settings-container">
    <!-- 顶部标题与说明 -->
    <div class="settings-header">
      <div class="header-left">
        <el-icon :size="24" color="#3b82f6"><Grid /></el-icon>
        <div>
          <h2 class="settings-title">监控画面布局与窗口绑定管理</h2>
          <p class="settings-subtitle">独立配置监控窗口排列与摄像头绑定关系，支持多布局独立记忆与断电重启持久化</p>
        </div>
      </div>
      <div class="header-actions">
        <el-button type="info" plain @click="handleCancel">
          <el-icon><RefreshLeft /></el-icon>
          <span>放弃变更</span>
        </el-button>
        <el-button type="warning" plain @click="handleResetDefault">
          <el-icon><Refresh /></el-icon>
          <span>恢复默认布局</span>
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
      <!-- 1. 布局模式选择卡片 -->
      <div class="config-card">
        <div class="card-title">
          <el-icon><Monitor /></el-icon>
          <span>第一步：选择监控画面布局结构</span>
        </div>
        <p class="card-desc">不同布局的窗口绑定关系各自独立记忆保存，切换布局不会导致其他布局的绑定信息丢失</p>

        <div class="layout-picker">
          <div
            v-for="opt in layoutOptions"
            :key="opt.key"
            class="layout-option-card"
            :class="{ active: currentLayoutKey === opt.key }"
            @click="switchLayout(opt.key, opt.count)"
          >
            <div class="layout-icon-grid" :class="`grid-${opt.key}`">
              <span v-for="n in opt.count" :key="n" class="mini-cell"></span>
            </div>
            <div class="layout-info">
              <span class="layout-name">{{ opt.name }}</span>
              <span class="layout-badge">{{ opt.count }} 画面</span>
            </div>
            <div v-if="currentLayoutKey === opt.key" class="active-badge">
              <el-icon><Check /></el-icon>
            </div>
          </div>
        </div>
      </div>

      <!-- 2. 窗口与摄像头绑定矩阵 -->
      <div class="config-card">
        <div class="card-header-flex">
          <div>
            <div class="card-title">
              <el-icon><Connection /></el-icon>
              <span>第二步：配置各窗口绑定的摄像头设备</span>
              <el-tag size="small" type="primary" style="margin-left: 10px;">
                当前布局: {{ currentLayoutName }} (共 {{ currentCount }} 个窗口)
              </el-tag>
            </div>
            <p class="card-desc">点击窗口可选择或更换接入的摄像头；已绑定的摄像头不可被其他窗口重复选择</p>
          </div>
          <div class="card-header-tools">
            <el-button size="small" type="primary" plain @click="autoAssignAvailableCameras">
              <el-icon><Plus /></el-icon>
              <span>顺序填入可用摄像头</span>
            </el-button>
            <el-button size="small" type="success" plain @click="setAllSlotsStreamType('sub')">
              <el-icon><Operation /></el-icon>
              <span>全设为子码流(流畅推荐)</span>
            </el-button>
            <el-button size="small" type="warning" plain @click="setAllSlotsStreamType('main')">
              <el-icon><VideoCamera /></el-icon>
              <span>全设为主码流(超清)</span>
            </el-button>
            <el-button size="small" type="danger" plain @click="clearAllSlotsInCurrentLayout">
              <el-icon><Delete /></el-icon>
              <span>清空当前布局绑定</span>
            </el-button>
          </div>
        </div>

        <!-- 窗口网格映射展示 (支持 64 路高密矩阵卡片) -->
        <div class="slots-grid" :style="gridStyle">
          <div
            v-for="(slot, idx) in currentSlots"
            :key="`slot-box-${idx}`"
            class="slot-card"
            :class="{ bound: !!slot.camera_id, dense: currentCount >= 25 }"
          >
            <div class="slot-card-header">
              <span class="slot-index-tag">窗口 #{{ idx + 1 }}</span>
              <div class="slot-header-actions" v-if="slot.camera_id">
                <el-dropdown trigger="click" @command="(cmd: string) => handleStreamTypeChange(idx, cmd)">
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
                  @click.stop="unbindSlot(idx)"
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
                <el-button size="small" type="primary" plain @click="openCameraPicker(idx)">
                  <el-icon><Switch /></el-icon>
                  <span>更换摄像头</span>
                </el-button>
              </div>
            </div>

            <!-- 未绑定 (空闲窗口) -->
            <div v-else class="slot-card-body empty-body" @click="openCameraPicker(idx)">
              <div class="empty-icon-wrap">
                <el-icon :size="36" color="#64748b"><VideoCamera /></el-icon>
              </div>
              <span class="empty-label">暂未绑定摄像头</span>
              <el-button size="small" type="primary" @click.stop="openCameraPicker(idx)">
                <el-icon><Plus /></el-icon>
                <span>分配摄像头</span>
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 摄像头选择弹窗 (支持搜索、状态筛选、禁用已绑定项) -->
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
            <!-- 已在其他窗口绑定时的提示徽章 -->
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

      <!-- 无摄像头空状态 -->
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

interface SlotConfig {
  slot_index: number
  camera_id: number | null
  stream_type: 'main' | 'sub'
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

// 当前选中的布局与其窗口数量
const currentLayoutKey = ref<string>('2x2')
const currentCount = ref<number>(4)

// 数据库持久化的各布局独立预设 map[layoutKey] -> SlotConfig[] (支持最多 64 路独立记忆)
const presetsMap = ref<Record<string, SlotConfig[]>>({
  '1x1': [],
  '2x2': [],
  '3x3': [],
  '4x4': [],
  '5x5': [],
  '6x6': [],
  '8x8': [],
})

// 摄像头选择弹窗状态
const pickerVisible = ref(false)
const pickerSlotIndex = ref<number>(0)
const selectedPickerCamId = ref<number | null>(null)
const pickerSearch = ref('')
const pickerStatusFilter = ref<'all' | 'online' | 'offline'>('all')

const currentLayoutName = computed(() => {
  const opt = layoutOptions.find((o) => o.key === currentLayoutKey.value)
  return opt ? opt.name : currentLayoutKey.value
})

const currentSlots = computed(() => {
  return presetsMap.value[currentLayoutKey.value] || []
})

const onlineCamerasCount = computed(() => {
  return cameras.value.filter((c) => c.is_online).length
})

const gridStyle = computed(() => {
  const count = currentCount.value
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

// 检查该摄像头是否已被当前布局的其他窗口绑定
const isCameraBoundInOtherSlot = (camId: number, currentEditingSlotIdx: number): boolean => {
  const slots = currentSlots.value
  return slots.some((s, idx) => idx !== currentEditingSlotIdx && s.camera_id === camId)
}

const getBoundSlotName = (camId: number, currentEditingSlotIdx: number): string => {
  const slots = currentSlots.value
  const foundIdx = slots.findIndex((s, idx) => idx !== currentEditingSlotIdx && s.camera_id === camId)
  if (foundIdx !== -1) {
    return `已绑定在窗口 #${foundIdx + 1}`
  }
  return ''
}

// 过滤选择列表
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

// 初始化确保某布局的 slots 长度与 count 一致
const ensureSlotsLength = (key: string, count: number) => {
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
    // 裁剪超长部分
    presetsMap.value[key] = list.slice(0, count)
  }
}

// 切换布局
const switchLayout = (key: string, count: number) => {
  if (currentLayoutKey.value === key) return

  // 检查是否是从大布局切到小布局，且旧布局有绑定的摄像头超出了新布局容量
  const oldKey = currentLayoutKey.value
  const oldCount = currentCount.value
  const oldSlots = presetsMap.value[oldKey] || []

  if (count < oldCount) {
    const affectedCams: string[] = []
    for (let i = count; i < oldCount; i++) {
      if (oldSlots[i]?.camera_id) {
        const cam = getCameraById(oldSlots[i].camera_id)
        affectedCams.push(`窗口 #${i + 1} (${cam ? cam.name : oldSlots[i].camera_id})`)
      }
    }

    if (affectedCams.length > 0) {
      ElMessageBox.confirm(
        `切换至 ${key} (${count}画面) 布局后，原 ${oldKey} 布局中超出范围的摄像机绑定：[${affectedCams.join(', ')}] 将不会在此较小布局中显示（但其在 ${oldKey} 预设中仍会被妥善记忆）。是否确认切换？`,
        '布局缩减提示',
        {
          confirmButtonText: '确认切换',
          cancelButtonText: '取消',
          type: 'warning',
        }
      )
        .then(() => {
          applyLayoutSwitch(key, count)
        })
        .catch(() => {})
      return
    }
  }

  applyLayoutSwitch(key, count)
}

const applyLayoutSwitch = (key: string, count: number) => {
  currentLayoutKey.value = key
  currentCount.value = count
  ensureSlotsLength(key, count)
}

// 打开摄像头绑定弹窗
const openCameraPicker = (slotIdx: number) => {
  pickerSlotIndex.value = slotIdx
  const currentBoundCamId = currentSlots.value[slotIdx]?.camera_id
  selectedPickerCamId.value = currentBoundCamId || null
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

const confirmPickerSelection = () => {
  if (!selectedPickerCamId.value) return
  const slotIdx = pickerSlotIndex.value
  if (currentSlots.value[slotIdx]) {
    currentSlots.value[slotIdx].camera_id = selectedPickerCamId.value
    currentSlots.value[slotIdx].stream_type = 'main'
  }
  pickerVisible.value = false
  ElMessage.success(`已将摄像头绑定到 窗口 #${slotIdx + 1}`)
}

// 解除绑定
const unbindSlot = (slotIdx: number) => {
  if (currentSlots.value[slotIdx]) {
    currentSlots.value[slotIdx].camera_id = null
    ElMessage.info(`已解除 窗口 #${slotIdx + 1} 的摄像头绑定`)
  }
}

// 码流切换
const handleStreamTypeChange = (slotIdx: number, type: string) => {
  if (currentSlots.value[slotIdx]) {
    currentSlots.value[slotIdx].stream_type = type as 'main' | 'sub'
    ElMessage.success(`窗口 #${slotIdx + 1} 码流已设为: ${type === 'main' ? '主码流' : '子码流'}`)
  }
}

// 一键全设为子码流或主码流
const setAllSlotsStreamType = (type: 'main' | 'sub') => {
  const slots = currentSlots.value
  let count = 0
  slots.forEach((s) => {
    if (s.camera_id) {
      s.stream_type = type
      count++
    }
  })
  ElMessage.success(`已将当前已绑定的 ${count} 个窗口统一设置为: ${type === 'main' ? '超清主码流' : '流畅子码流'}`)
}

// 一键顺序分配可用摄像头 (若分屏 > 4 则默认智能分配低码率子码流，杜绝 64 路卡死)
const autoAssignAvailableCameras = () => {
  const slots = currentSlots.value
  const availableCams = [...cameras.value]
  let assignedCount = 0
  const isMultiGrid = currentCount.value > 4

  slots.forEach((s, idx) => {
    if (availableCams[idx]) {
      s.camera_id = availableCams[idx].id
      s.stream_type = isMultiGrid ? 'sub' : 'main'
      assignedCount++
    }
  })

  ElMessage.success(`已自动顺序分配 ${assignedCount} 路摄像头${isMultiGrid ? ' (已自动设为子码流以保障多画面流畅)' : ''}`)
}

// 清空当前布局绑定
const clearAllSlotsInCurrentLayout = () => {
  ElMessageBox.confirm('确定要清空当前布局的所有摄像头绑定吗？', '提示', {
    type: 'warning',
  }).then(() => {
    currentSlots.value.forEach((s) => {
      s.camera_id = null
    })
    ElMessage.info('已清空当前布局所有窗口绑定')
  })
}

// 保存全部配置到后端数据库持久化
const handleSave = async () => {
  saving.value = true
  try {
    const payload = {
      active_layout: currentLayoutKey.value,
      active_count: currentCount.value,
      presets: presetsMap.value,
    }
    const res: any = await api.saveLayout(payload)
    if (res.code === 0) {
      ElMessage.success('监控布局配置已成功保存到系统数据库！重启或刷新页面将自动恢复。')
      // 同步缓存
      localStorage.setItem('nvr_live_layout_type', currentLayoutKey.value)
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (e: any) {
    ElMessage.error('保存布局配置失败: ' + e.message)
  } finally {
    saving.value = false
  }
}

// 取消 / 放弃变更
const handleCancel = () => {
  loadData()
  ElMessage.info('已放弃未保存的修改，恢复至上次保存的配置')
}

// 恢复系统默认
const handleResetDefault = () => {
  ElMessageBox.confirm('确定要恢复系统默认的 2×2 四分屏布局配置吗？', '确认重置', {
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
      currentLayoutKey.value = d.active_layout || '2x2'
      currentCount.value = d.active_count || 4
      if (d.presets) {
        presetsMap.value = d.presets
      }
    }

    // 确保所有布局数组结构健全
    layoutOptions.forEach((opt) => {
      ensureSlotsLength(opt.key, opt.count)
    })
  } catch (e: any) {
    console.error('加载布局配置失败:', e)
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
  border-radius: 8px;
  border: 1px solid var(--border-color);
  padding: 18px 20px;
}

.card-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 600;
  color: var(--text-main);
}

.card-desc {
  margin: 6px 0 16px 0;
  font-size: 13px;
  color: var(--text-muted);
}

.card-header-flex {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 10px;
}

.card-header-tools {
  display: flex;
  gap: 8px;
}

/* 布局选择器 */
.layout-picker {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 14px;
}

.layout-option-card {
  position: relative;
  border: 2px solid var(--border-color);
  border-radius: 8px;
  padding: 14px;
  background: var(--card-inner-bg);
  cursor: pointer;
  transition: all 0.2s ease;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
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
  width: 64px;
  height: 64px;
  background: var(--panel-header);
  border-radius: 4px;
  padding: 4px;
  display: grid;
  gap: 3px;
}

.grid-1x1 {
  grid-template-columns: 1fr;
  grid-template-rows: 1fr;
}

.grid-2x2 {
  grid-template-columns: repeat(2, 1fr);
  grid-template-rows: repeat(2, 1fr);
}

.grid-3x3 {
  grid-template-columns: repeat(3, 1fr);
  grid-template-rows: repeat(3, 1fr);
}

.grid-4x4 {
  grid-template-columns: repeat(4, 1fr);
  grid-template-rows: repeat(4, 1fr);
}

.grid-5x5 {
  grid-template-columns: repeat(5, 1fr);
  grid-template-rows: repeat(5, 1fr);
  gap: 2px;
}

.grid-6x6 {
  grid-template-columns: repeat(6, 1fr);
  grid-template-rows: repeat(6, 1fr);
  gap: 2px;
}

.grid-8x8 {
  grid-template-columns: repeat(8, 1fr);
  grid-template-rows: repeat(8, 1fr);
  gap: 1px;
}

.mini-cell {
  background: var(--card-inner-border);
  border-radius: 2px;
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
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
}

.layout-badge {
  font-size: 12px;
  color: var(--text-muted);
}

.active-badge {
  position: absolute;
  top: 8px;
  right: 8px;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: #3b82f6;
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
}

/* 窗口矩阵卡片 */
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
  min-height: 180px;
  transition: border-color 0.2s;
}

.slot-card.dense {
  min-height: 120px;
}

.slot-card.dense .slot-card-header {
  padding: 4px 8px;
}

.slot-card.dense .slot-index-tag {
  font-size: 11px;
}

.slot-card.dense .slot-card-body {
  padding: 8px;
}

.slot-card.dense .empty-icon-wrap {
  width: 32px;
  height: 32px;
}

.slot-card.dense .empty-label {
  font-size: 11px;
}

.slot-card.dense .cam-name {
  font-size: 12px;
}

.slot-card.dense .cam-ip {
  font-size: 11px;
}

.slot-card.dense .cam-meta-row {
  display: none;
}

.slot-card.bound {
  border-color: #1e3a8a;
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
  color: #93c5fd;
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
  margin: 12px;
  border-radius: 6px;
  transition: all 0.2s;
}

.empty-body:hover {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.05);
}

.empty-icon-wrap {
  width: 50px;
  height: 50px;
  border-radius: 50%;
  background: var(--card-inner-bg);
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
  gap: 8px;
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
  margin-top: 12px;
  display: flex;
  justify-content: flex-end;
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

.cursor-pointer {
  cursor: pointer;
}
</style>
