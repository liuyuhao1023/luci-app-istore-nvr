<template>
  <div class="settings-subview">
    <div class="subview-header">
      <div class="header-titles">
        <h3 class="subview-title">配置与数据管理</h3>
        <p class="subview-desc">支持 VMS 系统配置的全量导出备份、合法性导入恢复、本地快照版本管理与系统重置</p>
      </div>
    </div>

    <!-- 1. 配置导出与导入 -->
    <div class="config-card">
      <div class="card-title">
        <el-icon><FolderChecked /></el-icon>
        <span>系统全量配置导出与导入</span>
      </div>
      <p class="card-desc">导出包含摄像头清单、存储卷、画面布局、告警规则、通知参数的 JSON 归档文件（敏感凭证加密保护）</p>

      <div class="data-action-row">
        <el-button type="primary" :loading="exporting" @click="handleExport">
          <el-icon><Download /></el-icon>
          <span>导出全量配置 JSON 文件</span>
        </el-button>

        <el-upload
          action="#"
          :auto-upload="false"
          :show-file-list="false"
          accept=".json"
          :on-change="handleImportFile"
        >
          <el-button type="success" plain :loading="importing">
            <el-icon><Upload /></el-icon>
            <span>导入并应用配置文件</span>
          </el-button>
        </el-upload>
      </div>
    </div>

    <!-- 2. 本地历史配置快照 -->
    <div class="config-card">
      <div class="card-header-flex">
        <div>
          <div class="card-title">
            <el-icon><Collection /></el-icon>
            <span>本地系统配置备份快照</span>
          </div>
          <p class="card-desc">在进行重大系统变更或大改版前快速建立快照，支持随时秒级回滚</p>
        </div>
        <el-button type="primary" size="small" @click="handleCreateSnapshot">
          <el-icon><Plus /></el-icon>
          <span>创建当前配置快照</span>
        </el-button>
      </div>

      <el-table :data="snapshots" stripe style="width: 100%; margin-top: 14px;">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="name" label="快照名称" min-width="180" />
        <el-table-column prop="version" label="系统版本" width="100" />
        <el-table-column prop="description" label="备注说明" min-width="200" />
        <el-table-column label="创建时间" width="180">
          <template #default="{ row }">
            <span>{{ formatDate(row.created_at) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="warning" plain @click="handleRestoreSnapshot(row)">还原</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="snapshots.length === 0" description="暂无备份快照" />
    </div>

    <!-- 3. 危险区域：重置出厂设置 -->
    <div class="config-card danger-card">
      <div class="card-title text-danger">
        <el-icon><WarningFilled /></el-icon>
        <span>危险操作：恢复系统默认出厂配置</span>
      </div>
      <p class="card-desc">
        将布局管理、告警规则、通知参数及播放器配置恢复至初始默认状态。此操作不可逆，请谨慎执行。
      </p>

      <el-button type="danger" @click="handleResetFactory">
        <el-icon><RefreshLeft /></el-icon>
        <span>恢复系统默认配置</span>
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../../api'

const exporting = ref(false)
const importing = ref(false)
const snapshots = ref<any[]>([])

const formatDate = (val: string) => {
  if (!val) return ''
  return new Date(val).toLocaleString()
}

const loadSnapshots = async () => {
  try {
    const res: any = await api.listBackupSnapshots()
    if (res.code === 0) {
      snapshots.value = res.data || []
    }
  } catch (_) {}
}

const handleExport = async () => {
  exporting.value = true
  try {
    const res: any = await api.exportConfig()
    const blob = new Blob([JSON.stringify(res, null, 2)], { type: 'application/json' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `vms_config_backup_${Date.now()}.json`
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
    ElMessage.success('系统配置归档文件已成功导出')
  } catch (e: any) {
    ElMessage.error('导出失败: ' + e.message)
  } finally {
    exporting.value = false
  }
}

const handleImportFile = (file: any) => {
  const reader = new FileReader()
  reader.onload = async (e) => {
    try {
      const content = e.target?.result as string
      const json = JSON.parse(content)

      ElMessageBox.confirm('导入配置将覆盖当前系统的画面布局与核心偏好设置，是否确认继续导入？', '确认导入', {
        type: 'warning',
      }).then(async () => {
        importing.value = true
        try {
          const res: any = await api.importConfig(json)
          if (res.code === 0) {
            ElMessage.success(res.message || '配置导入恢复成功！')
            loadSnapshots()
          } else {
            ElMessage.error(res.message || '导入校验失败')
          }
        } catch (err: any) {
          ElMessage.error('导入失败: ' + err.message)
        } finally {
          importing.value = false
        }
      })
    } catch (parseErr) {
      ElMessage.error('配置文件格式损坏或非合法 JSON')
    }
  }
  reader.readAsText(file.raw)
}

const handleCreateSnapshot = () => {
  ElMessageBox.prompt('请输入配置快照名称与备注说明：', '创建备份快照', {
    inputValue: `快照_${new Date().toLocaleDateString().replace(/\//g, '')}`,
    confirmButtonText: '创建',
  }).then(async ({ value }) => {
    try {
      await api.createBackupSnapshot({ name: value.trim(), description: '手动创建的系统备份' })
      ElMessage.success('备份快照创建成功')
      loadSnapshots()
    } catch (e: any) {
      ElMessage.error('创建失败: ' + e.message)
    }
  })
}

const handleRestoreSnapshot = (row: any) => {
  ElMessageBox.confirm(`确定要将系统配置还原至快照【${row.name}】吗？`, '确认还原', {
    type: 'warning',
  }).then(async () => {
    try {
      const res: any = await api.restoreBackupSnapshot(row.id)
      if (res.code === 0) {
        ElMessage.success('已恢复至快照配置状态')
      }
    } catch (e: any) {
      ElMessage.error('还原失败: ' + e.message)
    }
  })
}

const handleResetFactory = () => {
  ElMessageBox.confirm('确定要恢复系统默认出厂配置吗？画面布局与规则将复位至初始状态。', '警告：重置出厂', {
    type: 'error',
    confirmButtonText: '确认重置',
    cancelButtonText: '取消',
  }).then(async () => {
    try {
      await api.resetLayout()
      ElMessage.success('已重置为系统出厂配置')
    } catch (e: any) {
      ElMessage.error('重置失败: ' + e.message)
    }
  })
}

onMounted(() => {
  loadSnapshots()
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

.config-card {
  background: var(--panel-bg);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  padding: 18px 20px;
}

.danger-card {
  border-color: rgba(239, 68, 68, 0.4);
}

.text-danger {
  color: #ef4444 !important;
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

.data-action-row {
  display: flex;
  gap: 16px;
  align-items: center;
  flex-wrap: wrap;
}
</style>
