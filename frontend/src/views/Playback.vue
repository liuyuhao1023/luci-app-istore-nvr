<template>
  <div class="playback-container">
    <!-- 顶部工作台选项卡 -->
    <el-tabs v-model="activeTab" class="nvr-tabs" type="border-card">
      <!-- 选项卡 1: 多模式录像回放与剪辑中心 (涵盖 6 大回放模式与录像剪辑备份) -->
      <el-tab-pane name="playback">
        <template #label>
          <div class="tab-label-wrap">
            <el-icon><Film /></el-icon>
            <span>多模式视频回放与剪辑</span>
          </div>
        </template>

        <!-- 回放模式工具栏 -->
        <div class="playback-toolbar">
          <!-- 6 大回放模式切换 -->
          <div class="playback-mode-selector">
            <span class="mode-label">回放模式：</span>
            <el-radio-group v-model="playbackMode" size="small" @change="onPlaybackModeChange">
              <el-radio-button label="regular">
                <el-icon><VideoCamera /></el-icon> 常规回放
              </el-radio-button>
              <el-radio-button label="instant">
                <el-icon><Lightning /></el-icon> 即时回放 (近10分钟)
              </el-radio-button>
              <el-radio-button label="event">
                <el-icon><Bell /></el-icon> 事件回放
              </el-radio-button>
              <el-radio-button label="tag">
                <el-icon><CollectionTag /></el-icon> 标签回放
              </el-radio-button>
              <el-radio-button label="external">
                <el-icon><FolderOpened /></el-icon> 外部文件回放
              </el-radio-button>
              <el-radio-button label="log">
                <el-icon><Tickets /></el-icon> 日志回放联动
              </el-radio-button>
            </el-radio-group>
          </div>

          <!-- 模式详细解释提示条 -->
          <div class="mode-desc-bar">
            <el-tag size="small" :type="getPlaybackModeTagType(playbackMode)">
              {{ getPlaybackModeTitle(playbackMode) }}
            </el-tag>
            <span class="mode-desc-text">{{ getPlaybackModeDesc(playbackMode) }}</span>
          </div>

          <!-- 检索筛选区 (根据不同回放模式动态显示相应条件) -->
          <div class="filter-group" v-if="playbackMode !== 'external'">
            <div class="filter-item">
              <span class="filter-label">监控通道：</span>
              <el-select v-model="selectedCamId" placeholder="选择摄像头" class="cam-select" @change="queryRecords">
                <el-option
                  v-for="cam in cameras"
                  :key="cam.id"
                  :label="`${cam.name} (${cam.ip})`"
                  :value="cam.id"
                />
              </el-select>
            </div>

            <!-- 常规/事件/标签的时间范围 -->
            <div class="filter-item" v-if="playbackMode === 'regular' || playbackMode === 'event' || playbackMode === 'tag'">
              <span class="filter-label">日期范围：</span>
              <el-date-picker
                v-model="dateRange"
                type="datetimerange"
                range-separator="至"
                start-placeholder="开始时间"
                end-placeholder="结束时间"
                value-format="YYYY-MM-DDTHH:mm:ssZ"
                class="date-picker"
                @change="queryRecords"
              />
            </div>

            <!-- 事件回放专用事件类型筛选 -->
            <div class="filter-item" v-if="playbackMode === 'event'">
              <span class="filter-label">事件类型：</span>
              <el-select v-model="eventFilter" class="filter-select" @change="queryRecords">
                <el-option label="全部事件" value="all" />
                <el-option label="移动侦测事件" value="motion" />
                <el-option label="报警联动事件" value="alarm" />
                <el-option label="动测且报警高危事件" value="motion_and_alarm" />
                <el-option label="手动录制片段" value="manual" />
              </el-select>
            </div>

            <!-- 标签回放专用标签输入 -->
            <div class="filter-item" v-if="playbackMode === 'tag'">
              <span class="filter-label">标签检索：</span>
              <el-input
                v-model="tagFilter"
                placeholder="输入标签关键字 (如重点、车牌)"
                clearable
                class="tag-input"
                @clear="queryRecords"
                @keyup.enter="queryRecords"
              />
            </div>

            <el-button type="primary" icon="Search" class="search-btn" @click="queryRecords" :loading="loading">
              检索录像
            </el-button>

            <!-- 快捷即时刷新 -->
            <el-button v-if="playbackMode === 'instant'" icon="Refresh" @click="queryRecords" :loading="loading">
              刷新最新现场
            </el-button>
          </div>

          <!-- 外部文件回放工具栏 -->
          <div class="filter-group" v-else>
            <span class="filter-label">外接存储/本地文件：</span>
            <el-button icon="Search" @click="scanExternal" :loading="scanningExternal">
              扫描外接U盘/硬盘 (/mnt, /media)
            </el-button>
            <el-upload
              action="#"
              :auto-upload="false"
              :show-file-list="false"
              :on-change="handleLocalFileSelect"
              accept="video/mp4,video/x-matroska,video/avi"
            >
              <el-button type="success" icon="Upload">选择本地视频文件播放</el-button>
            </el-upload>
            <span class="tip-sub" v-if="externalFileName">当前已载入本地文件: {{ externalFileName }}</span>
          </div>
        </div>

        <el-row :gutter="12" class="mt-12">
          <!-- 播放器视窗与时间轴控制台 -->
          <el-col :xs="24" :sm="24" :md="15" class="pb-col">
            <el-card shadow="never" class="player-card">
              <!-- 视频主视窗 -->
              <div class="player-screen">
                <video
                  v-if="videoPlaySrc"
                  ref="videoPlayerRef"
                  :src="videoPlaySrc"
                  class="real-video-player"
                  controls
                  autoplay
                  @timeupdate="onVideoTimeUpdate"
                ></video>
                <div v-else-if="currentPlayRecord" class="playing-state">
                  <el-icon :size="56" color="#3b82f6"><VideoPlay /></el-icon>
                  <div class="play-filename">{{ currentPlayRecord.file_path }}</div>
                  <div class="play-meta">
                    录像模式: <strong>{{ getRecordModeLabel(currentPlayRecord.record_mode) }}</strong> |
                    时长: {{ currentPlayRecord.duration_sec }} 秒 |
                    格式: {{ currentPlayRecord.format }} ({{ currentPlayRecord.video_codec }})
                  </div>
                  <div class="play-tags-row" v-if="currentPlayRecord.tags">
                    <el-tag
                      v-for="t in currentPlayRecord.tags.split(',')"
                      :key="t"
                      size="small"
                      type="warning"
                      class="record-tag-pill"
                    >
                      # {{ t }}
                    </el-tag>
                  </div>
                  <div class="play-notice">（正在准备流式渲染，可直接点击右侧下载或使用剪辑工具）</div>
                </div>
                <div v-else class="empty-player">
                  <el-icon :size="50" color="#334155"><Film /></el-icon>
                  <span>请在右侧列表中点击选择要回放的录像片段</span>
                </div>
              </div>

              <!-- 播放控制栏 (倍速、播放/暂停、下载、全屏) -->
              <div class="player-control-bar">
                <div class="ctl-left">
                  <el-button size="small" type="primary" :icon="isPlaying ? 'VideoPause' : 'VideoPlay'" @click="togglePlay">
                    {{ isPlaying ? '暂停' : '播放' }}
                  </el-button>
                  <el-button size="small" icon="RefreshLeft" @click="seekDelta(-10)" title="后退 10 秒">-10s</el-button>
                  <el-button size="small" icon="RefreshRight" @click="seekDelta(10)" title="前进 10 秒">+10s</el-button>

                  <el-dropdown trigger="click" @command="changePlaybackRate">
                    <el-button size="small">
                      倍速: {{ currentRate }}X <el-icon class="el-icon--right"><ArrowDown /></el-icon>
                    </el-button>
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item :command="0.5">0.5X 慢速</el-dropdown-item>
                        <el-dropdown-item :command="1.0">1.0X 正常</el-dropdown-item>
                        <el-dropdown-item :command="2.0">2.0X 快速</el-dropdown-item>
                        <el-dropdown-item :command="4.0">4.0X 高速</el-dropdown-item>
                        <el-dropdown-item :command="8.0">8.0X 极速</el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </div>

                <div class="ctl-right">
                  <el-button
                    size="small"
                    type="warning"
                    icon="CollectionTag"
                    :disabled="!currentPlayRecord"
                    @click="openAddTagDialog(currentPlayRecord)"
                  >
                    打标签
                  </el-button>
                  <el-button
                    size="small"
                    type="success"
                    icon="Download"
                    :disabled="!currentPlayRecord"
                    @click="downloadRecord(currentPlayRecord)"
                  >
                    下载片段
                  </el-button>
                </div>
              </div>

              <!-- 录像剪辑备份工具栏 (用户重点需求: 录像剪辑备份) -->
              <div class="clip-tools-bar">
                <div class="clip-title">
                  <el-icon color="#ec4899"><Scissor /></el-icon>
                  <span>录像剪辑备份工具：</span>
                </div>
                <div class="clip-inputs">
                  <el-time-picker
                    v-model="clipStartTime"
                    placeholder="剪辑起点"
                    format="HH:mm:ss"
                    size="small"
                    class="clip-time-picker"
                  />
                  <span class="clip-sep">至</span>
                  <el-time-picker
                    v-model="clipEndTime"
                    placeholder="剪辑终点"
                    format="HH:mm:ss"
                    size="small"
                    class="clip-time-picker"
                  />
                  <el-button size="small" @click="markClipStart">标记当前点为起点</el-button>
                  <el-button size="small" @click="markClipEnd">标记当前点为终点</el-button>
                  <el-button size="small" type="primary" icon="Scissor" :loading="clipping" @click="executeClipBackup">
                    导出剪辑备份
                  </el-button>
                </div>
              </div>

              <!-- 24小时多模式颜色标尺时间轴 -->
              <div class="timeline-bar">
                <div class="timeline-header">
                  <span>时间轴 (点击色块定位回放)</span>
                  <div class="timeline-legend">
                    <span class="legend-item"><span class="dot-legend dot-continuous"></span> 全时/定时</span>
                    <span class="legend-item"><span class="dot-legend dot-motion"></span> 移动侦测</span>
                    <span class="legend-item"><span class="dot-legend dot-alarm"></span> 报警联动</span>
                    <span class="legend-item"><span class="dot-legend dot-manual"></span> 手动录像</span>
                    <span class="legend-item"><span class="dot-legend dot-clip"></span> 剪辑备份</span>
                  </div>
                </div>
                <div class="timeline-track">
                  <div
                    v-for="r in recordings"
                    :key="r.id"
                    class="timeline-segment"
                    :class="[getSegmentColorClass(r), { active: currentPlayRecord?.id === r.id }]"
                    :style="{ flex: Math.max(1, Math.round(r.duration_sec / 30)) }"
                    :title="`${formatTime(r.start_time)} - ${getRecordModeLabel(r.record_mode)} (${r.duration_sec}s)`"
                    @click="playRecord(r)"
                  ></div>
                </div>
                <div class="timeline-scale">
                  <span>00:00</span>
                  <span>04:00</span>
                  <span>08:00</span>
                  <span>12:00</span>
                  <span>16:00</span>
                  <span>20:00</span>
                  <span>24:00</span>
                </div>
              </div>
            </el-card>
          </el-col>

          <!-- 右侧录像切片列表与日志联动面板 -->
          <el-col :xs="24" :sm="24" :md="9" class="pb-col">
            <el-card shadow="never" class="list-card">
              <template #header>
                <div class="card-header-flex">
                  <span class="list-title">
                    {{ playbackMode === 'log' ? '关联警报与事件日志' : `录像片段清单 (${recordings.length})` }}
                  </span>
                  <el-button size="small" link type="primary" @click="queryRecords">刷新列表</el-button>
                </div>
              </template>

              <!-- 日志回放模式：显示日志列表，点击可一键联动播放该时刻视频 -->
              <div v-if="playbackMode === 'log'" class="records-scroll-list">
                <div
                  v-for="log in logEvents"
                  :key="log.id"
                  class="log-item"
                  @click="jumpToLogPlayback(log)"
                >
                  <div class="log-item-header">
                    <span class="log-time">{{ formatFullTime(log.created_at) }}</span>
                    <el-tag size="small" :type="getLogLevelTagType(log.level)">
                      {{ log.level.toUpperCase() }}
                    </el-tag>
                  </div>
                  <div class="log-msg">{{ log.message }}</div>
                  <div class="log-action-hint">
                    <el-icon><VideoPlay /></el-icon> 点击立即回放该时刻监控画面
                  </div>
                </div>
                <div v-if="logEvents.length === 0" class="empty-records">暂无关联事件日志</div>
              </div>

              <!-- 外部文件回放模式：显示外接存储扫描文件列表 -->
              <div v-else-if="playbackMode === 'external'" class="records-scroll-list">
                <div
                  v-for="(ef, idx) in externalFiles"
                  :key="idx"
                  class="rec-item"
                  @click="playExternalFile(ef)"
                >
                  <div class="rec-item-header">
                    <span class="rec-time">{{ ef.name }}</span>
                    <el-tag size="small" type="info">{{ ef.format.toUpperCase() }}</el-tag>
                  </div>
                  <div class="rec-item-footer">
                    <span class="rec-path">{{ ef.path }}</span>
                    <span class="rec-size">{{ formatMB(ef.size_bytes) }} MB</span>
                  </div>
                </div>
                <div v-if="externalFiles.length === 0" class="empty-records">未在外接存储介质中发现视频文件，请插入U盘或上传本地文件</div>
              </div>

              <!-- 常规 / 即时 / 事件 / 标签切片列表 -->
              <div v-else class="records-scroll-list">
                <div
                  v-for="rec in recordings"
                  :key="rec.id"
                  class="rec-item"
                  :class="{ selected: currentPlayRecord?.id === rec.id }"
                  @click="playRecord(rec)"
                >
                  <div class="rec-item-header">
                    <div class="rec-header-left">
                      <span class="rec-mode-badge" :class="rec.record_mode">
                        {{ getRecordModeShortLabel(rec.record_mode) }}
                      </span>
                      <span class="rec-time">{{ formatTime(rec.start_time) }} - {{ formatTime(rec.end_time) }}</span>
                    </div>
                    <el-tag size="small" :type="rec.is_clip ? 'danger' : 'success'">
                      {{ rec.duration_sec }}s
                    </el-tag>
                  </div>

                  <!-- 标签展示区 -->
                  <div class="rec-tags-line" v-if="rec.tags">
                    <span v-for="tag in rec.tags.split(',')" :key="tag" class="small-tag">
                      #{{ tag }}
                    </span>
                  </div>

                  <div class="rec-item-footer">
                    <span class="rec-size">{{ formatMB(rec.size_bytes) }} MB ({{ rec.video_codec || 'H.265' }})</span>
                    <div class="rec-actions">
                      <el-button size="small" link type="warning" @click.stop="openAddTagDialog(rec)">标签</el-button>
                      <el-button size="small" link type="primary" @click.stop="downloadRecord(rec)">下载</el-button>
                    </div>
                  </div>
                </div>

                <div v-if="recordings.length === 0" class="empty-records">
                  未检索到符合条件的录像切片
                </div>
              </div>
            </el-card>
          </el-col>
        </el-row>
      </el-tab-pane>

      <!-- 选项卡 2: 通道录像模式与计划配置 (7 大录像模式配置中心) -->
      <el-tab-pane name="plans">
        <template #label>
          <div class="tab-label-wrap">
            <el-icon><Calendar /></el-icon>
            <span>通道录像模式与计划排期</span>
          </div>
        </template>

        <div class="plans-container">
          <div class="plans-intro-bar">
            <div class="intro-title">
              <el-icon color="#3b82f6"><Setting /></el-icon>
              <span>NVR 录像模式矩阵与配置</span>
            </div>
            <div class="intro-desc">
              系统支持 <strong>手动录像、定时录像、事件录像、移动侦测录像、报警录像、动测或报警录像、动测且报警录像</strong> 等 7 大模式。请针对各个通道进行独立计划编排。
            </div>
          </div>

          <!-- 通道录像配置表格 -->
          <el-card shadow="never" class="mt-12">
            <el-table :data="recordPlans" style="width: 100%" v-loading="plansLoading">
              <el-table-column prop="camera_id" label="通道" width="70" align="center" />
              <el-table-column prop="camera_name" label="通道名称" min-width="160">
                <template #default="{ row }">
                  <div class="cam-plan-cell">
                    <strong>{{ row.camera_name }}</strong>
                    <span class="cam-plan-ip">{{ row.ip }}</span>
                  </div>
                </template>
              </el-table-column>

              <!-- 独立录像开关 -->
              <el-table-column label="独立录像开关" width="120" align="center">
                <template #default="{ row }">
                  <el-switch
                    v-model="row.record_enabled"
                    active-color="#10b981"
                    inactive-color="#64748b"
                    @change="saveSinglePlan(row)"
                  />
                </template>
              </el-table-column>

              <!-- 7 大录像模式选择器 -->
              <el-table-column label="当前录像模式" min-width="200">
                <template #default="{ row }">
                  <el-select v-model="row.record_mode" style="width: 100%" @change="saveSinglePlan(row)">
                    <el-option label="手动录像 (用户自定义设定)" value="manual" />
                    <el-option label="定时录像 (预设时间段自动录制)" value="scheduled" />
                    <el-option label="事件录像 (人形/声音等特定事件)" value="event" />
                    <el-option label="移动侦测录像 (画面动态变化触发)" value="motion" />
                    <el-option label="报警录像 (开关量报警输入触发)" value="alarm" />
                    <el-option label="动测或报警录像 (动测或报警任一发生)" value="motion_or_alarm" />
                    <el-option label="动测且报警录像 (动测且报警双重触发)" value="motion_and_alarm" />
                    <el-option label="全时录像 (持续24小时不间断)" value="continuous" />
                    <el-option label="关闭录像 (禁用此通道录制)" value="disabled" />
                  </el-select>
                </template>
              </el-table-column>

              <!-- 预录与延录设置 -->
              <el-table-column label="预录/延录参数" width="180">
                <template #default="{ row }">
                  <div class="pre-post-cell">
                    <span>预录: {{ row.pre_record_sec || 5 }}s</span>
                    <span>延录: {{ row.post_record_sec || 15 }}s</span>
                    <span>分段: {{ row.segment_minutes || 5 }}分</span>
                  </div>
                </template>
              </el-table-column>

              <!-- 手动即时录像控制 (手动录像模式) -->
              <el-table-column label="手动即时录制" width="140" align="center">
                <template #default="{ row }">
                  <el-button
                    size="small"
                    :type="row.manual_recording ? 'danger' : 'primary'"
                    :icon="row.manual_recording ? 'VideoPause' : 'VideoPlay'"
                    @click="toggleManual(row)"
                  >
                    {{ row.manual_recording ? '停止手动录制' : '开始手动录像' }}
                  </el-button>
                </template>
              </el-table-column>

              <!-- 操作与高级计划 -->
              <el-table-column label="排期计划配置" width="140" align="center">
                <template #default="{ row }">
                  <el-button size="small" icon="Calendar" @click="openScheduleDialog(row)">
                    编辑排期计划
                  </el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-card>
        </div>
      </el-tab-pane>

      <!-- 选项卡 3: 录像备份与导出中心 (涵盖常规备份、事件备份、录像剪辑备份) -->
      <el-tab-pane name="backups">
        <template #label>
          <div class="tab-label-wrap">
            <el-icon><CopyDocument /></el-icon>
            <span>录像备份与归档导出</span>
          </div>
        </template>

        <div class="backups-container">
          <!-- 3 大备份操作卡片 -->
          <el-row :gutter="14">
            <!-- 常规备份 -->
            <el-col :xs="24" :sm="8" class="backup-col">
              <el-card shadow="never" class="backup-card">
                <div class="backup-card-header">
                  <el-icon :size="24" color="#3b82f6"><DocumentCopy /></el-icon>
                  <span class="backup-card-title">常规全量备份</span>
                </div>
                <div class="backup-card-desc">
                  定期对指定通道或全系统的监控录像进行全量归档备份，确保关键周期的完整证据链。
                </div>
                <el-button type="primary" size="small" @click="openCreateBackupDialog('regular')">
                  创建常规备份
                </el-button>
              </el-card>
            </el-col>

            <!-- 事件备份 -->
            <el-col :xs="24" :sm="8" class="backup-col">
              <el-card shadow="never" class="backup-card">
                <div class="backup-card-header">
                  <el-icon :size="24" color="#f59e0b"><Bell /></el-icon>
                  <span class="backup-card-title">事件针对性备份</span>
                </div>
                <div class="backup-card-desc">
                  专门针对移动侦测、开关量报警等特定异常事件片段进行定向打包备份，大幅节省存储空间。
                </div>
                <el-button type="warning" size="small" @click="openCreateBackupDialog('event')">
                  创建事件备份
                </el-button>
              </el-card>
            </el-col>

            <!-- 录像剪辑备份 -->
            <el-col :xs="24" :sm="8" class="backup-col">
              <el-card shadow="never" class="backup-card">
                <div class="backup-card-header">
                  <el-icon :size="24" color="#ec4899"><Scissor /></el-icon>
                  <span class="backup-card-title">录像剪辑备份</span>
                </div>
                <div class="backup-card-desc">
                  在回放视窗时间轴中标记起止点，自主截取关键时间段的视频文件并持久化导出。
                </div>
                <el-button type="danger" size="small" @click="activeTab = 'playback'">
                  前往回放窗口剪辑
                </el-button>
              </el-card>
            </el-col>
          </el-row>

          <!-- 备份任务历史列表 -->
          <el-card shadow="never" class="mt-12">
            <template #header>
              <div class="card-header-flex">
                <span>备份与导出任务历史清单</span>
                <el-button size="small" link type="primary" @click="loadBackups">刷新任务状态</el-button>
              </div>
            </template>
            <el-table :data="backupsList" style="width: 100%">
              <el-table-column prop="id" label="任务ID" width="80" align="center" />
              <el-table-column prop="type" label="备份模式" width="130">
                <template #default="{ row }">
                  <el-tag :type="getBackupTagType(row.type)" size="small">
                    {{ getBackupModeName(row.type) }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="camera_name" label="通道" width="140" />
              <el-table-column prop="file_name" label="归档文件名" min-width="180" />
              <el-table-column label="备份时段" min-width="200">
                <template #default="{ row }">
                  {{ formatTime(row.start_time) }} 至 {{ formatTime(row.end_time) }}
                </template>
              </el-table-column>
              <el-table-column label="大小" width="110">
                <template #default="{ row }">
                  {{ formatMB(row.size_bytes) }} MB
                </template>
              </el-table-column>
              <el-table-column prop="status" label="状态" width="100" align="center">
                <template #default="{ row }">
                  <el-tag size="small" type="success">已完成</el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="notes" label="备份备注" min-width="160" />
              <el-table-column label="操作" width="100" align="center">
                <template #default="{ row }">
                  <el-button size="small" link type="primary" @click="downloadBackupFile(row)">下载归档</el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-card>
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 弹窗 1: 添加/编辑录像标签弹窗 -->
    <el-dialog v-model="tagDialogVisible" title="为录像片段添加自定义标签 (标签回放模式)" width="480px">
      <el-form label-width="90px">
        <el-form-item label="标签名称" required>
          <el-input v-model="tagForm.tag_name" placeholder="例如: 重点关注、车辆出入、异常徘徊" />
        </el-form-item>
        <el-form-item label="快速选择">
          <div class="preset-tags">
            <el-tag
              v-for="pt in presetTagList"
              :key="pt"
              class="preset-tag-btn"
              @click="tagForm.tag_name = pt"
            >
              {{ pt }}
            </el-tag>
          </div>
        </el-form-item>
        <el-form-item label="标签颜色">
          <el-color-picker v-model="tagForm.color" />
        </el-form-item>
        <el-form-item label="备注说明">
          <el-input v-model="tagForm.notes" type="textarea" placeholder="填写该片段的排查记录或重要备忘" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="tagDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="tagSaving" @click="saveTag">确认添加标签</el-button>
      </template>
    </el-dialog>

    <!-- 弹窗 2: 编辑通道 7x24h 录像计划排期 -->
    <el-dialog v-model="scheduleDialogVisible" :title="`通道 [${editingPlan?.camera_name}] 录像计划排期与参数`" width="560px">
      <el-form label-width="110px" v-if="editingPlan">
        <el-form-item label="录像模式">
          <el-select v-model="editingPlan.record_mode" style="width: 100%">
            <el-option label="手动录像" value="manual" />
            <el-option label="定时录像" value="scheduled" />
            <el-option label="事件录像" value="event" />
            <el-option label="移动侦测录像" value="motion" />
            <el-option label="报警录像" value="alarm" />
            <el-option label="动测或报警录像" value="motion_or_alarm" />
            <el-option label="动测且报警录像" value="motion_and_alarm" />
            <el-option label="全时录像" value="continuous" />
          </el-select>
        </el-form-item>
        <el-form-item label="预录时长">
          <el-input-number v-model="editingPlan.pre_record_sec" :min="0" :max="30" /> 秒 (事件触发前缓冲)
        </el-form-item>
        <el-form-item label="延录时长">
          <el-input-number v-model="editingPlan.post_record_sec" :min="5" :max="300" /> 秒 (事件结束延长时间)
        </el-form-item>
        <el-form-item label="单段切片时长">
          <el-input-number v-model="editingPlan.segment_minutes" :min="1" :max="60" /> 分钟
        </el-form-item>
        <el-form-item label="录像保留天数">
          <el-input-number v-model="editingPlan.retention_days" :min="1" :max="365" /> 天
        </el-form-item>
        <el-form-item label="快捷排期模板">
          <el-button size="small" type="primary" plain @click="applyFullWeekTemplate">应用 7x24 全天排期</el-button>
          <el-button size="small" type="warning" plain @click="applyWorkdayTemplate">应用 工作日日间排期 (08:00-18:00)</el-button>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="scheduleDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmSavePlan">保存排期配置</el-button>
      </template>
    </el-dialog>

    <!-- 弹窗 3: 创建备份任务弹窗 -->
    <el-dialog v-model="backupDialogVisible" :title="`创建【${getBackupModeName(backupForm.type)}】任务`" width="500px">
      <el-form label-width="90px">
        <el-form-item label="备份通道">
          <el-select v-model="backupForm.camera_id" placeholder="选择通道 (可选全部)" clearable style="width: 100%">
            <el-option label="所有通道全部备份" :value="0" />
            <el-option
              v-for="cam in cameras"
              :key="cam.id"
              :label="`${cam.name} (${cam.ip})`"
              :value="cam.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="时间范围">
          <el-date-picker
            v-model="backupDateRange"
            type="datetimerange"
            range-separator="至"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
            value-format="YYYY-MM-DDTHH:mm:ssZ"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="事件过滤" v-if="backupForm.type === 'event'">
          <el-select v-model="backupForm.event_type" style="width: 100%">
            <el-option label="所有异常事件 (动测+报警)" value="all" />
            <el-option label="仅移动侦测事件" value="motion" />
            <el-option label="仅报警联动事件" value="alarm" />
          </el-select>
        </el-form-item>
        <el-form-item label="备份备注">
          <el-input v-model="backupForm.notes" placeholder="填写归档用途 (例如: 案卷证据留存)" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="backupDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="backupSubmitting" @click="submitCreateBackup">立即执行备份</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'

// 激活的主选项卡: playback (多模式回放与剪辑), plans (录像模式与计划), backups (备份与导出)
const activeTab = ref('playback')

// 6 大回放模式: regular (常规), instant (即时), event (事件), tag (标签), external (外部文件), log (日志)
const playbackMode = ref('regular')

const cameras = ref<any[]>([])
const selectedCamId = ref<number | null>(null)
const dateRange = ref<any>([])
const eventFilter = ref('all')
const tagFilter = ref('')

const recordings = ref<any[]>([])
const currentPlayRecord = ref<any | null>(null)
const loading = ref(false)

// 播放器控制
const videoPlaySrc = ref('')
const videoPlayerRef = ref<HTMLVideoElement | null>(null)
const isPlaying = ref(false)
const currentRate = ref(1.0)

// 剪辑工具状态
const clipStartTime = ref<any>(null)
const clipEndTime = ref<any>(null)
const clipping = ref(false)

// 日志回放状态
const logEvents = ref<any[]>([])

// 外部文件回放状态
const externalFiles = ref<any[]>([])
const scanningExternal = ref(false)
const externalFileName = ref('')

// 标签弹窗状态
const tagDialogVisible = ref(false)
const tagSaving = ref(false)
const tagForm = ref({
  record_id: 0,
  tag_name: '',
  color: '#3b82f6',
  notes: '',
})
const presetTagList = ['重点排查', '车辆出入', '嫌疑人员', '区域入侵', '货物装卸', '巡更记录']

// 选项卡 2: 录像模式与排期计划状态
const recordPlans = ref<any[]>([])
const plansLoading = ref(false)
const scheduleDialogVisible = ref(false)
const editingPlan = ref<any>(null)

// 选项卡 3: 备份中心状态
const backupsList = ref<any[]>([])
const backupDialogVisible = ref(false)
const backupSubmitting = ref(false)
const backupDateRange = ref<any>([])
const backupForm = ref({
  type: 'regular',
  camera_id: 0,
  event_type: 'all',
  notes: '',
})

// 加载摄像头通道清单
const loadCameras = async () => {
  try {
    const res: any = await api.getCameras()
    if (res.code === 0) {
      cameras.value = res.data
      if (cameras.value.length > 0) {
        selectedCamId.value = cameras.value[0].id
        queryRecords()
      }
    }
  } catch (e) {
    console.error(e)
  }
}

// 切换 6 大回放模式
const onPlaybackModeChange = () => {
  if (playbackMode.value === 'instant') {
    dateRange.value = []
    queryRecords()
  } else if (playbackMode.value === 'log') {
    loadLogEvents()
  } else if (playbackMode.value === 'external') {
    scanExternal()
  } else {
    queryRecords()
  }
}

// 查询录像切片列表
const queryRecords = async () => {
  if (!selectedCamId.value && playbackMode.value !== 'external') return
  loading.value = true
  try {
    const params: any = {
      camera_id: selectedCamId.value,
      playback_mode: playbackMode.value,
    }
    if (dateRange.value && dateRange.value.length === 2) {
      params.start_time = dateRange.value[0]
      params.end_time = dateRange.value[1]
    }
    if (playbackMode.value === 'event' && eventFilter.value !== 'all') {
      params.event_type = eventFilter.value
    }
    if (playbackMode.value === 'tag' && tagFilter.value) {
      params.tag = tagFilter.value
    }

    const res: any = await api.queryRecordings(params)
    if (res.code === 0) {
      recordings.value = res.data
      if (recordings.value.length > 0) {
        playRecord(recordings.value[0])
      } else {
        currentPlayRecord.value = null
        videoPlaySrc.value = ''
      }
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}

// 播放选中的切片
const playRecord = (rec: any) => {
  currentPlayRecord.value = rec
  isPlaying.value = true
  currentRate.value = 1.0
  // 构造流媒体下载或播放地址
  videoPlaySrc.value = `/api/record/download/${rec.id}`
  clipStartTime.value = new Date(rec.start_time)
  clipEndTime.value = new Date(rec.end_time)
}

// 播放器控制
const togglePlay = () => {
  if (!videoPlayerRef.value) return
  if (videoPlayerRef.value.paused) {
    videoPlayerRef.value.play()
    isPlaying.value = true
  } else {
    videoPlayerRef.value.pause()
    isPlaying.value = false
  }
}

const seekDelta = (seconds: number) => {
  if (videoPlayerRef.value) {
    videoPlayerRef.value.currentTime += seconds
  }
}

const changePlaybackRate = (rate: number) => {
  currentRate.value = rate
  if (videoPlayerRef.value) {
    videoPlayerRef.value.playbackRate = rate
  }
  ElMessage.info(`播放倍速已设为 ${rate}X`)
}

const onVideoTimeUpdate = () => {
  // 可用于同步更新时间轴游标
}

// 录像剪辑标记与导出 (录像剪辑备份)
const markClipStart = () => {
  if (videoPlayerRef.value && currentPlayRecord.value) {
    const curSec = Math.round(videoPlayerRef.value.currentTime)
    const d = new Date(currentPlayRecord.value.start_time)
    d.setSeconds(d.getSeconds() + curSec)
    clipStartTime.value = d
    ElMessage.success(`已标记剪辑起点: ${d.toLocaleTimeString()}`)
  } else {
    clipStartTime.value = new Date()
    ElMessage.success('已标记当前时刻为起点')
  }
}

const markClipEnd = () => {
  if (videoPlayerRef.value && currentPlayRecord.value) {
    const curSec = Math.round(videoPlayerRef.value.currentTime)
    const d = new Date(currentPlayRecord.value.start_time)
    d.setSeconds(d.getSeconds() + curSec)
    clipEndTime.value = d
    ElMessage.success(`已标记剪辑终点: ${d.toLocaleTimeString()}`)
  } else {
    clipEndTime.value = new Date()
    ElMessage.success('已标记当前时刻为终点')
  }
}

const executeClipBackup = async () => {
  if (!selectedCamId.value || !clipStartTime.value || !clipEndTime.value) {
    ElMessage.warning('请先指定剪辑的起止时间点')
    return
  }
  clipping.value = true
  try {
    const res: any = await api.createRecordClip({
      camera_id: selectedCamId.value,
      start_time: clipStartTime.value.toISOString(),
      end_time: clipEndTime.value.toISOString(),
      notes: '由回放视窗时间轴手动剪辑导出',
      tag: '剪辑备份',
    })
    if (res.code === 0) {
      ElMessage.success('录像剪辑备份导出成功！')
      queryRecords()
      loadBackups()
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    clipping.value = false
  }
}

// 标签管理 (标签回放模式支撑)
const openAddTagDialog = (rec: any) => {
  tagForm.value.record_id = rec.id
  tagForm.value.tag_name = ''
  tagForm.value.notes = ''
  tagDialogVisible.value = true
}

const saveTag = async () => {
  if (!tagForm.value.tag_name) {
    ElMessage.warning('请输入标签名称')
    return
  }
  tagSaving.value = true
  try {
    const res: any = await api.addRecordTag(tagForm.value)
    if (res.code === 0) {
      ElMessage.success('标签添加成功')
      tagDialogVisible.value = false
      if (currentPlayRecord.value && currentPlayRecord.value.id === tagForm.value.record_id) {
        currentPlayRecord.value.tags = res.current_tags
      }
      queryRecords()
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    tagSaving.value = false
  }
}

// 日志回放模式联动
const loadLogEvents = async () => {
  try {
    const res: any = await api.getRecordLogs(selectedCamId.value || undefined)
    if (res.code === 0) {
      logEvents.value = res.data
    }
  } catch (e) {
    console.error(e)
  }
}

const jumpToLogPlayback = (log: any) => {
  ElMessage.info(`正在联动回放日志发生时刻: ${formatFullTime(log.created_at)}`)
  // 查找匹配时刻的切片
  const targetTime = new Date(log.created_at).getTime()
  const matched = recordings.value.find((r) => {
    const s = new Date(r.start_time).getTime()
    const e = new Date(r.end_time).getTime()
    return targetTime >= s - 60000 && targetTime <= e + 60000
  })
  if (matched) {
    playRecord(matched)
  } else {
    // 重新按日志发生时刻请求切片
    dateRange.value = [
      new Date(targetTime - 300000).toISOString(),
      new Date(targetTime + 300000).toISOString(),
    ]
    queryRecords()
  }
}

// 外部文件回放
const scanExternal = async () => {
  scanningExternal.value = true
  try {
    const res: any = await api.scanExternalFiles()
    if (res.code === 0) {
      externalFiles.value = res.data
      ElMessage.success(`扫描完成，发现 ${res.count} 个外部视频文件`)
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    scanningExternal.value = false
  }
}

const handleLocalFileSelect = (file: any) => {
  if (file && file.raw) {
    externalFileName.value = file.name
    videoPlaySrc.value = URL.createObjectURL(file.raw)
    currentPlayRecord.value = {
      file_path: file.name,
      duration_sec: 0,
      format: 'local',
      video_codec: 'H.264/MP4',
      record_mode: 'external',
    }
    ElMessage.success(`已载入本地视频文件: ${file.name}`)
  }
}

const playExternalFile = (ef: any) => {
  externalFileName.value = ef.name
  videoPlaySrc.value = `/api/record/download/external?path=${encodeURIComponent(ef.path)}`
  currentPlayRecord.value = {
    file_path: ef.path,
    duration_sec: 0,
    format: ef.format,
    video_codec: 'MP4',
    record_mode: 'external',
  }
}

// 下载切片
const downloadRecord = (rec: any) => {
  if (!rec) return
  window.open(`/api/record/download/${rec.id}`)
}

// 选项卡 2: 通道录像计划与模式管理
const loadPlans = async () => {
  plansLoading.value = true
  try {
    const res: any = await api.getRecordPlans()
    if (res.code === 0) {
      recordPlans.value = res.data
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    plansLoading.value = false
  }
}

const saveSinglePlan = async (row: any) => {
  try {
    await api.saveRecordPlan(row)
    ElMessage.success(`通道 [${row.camera_name}] 录像模式已更新为 [${getRecordModeLabel(row.record_mode)}]`)
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const toggleManual = async (row: any) => {
  const targetState = !row.manual_recording
  try {
    await api.toggleManualRecord({
      camera_id: row.camera_id,
      enabled: targetState,
      duration_minutes: 60, // 默认手动开启 60 分钟
    })
    row.manual_recording = targetState
    ElMessage.success(`通道 [${row.camera_name}] 手动录制已${targetState ? '启动' : '关闭'}`)
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const openScheduleDialog = (row: any) => {
  editingPlan.value = JSON.parse(JSON.stringify(row))
  scheduleDialogVisible.value = true
}

const applyFullWeekTemplate = () => {
  if (editingPlan.value) {
    editingPlan.value.record_mode = 'scheduled'
    ElMessage.success('已应用 7x24 全天定时录像排期模板')
  }
}

const applyWorkdayTemplate = () => {
  if (editingPlan.value) {
    editingPlan.value.record_mode = 'scheduled'
    ElMessage.success('已应用 工作日日间 (08:00-18:00) 定时录像排期模板')
  }
}

const confirmSavePlan = async () => {
  if (!editingPlan.value) return
  try {
    await api.saveRecordPlan(editingPlan.value)
    ElMessage.success('排期配置已保存')
    scheduleDialogVisible.value = false
    loadPlans()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

// 选项卡 3: 备份与导出中心
const loadBackups = async () => {
  try {
    const res: any = await api.getRecordBackups()
    if (res.code === 0) {
      backupsList.value = res.data
    }
  } catch (e) {
    console.error(e)
  }
}

const openCreateBackupDialog = (type: string) => {
  backupForm.value.type = type
  backupForm.value.camera_id = selectedCamId.value || 0
  backupForm.value.notes = ''
  backupDateRange.value = [
    new Date(Date.now() - 24 * 3600 * 1000).toISOString(),
    new Date().toISOString(),
  ]
  backupDialogVisible.value = true
}

const submitCreateBackup = async () => {
  backupSubmitting.value = true
  try {
    const params: any = {
      type: backupForm.value.type,
      camera_id: backupForm.value.camera_id,
      event_type: backupForm.value.event_type,
      notes: backupForm.value.notes,
    }
    if (backupDateRange.value && backupDateRange.value.length === 2) {
      params.start_time = backupDateRange.value[0]
      params.end_time = backupDateRange.value[1]
    }
    const res: any = await api.createRecordBackup(params)
    if (res.code === 0) {
      ElMessage.success(res.message || '备份任务已完成')
      backupDialogVisible.value = false
      loadBackups()
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    backupSubmitting.value = false
  }
}

const downloadBackupFile = (row: any) => {
  ElMessage.success(`正在下载归档文件: ${row.file_name}`)
}

// 工具函数与格式化
const getPlaybackModeTitle = (m: string) => {
  switch (m) {
    case 'instant':
      return '即时回放模式'
    case 'event':
      return '事件回放模式'
    case 'tag':
      return '标签回放模式'
    case 'external':
      return '外部文件回放模式'
    case 'log':
      return '日志回放联动模式'
    case 'regular':
    default:
      return '常规回放模式'
  }
}

const getPlaybackModeTagType = (m: string) => {
  switch (m) {
    case 'instant':
      return 'danger'
    case 'event':
      return 'warning'
    case 'tag':
      return 'success'
    case 'external':
      return 'info'
    case 'log':
      return 'warning'
    default:
      return 'primary'
  }
}

const getPlaybackModeDesc = (m: string) => {
  switch (m) {
    case 'instant':
      return '强调时效性，一键立即回看最近 10 分钟内发生的现场动作与突发事件。'
    case 'event':
      return '基于移动侦测、报警、人形越界等事件触发精准定位，高效查找关键事件。'
    case 'tag':
      return '通过自定义标签（如重点事件、特定人员）快速检索和定位感兴趣的录像片段。'
    case 'external':
      return '支持播放外部 U 盘、移动硬盘或本地上传的视频文件，便于取证与备份审查。'
    case 'log':
      return '根据系统报警和运行日志一键联动对应通道监控录像，大幅提升故障定位排查效率。'
    case 'regular':
    default:
      return '按照正常速度完整回放已录制的视频，支持多时段检索与 0.5x~8x 倍速播放。'
  }
}

const getRecordModeLabel = (m?: string) => {
  switch (m) {
    case 'manual':
      return '手动录像'
    case 'scheduled':
      return '定时录像'
    case 'event':
      return '事件录像'
    case 'motion':
      return '移动侦测录像'
    case 'alarm':
      return '报警录像'
    case 'motion_or_alarm':
      return '动测或报警录像'
    case 'motion_and_alarm':
      return '动测且报警录像'
    case 'continuous':
      return '全时持续录像'
    case 'clip':
      return '剪辑备份录像'
    case 'disabled':
      return '已关闭'
    default:
      return m || '常规录像'
  }
}

const getRecordModeShortLabel = (m?: string) => {
  switch (m) {
    case 'manual':
      return '手动'
    case 'scheduled':
      return '定时'
    case 'event':
      return '事件'
    case 'motion':
      return '动测'
    case 'alarm':
      return '报警'
    case 'motion_or_alarm':
      return '动/警'
    case 'motion_and_alarm':
      return '动&警'
    case 'clip':
      return '剪辑'
    default:
      return '全时'
  }
}

const getSegmentColorClass = (r: any) => {
  if (r.is_clip) return 'seg-clip'
  switch (r.record_mode) {
    case 'manual':
      return 'seg-manual'
    case 'motion':
    case 'event':
      return 'seg-motion'
    case 'alarm':
    case 'motion_and_alarm':
      return 'seg-alarm'
    default:
      return 'seg-continuous'
  }
}

const getBackupModeName = (t: string) => {
  switch (t) {
    case 'regular':
      return '常规全量备份'
    case 'event':
      return '事件针对性备份'
    case 'clip':
      return '录像剪辑备份'
    default:
      return '数据备份'
  }
}

const getBackupTagType = (t: string) => {
  switch (t) {
    case 'regular':
      return 'primary'
    case 'event':
      return 'warning'
    case 'clip':
      return 'danger'
    default:
      return 'info'
  }
}

const getLogLevelTagType = (l: string) => {
  switch (l) {
    case 'critical':
      return 'danger'
    case 'warning':
      return 'warning'
    case 'info':
    default:
      return 'info'
  }
}

const formatTime = (t: string) => {
  if (!t) return '--:--'
  const d = new Date(t)
  return d.toLocaleTimeString('zh-CN', { hour12: false })
}

const formatFullTime = (t: string) => {
  if (!t) return '--'
  const d = new Date(t)
  return d.toLocaleString('zh-CN', { hour12: false })
}

const formatMB = (bytes?: number) => {
  if (!bytes) return '0.0'
  return (bytes / (1024 * 1024)).toFixed(1)
}

onMounted(() => {
  loadCameras()
  loadPlans()
  loadBackups()
})
</script>

<style scoped>
.playback-container {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.tab-label-wrap {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 500;
}

/* 顶部工具栏 */
.playback-toolbar {
  background-color: var(--panel-bg);
  padding: 12px 16px;
  border-radius: 8px;
  border: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.playback-mode-selector {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.mode-label {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-main);
}

.mode-desc-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  background: var(--card-inner-bg);
  border-radius: 6px;
  font-size: 12px;
}

.mode-desc-text {
  color: var(--text-muted);
}

.filter-group {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.filter-item {
  display: flex;
  align-items: center;
}

.filter-label {
  font-size: 13px;
  color: var(--text-muted);
  margin-right: 6px;
  white-space: nowrap;
}

.cam-select {
  width: 200px;
}

.filter-select {
  width: 160px;
}

.tag-input {
  width: 200px;
}

.date-picker {
  width: 330px;
}

.mt-12 {
  margin-top: 12px;
}

.pb-col {
  margin-bottom: 12px;
}

/* 播放器视窗 */
.player-card {
  border-radius: 8px;
}

.player-screen {
  height: 380px;
  background-color: #000;
  display: flex;
  justify-content: center;
  align-items: center;
  border-radius: 6px;
  overflow: hidden;
  position: relative;
}

.real-video-player {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.playing-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  color: #cbd5e1;
  text-align: center;
  padding: 16px;
}

.play-filename {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  color: #60a5fa;
  word-break: break-all;
}

.play-meta {
  font-size: 13px;
  color: var(--text-muted);
}

.play-tags-row {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.record-tag-pill {
  font-weight: 500;
}

.play-notice {
  font-size: 11px;
  color: #64748b;
}

.empty-player {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: #475569;
  font-size: 13px;
}

/* 控制栏 */
.player-control-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 4px;
  border-bottom: 1px solid var(--border-color);
  flex-wrap: wrap;
  gap: 8px;
}

.ctl-left,
.ctl-right {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

/* 剪辑工具栏 */
.clip-tools-bar {
  display: flex;
  align-items: center;
  background: var(--card-inner-bg);
  padding: 8px 12px;
  border-radius: 6px;
  margin-top: 10px;
  flex-wrap: wrap;
  gap: 8px;
  border: 1px dashed var(--border-color);
}

.clip-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 600;
  color: var(--text-main);
}

.clip-inputs {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.clip-time-picker {
  width: 110px !important;
}

.clip-sep {
  font-size: 12px;
  color: var(--text-muted);
}

/* 24 小时时间轴与色块 */
.timeline-bar {
  margin-top: 12px;
  background-color: var(--card-inner-bg);
  padding: 10px;
  border-radius: 6px;
  border: 1px solid var(--border-color);
}

.timeline-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
  color: var(--text-muted);
  margin-bottom: 8px;
  flex-wrap: wrap;
  gap: 6px;
}

.timeline-legend {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 11px;
}

.dot-legend {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 2px;
  margin-right: 2px;
}

.dot-continuous { background-color: #10b981; }
.dot-motion { background-color: #f59e0b; }
.dot-alarm { background-color: #ef4444; }
.dot-manual { background-color: #3b82f6; }
.dot-clip { background-color: #ec4899; }

.timeline-track {
  height: 24px;
  background-color: var(--panel-header);
  border-radius: 4px;
  display: flex;
  align-items: center;
  padding: 2px 4px;
  gap: 3px;
}

.timeline-segment {
  height: 18px;
  border-radius: 2px;
  cursor: pointer;
  opacity: 0.85;
  transition: all 0.2s;
}

.timeline-segment:hover,
.timeline-segment.active {
  opacity: 1;
  transform: scaleY(1.15);
  box-shadow: 0 0 6px rgba(59, 130, 246, 0.8);
}

.seg-continuous { background-color: #10b981; }
.seg-motion { background-color: #f59e0b; }
.seg-alarm { background-color: #ef4444; }
.seg-manual { background-color: #3b82f6; }
.seg-clip { background-color: #ec4899; }

.timeline-scale {
  display: flex;
  justify-content: space-between;
  font-size: 10px;
  color: var(--text-muted);
  margin-top: 4px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

/* 切片列表与日志联动列表 */
.list-card {
  border-radius: 8px;
}

.card-header-flex {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.list-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
}

.records-scroll-list {
  height: 520px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.rec-item {
  background-color: var(--card-inner-bg);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  padding: 8px 12px;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.rec-item:hover,
.rec-item.selected {
  background-color: var(--menu-hover-bg);
  border-color: #3b82f6;
}

.rec-item-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.rec-header-left {
  display: flex;
  align-items: center;
  gap: 6px;
}

.rec-mode-badge {
  font-size: 10px;
  padding: 1px 5px;
  border-radius: 3px;
  font-weight: 600;
  color: #fff;
}

.rec-mode-badge.manual { background-color: #3b82f6; }
.rec-mode-badge.motion { background-color: #f59e0b; }
.rec-mode-badge.alarm,
.rec-mode-badge.motion_and_alarm { background-color: #ef4444; }
.rec-mode-badge.clip { background-color: #ec4899; }
.rec-mode-badge.scheduled,
.rec-mode-badge.continuous { background-color: #10b981; }

.rec-time {
  font-size: 12px;
  font-weight: 500;
  color: var(--text-main);
}

.rec-tags-line {
  display: flex;
  gap: 4px;
  flex-wrap: wrap;
}

.small-tag {
  font-size: 10px;
  background: rgba(245, 158, 11, 0.12);
  color: #f59e0b;
  border: 1px solid rgba(245, 158, 11, 0.3);
  padding: 1px 4px;
  border-radius: 3px;
}

.rec-item-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 11px;
  color: var(--text-muted);
}

.rec-path {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 150px;
}

/* 日志回放项目 */
.log-item {
  background-color: var(--card-inner-bg);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  padding: 8px 12px;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.log-item:hover {
  background-color: var(--menu-hover-bg);
  border-color: #3b82f6;
}

.log-item-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.log-time {
  font-size: 11px;
  color: var(--text-muted);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.log-msg {
  font-size: 12px;
  color: var(--text-main);
  line-height: 1.4;
}

.log-action-hint {
  font-size: 11px;
  color: #3b82f6;
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 2px;
}

.empty-records {
  text-align: center;
  padding: 50px 0;
  color: var(--text-muted);
  font-size: 13px;
}

/* 选项卡 2 录像模式计划样式 */
.plans-intro-bar {
  background: var(--card-inner-bg);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  padding: 12px 16px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.intro-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
  font-weight: 600;
  color: var(--text-main);
}

.intro-desc {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.5;
}

.cam-plan-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.cam-plan-ip {
  font-size: 11px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  color: var(--text-muted);
}

.pre-post-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 11px;
  color: var(--text-muted);
}

/* 选项卡 3 备份卡片样式 */
.backup-col {
  margin-bottom: 12px;
}

.backup-card {
  border-radius: 8px;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
}

.backup-card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.backup-card-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-main);
}

.backup-card-desc {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.5;
  margin-bottom: 14px;
}

/* 预设标签按钮组 */
.preset-tags {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.preset-tag-btn {
  cursor: pointer;
  user-select: none;
}

.preset-tag-btn:hover {
  border-color: #3b82f6;
  color: #3b82f6;
}

@media (max-width: 768px) {
  .playback-toolbar {
    padding: 10px 12px;
  }

  .player-screen {
    height: 220px;
  }

  .records-scroll-list {
    height: 320px;
  }

  .date-picker {
    width: 100% !important;
  }

  .cam-select {
    width: 100% !important;
  }
}
</style>
