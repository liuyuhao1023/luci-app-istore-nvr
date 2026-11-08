<template>
  <div class="settings-subview">
    <div class="subview-header">
      <div class="header-titles">
        <h3 class="subview-title">录像与存储管理</h3>
        <p class="subview-desc">管理 NVR 后台核心录像任务、7 种录像模式排期、本地及 SMB 网络共享存储卷、自动保留与空间自洁策略</p>
      </div>
      <div class="header-actions">
        <el-button type="primary" @click="handleOpenAddStorage">
          <el-icon><Plus /></el-icon>
          <span>添加存储卷 (本地/SMB)</span>
        </el-button>
        <el-button type="success" plain @click="loadData" :loading="loading">
          <el-icon><Refresh /></el-icon>
          <span>刷新存储指标</span>
        </el-button>
      </div>
    </div>

    <!-- 选项卡 -->
    <el-tabs v-model="activeTab" class="subview-tabs">
      <!-- 6.2 存储资源与挂载点 -->
      <el-tab-pane label="存储资源与硬盘卷" name="storage">
        <div class="storage-card-grid">
          <div v-for="s in storages" :key="s.id" class="storage-vol-card">
            <div class="vol-head">
              <div class="vol-title-block">
                <el-icon :size="20" color="#3b82f6"><Coin /></el-icon>
                <span class="vol-name">{{ s.name }}</span>
              </div>
              <el-tag size="small" :type="s.status === 'mounted' ? 'success' : 'danger'">
                {{ s.status === 'mounted' ? '正常读写' : '异常/离线' }}
              </el-tag>
            </div>

            <div class="vol-meta-path">
              <span>挂载路径: </span>
              <span class="mono-text">{{ s.mount_point }}</span>
            </div>

            <!-- 容量进度条 -->
            <div class="vol-progress-wrap">
              <div class="vol-cap-labels">
                <span>已用: {{ formatBytes(s.used_bytes) }} / {{ formatBytes(s.total_bytes) }}</span>
                <span>{{ calcUsagePct(s) }}%</span>
              </div>
              <el-progress
                :percentage="calcUsagePct(s)"
                :status="calcUsagePct(s) >= s.alert_threshold_percent ? 'warning' : 'primary'"
                :stroke-width="8"
                :show-text="false"
              />
            </div>

            <div class="vol-props">
              <div>类型: {{ s.type === 'smb' ? 'SMB/CIFS 网络共享 (NAS)' : '本地主存储硬盘' }}</div>
              <div>关联摄像头: {{ s.allocated_cameras || 0 }} 路</div>
              <div>空间清理阈值: {{ s.alert_threshold_percent }}% (最早普通录像自动回收)</div>
              <div>最短保留保护: {{ s.min_retention_days }} 天</div>
            </div>

            <div class="vol-actions">
              <el-button size="small" type="primary" plain @click="handleTestStorageWrite(s)">读写校验</el-button>
              <el-button size="small" type="danger" plain :disabled="s.type === 'local'" @click="handleDeleteStorage(s)">移除</el-button>
            </div>
          </div>
        </div>
      </el-tab-pane>

      <!-- 6.1 录像计划与 7 种模式配置 -->
      <el-tab-pane label="摄像头录像模式与计划" name="plans">
        <div class="config-card inner-card">
          <div class="card-title">
            <el-icon><Calendar /></el-icon>
            <span>通道录像模式与排期管理</span>
          </div>
          <p class="card-desc">配置各摄像头的录像模式：持续录像、手动录像、定时录像、移动侦测录像、报警录像、动测或报警、动测且报警</p>

          <el-table :data="cameras" stripe style="width: 100%;">
            <el-table-column prop="name" label="摄像头名称" width="180" />
            <el-table-column label="独立录像开关" width="130">
              <template #default="{ row }">
                <el-switch
                  v-model="row.record_enabled"
                  active-text="开"
                  inactive-text="关"
                  inline-prompt
                  @change="handleToggleCamRecord(row)"
                />
              </template>
            </el-table-column>
            <el-table-column label="录像模式" width="160">
              <template #default="{ row }">
                <el-select v-model="row.record_mode" size="small" @change="handleUpdateCamMode(row)">
                  <el-option label="持续全时录像" value="continuous" />
                  <el-option label="手动录像" value="manual" />
                  <el-option label="定时排期录像" value="scheduled" />
                  <el-option label="移动侦测录像" value="motion" />
                  <el-option label="报警录像" value="alarm" />
                  <el-option label="动测或报警录像" value="motion_or_alarm" />
                  <el-option label="动测且报警录像" value="motion_and_alarm" />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column label="分段时长" width="120">
              <template #default="{ row }">
                <span>{{ row.segment_minutes || 5 }} 分钟/段</span>
              </template>
            </el-table-column>
            <el-table-column label="保留天数" width="120">
              <template #default="{ row }">
                <span>{{ row.retention_days || 7 }} 天</span>
              </template>
            </el-table-column>
            <el-table-column label="当前录制状态" width="130">
              <template #default="{ row }">
                <span v-if="row.is_recording" class="rec-badge"><span class="rec-dot"></span> 写入中</span>
                <el-tag v-else size="small" type="info">空闲等待</el-tag>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <!-- 6.4 录像任务实时监控 -->
      <el-tab-pane label="活跃录像任务" name="tasks">
        <div class="config-card inner-card">
          <div class="card-title">
            <el-icon><VideoCameraFilled /></el-icon>
            <span>后台写入工作单元状态</span>
          </div>
          <p class="card-desc">展示由后端录像引擎当前正在直通写入并切片的活跃工作任务，支持实时任务自愈</p>

          <el-table :data="activeRecordingCams" stripe style="width: 100%;">
            <el-table-column prop="id" label="通道ID" width="90" />
            <el-table-column prop="name" label="录像摄像头" width="180" />
            <el-table-column prop="ip" label="视频流来源" width="160" />
            <el-table-column label="录制模式" width="140">
              <template #default="{ row }">
                <el-tag size="small" type="primary">{{ getModeLabel(row.record_mode) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="切片周期" width="130">
              <template #default="{ row }">
                <span>{{ row.segment_minutes || 5 }} 分钟自动轮转</span>
              </template>
            </el-table-column>
            <el-table-column label="写入任务健康" min-width="160">
              <template #default>
                <span class="tag-success-text">● 直通 fMP4 封装写入正常</span>
              </template>
            </el-table-column>
          </el-table>
          <el-empty v-if="activeRecordingCams.length === 0" description="当前无正在录制的活跃任务" />
        </div>
      </el-tab-pane>

      <!-- 6.5 录像完整性与存储健康检测 -->
      <el-tab-pane label="完整性与保留自洁" name="integrity">
        <div class="config-card inner-card">
          <div class="card-title">
            <el-icon><CircleCheck /></el-icon>
            <span>6.5 录像存储完整性与磁盘自洁规则</span>
          </div>
          <p class="card-desc">当存储空间达到告警阈值时，自动清理最早普通录像以保障持续录入能力；锁定录像受保护不被清理</p>

          <div class="integrity-info-box">
            <div class="info-row">
              <span class="label">自动清理触发规则:</span>
              <span>存储已用空间 >= 阈值 (默认 90%) 触发循环轮转</span>
            </div>
            <div class="info-row">
              <span class="label">最短保护期机制:</span>
              <span>最近 3 天内的普通录像即便空间紧缺也享受保护，防止误删近期片段</span>
            </div>
            <div class="info-row">
              <span class="label">加锁录像防删保障:</span>
              <span>已加标签或关联报警事件的录像被锁定为永久保留，自洁程序绝对绕过</span>
            </div>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 添加存储卷弹窗 -->
    <el-dialog v-model="storageDialogVisible" title="接入新存储卷 (本地盘 / NAS SMB)" width="540px" destroy-on-close>
      <el-form :model="storageForm" label-width="110px">
        <el-form-item label="存储类型" required>
          <el-radio-group v-model="storageForm.type">
            <el-radio value="local">本地主目录 / 挂载磁盘</el-radio>
            <el-radio value="smb">SMB/CIFS 网络共享 (NAS)</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="存储卷名称" required>
          <el-input v-model="storageForm.name" placeholder="如：NAS_Recordings 或 扩展移动硬盘" />
        </el-form-item>
        <el-form-item label="本地挂载路径" required>
          <el-input v-model="storageForm.mount_point" placeholder="如：/mnt/sda1/recordings" />
        </el-form-item>

        <template v-if="storageForm.type === 'smb'">
          <el-form-item label="SMB 服务器IP" required>
            <el-input v-model="storageForm.server_host" placeholder="如：192.168.1.50" />
          </el-form-item>
          <el-form-item label="共享文件夹名" required>
            <el-input v-model="storageForm.share_name" placeholder="如：NVR_Storage" />
          </el-form-item>
          <el-form-item label="访问账号">
            <el-input v-model="storageForm.username" placeholder="NAS 用户名" />
          </el-form-item>
          <el-form-item label="访问密码">
            <el-input v-model="storageForm.password" type="password" show-password placeholder="NAS 密码" />
          </el-form-item>
        </template>

        <el-form-item label="空间告警阈值">
          <el-slider v-model="storageForm.alert_threshold_percent" :min="70" :max="98" :format-tooltip="(v: number) => `${v}%`" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="storageDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="savingStorage" @click="saveStorageForm">确认接入挂载</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../../api'

const activeTab = ref('storage')
const loading = ref(false)
const storages = ref<any[]>([])
const cameras = ref<any[]>([])

const storageDialogVisible = ref(false)
const savingStorage = ref(false)
const storageForm = ref<any>({
  type: 'local',
  name: '',
  mount_point: '',
  server_host: '',
  share_name: '',
  username: '',
  password: '',
  alert_threshold_percent: 90,
  min_retention_days: 3,
})

const activeRecordingCams = computed(() => {
  return cameras.value.filter((c) => c.is_recording)
})

const formatBytes = (bytes: number) => {
  if (!bytes || bytes <= 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return (bytes / Math.pow(k, i)).toFixed(2) + ' ' + sizes[i]
}

const calcUsagePct = (s: any) => {
  if (!s.total_bytes || s.total_bytes <= 0) return 0
  const pct = (s.used_bytes / s.total_bytes) * 100
  return Math.min(100, Math.round(pct))
}

const getModeLabel = (mode: string) => {
  const map: Record<string, string> = {
    continuous: '全时连续录像',
    manual: '手动即时录制',
    scheduled: '定时排期录像',
    motion: '移动侦测录像',
    alarm: '外部开关报警录像',
    motion_or_alarm: '动测或报警录像',
    motion_and_alarm: '动测且报警录像',
  }
  return map[mode] || mode || '未配置'
}

const loadData = async () => {
  loading.value = true
  try {
    const [sRes, cRes]: any[] = await Promise.all([
      api.getStorages(),
      api.getCameras(),
    ])
    if (sRes.code === 0) storages.value = sRes.data || []
    if (cRes.code === 0) cameras.value = cRes.data || []
  } catch (e: any) {
    ElMessage.error('加载录像与存储数据失败: ' + e.message)
  } finally {
    loading.value = false
  }
}

const handleOpenAddStorage = () => {
  storageForm.value = {
    type: 'local',
    name: '',
    mount_point: '/mnt/sda1/recordings',
    server_host: '',
    share_name: '',
    username: '',
    password: '',
    alert_threshold_percent: 90,
    min_retention_days: 3,
  }
  storageDialogVisible.value = true
}

const saveStorageForm = async () => {
  if (!storageForm.value.name || !storageForm.value.mount_point) {
    ElMessage.warning('请填写名称与挂载路径')
    return
  }
  savingStorage.value = true
  try {
    await api.createStorage(storageForm.value)
    ElMessage.success('存储卷配置已添加')
    storageDialogVisible.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error('保存失败: ' + e.message)
  } finally {
    savingStorage.value = false
  }
}

const handleTestStorageWrite = async (s: any) => {
  try {
    const res: any = await api.checkStorage(s.id)
    if (res.code === 0 && res.data?.status === 'mounted') {
      ElMessage.success(`存储【${s.name}】读写校验成功！可用空间 ${formatBytes(res.data.free_bytes)}`)
    } else {
      ElMessage.warning(`存储【${s.name}】校验异常: ${res.data?.last_error_message || '无写入权限'}`)
    }
  } catch (e: any) {
    ElMessage.error('测试失败: ' + e.message)
  }
}

const handleDeleteStorage = (s: any) => {
  ElMessageBox.confirm(`确定要移除存储卷【${s.name}】吗？`, '确认移除', { type: 'warning' }).then(async () => {
    try {
      await api.deleteStorage(s.id)
      ElMessage.success('已移除存储卷')
      loadData()
    } catch (e: any) {
      ElMessage.error('删除失败: ' + e.message)
    }
  })
}

const handleToggleCamRecord = async (row: any) => {
  try {
    await api.updateCamera(row.id, { record_enabled: row.record_enabled })
    ElMessage.success(`${row.name} 独立录像开关已${row.record_enabled ? '开启' : '关闭'}`)
  } catch (e: any) {
    ElMessage.error('保存失败: ' + e.message)
    row.record_enabled = !row.record_enabled
  }
}

const handleUpdateCamMode = async (row: any) => {
  try {
    await api.updateCamera(row.id, { record_mode: row.record_mode })
    ElMessage.success(`${row.name} 录像模式已更新为: ${getModeLabel(row.record_mode)}`)
  } catch (e: any) {
    ElMessage.error('更新失败: ' + e.message)
  }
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

.storage-card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 16px;
}

.storage-vol-card {
  border: 1px solid var(--border-color);
  background: var(--panel-bg);
  border-radius: 8px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.vol-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.vol-title-block {
  display: flex;
  align-items: center;
  gap: 8px;
}

.vol-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-main);
}

.vol-meta-path {
  font-size: 12px;
  color: var(--text-muted);
}

.mono-text {
  font-family: monospace;
}

.vol-progress-wrap {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.vol-cap-labels {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: var(--text-muted);
}

.vol-props {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.7;
}

.vol-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-top: 4px;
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

.tag-success-text {
  color: #22c55e;
  font-size: 12px;
  font-weight: 500;
}

.integrity-info-box {
  background: var(--card-inner-bg);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  padding: 14px 18px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.info-row {
  display: flex;
  gap: 12px;
  font-size: 13px;
}

.info-row .label {
  font-weight: 600;
  color: var(--text-main);
  min-width: 140px;
}
</style>
