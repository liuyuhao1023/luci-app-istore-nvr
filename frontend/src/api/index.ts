import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 15000,
})

api.interceptors.response.use(
  (response) => response.data,
  (error) => {
    const msg = error.response?.data?.error || error.message || '请求服务发生异常'
    return Promise.reject(new Error(msg))
  }
)

export default {
  // 1. 摄像头接口
  getCameras(params?: any) {
    return api.get('/cameras', { params })
  },
  getCamera(id: number) {
    return api.get(`/cameras/${id}`)
  },
  refreshCamera(id: number) {
    return api.post(`/cameras/${id}/refresh`)
  },
  addCamera(data: any) {
    return api.post('/cameras', data)
  },
  updateCamera(id: number, data: any) {
    return api.put(`/cameras/${id}`, data)
  },
  deleteCamera(id: number) {
    return api.delete(`/cameras/${id}`)
  },
  testCamera(data: any) {
    return api.post('/cameras/test', data)
  },
  getLocalSubnets() {
    return api.get('/cameras/subnets')
  },
  scanDevices(data: { subnets: string[]; use_multicast: boolean }) {
    return api.post('/cameras/scan', data, { timeout: 60000 })
  },
  toggleCameraRecord(id: number, enabled: boolean) {
    return api.put(`/cameras/${id}/record`, { enabled })
  },
  batchRecord(ids: number[], enabled: boolean) {
    return api.post('/cameras/batch/record', { ids, enabled })
  },
  batchStorage(ids: number[], storageId: number) {
    return api.post('/cameras/batch/storage', { ids, storage_id: storageId })
  },
  batchPassword(ids: number[], data: { username?: string; password: string }) {
    return api.post('/cameras/batch/password', { ids, ...data })
  },
  batchPorts(ids: number[], data: { rtsp_port?: number; http_port?: number }) {
    return api.post('/cameras/batch/ports', { ids, ...data })
  },

  // 2. 存储管理接口 (含 SMB)
  getStorages() {
    return api.get('/storages')
  },
  addStorage(data: any) {
    return api.post('/storages', data)
  },
  updateStorage(id: number, data: any) {
    return api.put(`/storages/${id}`, data)
  },
  deleteStorage(id: number) {
    return api.delete(`/storages/${id}`)
  },
  mountStorage(id: number) {
    return api.post(`/storages/${id}/mount`)
  },

  // 3. 录像管理体系 (7大录像模式、6大回放模式、3大备份模式)
  getGlobalRecord() {
    return api.get('/record/global')
  },
  setGlobalRecord(enabled: boolean) {
    return api.post('/record/global', { enabled })
  },
  queryRecordings(params: any) {
    return api.get('/record/query', { params })
  },
  addRecordTag(data: { record_id: number; tag_name: string; color?: string; notes?: string }) {
    return api.post('/record/tag', data)
  },
  getRecordTags() {
    return api.get('/record/tags')
  },
  deleteRecordTag(id: number) {
    return api.delete(`/record/tag/${id}`)
  },
  createRecordClip(data: { camera_id: number; start_time: string; end_time: string; clip_name?: string; notes?: string; tag?: string }) {
    return api.post('/record/clip', data)
  },
  createRecordBackup(data: { type: string; camera_id?: number; start_time?: string; end_time?: string; event_type?: string; notes?: string }) {
    return api.post('/record/backup', data)
  },
  getRecordBackups() {
    return api.get('/record/backup/list')
  },
  getRecordPlans() {
    return api.get('/record/plans')
  },
  saveRecordPlan(data: any) {
    return api.post('/record/plan', data)
  },
  toggleManualRecord(data: { camera_id: number; enabled: boolean; duration_minutes?: number }) {
    return api.post('/record/manual/toggle', data)
  },
  getRecordLogs(cameraId?: number) {
    return api.get('/record/logs', { params: { camera_id: cameraId } })
  },
  scanExternalFiles() {
    return api.get('/record/external/scan')
  },

  // 4. 流媒体
  requestStream(id: number, stream: 'main' | 'sub') {
    return api.get(`/stream/${id}/request?stream=${stream}`)
  },
  releaseStream(id: number, stream: 'main' | 'sub') {
    return api.post(`/stream/${id}/release?stream=${stream}`)
  },

  // 5. 系统状态
  getSystemStats() {
    return api.get('/system/stats')
  },

  // 6. 监控布局与窗口绑定独立持久化配置
  getLayout() {
    return api.get('/system/layout')
  },
  saveLayout(data: any) {
    return api.post('/system/layout', data)
  },
  bindLayoutSlot(data: any) {
    return api.post('/system/layout/slot', data)
  },
  setLayoutFitMode(fitMode: 'contain' | 'cover') {
    return api.post('/system/layout/fit-mode', { fit_mode: fitMode })
  },
  resetLayout() {
    return api.post('/system/layout/reset')
  },

  // 7. 专业 VMS 系统设置全模块接口
  getAllSettings() {
    return api.get('/settings/all')
  },
  savePlayback(data: any) {
    return api.post('/settings/playback', data)
  },
  saveAppearance(data: any) {
    return api.post('/settings/appearance', data)
  },
  getCameraGroups() {
    return api.get('/settings/groups')
  },
  saveCameraGroup(data: any) {
    return api.post('/settings/groups', data)
  },
  deleteCameraGroup(id: number) {
    return api.delete(`/settings/groups/${id}`)
  },
  getAlarmRules() {
    return api.get('/settings/alarms/rules')
  },
  saveAlarmRule(data: any) {
    return api.post('/settings/alarms/rules', data)
  },
  deleteAlarmRule(id: number) {
    return api.delete(`/settings/alarms/rules/${id}`)
  },
  getAlarmHistory(params?: any) {
    return api.get('/settings/alarms/history', { params })
  },
  clearAlarmHistory() {
    return api.post('/settings/alarms/clear')
  },
  getNotificationConfig() {
    return api.get('/settings/notifications')
  },
  saveNotificationConfig(data: any) {
    return api.post('/settings/notifications', data)
  },
  testNotification(data: any) {
    const payload = typeof data === 'string' ? { channel: data } : data
    return api.post('/settings/notifications/test', payload)
  },
  getServerNodes() {
    return api.get('/settings/nodes')
  },
  runDiagnostics() {
    return api.get('/settings/diagnostics/run')
  },
  getSystemLogs(params?: any) {
    return api.get('/settings/logs', { params })
  },
  exportConfig() {
    return api.get('/settings/config/export')
  },
  importConfig(data: any) {
    return api.post('/settings/config/import', data)
  },
  createBackupSnapshot(data: { name: string; description?: string }) {
    return api.post('/settings/config/backup', data)
  },
  listBackupSnapshots() {
    return api.get('/settings/config/backups')
  },
  restoreBackupSnapshot(id: number) {
    return api.post(`/settings/config/restore/${id}`)
  },
  restartService() {
    return api.post('/settings/service/restart')
  },
}
