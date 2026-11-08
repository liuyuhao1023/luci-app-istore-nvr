<template>
  <div class="settings-subview">
    <div class="subview-header">
      <div class="header-titles">
        <h3 class="subview-title">事件与告警管理</h3>
        <p class="subview-desc">配置监控设备离线、网络中断、磁盘空间低、录像异常等关键事件的告警规则、通知渠道与联动策略</p>
      </div>
      <div class="header-actions">
        <el-button type="primary" size="small" @click="handleOpenAddRule">
          <el-icon><Plus /></el-icon>
          <span>新建告警规则</span>
        </el-button>
        <el-button type="info" plain size="small" @click="loadData" :loading="loading">
          <el-icon><Refresh /></el-icon>
          <span>刷新</span>
        </el-button>
      </div>
    </div>

    <el-tabs v-model="activeTab" class="subview-tabs">
      <!-- 7.2 告警规则配置 -->
      <el-tab-pane label="告警规则与联动" name="rules">
        <div class="config-card inner-card">
          <div class="card-title">
            <el-icon><BellFilled /></el-icon>
            <span>系统事件告警规则列表</span>
          </div>
          <p class="card-desc">当满足触发条件且达到持续时长时触发规则，并根据配置向企业微信、Webhook 或邮件发送通知</p>

          <el-table :data="rules" stripe style="width: 100%;">
            <el-table-column prop="id" label="ID" width="70" />
            <el-table-column prop="name" label="规则名称" min-width="160" />
            <el-table-column label="事件源类型" width="150">
              <template #default="{ row }">
                <el-tag size="small" type="primary">{{ getEventLabel(row.event_type) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="严重级别" width="110">
              <template #default="{ row }">
                <el-tag size="small" :type="getSeverityTag(row.severity)">
                  {{ getSeverityLabel(row.severity) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="冷却时间" width="110">
              <template #default="{ row }">
                <span>{{ row.cooldown_sec }} 秒</span>
              </template>
            </el-table-column>
            <el-table-column label="通知渠道" width="160">
              <template #default="{ row }">
                <div class="channel-tags">
                  <el-tag v-if="row.notify_wechat" size="small" type="success">企微</el-tag>
                  <el-tag v-if="row.notify_webhook" size="small" type="info">Webhook</el-tag>
                  <el-tag v-if="row.notify_email" size="small" type="warning">邮件</el-tag>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="联动录像加锁" width="120">
              <template #default="{ row }">
                <el-tag size="small" :type="row.lock_recording ? 'danger' : 'info'">
                  {{ row.lock_recording ? '防删保护' : '不锁定' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="启用状态" width="100">
              <template #default="{ row }">
                <el-switch v-model="row.enabled" size="small" @change="handleToggleRule(row)" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="140" fixed="right">
              <template #default="{ row }">
                <el-button size="small" type="primary" plain @click="handleEditRule(row)">编辑</el-button>
                <el-button size="small" type="danger" plain @click="handleDeleteRule(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <!-- 7.3 通知渠道配置与测试 -->
      <el-tab-pane label="通知推送渠道 (企微/Webhook/邮件)" name="channels">
        <div class="config-card inner-card">
          <div class="card-title">
            <el-icon><Message /></el-icon>
            <span>7.3 通知推送渠道配置与即时测试</span>
          </div>
          <p class="card-desc">配置告警消息外送渠道，并可点击「发送测试消息」验证通道畅通性</p>

          <el-form :model="notifyForm" label-width="160px" class="notify-form">
            <!-- 企业微信机器人 -->
            <el-divider content-position="left">企业微信群机器人 Webhook</el-divider>
            <el-form-item label="启用企微机器人">
              <el-switch v-model="notifyForm.wechat_enabled" />
            </el-form-item>
            <el-form-item label="Webhook URL">
              <div class="input-with-test">
                <el-input v-model="notifyForm.wechat_webhook_url" placeholder="https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..." />
                <el-button type="success" plain :loading="testingWechat" @click="testChannel('wechat')">测试发送</el-button>
              </div>
            </el-form-item>

            <!-- 通用 Webhook -->
            <el-divider content-position="left">通用 HTTP Webhook (JSON POST)</el-divider>
            <el-form-item label="启用通用 Webhook">
              <el-switch v-model="notifyForm.generic_webhook_enabled" />
            </el-form-item>
            <el-form-item label="POST 接收端点">
              <div class="input-with-test">
                <el-input v-model="notifyForm.generic_webhook_url" placeholder="https://api.yourdomain.com/vms/alerts" />
                <el-button type="success" plain :loading="testingWebhook" @click="testChannel('webhook')">测试发送</el-button>
              </div>
            </el-form-item>

            <!-- 邮件通知 -->
            <el-divider content-position="left">SMTP 邮件通知服务</el-divider>
            <el-form-item label="启用邮件告警">
              <el-switch v-model="notifyForm.smtp_enabled" />
            </el-form-item>
            <el-form-item label="SMTP 服务器与端口">
              <div class="host-port-row">
                <el-input v-model="notifyForm.smtp_host" placeholder="如 smtp.exmail.qq.com" style="flex: 2;" />
                <el-input-number v-model="notifyForm.smtp_port" :min="25" :max="65535" style="width: 130px;" />
              </div>
            </el-form-item>
            <el-form-item label="认证账号与密码">
              <div class="host-port-row">
                <el-input v-model="notifyForm.smtp_user" placeholder="用户名/邮箱地址" style="flex: 1;" />
                <el-input v-model="notifyForm.smtp_password" type="password" show-password placeholder="授权码或密码(不修改留空)" style="flex: 1;" />
              </div>
            </el-form-item>
            <el-form-item label="发件人 / 收件人">
              <div class="host-port-row">
                <el-input v-model="notifyForm.smtp_from" placeholder="发件人邮箱" style="flex: 1;" />
                <el-input v-model="notifyForm.smtp_to" placeholder="接收告警邮箱" style="flex: 1;" />
                <el-button type="success" plain :loading="testingEmail" @click="testChannel('email')">发信测试</el-button>
              </div>
            </el-form-item>

            <el-form-item style="margin-top: 24px;">
              <el-button type="primary" :loading="savingNotify" @click="saveNotificationConfig">保存通知设置</el-button>
            </el-form-item>
          </el-form>
        </div>
      </el-tab-pane>

      <!-- 7.5 告警历史记录 -->
      <el-tab-pane label="告警历史日志" name="history">
        <div class="config-card inner-card">
          <div class="card-header-flex">
            <div>
              <div class="card-title">
                <el-icon><Document /></el-icon>
                <span>系统历史告警事件记录</span>
              </div>
              <p class="card-desc">记录历次摄像头掉线、磁盘低空间警告、录像写入异常与系统故障事件</p>
            </div>
            <div class="card-header-tools">
              <el-button size="small" type="danger" plain @click="clearHistory">
                <el-icon><Delete /></el-icon>
                <span>清空历史告警</span>
              </el-button>
            </div>
          </div>

          <div class="history-filter-bar">
            <el-select v-model="historyLevel" size="small" style="width: 120px;" @change="loadHistory">
              <el-option label="全部级别" value="all" />
              <el-option label="错误 (Error)" value="error" />
              <el-option label="警告 (Warning)" value="warning" />
              <el-option label="通知 (Info)" value="info" />
            </el-select>
            <el-input v-model="historyKeyword" size="small" placeholder="搜索告警内容..." clearable style="width: 200px;" @keyup.enter="loadHistory" />
            <el-button size="small" type="primary" @click="loadHistory">筛选</el-button>
          </div>

          <el-table :data="historyEvents" stripe style="width: 100%; margin-top: 10px;">
            <el-table-column prop="id" label="ID" width="70" />
            <el-table-column prop="created_at" label="发生时间" width="180">
              <template #default="{ row }">
                <span>{{ formatDate(row.created_at) }}</span>
              </template>
            </el-table-column>
            <el-table-column label="级别" width="100">
              <template #default="{ row }">
                <el-tag size="small" :type="getSeverityTag(row.level)">{{ row.level.toUpperCase() }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="source" label="来源模块" width="110" />
            <el-table-column prop="message" label="告警事件详细信息" min-width="260" />
          </el-table>
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 规则添加/编辑弹窗 -->
    <el-dialog v-model="ruleDialogVisible" :title="ruleForm.id ? '编辑告警规则' : '创建告警规则'" width="560px" destroy-on-close>
      <el-form :model="ruleForm" label-width="120px">
        <el-form-item label="规则名称" required>
          <el-input v-model="ruleForm.name" placeholder="如：核心摄像头离线告警" />
        </el-form-item>
        <el-form-item label="事件源类型" required>
          <el-select v-model="ruleForm.event_type" style="width: 100%;">
            <el-option label="摄像头离线" value="offline" />
            <el-option label="摄像头重新上线" value="online" />
            <el-option label="存储磁盘空间告警 (>=90%)" value="disk_low" />
            <el-option label="录像写入服务异常" value="record_error" />
            <el-option label="系统核心节点故障" value="service_error" />
          </el-select>
        </el-form-item>
        <el-form-item label="严重级别">
          <el-select v-model="ruleForm.severity" style="width: 100%;">
            <el-option label="提示 (Info)" value="info" />
            <el-option label="警告 (Warning)" value="warning" />
            <el-option label="错误 (Error)" value="error" />
            <el-option label="紧急 (Critical)" value="critical" />
          </el-select>
        </el-form-item>
        <el-form-item label="冷却时间 (秒)">
          <el-input-number v-model="ruleForm.cooldown_sec" :min="10" :max="86400" />
        </el-form-item>
        <el-form-item label="推送渠道联动">
          <el-checkbox v-model="ruleForm.notify_wechat">企业微信</el-checkbox>
          <el-checkbox v-model="ruleForm.notify_webhook">通用 Webhook</el-checkbox>
          <el-checkbox v-model="ruleForm.notify_email">邮件通知</el-checkbox>
        </el-form-item>
        <el-form-item label="联动行为">
          <el-checkbox v-model="ruleForm.lock_recording">标记录像防清理锁定</el-checkbox>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="ruleDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveRuleForm">保存规则</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../../api'

const activeTab = ref('rules')
const loading = ref(false)
const rules = ref<any[]>([])
const historyEvents = ref<any[]>([])
const historyLevel = ref('all')
const historyKeyword = ref('')

const testingWechat = ref(false)
const testingWebhook = ref(false)
const testingEmail = ref(false)
const savingNotify = ref(false)

const notifyForm = ref<any>({
  wechat_webhook_url: '',
  wechat_enabled: false,
  generic_webhook_url: '',
  generic_webhook_enabled: false,
  smtp_host: '',
  smtp_port: 465,
  smtp_user: '',
  smtp_password: '',
  smtp_from: '',
  smtp_to: '',
  smtp_enabled: false,
})

const ruleDialogVisible = ref(false)
const ruleForm = ref<any>({
  id: 0,
  name: '',
  event_type: 'offline',
  severity: 'warning',
  cooldown_sec: 300,
  enabled: true,
  notify_wechat: true,
  notify_webhook: true,
  notify_email: false,
  lock_recording: false,
})

const getEventLabel = (type: string) => {
  const map: Record<string, string> = {
    offline: '摄像头离线',
    online: '连接恢复上线',
    disk_low: '存储磁盘告警',
    record_error: '录像写入异常',
    service_error: '系统服务故障',
  }
  return map[type] || type
}

const getSeverityLabel = (sev: string) => {
  const map: Record<string, string> = {
    info: '提示',
    warning: '警告',
    error: '错误',
    critical: '紧急',
  }
  return map[sev] || sev
}

const getSeverityTag = (sev: string) => {
  if (sev === 'critical' || sev === 'error') return 'danger'
  if (sev === 'warning') return 'warning'
  return 'info'
}

const formatDate = (val: string) => {
  if (!val) return ''
  return new Date(val).toLocaleString()
}

const loadData = async () => {
  loading.value = true
  try {
    const [rRes, nRes]: any[] = await Promise.all([
      api.getAlarmRules(),
      api.getNotificationConfig(),
    ])
    if (rRes.code === 0) rules.value = rRes.data || []
    if (nRes.code === 0 && nRes.data) {
      notifyForm.value = { ...notifyForm.value, ...nRes.data }
    }
    loadHistory()
  } catch (e: any) {
    ElMessage.error('加载告警配置失败: ' + e.message)
  } finally {
    loading.value = false
  }
}

const loadHistory = async () => {
  try {
    const res: any = await api.getAlarmHistory({
      level: historyLevel.value,
      keyword: historyKeyword.value,
    })
    if (res.code === 0) {
      historyEvents.value = res.data?.items || []
    }
  } catch (_) {}
}

const clearHistory = () => {
  ElMessageBox.confirm('确定要清空全部历史告警日志吗？', '提示', { type: 'warning' }).then(async () => {
    try {
      await api.clearAlarmHistory()
      ElMessage.success('告警日志已清空')
      loadHistory()
    } catch (e: any) {
      ElMessage.error('清空失败: ' + e.message)
    }
  })
}

const handleOpenAddRule = () => {
  ruleForm.value = {
    id: 0,
    name: '',
    event_type: 'offline',
    severity: 'warning',
    cooldown_sec: 300,
    enabled: true,
    notify_wechat: true,
    notify_webhook: true,
    notify_email: false,
    lock_recording: false,
  }
  ruleDialogVisible.value = true
}

const handleEditRule = (row: any) => {
  ruleForm.value = { ...row }
  ruleDialogVisible.value = true
}

const saveRuleForm = async () => {
  if (!ruleForm.value.name) {
    ElMessage.warning('规则名称不能为空')
    return
  }
  try {
    await api.saveAlarmRule(ruleForm.value)
    ElMessage.success('规则保存成功')
    ruleDialogVisible.value = false
    loadData()
  } catch (e: any) {
    ElMessage.error('保存失败: ' + e.message)
  }
}

const handleToggleRule = async (row: any) => {
  try {
    await api.saveAlarmRule(row)
    ElMessage.success(`规则【${row.name}】已${row.enabled ? '启用' : '禁用'}`)
  } catch (e: any) {
    ElMessage.error('更新状态失败: ' + e.message)
    row.enabled = !row.enabled
  }
}

const handleDeleteRule = (row: any) => {
  ElMessageBox.confirm(`确定要删除规则【${row.name}】吗？`, '确认删除', { type: 'warning' }).then(async () => {
    try {
      await api.deleteAlarmRule(row.id)
      ElMessage.success('已删除规则')
      loadData()
    } catch (e: any) {
      ElMessage.error('删除失败: ' + e.message)
    }
  })
}

const saveNotificationConfig = async () => {
  savingNotify.value = true
  try {
    await api.saveNotificationConfig(notifyForm.value)
    ElMessage.success('通知渠道配置已保存')
  } catch (e: any) {
    ElMessage.error('保存失败: ' + e.message)
  } finally {
    savingNotify.value = false
  }
}

const testChannel = async (channel: 'wechat' | 'webhook' | 'email') => {
  if (channel === 'wechat') testingWechat.value = true
  if (channel === 'webhook') testingWebhook.value = true
  if (channel === 'email') testingEmail.value = true

  try {
    // 携带当前表单输入的配置数据，支持无需先点保存即可测试，测试成功后后端自动同步入库
    const res: any = await api.testNotification({
      channel,
      ...notifyForm.value,
    })
    if (res.data?.code === 0 && res.data?.success) {
      ElMessage.success(res.data.message || '测试消息发送成功！')
      if (channel === 'wechat') notifyForm.value.wechat_enabled = true
      if (channel === 'webhook') notifyForm.value.generic_webhook_enabled = true
      if (channel === 'email') notifyForm.value.smtp_enabled = true
    } else {
      ElMessage.warning(res.data?.message || '测试未能送达，请检查填写的地址或网络')
    }
  } catch (e: any) {
    ElMessage.error('测试请求异常: ' + (e.response?.data?.message || e.message))
  } finally {
    testingWechat.value = false
    testingWebhook.value = false
    testingEmail.value = false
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

.channel-tags {
  display: flex;
  gap: 4px;
}

.notify-form {
  max-width: 760px;
}

.input-with-test {
  display: flex;
  gap: 10px;
  width: 100%;
}

.host-port-row {
  display: flex;
  gap: 10px;
  width: 100%;
}

.history-filter-bar {
  display: flex;
  gap: 10px;
  align-items: center;
  margin-top: 10px;
}
</style>
