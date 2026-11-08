<template>
  <div class="settings-subview">
    <div class="subview-header">
      <div class="header-titles">
        <h3 class="subview-title">外观与界面设置</h3>
        <p class="subview-desc">自定义 VMS 系统主题风格、监视墙网格间距、显示密度、OSD 叠加信息与默认画面比例偏好</p>
      </div>
      <div class="header-actions">
        <el-button type="primary" :loading="saving" @click="saveAppearance">
          <el-icon><Check /></el-icon>
          <span>保存外观偏好</span>
        </el-button>
      </div>
    </div>

    <!-- 1. 主题风格选择 -->
    <div class="config-card">
      <div class="card-title">
        <el-icon><Sunny /></el-icon>
        <span>系统主题模式</span>
      </div>
      <p class="card-desc">支持深色监控室模式与浅色办公模式；切换即时生效无需刷新页面，且绝不中断当前视频播放流</p>

      <div class="theme-select-grid">
        <div
          class="theme-card"
          :class="{ active: currentTheme === 'dark' }"
          @click="applyTheme('dark')"
        >
          <div class="theme-preview dark-preview">
            <div class="preview-header"></div>
            <div class="preview-body">
              <div class="preview-slot"></div>
              <div class="preview-slot"></div>
            </div>
          </div>
          <div class="theme-info">
            <span class="theme-name">深色监控模式 (Dark)</span>
            <span class="theme-sub">沉浸式黑曜底色，适合 7×24h 监控中心安防大屏</span>
          </div>
          <div v-if="currentTheme === 'dark'" class="theme-active-mark">
            <el-icon><Check /></el-icon>
          </div>
        </div>

        <div
          class="theme-card"
          :class="{ active: currentTheme === 'light' }"
          @click="applyTheme('light')"
        >
          <div class="theme-preview light-preview">
            <div class="preview-header"></div>
            <div class="preview-body">
              <div class="preview-slot"></div>
              <div class="preview-slot"></div>
            </div>
          </div>
          <div class="theme-info">
            <span class="theme-name">浅色商务模式 (Light)</span>
            <span class="theme-sub">现代化清爽界面，高对比度边框，适合日常办公室环境</span>
          </div>
          <div v-if="currentTheme === 'light'" class="theme-active-mark">
            <el-icon><Check /></el-icon>
          </div>
        </div>
      </div>
    </div>

    <!-- 2. 监视墙空间与显示偏好 -->
    <div class="config-card">
      <div class="card-title">
        <el-icon><Monitor /></el-icon>
        <span>监控画面空间与布局利用率</span>
      </div>
      <p class="card-desc">控制监视网格边距、留白比例及画面默认拉伸模式</p>

      <el-form :model="form" label-width="160px" class="settings-form">
        <el-form-item label="画面间距 (Gap)">
          <el-radio-group v-model="form.grid_gap">
            <el-radio :value="2">超紧凑 (2px，极高屏占比，推荐大屏)</el-radio>
            <el-radio :value="3">标准 (3px，兼顾视觉区隔与空间)</el-radio>
            <el-radio :value="6">舒适 (6px，适合宽屏监视器)</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="默认画面比例模式">
          <el-radio-group v-model="form.default_fit_mode">
            <el-radio value="contain">等比适应 (Contain：保持 16:9/4:3 原始比例留黑边，不变形不裁剪)</el-radio>
            <el-radio value="cover">裁切填满 (Cover：100% 铺满窗口无黑边)</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="通道标题与 OSD 叠加">
          <el-switch
            v-model="form.show_osd_title"
            active-text="在每个监控窗口顶部显示通道名称与状态指示栏"
          />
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
const currentTheme = ref(localStorage.getItem('nvr-theme') || 'dark')

const form = ref<any>({
  theme: currentTheme.value,
  grid_gap: 3,
  grid_density: 'compact',
  show_osd_title: true,
  default_fit_mode: 'contain',
})

const applyTheme = (theme: 'dark' | 'light') => {
  currentTheme.value = theme
  form.value.theme = theme

  if (theme === 'dark') {
    document.documentElement.classList.add('dark')
    document.documentElement.classList.remove('light')
  } else {
    document.documentElement.classList.remove('dark')
    document.documentElement.classList.add('light')
  }
  localStorage.setItem('nvr-theme', theme)
  ElMessage.success(`已切换为${theme === 'dark' ? '深色监控' : '浅色商务'}主题`)
}

const loadAppearance = async () => {
  try {
    const res: any = await api.getAllSettings()
    if (res.code === 0 && res.data?.appearance) {
      form.value = { ...form.value, ...res.data.appearance }
      if (res.data.appearance.theme) {
        currentTheme.value = res.data.appearance.theme
      }
    }
  } catch (e: any) {
    ElMessage.error('加载外观设置失败: ' + e.message)
  }
}

const saveAppearance = async () => {
  saving.value = true
  try {
    await api.saveAppearance(form.value)
    ElMessage.success('外观与界面设置已持久化保存')
  } catch (e: any) {
    ElMessage.error('保存失败: ' + e.message)
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  loadAppearance()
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

.theme-select-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}

.theme-card {
  border: 2px solid var(--border-color);
  background: var(--card-inner-bg);
  border-radius: 8px;
  padding: 14px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  cursor: pointer;
  position: relative;
  transition: all 0.2s;
}

.theme-card:hover {
  border-color: #3b82f6;
}

.theme-card.active {
  border-color: #3b82f6;
  background: rgba(59, 130, 246, 0.08);
}

.theme-preview {
  height: 90px;
  border-radius: 6px;
  padding: 6px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  border: 1px solid rgba(0, 0, 0, 0.1);
}

.dark-preview {
  background: #080c14;
}

.dark-preview .preview-header {
  height: 14px;
  background: #111827;
  border-radius: 3px;
}

.dark-preview .preview-body {
  flex: 1;
  display: flex;
  gap: 4px;
}

.dark-preview .preview-slot {
  flex: 1;
  background: #0b1120;
  border: 1px solid #1e293b;
  border-radius: 3px;
}

.light-preview {
  background: #e2e8f0;
}

.light-preview .preview-header {
  height: 14px;
  background: #ffffff;
  border-radius: 3px;
}

.light-preview .preview-body {
  flex: 1;
  display: flex;
  gap: 4px;
}

.light-preview .preview-slot {
  flex: 1;
  background: #ffffff;
  border: 1px solid #cbd5e1;
  border-radius: 3px;
}

.theme-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.theme-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
}

.theme-sub {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.5;
}

.theme-active-mark {
  position: absolute;
  top: 10px;
  right: 10px;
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

.settings-form {
  max-width: 760px;
}
</style>
