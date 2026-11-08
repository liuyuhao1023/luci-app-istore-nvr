<template>
  <div class="settings-subview">
    <div class="subview-header">
      <div class="header-titles">
        <h3 class="subview-title">视频播放与解码设置</h3>
        <p class="subview-desc">配置 Web 客户端流媒体播放引擎、低延迟策略、硬件解码提示、多画面性能优化与断流看门狗恢复参数</p>
      </div>
      <div class="header-actions">
        <el-button type="primary" :loading="saving" @click="savePlaybackConfig">
          <el-icon><Check /></el-icon>
          <span>保存播放配置</span>
        </el-button>
      </div>
    </div>

    <!-- 1. 播放引擎与支持协议 -->
    <div class="config-card">
      <div class="card-title">
        <el-icon><VideoPlay /></el-icon>
        <span>5.1 播放引擎与协议就绪状态</span>
      </div>
      <p class="card-desc">系统基于 MediaMTX 核心流转发引擎，为浏览器提供端到端高并发、超低延迟的视频流传输服务</p>

      <div class="engine-protocol-grid">
        <div class="protocol-box">
          <div class="proto-top">
            <span class="proto-name">HLS 直播流 (fMP4)</span>
            <el-tag size="small" type="success">主推推荐</el-tag>
          </div>
          <div class="proto-detail">
            <div>端口: 8888 (HTTP)</div>
            <div>延迟: 1.0s ~ 2.5s (超低延迟分片)</div>
            <div>特性: 纯 HTML5/Wasm 解码，全平台全浏览器兼容，支持 64 路并发</div>
          </div>
        </div>

        <div class="protocol-box">
          <div class="proto-top">
            <span class="proto-name">WebRTC 极低延迟</span>
            <el-tag size="small" type="primary">毫秒就绪</el-tag>
          </div>
          <div class="proto-detail">
            <div>端口: 8889 (Whip/Whep)</div>
            <div>延迟: 200ms ~ 500ms (亚秒级)</div>
            <div>特性: UDP 打洞与实时交互，适合单画面实时对讲与云台精准控制</div>
          </div>
        </div>

        <div class="protocol-box">
          <div class="proto-top">
            <span class="proto-name">RTSP 原始流直通</span>
            <el-tag size="small" type="info">核心传输</el-tag>
          </div>
          <div class="proto-detail">
            <div>端口: 8554 (TCP/UDP)</div>
            <div>用途: 前端摄像头接入、NVR 直通落盘存储、第三方 VMS 系统级转发</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 2. 解码与性能参数 -->
    <div class="config-card">
      <div class="card-title">
        <el-icon><Cpu /></el-icon>
        <span>5.2 播放器解码与性能控制</span>
      </div>
      <p class="card-desc">针对 PC 监视墙大屏和软路由低功耗环境进行的自适应性能调控</p>

      <el-form :model="form" label-width="170px" class="settings-form">
        <el-form-item label="自动播放策略">
          <el-switch v-model="form.auto_play" active-text="进入监控页面自动加载播放" inactive-text="手动点击后播放" />
        </el-form-item>

        <el-form-item label="默认静音策略">
          <el-switch v-model="form.default_mute" active-text="默认静音 (推荐，保障浏览器自动播放成功率)" inactive-text="尝试带音频" />
        </el-form-item>

        <el-form-item label="前向缓冲策略">
          <el-radio-group v-model="form.buffer_strategy">
            <el-radio value="low_latency">超低延迟模式 (缓冲 5s，快速追帧，防内存堆积)</el-radio>
            <el-radio value="balanced">均衡模式 (缓冲 8s，平衡抗抖动与流畅度)</el-radio>
            <el-radio value="smooth">平滑抗丢包模式 (缓冲 12s，适合弱网跨网段环境)</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="硬件加速解码提示">
          <div class="hw-detect-bar">
            <el-tag :type="hwSupport ? 'success' : 'info'">
              {{ hwSupport ? '当前客户端浏览器支持 GPU 硬件解码加速 (WebCodecs / H.264 加速)' : '当前运行于标准 CPU 软解码模式' }}
            </el-tag>
          </div>
        </el-form-item>
      </el-form>
    </div>

    <!-- 3. 码流分发与动态升降级 -->
    <div class="config-card">
      <div class="card-title">
        <el-icon><Operation /></el-icon>
        <span>5.3 码流切换策略</span>
      </div>
      <p class="card-desc">动态平衡软路由网络带宽 (160Mbps 输入上限) 与客户端显卡负载</p>

      <el-form :model="form" label-width="170px" class="settings-form">
        <el-form-item label="多画面优先子码流">
          <el-switch
            v-model="form.multi_grid_sub_stream"
            active-text="多画面网格 (>4 画面) 自动使用低码率子码流，杜绝 64 路卡顿与显存溢出"
          />
        </el-form-item>

        <el-form-item label="全屏自动升级超清">
          <el-switch
            v-model="form.fullscreen_elevation"
            active-text="双击或点击单路全屏时，画面自动无缝升级为原始超清主码流；退出全屏自动恢复"
          />
        </el-form-item>
      </el-form>
    </div>

    <!-- 4. 断流自愈与看门狗策略 -->
    <div class="config-card">
      <div class="card-title">
        <el-icon><Aim /></el-icon>
        <span>5.4 断流自愈与看门狗配置</span>
      </div>
      <p class="card-desc">配置前端播放器 2.5s 心跳看门狗对黑屏、卡顿假死、摄像头网络抖动的自愈重连规则</p>

      <el-form :model="form" label-width="170px" class="settings-form">
        <el-form-item label="连接超时判定 (秒)">
          <el-input-number v-model="form.connect_timeout_sec" :min="3" :max="30" />
          <span class="form-tip">超过此时间未获取到流时，自动判定为离线或中断</span>
        </el-form-item>

        <el-form-item label="连续失败重试次数">
          <el-input-number v-model="form.max_retry_count" :min="1" :max="10" />
          <span class="form-tip">达到上限后转入低频休眠重试，杜绝死循环拉崩网段</span>
        </el-form-item>

        <el-form-item label="自愈重试间隔 (秒)">
          <el-input-number v-model="form.retry_interval_sec" :min="1" :max="10" />
          <span class="form-tip">短时中断时的重试拉流退避基准时间</span>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../../api'

