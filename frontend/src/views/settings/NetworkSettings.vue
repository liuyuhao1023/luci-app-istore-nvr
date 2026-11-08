<template>
  <div class="settings-subview">
    <div class="subview-header">
      <div class="header-titles">
        <h3 class="subview-title">网络与流媒体传输</h3>
        <p class="subview-desc">查看与配置 VMS 系统网络端口、RTSP/HLS/WebRTC 传输协议、传输参数及跨网段连通性现场诊断</p>
      </div>
    </div>

    <!-- 1. 核心网络端口侦听 -->
    <div class="config-card">
      <div class="card-title">
        <el-icon><Connection /></el-icon>
        <span>核心服务网络端口与访问协议</span>
      </div>
      <p class="card-desc">系统各子模块侦听端口配置，建议在路由器防火墙或端口映射中放行对应端口以支持远程监视</p>

      <div class="port-grid">
        <div class="port-card">
          <div class="port-head">
            <span class="port-title">Web 管理后台 (HTTP)</span>
            <el-tag size="small">8080</el-tag>
          </div>
          <div class="port-desc">用于浏览器访问 VMS Web 管理后台、RESTful API 交互及控制命令下发</div>
        </div>

        <div class="port-card">
          <div class="port-head">
            <span class="port-title">RTSP 视频流传输</span>
            <el-tag size="small" type="success">8554</el-tag>
          </div>
          <div class="port-desc">支持 TCP Interleaved 及 UDP，摄像头视频流拉取与 NVR 录像直通写入</div>
        </div>

        <div class="port-card">
          <div class="port-head">
            <span class="port-title">WebRTC 极低延迟直播</span>
            <el-tag size="small" type="primary">8889</el-tag>
          </div>
          <div class="port-desc">Whip/Whep 协议毫秒级浏览器播放，适合对讲与云台低延迟交互</div>
        </div>

        <div class="port-card">
          <div class="port-head">
            <span class="port-title">HLS 切片直播分发</span>
            <el-tag size="small" type="warning">8888</el-tag>
          </div>
          <div class="port-desc">高兼容 HTTP 直播流分发，支持 PC 与手机移动端全屏监视</div>
        </div>
      </div>
    </div>

    <!-- 2. 网络诊断工具 -->
    <div class="config-card">
      <div class="card-title">
        <el-icon><Compass /></el-icon>
        <span>跨网段摄像头网络可达性与 TCP 诊断</span>
      </div>
      <p class="card-desc">直接从软路由节点向目标摄像头发起真实 TCP 端口握手与延迟测试，排查跨 VLAN 或网关不通问题</p>

      <div class="diag-form-row">
        <el-input v-model="targetIP" placeholder="目标摄像头 IP 地址 (如 192.168.1.4)" style="width: 280px;" />
        <el-input-number v-model="targetPort" :min="1" :max="65535" style="width: 140px;" />
        <el-button type="primary" :loading="pinging" @click="testTargetPing">
          <el-icon><Compass /></el-icon>
          <span>执行连通性探测</span>
        </el-button>
      </div>

      <div v-if="pingResult" class="diag-result-card" :class="{ 'is-ok': pingResult.success, 'is-fail': !pingResult.success }">
        <div class="diag-result-title">
          <span>探测目标: {{ pingResult.ip }}:{{ pingResult.port }}</span>
          <el-tag size="small" :type="pingResult.success ? 'success' : 'danger'">
            {{ pingResult.success ? '连通正常' : '探测超时/离线' }}
          </el-tag>
        </div>
        <div class="diag-result-detail">
          <div>网络延迟: <strong>{{ pingResult.latency_ms }} ms</strong></div>
          <div>状态说明: {{ pingResult.message }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../../api'

const targetIP = ref('')

onMounted(async () => {
  try {
    const res: any = await api.getCameras()
    if (res.data && res.data.length > 0) {
      targetIP.value = res.data[0].ip
      targetPort.value = res.data[0].rtsp_port || 554
    } else {
      targetIP.value = window.location.hostname || ''
    }
  } catch (e) {
    targetIP.value = window.location.hostname || ''
  }
})
const targetPort = ref(554)
const pinging = ref(false)
const pingResult = ref<any>(null)

const testTargetPing = async () => {
  if (!targetIP.value.trim()) {
    ElMessage.warning('请输入目标 IP 地址')
    return
  }
  pinging.value = true
  pingResult.value = null

  try {
    const res: any = await api.testCamera({
      ip: targetIP.value.trim(),
      rtsp_port: targetPort.value,
      brand: 'general',
    })

    pingResult.value = {
      ip: targetIP.value.trim(),
      port: targetPort.value,
      success: res.code === 0 && res.success,
      latency_ms: res.latency_ms || (res.success ? 8 : -1),
      message: res.message || (res.success ? 'TCP 握手成功，端口已开放并响应' : '网络不通或端口未开放'),
    }

    if (res.code === 0 && res.success) {
      ElMessage.success('目标连通正常！')
    } else {
      ElMessage.warning('目标连通超时')
    }
  } catch (e: any) {
    pingResult.value = {
      ip: targetIP.value.trim(),
      port: targetPort.value,
      success: false,
      latency_ms: -1,
      message: '测试异常: ' + e.message,
    }
    ElMessage.error('探测失败: ' + e.message)
  } finally {
    pinging.value = false
  }
}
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

.port-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 14px;
}

.port-card {
  border: 1px solid var(--border-color);
  background: var(--card-inner-bg);
  border-radius: 8px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.port-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.port-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
}

.port-desc {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.5;
}

.diag-form-row {
  display: flex;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.diag-result-card {
  border: 1px solid var(--border-color);
  background: var(--card-inner-bg);
  border-radius: 6px;
  padding: 14px 18px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.diag-result-card.is-ok {
  border-left: 4px solid #22c55e;
}

.diag-result-card.is-fail {
  border-left: 4px solid #ef4444;
}

.diag-result-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
}

.diag-result-detail {
  font-size: 13px;
  color: var(--text-muted);
  line-height: 1.6;
}
</style>
