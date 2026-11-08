<template>
  <div class="settings-subview">
    <div class="subview-header">
      <div class="header-titles">
        <h3 class="subview-title">设备与摄像头管理</h3>
        <p class="subview-desc">集中管理视频监控前端设备、ONVIF 设备发现、自定义分组、主子码流分配与日常链路维护</p>
      </div>
      <div class="header-actions">
        <el-button type="primary" @click="handleOpenAddCam">
          <el-icon><Plus /></el-icon>
          <span>接入新摄像头</span>
        </el-button>
        <el-button type="success" plain @click="refreshAllCameras" :loading="refreshing">
          <el-icon><Refresh /></el-icon>
          <span>刷新设备状态</span>
        </el-button>
      </div>
    </div>

    <!-- 二级导航 -->
    <el-tabs v-model="activeTab" class="subview-tabs">
      <!-- 3.1 摄像头列表与综合管理 -->
      <el-tab-pane label="摄像头设备列表" name="list">
        <div class="filter-toolbar">
          <div class="filter-left">
            <el-input
              v-model="searchKeyword"
              placeholder="按名称、IP、品牌搜索..."
              clearable
              prefix-icon="Search"
              style="width: 260px;"
            />
            <el-select v-model="filterGroup" placeholder="所属分组" clearable style="width: 150px;">
              <el-option label="全部分组" value="" />
              <el-option v-for="g in groups" :key="g.id" :label="g.name" :value="g.name" />
            </el-select>
            <el-select v-model="filterStatus" placeholder="在线状态" clearable style="width: 130px;">
              <el-option label="全部状态" value="" />
              <el-option label="在线就绪" value="online" />
              <el-option label="设备离线" value="offline" />
            </el-select>
          </div>
          <div class="filter-right">
            <el-tag type="info">共 {{ filteredCameras.length }} / {{ cameras.length }} 路设备</el-tag>
          </div>
        </div>

        <el-table :data="filteredCameras" v-loading="loading" stripe class="device-table">
          <el-table-column prop="id" label="ID" width="70" />
          <el-table-column label="设备名称" min-width="160">
            <template #default="{ row }">
              <div class="cam-name-cell">
                <span class="online-dot" :class="row.is_online ? 'online' : 'offline'"></span>
                <span class="cam-title-text">{{ row.name }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="IP 与网络" min-width="160">
            <template #default="{ row }">
              <span class="mono-text">{{ row.ip }}:{{ row.rtsp_port || 554 }}</span>
              <span v-if="row.subnet" class="sub-text">({{ row.subnet }})</span>
            </template>
          </el-table-column>
          <el-table-column prop="brand" label="协议/品牌" width="120">
            <template #default="{ row }">
              <el-tag size="small" type="info">{{ row.brand || 'RTSP' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="group" label="所属分组" width="130">
            <template #default="{ row }">
              <el-tag size="small">{{ row.group || '默认分组' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="码流状态" width="130">
            <template #default="{ row }">
              <div v-if="row.is_online">
                <span class="tag-success-text">● 正常分发</span>
                <span v-if="row.video_codec" class="sub-text">({{ row.video_codec }})</span>
              </div>
              <div v-else>
                <span class="tag-offline-text">○ 信号中断</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="录像状态" width="110">
            <template #default="{ row }">
              <span v-if="row.is_recording" class="rec-badge"><span class="rec-dot"></span> REC</span>
              <el-tag v-else size="small" type="info">未录制</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="220" fixed="right">
            <template #default="{ row }">
              <el-button size="small" type="primary" plain @click="handleEditCam(row)">编辑</el-button>
              <el-button size="small" type="success" plain @click="handleTestConnection(row)">测通</el-button>
              <el-button size="small" type="danger" plain @click="handleDeleteCam(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- 3.2 设备发现与接入 -->
      <el-tab-pane label="ONVIF 自动发现与接入" name="discovery">
        <div class="config-card inner-card">
          <div class="card-title">
            <el-icon><Search /></el-icon>
            <span>局域网 / 跨网段 ONVIF 设备主动探测</span>
          </div>
          <p class="card-desc">通过 WS-Discovery 协议自动广播搜寻局域网内所有支持 ONVIF 2.5+ 的网络摄像机设备</p>

          <div class="discovery-actions">
            <el-button type="primary" :loading="discovering" @click="startDiscovery">
              <el-icon><Compass /></el-icon>
              <span>开始扫描网络摄像头</span>
            </el-button>
          </div>

          <div v-if="discoveredDevices.length > 0" class="discovered-list">
            <div v-for="dev in discoveredDevices" :key="dev.ip" class="discovered-item">
              <div class="discovered-item-info">
                <span class="online-dot online"></span>
                <div>
                  <div class="dev-name">{{ dev.name || 'ONVIF 监控摄像机' }}</div>
                  <div class="dev-meta">IP: {{ dev.ip }} | 端口: {{ dev.onvif_port || 80 }} | 型号: {{ dev.model || '通用' }}</div>
                </div>
              </div>
              <el-button size="small" type="primary" @click="handleImportDiscovered(dev)">快速接入</el-button>
            </div>
          </div>
          <el-empty v-else-if="!discovering" description="暂未探测到新接入的 ONVIF 摄像头，可手动添加" />
        </div>
      </el-tab-pane>

      <!-- 3.3 设备分组管理 -->
      <el-tab-pane label="摄像头设备分组" name="groups">
        <div class="config-card inner-card">
          <div class="card-header-flex">
            <div>
              <div class="card-title">
                <el-icon><FolderOpened /></el-icon>
                <span>监控设备分组列表</span>
              </div>
              <p class="card-desc">按监控区域、楼层或业务通道对摄像头进行分组分类，便于权限分配与快速检索</p>
            </div>
            <el-button type="primary" size="small" @click="handleOpenAddGroup">
              <el-icon><Plus /></el-icon>
              <span>创建新分组</span>
            </el-button>
          </div>

          <el-table :data="groups" stripe style="width: 100%; margin-top: 14px;">
            <el-table-column prop="id" label="ID" width="70" />
            <el-table-column prop="name" label="分组名称" min-width="160" />
            <el-table-column prop="camera_count" label="当前关联摄像头" width="140">
              <template #default="{ row }">
                <el-tag size="small" type="primary">{{ row.camera_count || 0 }} 路设备</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="sort_order" label="排序权重" width="100" />
            <el-table-column prop="description" label="备注说明" min-width="200" />
            <el-table-column label="操作" width="160" fixed="right">
              <template #default="{ row }">
                <el-button size="small" type="primary" plain @click="handleEditGroup(row)">编辑</el-button>
                <el-button size="small" type="danger" plain :disabled="row.name === '默认分组'" @click="handleDeleteGroup(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <!-- 3.4 码流与编码参数配置 -->
      <el-tab-pane label="视频码流配置" name="streams">
        <div class="config-card inner-card">
          <div class="card-title">
            <el-icon><Film /></el-icon>
            <span>主/子双码流策略说明与配置</span>
          </div>
          <p class="card-desc">
            VMS 平台支持双码流自动分发：多画面或高密度监视墙优先订阅流畅子码流，单画面放大或录像写入时自动拉取原始超清主码流。
          </p>

          <el-table :data="cameras" stripe style="width: 100%; margin-top: 14px;">
            <el-table-column prop="name" label="设备名称" width="180" />
            <el-table-column prop="main_stream_url" label="主码流 RTSP 地址" min-width="240">
              <template #default="{ row }">
                <span class="mono-text url-text" :title="row.main_stream_url">{{ row.main_stream_url || '自动按协议派生' }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="sub_stream_url" label="子码流 RTSP 地址" min-width="240">
              <template #default="{ row }">
                <span class="mono-text url-text" :title="row.sub_stream_url">{{ row.sub_stream_url || '自动按协议派生' }}</span>
              </template>
            </el-table-column>
            <el-table-column label="传输协议" width="100">
              <template #default="{ row }">
                <el-tag size="small" type="success">{{ (row.transport_mode || 'tcp').toUpperCase() }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="编码/分辨率" width="140">
              <template #default="{ row }">
                <span>{{ row.video_codec || 'H.264' }} · {{ row.resolution || '1080P' }}</span>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <!-- 3.5 设备维护与链路检测 -->
      <el-tab-pane label="设备维护与诊断" name="maintenance">
        <div class="config-card inner-card">
          <div class="card-title">
            <el-icon><Tools /></el-icon>
            <span>链路健康检测与重新连接</span>
          </div>
          <p class="card-desc">检测各前端摄像头的 TCP 端口开放与 RTSP 握手响应状态，支持对异常设备执行链路热重连</p>

          <div class="maintenance-grid">
            <div v-for="cam in cameras" :key="cam.id" class="maint-card">
              <div class="maint-card-head">
                <span class="cam-title-text">{{ cam.name }}</span>
                <el-tag size="small" :type="cam.is_online ? 'success' : 'danger'">
                  {{ cam.is_online ? '在线就绪' : '离线异常' }}
                </el-tag>
              </div>
              <div class="maint-meta">
                <div>IP: {{ cam.ip }}:{{ cam.rtsp_port || 554 }}</div>
                <div>协议: {{ cam.brand || 'RTSP' }}</div>
                <div v-if="cam.last_offline_reason" class="err-text">异常: {{ cam.last_offline_reason }}</div>
              </div>
              <div class="maint-foot">
                <el-button size="small" type="primary" plain @click="handleTestConnection(cam)">重新探测</el-button>
                <el-button size="small" type="warning" plain @click="handleRestartStream(cam)">重启拉流</el-button>
              </div>
            </div>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 添加/编辑摄像头弹窗 -->
    <el-dialog v-model="camDialogVisible" :title="camForm.id ? '编辑摄像头配置' : '接入新摄像头'" width="600px" destroy-on-close>
      <el-form :model="camForm" label-width="110px">
        <el-form-item label="设备名称" required>
          <el-input v-model="camForm.name" placeholder="如：1楼大厅东南角枪机" />
        </el-form-item>
        <el-form-item label="接入协议" required>
          <el-select v-model="camForm.brand" style="width: 100%;">
            <el-option label="海康威视 (HIKVISION)" value="hikvision" />
            <el-option label="大华 (Dahua)" value="dahua" />
            <el-option label="ONVIF (版本支持 2.5)" value="onvif" />
            <el-option label="通用 RTSP 协议" value="general" />
            <el-option label="AXIS" value="axis" />
            <el-option label="BOSCH" value="bosch" />
            <el-option label="PELCO" value="pelco" />
            <el-option label="PANASONIC" value="panasonic" />
            <el-option label="SONY" value="sony" />
            <el-option label="SAMSUNG" value="samsung" />
            <el-option label="VIVOTEK" value="vivotek" />
          </el-select>
        </el-form-item>
        <el-form-item label="IP 地址" required>
          <el-input v-model="camForm.ip" placeholder="如：192.168.1.100" />
        </el-form-item>
        <el-form-item label="RTSP 端口">
          <el-input-number v-model="camForm.rtsp_port" :min="1" :max="65535" />
        </el-form-item>
        <el-form-item label="认证账号">
          <el-input v-model="camForm.username" placeholder="默认 admin" />
        </el-form-item>
        <el-form-item label="认证密码">
          <el-input v-model="camForm.password" type="password" show-password placeholder="不修改则留空" />
        </el-form-item>
        <el-form-item label="所属设备组">
          <el-select v-model="camForm.group" style="width: 100%;">
            <el-option v-for="g in groups" :key="g.id" :label="g.name" :value="g.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="传输协议">
          <el-radio-group v-model="camForm.transport_mode">
            <el-radio value="tcp">TCP (推荐，跨网段防丢包)</el-radio>
            <el-radio value="udp">UDP</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="camDialogVisible = false">取消</el-button>
        <el-button type="success" plain @click="testFormCamConnection" :loading="testingForm">连接测通测试</el-button>
        <el-button type="primary" :loading="savingCam" @click="saveCamForm">确认保存</el-button>
      </template>
    </el-dialog>

    <!-- 分组添加/编辑弹窗 -->
    <el-dialog v-model="groupDialogVisible" :title="groupForm.id ? '编辑设备组' : '创建新设备组'" width="480px" destroy-on-close>
      <el-form :model="groupForm" label-width="90px">
        <el-form-item label="分组名称" required>
          <el-input v-model="groupForm.name" placeholder="如：2号厂房南门" />
        </el-form-item>
        <el-form-item label="排序权重">
          <el-input-number v-model="groupForm.sort_order" :min="0" :max="999" />
        </el-form-item>
        <el-form-item label="描述说明">
          <el-input v-model="groupForm.description" type="textarea" :rows="3" placeholder="可选备注说明" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="groupDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveGroupForm">保存分组</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../../api'

const activeTab = ref('list')
const loading = ref(false)
const refreshing = ref(false)
const discovering = ref(false)
const cameras = ref<any[]>([])
const groups = ref<any[]>([])
const discoveredDevices = ref<any[]>([])
const searchKeyword = ref('')
const filterGroup = ref('')
const filterStatus = ref('')

// 摄像头表单
const camDialogVisible = ref(false)
const savingCam = ref(false)
const testingForm = ref(false)
const camForm = ref<any>({
  id: 0,
  name: '',
  brand: 'hikvision',
  ip: '',
  rtsp_port: 554,
  username: 'admin',
  password: '',
  group: '默认分组',
  transport_mode: 'tcp',
})

// 分组表单
const groupDialogVisible = ref(false)
const groupForm = ref<any>({
  id: 0,
  name: '',
  sort_order: 0,
  description: '',
})

const filteredCameras = computed(() => {
  return cameras.value.filter((cam) => {
    if (searchKeyword.value.trim()) {
      const q = searchKeyword.value.trim().toLowerCase()
      const matchName = cam.name && cam.name.toLowerCase().includes(q)
      const matchIp = cam.ip && cam.ip.toLowerCase().includes(q)
      const matchBrand = cam.brand && cam.brand.toLowerCase().includes(q)
      if (!matchName && !matchIp && !matchBrand) return false
    }
    if (filterGroup.value && cam.group !== filterGroup.value) return false
    if (filterStatus.value === 'online' && !cam.is_online) return false
    if (filterStatus.value === 'offline' && cam.is_online) return false
    return true
  })
})

const loadData = async () => {
  loading.value = true
  try {
    const [cRes, gRes]: any[] = await Promise.all([
      api.getCameras(),
      api.getCameraGroups(),
    ])
    if (cRes.code === 0) cameras.value = cRes.data || []
    if (gRes.code === 0) groups.value = gRes.data || []
  } catch (e: any) {
    ElMessage.error('加载设备列表失败: ' + e.message)
  } finally {
    loading.value = false
  }
}

const refreshAllCameras = async () => {
  refreshing.value = true
  try {
    await loadData()
    ElMessage.success('设备状态已刷新')
  } finally {
    refreshing.value = false
  }
}

const handleOpenAddCam = () => {
  camForm.value = {
    id: 0,
    name: '',
    brand: 'hikvision',
    ip: '',
    rtsp_port: 554,
    username: 'admin',
    password: '',
    group: groups.value[0]?.name || '默认分组',
    transport_mode: 'tcp',
  }
  camDialogVisible.value = true
}

const handleEditCam = (row: any) => {
  camForm.value = { ...row, password: '' }
  camDialogVisible.value = true
}

const testFormCamConnection = async () => {
  if (!camForm.value.ip) {
    ElMessage.warning('请先填写 IP 地址')
    return
  }
  testingForm.value = true
  try {
    const res: any = await api.testCamera({
      ip: camForm.value.ip,
      rtsp_port: camForm.value.rtsp_port,
      brand: camForm.value.brand,
      username: camForm.value.username,
      password: camForm.value.password,
    })
    if (res.code === 0 && res.success) {
      ElMessage.success('设备连通性测试通过！')
    } else {
      ElMessage.warning('测通失败: ' + (res.message || '端口未开放'))
    }
  } catch (e: any) {
    ElMessage.error('测试失败: ' + e.message)
  } finally {
    testingForm.value = false
  }
}

const saveCamForm = async () => {
  if (!camForm.value.name || !camForm.value.ip) {
    ElMessage.warning('请完整填写名称与 IP 地址')
    return
  }
  savingCam.value = true
  try {
    if (camForm.value.id) {
      await api.updateCamera(camForm.value.id, camForm.value)
      ElMessage.success('摄像头更新成功')
    } else {
      await api.createCamera(camForm.value)
      ElMessage.success('摄像头接入成功')
    }
    camDialogVisible.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error('保存失败: ' + e.message)
  } finally {
    savingCam.value = false
  }
}

const handleDeleteCam = (row: any) => {
  ElMessageBox.confirm(`确定要从系统中删除摄像头【${row.name}】吗？删除后相关录像索引与配置将解除关联。`, '确认删除', {
    type: 'warning',
  }).then(async () => {
    try {
      await api.deleteCamera(row.id)
      ElMessage.success('已删除设备')
      loadData()
    } catch (e: any) {
      ElMessage.error('删除失败: ' + e.message)
    }
  })
}

const handleTestConnection = async (row: any) => {
  try {
    ElMessage.info(`正在探测 ${row.name} (${row.ip})...`)
    const res: any = await api.refreshCamera(row.id)
    if (res.code === 0 && res.data && res.data.is_online) {
      ElMessage.success(`${row.name} 连接正常，视频信号良好`)
      loadData()
    } else {
      ElMessage.warning(`${row.name} 响应超时或离线: ${res.data?.last_offline_reason || '无法连通'}`)
      loadData()
    }
  } catch (e: any) {
    ElMessage.error('测试失败: ' + e.message)
  }
}

const handleRestartStream = async (row: any) => {
  try {
    await api.releaseStream(row.id, 'main')
    ElMessage.success(`已重置 ${row.name} 的流媒体通道，系统将自动重新拉流`)
  } catch (e: any) {
    ElMessage.error('操作失败: ' + e.message)
  }
}

// 自动发现
const startDiscovery = async () => {
  discovering.value = true
  try {
    const res: any = await api.discoverCameras()
    if (res.code === 0) {
      discoveredDevices.value = res.data || []
      ElMessage.success(`扫描完成，发现 ${discoveredDevices.value.length} 台设备`)
    }
  } catch (e: any) {
    ElMessage.error('扫描失败: ' + e.message)
  } finally {
    discovering.value = false
  }
}

const handleImportDiscovered = (dev: any) => {
  camForm.value = {
    id: 0,
    name: dev.name || `摄像头_${dev.ip}`,
    brand: dev.brand || 'onvif',
    ip: dev.ip,
    rtsp_port: dev.rtsp_port || 554,
    username: 'admin',
    password: '',
    group: groups.value[0]?.name || '默认分组',
    transport_mode: 'tcp',
  }
  camDialogVisible.value = true
}

// 分组操作
const handleOpenAddGroup = () => {
  groupForm.value = { id: 0, name: '', sort_order: 0, description: '' }
  groupDialogVisible.value = true
}

const handleEditGroup = (row: any) => {
  groupForm.value = { ...row }
  groupDialogVisible.value = true
}

const saveGroupForm = async () => {
  if (!groupForm.value.name) {
    ElMessage.warning('分组名称不能为空')
    return
  }
  try {
    await api.saveCameraGroup(groupForm.value)
    ElMessage.success('分组保存成功')
    groupDialogVisible.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error('保存失败: ' + e.message)
  }
}

const handleDeleteGroup = (row: any) => {
  ElMessageBox.confirm(`确定要删除分组【${row.name}】吗？该组下的所有摄像头将自动归入“默认分组”。`, '确认删除', {
    type: 'warning',
  }).then(async () => {
    try {
      await api.deleteCameraGroup(row.id)
      ElMessage.success('分组已删除')
      loadData()
    } catch (e: any) {
      ElMessage.error('删除失败: ' + e.message)
    }
  })
}

onMounted(() => {
  loadData()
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

.filter-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  flex-wrap: wrap;
  gap: 10px;
}

.filter-left {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.cam-name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.cam-title-text {
  font-weight: 500;
  color: var(--text-main);
}

.online-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.online-dot.online {
  background: #22c55e;
  box-shadow: 0 0 6px rgba(34, 197, 94, 0.6);
}

.online-dot.offline {
  background: #64748b;
}

.mono-text {
  font-family: monospace;
  font-size: 12px;
}

.url-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  display: inline-block;
  max-width: 280px;
}

.sub-text {
  font-size: 11px;
  color: var(--text-muted);
  margin-left: 4px;
}

.tag-success-text {
  color: #22c55e;
  font-size: 12px;
  font-weight: 500;
}

.tag-offline-text {
  color: #64748b;
  font-size: 12px;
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
  margin: 6px 0 16px 0;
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

.discovery-actions {
  margin-bottom: 16px;
}

.discovered-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.discovered-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  border: 1px solid var(--border-color);
  border-radius: 6px;
  background: var(--card-inner-bg);
}

.discovered-item-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.dev-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-main);
}

.dev-meta {
  font-size: 12px;
  color: var(--text-muted);
  font-family: monospace;
}

.maintenance-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 14px;
}

.maint-card {
  border: 1px solid var(--border-color);
  background: var(--card-inner-bg);
  border-radius: 8px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.maint-card-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.maint-meta {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.6;
}

.err-text {
  color: #ef4444;
}

.maint-foot {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 4px;
}
</style>