const saving = ref(false)
const hwSupport = ref(typeof window !== 'undefined' && 'VideoDecoder' in window)

const form = ref<any>({
  auto_play: true,
  default_mute: true,
  buffer_strategy: 'low_latency',
  low_latency_mode: true,
  hardware_decode: true,
  multi_grid_sub_stream: true,
  fullscreen_elevation: true,
  connect_timeout_sec: 8,
  max_retry_count: 3,
  retry_interval_sec: 2,
})

const loadConfig = async () => {
  try {
    const res: any = await api.getAllSettings()
    if (res.code === 0 && res.data?.playback) {
      form.value = { ...form.value, ...res.data.playback }
    }
  } catch (e: any) {
    ElMessage.error('加载播放配置失败: ' + e.message)
  }
}

const savePlaybackConfig = async () => {
  saving.value = true
  try {
    await api.savePlayback(form.value)
    ElMessage.success('视频播放与解码参数已保存生效')
  } catch (e: any) {
    ElMessage.error('保存失败: ' + e.message)
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  loadConfig()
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

.engine-protocol-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 14px;
}

.protocol-box {
  border: 1px solid var(--border-color);
  background: var(--card-inner-bg);
  border-radius: 8px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.proto-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.proto-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
}

.proto-detail {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.6;
}

.settings-form {
  max-width: 800px;
}

.form-tip {
  font-size: 12px;
  color: var(--text-muted);
  margin-left: 12px;
}

.hw-detect-bar {
  display: flex;
  align-items: center;
}
</style>
