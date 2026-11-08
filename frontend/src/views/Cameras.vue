<template>
  <div class="cameras-container">
    <!-- 顶部操作栏 -->
    <div class="action-bar">
      <div class="action-left">
        <el-button type="primary" icon="Plus" @click="openAddDialog">添加摄像头</el-button>
        <el-button type="success" icon="Search" @click="openScanDialog">跨网段扫描</el-button>
        <el-divider direction="vertical" class="action-divider" />
        <el-button :disabled="selectedIds.length === 0" @click="handleBatchRecord(true)">批量录像</el-button>
        <el-button :disabled="selectedIds.length === 0" @click="handleBatchRecord(false)">批量停录</el-button>
        <el-button :disabled="selectedIds.length === 0" @click="openBatchStorageDialog">批量改存储</el-button>
        <el-button type="warning" plain :disabled="selectedIds.length === 0" @click="openBatchPasswordDialog">批量设密码</el-button>
        <el-button type="info" plain :disabled="selectedIds.length === 0" @click="openBatchPortDialog">批量改端口</el-button>
      </div>

      <div class="action-right">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索名称 / IP / 型号"
          prefix-icon="Search"
          clearable
          class="search-input"
          @input="loadCameras"
        />
        <el-button icon="Refresh" circle @click="loadCameras" />
      </div>
    </div>

    <!-- 桌面端：摄像头列表表格 -->
    <el-card v-if="!isMobile" shadow="never" class="mt-12 table-card">
      <el-table
        :data="cameras"
        v-loading="loading"
        @selection-change="handleSelectionChange"
        row-key="id"
      >
        <el-table-column type="selection" width="45" />
        <el-table-column label="在线" width="70" align="center">
          <template #default="{ row }">
            <el-tooltip :content="row.is_online ? '设备在线' : (row.last_offline_reason || '离线中')" placement="top">
              <span class="status-dot" :class="row.is_online ? 'online' : 'offline'"></span>
            </el-tooltip>
          </template>
        </el-table-column>

        <el-table-column prop="name" label="设备名称" min-width="150">
          <template #default="{ row }">
            <div style="display: flex; align-items: center; gap: 6px;">
              <span class="cam-name">{{ row.name }}</span>
              <el-tag v-if="!row.has_password" type="danger" size="small" style="cursor: pointer;" @click="openSinglePasswordDialog(row)">未设密码</el-tag>
            </div>
            <div class="cam-sub">{{ row.group || '默认分组' }}</div>
          </template>
        </el-table-column>

        <el-table-column label="IP 地址 / 端口配置" min-width="170">
          <template #default="{ row }">
            <div style="display: flex; align-items: center; flex-wrap: wrap; gap: 4px;">
              <span class="cam-ip">{{ row.ip }}:{{ row.rtsp_port || 554 }}</span>
              <span v-if="row.http_port && row.http_port !== 80" class="http-port-tag">
                Web:{{ row.http_port }}
              </span>
            </div>
            <div v-if="row.network_interface" class="iface-tag">
              出口网卡: {{ row.network_interface }}
            </div>
            <div v-if="row.subnet" class="subnet-tag">
              网段: {{ row.subnet }}
            </div>
          </template>
        </el-table-column>

        <el-table-column label="品牌" width="115" align="center">
          <template #default="{ row }">
            <el-tag size="small" :type="getBrandTagType(row.brand)">
              {{ getBrandLabel(row.brand) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="model" label="型号 / 编码" min-width="140">
          <template #default="{ row }">
            <div>{{ row.model || '通用摄像机' }}</div>
            <div class="codec-tag">{{ row.video_codec || 'H.264' }} | {{ row.resolution || '1080P' }}</div>
          </template>
        </el-table-column>

        <!-- 独立录像开关 (第7.2节需求) -->
        <el-table-column label="录像独立开关" width="130" align="center">
          <template #default="{ row }">
            <el-switch
              v-model="row.record_enabled"
              active-color="#ef4444"
              inactive-color="#475569"
              @change="(val: boolean) => toggleRecord(row, val)"
            />
          </template>
        </el-table-column>

        <!-- 实时录像状态 (REC 标识) -->
        <el-table-column label="录像状态" width="110" align="center">
          <template #default="{ row }">
            <span v-if="row.is_recording" class="rec-badge">
              <span class="rec-dot"></span> REC
            </span>
            <el-tag v-else-if="!row.record_enabled" size="small" type="info">未启用</el-tag>
            <el-tag v-else size="small" type="warning">等待上线</el-tag>
          </template>
        </el-table-column>

        <!-- 录像存储位置 (第17.4节需求) -->
        <el-table-column label="录像存储位置" min-width="140">
          <template #default="{ row }">
            <el-tag size="small" :type="getStorageTagType(row.storage_id)">
              {{ getStorageName(row.storage_id) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="180" align="center" fixed="right">
          <template #default="{ row }">
            <el-button size="small" link type="primary" @click="testCamera(row)">测试</el-button>
            <el-button size="small" link type="primary" @click="editCamera(row)">编辑</el-button>
            <el-popconfirm title="确定删除该摄像头吗？" @confirm="deleteCamera(row.id)">
              <template #reference>
                <el-button size="small" link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 移动端：摄像头卡片列表 (<= 768px) -->
    <div v-else class="mobile-cam-list mt-12" v-loading="loading">
      <div class="mobile-select-bar" v-if="cameras.length > 0">
        <el-checkbox
          :model-value="selectedIds.length === cameras.length && cameras.length > 0"
          :indeterminate="selectedIds.length > 0 && selectedIds.length < cameras.length"
          @change="toggleSelectAllMobile"
        >
          全选 ({{ selectedIds.length }}/{{ cameras.length }})
        </el-checkbox>
      </div>

      <div
        v-for="row in cameras"
        :key="row.id"
        class="mobile-cam-card"
        :class="{ selected: selectedIds.includes(row.id) }"
      >
        <div class="m-card-header">
          <div class="m-header-left" @click="toggleMobileSelect(row.id)">
            <el-checkbox
              :model-value="selectedIds.includes(row.id)"
              @change="() => toggleMobileSelect(row.id)"
              @click.stop
            />
            <span class="status-dot" :class="row.is_online ? 'online' : 'offline'"></span>
            <span class="cam-name">{{ row.name }}</span>
          </div>
          <div class="m-header-right">
            <el-tag size="small" :type="getBrandTagType(row.brand)">
              {{ getBrandLabel(row.brand) }}
            </el-tag>
            <span v-if="row.is_recording" class="rec-badge">
              <span class="rec-dot"></span> REC
            </span>
          </div>
        </div>

        <div class="m-card-body">
          <div class="m-info-row">
            <span class="m-label">地址：</span>
            <span class="cam-ip">{{ row.ip }}:{{ row.rtsp_port || 554 }}</span>
            <span v-if="row.http_port && row.http_port !== 80" class="http-port-tag">Web:{{ row.http_port }}</span>
            <span class="codec-tag ml-auto">{{ row.video_codec || 'H.264' }} · {{ row.resolution || '1080P' }}</span>
          </div>
          <div class="m-info-row">
            <span class="m-label">型号：</span>
            <span class="m-val">{{ row.model || '通用摄像机' }}</span>
            <el-tag size="small" :type="getStorageTagType(row.storage_id)" class="ml-auto">
              {{ getStorageName(row.storage_id) }}
            </el-tag>
          </div>
        </div>

        <div class="m-card-footer">
          <div class="m-rec-switch">
            <span>独立录像：</span>
            <el-switch
              v-model="row.record_enabled"
              size="small"
              active-color="#ef4444"
              inactive-color="#475569"
              @change="(val: boolean) => toggleRecord(row, val)"
            />
          </div>
          <div class="m-actions">
            <el-button size="small" link type="primary" @click="testCamera(row)">测试</el-button>
            <el-button size="small" link type="primary" @click="editCamera(row)">编辑</el-button>
            <el-popconfirm title="确定删除该摄像头吗？" @confirm="deleteCamera(row.id)">
              <template #reference>
                <el-button size="small" link type="danger">删除</el-button>
              </template>
            </el-popconfirm>
          </div>
        </div>
      </div>

      <div v-if="cameras.length === 0" class="mobile-empty">
        暂无摄像头设备，请点击上方按钮添加或扫描
      </div>
    </div>

    <!-- 添加 / 编辑摄像头对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑摄像头配置' : '添加摄像头 (适配跨网段与多网卡)'"
      width="660px"
      top="5vh"
    >
      <!-- 实时真实参数展示面板 (编辑模式或在线设备直接展示) -->
      <div v-if="isEdit && currentDeviceDetails" class="real-params-box">
        <div class="box-top">
          <div class="box-title">
            <el-icon class="mr-1 text-primary"><Monitor /></el-icon>
            <span class="title-text">设备物理真实参数 (实机探测)</span>
            <span class="status-badge" :class="currentDeviceDetails.is_online ? 'online' : 'offline'">
              <span class="dot"></span>
              {{ currentDeviceDetails.is_online ? '设备在线' : '设备离线' }}
            </span>
          </div>
          <el-button
            size="small"
            type="primary"
            plain
            icon="Refresh"
            :loading="refreshingRealParams"
            @click="syncRealParameters"
          >
            重新读取真实参数
          </el-button>
        </div>

        <el-descriptions :column="isMobile ? 1 : 2" border size="small" class="params-table">
          <el-descriptions-item label="设备型号">
            <span class="param-val highlight">{{ currentDeviceDetails.model || '通用摄像机' }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="品牌厂商">
            <span class="param-val">{{ getBrandLabel(currentDeviceDetails.brand) }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="硬件序列号" :span="isMobile ? 1 : 2">
            <code class="serial-code">{{ currentDeviceDetails.serial_number || '暂未探测到序列号' }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="固件版本">
            <span class="param-val">{{ currentDeviceDetails.firmware_version || '未知' }}</span>
          </el-descriptions-item>
          <el-descriptions-item label="视频规格">
            <el-tag size="small" :type="currentDeviceDetails.video_codec === 'H.265' ? 'success' : 'info'">
              {{ currentDeviceDetails.video_codec || 'H.264' }}
            </el-tag>
            <span class="res-text ml-1">{{ currentDeviceDetails.resolution || '1080P' }}</span>
            <span v-if="currentDeviceDetails.frame_rate" class="fps-text"> @ {{ currentDeviceDetails.frame_rate }}fps</span>
          </el-descriptions-item>
          <el-descriptions-item label="真实主码流" :span="isMobile ? 1 : 2">
            <span class="url-badge" :title="currentDeviceDetails.main_stream_url">
              {{ currentDeviceDetails.main_stream_url || '未生成' }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="真实子码流" :span="isMobile ? 1 : 2">
            <span class="url-badge" :title="currentDeviceDetails.sub_stream_url">
              {{ currentDeviceDetails.sub_stream_url || '未生成' }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item v-if="!currentDeviceDetails.is_online && currentDeviceDetails.last_offline_reason" label="离线原因" :span="isMobile ? 1 : 2">
            <span class="offline-reason-text">{{ currentDeviceDetails.last_offline_reason }}</span>
          </el-descriptions-item>
        </el-descriptions>
      </div>

      <el-divider v-if="isEdit" content-position="left">基础与网络配置</el-divider>

      <el-form :model="camForm" :label-width="isMobile ? 'auto' : '110px'" :label-position="isMobile ? 'top' : 'right'">
        <el-form-item label="设备名称" required>
          <el-input v-model="camForm.name" placeholder="例如: 1楼东门监控枪机" />
        </el-form-item>

        <el-form-item label="接入协议 / 品牌驱动" required>
          <el-select v-model="camForm.brand" @change="onBrandChange" filterable style="width: 100%">
            <el-option-group label="国际通用网络视频接入协议">
              <el-option label="ONVIF (版本支持 2.5 / Profile S/T/G)" value="onvif" />
              <el-option label="标准 RTSP (RFC 2326 实时流协议)" value="rtsp" />
            </el-option-group>
            <el-option-group label="全球安防主流厂商协议">
              <el-option label="海康威视 (HIKVISION / ISAPI)" value="hikvision" />
              <el-option label="安讯士 (AXIS Communications)" value="axis" />
              <el-option label="派尔高 (PELCO / 施耐德电气)" value="pelco" />
              <el-option label="博世安防 (BOSCH)" value="bosch" />
              <el-option label="松下 (PANASONIC)" value="panasonic" />
              <el-option label="索尼 (SONY)" value="sony" />
              <el-option label="三星 / 韩华 (SAMSUNG / Hanwha)" value="samsung" />
              <el-option label="三洋 (SANYO)" value="sanyo" />
              <el-option label="佳能 (CANON)" value="canon" />
              <el-option label="ACTi 宏碁安防 (ACTi)" value="acti" />
              <el-option label="ARECONT Vision (ARECONT)" value="arecont" />
              <el-option label="金磚通訊 (BRICKCOM)" value="brickcom" />
              <el-option label="汉特 (HUNT)" value="hunt" />
              <el-option label="晶睿通讯 (VIVOTEK)" value="vivotek" />
              <el-option label="宏视科技 (ZAVIO)" value="zavio" />
            </el-option-group>
            <el-option-group label="国内及其他厂商">
              <el-option label="大华股份 / 乐橙 (Dahua)" value="dahua" />
              <el-option label="中维世纪 / 云视通 (Jovision)" value="jovision" />
              <el-option label="TP-Link / 水星 / 迅捷" value="tplink" />
              <el-option label="宇视科技 (Uniview)" value="uniview" />
              <el-option label="雄迈技术 (Xiongmai / XM)" value="xiongmai" />
            </el-option-group>
            <el-option-group label="高级">
              <el-option label="自定义完整码流" value="custom" />
            </el-option-group>
          </el-select>
        </el-form-item>

        <el-form-item label="摄像头 IP" required>
          <el-input v-model="camForm.ip" placeholder="支持任意跨网段 IP，如 192.168.2.64" />
        </el-form-item>

        <el-row :gutter="10">
          <el-col :xs="12" :sm="12">
            <el-form-item label="RTSP 端口">
              <el-input-number v-model="camForm.rtsp_port" :min="1" :max="65535" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :xs="12" :sm="12">
            <el-form-item label="HTTP/ONVIF 端口">
              <el-input-number v-model="camForm.http_port" :min="1" :max="65535" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="10">
          <el-col :xs="12" :sm="12">
            <el-form-item label="访问账号">
              <el-input v-model="camForm.username" placeholder="默认 admin" />
            </el-form-item>
          </el-col>
          <el-col :xs="12" :sm="12">
            <el-form-item label="访问密码">
              <el-input
                v-model="camForm.password"
                type="password"
                show-password
                :placeholder="isEdit ? '留空保持原密码' : '请输入摄像头密码'"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="主码流 RTSP">
          <el-input v-model="camForm.main_stream_url" placeholder="留空则按品牌规范自动生成，如 rtsp://...">
            <template #append>
              <el-button @click="resetStreamURLs" title="根据当前品牌和IP重新生成推荐码流地址">重置地址</el-button>
            </template>
          </el-input>
        </el-form-item>

        <el-form-item label="子码流 RTSP">
          <el-input v-model="camForm.sub_stream_url" placeholder="留空则按品牌规范自动生成" />
        </el-form-item>

        <el-form-item label="出口物理网卡">
          <el-select v-model="camForm.network_interface" placeholder="默认走系统路由表" clearable style="width: 100%">
            <el-option label="默认自动选择 (系统路由)" value="" />
            <el-option v-for="nic in availableNICs" :key="nic" :label="nic" :value="nic" />
          </el-select>
        </el-form-item>

        <el-form-item label="所属网段标签">
          <el-input v-model="camForm.subnet" placeholder="例如: 192.168.2.0/24 监控专网" />
        </el-form-item>

        <el-form-item label="所属设备分组">
          <el-input v-model="camForm.group" placeholder="例如: 1号办公楼 / 车库" />
        </el-form-item>

        <el-divider content-position="left">录像独立配置</el-divider>

        <el-form-item label="启用录像">
          <el-switch v-model="camForm.record_enabled" active-color="#ef4444" />
        </el-form-item>

        <el-form-item label="录像存储位置">
          <el-select v-model="camForm.storage_id" placeholder="选择存储设备" style="width: 100%">
            <el-option
              v-for="st in storages"
              :key="st.id"
              :label="`${st.name} (${st.type === 'smb' ? 'SMB NAS' : '本地盘'})`"
              :value="st.id"
            />
          </el-select>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="testCurrentForm" :loading="testLoading">连通性测试</el-button>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveCamera" :loading="saveLoading">保存配置</el-button>
      </template>
    </el-dialog>

    <!-- 跨网段扫描与自动探测对话框 -->
    <el-dialog v-model="scanDialogVisible" title="跨网段摄像头自动发现与扫描" width="1020px">
      <div class="scan-panel">
        <el-form label-width="120px">
          <el-form-item label="探测扫描范围">
            <el-radio-group v-model="scanMode">
              <el-radio-button label="all">扫描所有网段 (推荐)</el-radio-button>
              <el-radio-button label="custom">自定义网段</el-radio-button>
            </el-radio-group>
          </el-form-item>

          <el-form-item v-if="scanMode === 'all'" label="已识别的网卡">
            <div class="detected-subnets">
              <el-tag
                v-for="s in localSubnets"
                :key="s.interface"
                class="subnet-tag"
                type="success"
                effect="plain"
              >
                <strong>{{ s.interface }}</strong>: {{ s.subnet }} (IP: {{ s.ip }})
              </el-tag>
              <div v-if="localSubnets.length === 0" class="text-gray">
                正在探测本机物理网卡网段...
              </div>
            </div>
          </el-form-item>

          <el-form-item v-if="scanMode === 'custom'" label="扫描网段列表">
            <el-input
              v-model="scanSubnetsInput"
              type="textarea"
              rows="3"
              placeholder="每行一个网段或范围，例如：
192.168.0.0/24
192.168.1.0/24
192.168.2.1-192.168.2.100"
            />
            <div style="margin-top: 6px;">
              <el-button link type="primary" size="small" @click="resetToLocalSubnets">
                自动填充当前软路由识别到的所有网段
              </el-button>
            </div>
          </el-form-item>

          <el-form-item label="多网卡发现">
            <el-checkbox v-model="scanUseMulticast">同时在所有网卡上执行 ONVIF 组播与定向广播发现</el-checkbox>
          </el-form-item>
        </el-form>

        <div class="scan-action">
          <el-button type="primary" :loading="scanning" @click="startScan">
            <el-icon><Search /></el-icon>
            {{ scanning ? '正在并发扫描探测网段...' : (scanMode === 'all' ? '一键并发扫描所有网段' : '开始跨网段探测') }}
          </el-button>
        </div>

        <el-divider v-if="discoveredDevices.length > 0">扫描结果 (找到 {{ discoveredDevices.length }} 台设备)</el-divider>

        <!-- 批量预设密码与统一端口控制栏 -->
        <div v-if="discoveredDevices.length > 0" class="batch-auth-panel">
          <div class="auth-panel-controls">
            <span class="control-label">统一访问凭据：</span>
            <el-input
              v-model="batchUsername"
              placeholder="默认账号 (admin)"
              style="width: 120px;"
            />
            <el-input
              v-model="batchPassword"
              placeholder="统一访问密码"
              type="password"
              show-password
              style="width: 150px;"
            />
            <el-button type="primary" plain @click="applyBatchCredentials">
              一键填充凭据
            </el-button>
            <el-button type="success" :loading="batchTesting" @click="testAllDiscoveredPasswords">
              批量验证密码
            </el-button>
          </div>
          <div class="auth-panel-controls" style="margin-top: 6px;">
            <span class="control-label">统一网络端口：</span>
            <span class="control-sublabel">RTSP:</span>
            <el-input-number
              v-model="batchRTSPPort"
              :min="1"
              :max="65535"
              :controls="false"
              placeholder="如 5552"
              size="default"
              style="width: 100px;"
            />
            <span class="control-sublabel" style="margin-left: 6px;">HTTP:</span>
            <el-input-number
              v-model="batchHTTPPort"
              :min="1"
              :max="65535"
              :controls="false"
              placeholder="如 8080"
              size="default"
              style="width: 100px;"
            />
            <el-button type="info" plain @click="applyBatchPortsToDiscovered">
              一键填充端口到所有设备
            </el-button>
          </div>
          <div class="auth-tip">
            系统已自动探测摄像头真实 RTSP 视频流端口 (如 554/5552) 与 HTTP/ONVIF 端口。您可在下方直接微调任意摄像头的端口，或使用上方工具一键批量填充。
          </div>
        </div>

        <el-table
          v-if="discoveredDevices.length > 0"
          :data="discoveredDevices"
          max-height="340"
          @selection-change="handleDiscoveredSelect"
        >
          <el-table-column type="selection" width="45" />
          <el-table-column prop="ip" label="IP 地址" width="125" />
          <el-table-column prop="subnet" label="所属网段" width="115">
            <template #default="{ row }">
              <el-tag size="small" type="info">{{ row.subnet || '默认网段' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="brand" label="品牌" width="90" align="center">
            <template #default="{ row }">
              <el-tag :type="getBrandTagType(row.brand)" size="small">
                {{ getBrandLabel(row.brand) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="RTSP端口" width="90" align="center">
            <template #default="{ row }">
              <el-input-number
                v-model="row.rtsp_port"
                :min="1"
                :max="65535"
                :controls="false"
                size="small"
                style="width: 100%;"
              />
            </template>
          </el-table-column>
          <el-table-column label="HTTP端口" width="90" align="center">
            <template #default="{ row }">
              <el-input-number
                v-model="row.http_port"
                :min="1"
                :max="65535"
                :controls="false"
                size="small"
                style="width: 100%;"
              />
            </template>
          </el-table-column>
          <el-table-column label="访问账号" width="100">
            <template #default="{ row }">
              <el-input v-model="row.username" size="small" placeholder="admin" />
            </template>
          </el-table-column>
          <el-table-column label="访问密码" width="130">
            <template #default="{ row }">
              <el-input
                v-model="row.password"
                type="password"
                show-password
                size="small"
                placeholder="请输入密码"
                @change="row.auth_status = ''"
              />
            </template>
          </el-table-column>
          <el-table-column label="密码状态" width="115" align="center">
            <template #default="{ row }">
              <el-button
                v-if="!row.auth_status"
                size="small"
                link
                type="primary"
                :loading="row.testing"
                @click="testSingleDiscovered(row)"
              >
                测试连通
              </el-button>
              <el-tag v-else-if="row.auth_status === 'success'" type="success" size="small">
                密码正确
              </el-tag>
              <el-tooltip v-else-if="row.auth_status === 'failed'" :content="row.auth_msg || '密码错误或无权限'" placement="top">
                <el-tag type="danger" size="small" style="cursor: pointer;" @click="testSingleDiscovered(row)">
                  密码错误(重试)
                </el-tag>
              </el-tooltip>
            </template>
          </el-table-column>
          <el-table-column prop="model" label="型号/状态" min-width="120" show-overflow-tooltip />
        </el-table>
      </div>

      <template #footer>
        <el-button @click="scanDialogVisible = false">关闭</el-button>
        <el-button
          type="success"
          :disabled="selectedDiscovered.length === 0"
          @click="importDiscovered"
        >
          一键批量导入选中设备 ({{ selectedDiscovered.length }})
        </el-button>
      </template>
    </el-dialog>

    <!-- 批量设置密码对话框 -->
    <el-dialog v-model="batchPasswordVisible" title="批量设置摄像头访问密码" width="460px">
      <el-alert type="info" :closable="false" show-icon style="margin-bottom: 16px;">
        <template #title>
          <span>将为已选中的 <strong>{{ selectedIds.length }}</strong> 台摄像头批量更新访问账号和密码，并重新建立连接与拉流。</span>
        </template>
      </el-alert>
      <el-form label-width="90px">
        <el-form-item label="登录账号">
          <el-input v-model="batchPassForm.username" placeholder="默认为 admin" />
        </el-form-item>
        <el-form-item label="访问密码" required>
          <el-input
            v-model="batchPassForm.password"
            type="password"
            show-password
            placeholder="请输入摄像头的访问密码"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="batchPasswordVisible = false">取消</el-button>
        <el-button type="primary" :loading="batchPassLoading" @click="confirmBatchPassword">
          确认批量设置
        </el-button>
      </template>
    </el-dialog>

    <!-- 批量修改端口对话框 -->
    <el-dialog v-model="batchPortVisible" title="批量修改摄像头端口" width="460px">
      <el-alert type="info" :closable="false" show-icon style="margin-bottom: 16px;">
        <template #title>
          <span>将为已选中的 <strong>{{ selectedIds.length }}</strong> 台摄像头批量更新端口配置，自动重新计算 RTSP 播放地址并同步流媒体引擎。</span>
        </template>
      </el-alert>
      <el-form label-width="130px">
        <el-form-item label="修改 RTSP 端口">
          <div style="display: flex; align-items: center; gap: 10px; width: 100%;">
            <el-switch v-model="batchPortForm.updateRTSP" />
            <el-input-number
              v-model="batchPortForm.rtsp_port"
              :min="1"
              :max="65535"
              :controls="false"
              :disabled="!batchPortForm.updateRTSP"
              placeholder="如 554 或 5552"
              style="width: 140px;"
            />
          </div>
        </el-form-item>
        <el-form-item label="修改 HTTP/ONVIF 端口">
          <div style="display: flex; align-items: center; gap: 10px; width: 100%;">
            <el-switch v-model="batchPortForm.updateHTTP" />
            <el-input-number
              v-model="batchPortForm.http_port"
              :min="1"
              :max="65535"
              :controls="false"
              :disabled="!batchPortForm.updateHTTP"
              placeholder="如 80 或 8080"
              style="width: 140px;"
            />
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="batchPortVisible = false">取消</el-button>
        <el-button type="primary" :loading="batchPortLoading" @click="confirmBatchPort">
          确认批量更新
        </el-button>
      </template>
    </el-dialog>

    <!-- 批量修改存储位置对话框 -->
    <el-dialog v-model="batchStorageVisible" title="批量修改摄像头录像存储位置" width="440px">
      <el-form label-width="100px">
        <el-form-item label="目标存储设备">
          <el-select v-model="targetBatchStorageId" style="width: 100%">
            <el-option
              v-for="st in storages"
              :key="st.id"
              :label="`${st.name} (${st.type === 'smb' ? 'SMB NAS' : '本地'})`"
              :value="st.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="batchStorageVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmBatchStorage">确认批量变更</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'

const cameras = ref<any[]>([])
const storages = ref<any[]>([])
const loading = ref(false)
const searchKeyword = ref('')
const selectedIds = ref<number[]>([])
const isMobile = ref(window.innerWidth <= 768)
const updateIsMobile = () => {
  isMobile.value = window.innerWidth <= 768
}

// 对话框表单
const dialogVisible = ref(false)
const isEdit = ref(false)
const currentEditId = ref<number | null>(null)
const saveLoading = ref(false)
const testLoading = ref(false)
const currentDeviceDetails = ref<any>(null)
const refreshingRealParams = ref(false)

const camForm = ref<any>({
  name: '',
  ip: '',
  rtsp_port: 554,
  http_port: 80,
  username: 'admin',
  password: '',
  network_interface: '',
  subnet: '',
  group: '默认分组',
  record_enabled: false,
  storage_id: 1,
})

// 扫描
const scanDialogVisible = ref(false)
const scanning = ref(false)
const scanMode = ref<'all' | 'custom'>('all')
const localSubnets = ref<any[]>([])
const availableNICs = ref<string[]>([])
const scanSubnetsInput = ref('')
const scanUseMulticast = ref(true)
const discoveredDevices = ref<any[]>([])
const selectedDiscovered = ref<any[]>([])
const batchUsername = ref('admin')
const batchPassword = ref('')
const batchTesting = ref(false)
const batchRTSPPort = ref<number | undefined>(undefined)
const batchHTTPPort = ref<number | undefined>(undefined)

// 批量密码
const batchPasswordVisible = ref(false)
const batchPassLoading = ref(false)
const batchPassForm = ref({
  username: 'admin',
  password: '',
})

// 批量修改端口
const batchPortVisible = ref(false)
const batchPortLoading = ref(false)
const batchPortForm = ref({
  updateRTSP: true,
  rtsp_port: 554,
  updateHTTP: false,
  http_port: 80,
})

// 批量存储
const batchStorageVisible = ref(false)
const targetBatchStorageId = ref<number | null>(null)

const loadCameras = async () => {
  loading.value = true
  try {
    const res: any = await api.getCameras({ keyword: searchKeyword.value })
    if (res.code === 0) {
      cameras.value = res.data
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    loading.value = false
  }
}

const loadStorages = async () => {
  try {
    const res: any = await api.getStorages()
    if (res.code === 0) {
      storages.value = res.data
      if (storages.value.length > 0 && !camForm.value.storage_id) {
        camForm.value.storage_id = storages.value[0].id
      }
    }
  } catch (e) {
    console.error(e)
  }
}

const getStorageName = (id: number) => {
  const st = storages.value.find((s) => s.id === id)
  return st ? st.name : `存储#${id}`
}

const getStorageTagType = (id: number) => {
  const st = storages.value.find((s) => s.id === id)
  if (st && st.type === 'smb') return 'warning'
  return 'primary'
}

const handleSelectionChange = (selection: any[]) => {
  selectedIds.value = selection.map((item) => item.id)
}

const toggleMobileSelect = (id: number) => {
  const idx = selectedIds.value.indexOf(id)
  if (idx === -1) {
    selectedIds.value.push(id)
  } else {
    selectedIds.value.splice(idx, 1)
  }
}

const toggleSelectAllMobile = (val: any) => {
  if (val) {
    selectedIds.value = cameras.value.map((c) => c.id)
  } else {
    selectedIds.value = []
  }
}

const toggleRecord = async (row: any, val: boolean) => {
  try {
    await api.toggleCameraRecord(row.id, val)
    ElMessage.success(`摄像头 [${row.name}] 录像已${val ? '开启' : '关闭'}`)
    loadCameras()
  } catch (e: any) {
    row.record_enabled = !val
    ElMessage.error(e.message)
  }
}

const handleBatchRecord = async (enabled: boolean) => {
  try {
    await api.batchRecord(selectedIds.value, enabled)
    ElMessage.success(`已批量${enabled ? '开启' : '停止'} ${selectedIds.value.length} 台摄像头的录像`)
    loadCameras()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const openBatchStorageDialog = () => {
  if (storages.value.length > 0) {
    targetBatchStorageId.value = storages.value[0].id
  }
  batchStorageVisible.value = true
}

const confirmBatchStorage = async () => {
  if (!targetBatchStorageId.value) return
  try {
    await api.batchStorage(selectedIds.value, targetBatchStorageId.value)
    ElMessage.success('批量修改录像存储位置成功')
    batchStorageVisible.value = false
    loadCameras()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const openAddDialog = () => {
  isEdit.value = false
  currentEditId.value = null
  currentDeviceDetails.value = null
  camForm.value = {
    name: '',
    brand: 'hikvision',
    ip: '',
    rtsp_port: 554,
    http_port: 80,
    username: 'admin',
    password: '',
    main_stream_url: '',
    sub_stream_url: '',
    network_interface: '',
    subnet: '',
    group: '默认分组',
    record_enabled: false,
    storage_id: storages.value[0]?.id || 1,
  }
  dialogVisible.value = true
}

const editCamera = async (row: any) => {
  isEdit.value = true
  currentEditId.value = row.id
  currentDeviceDetails.value = { ...row }
  camForm.value = {
    name: row.name,
    brand: row.brand || 'hikvision',
    ip: row.ip,
    rtsp_port: row.rtsp_port || 554,
    http_port: row.http_port || 80,
    username: row.username,
    password: '',
    main_stream_url: row.main_stream_url || '',
    sub_stream_url: row.sub_stream_url || '',
    network_interface: row.network_interface,
    subnet: row.subnet,
    group: row.group,
    record_enabled: row.record_enabled,
    storage_id: row.storage_id,
  }
  dialogVisible.value = true

  // 异步获取后台存储的最新真实参数详情，确保弹窗展示的数据 100% 准确
  try {
    const res: any = await api.getCamera(row.id)
    if (res.code === 0 && res.data) {
      currentDeviceDetails.value = res.data
      camForm.value.brand = res.data.brand || camForm.value.brand
      camForm.value.rtsp_port = res.data.rtsp_port || camForm.value.rtsp_port
      camForm.value.http_port = res.data.http_port || camForm.value.http_port
      camForm.value.name = res.data.name || camForm.value.name
      camForm.value.ip = res.data.ip || camForm.value.ip
      camForm.value.username = res.data.username || camForm.value.username
      camForm.value.main_stream_url = res.data.main_stream_url || camForm.value.main_stream_url
      camForm.value.sub_stream_url = res.data.sub_stream_url || camForm.value.sub_stream_url
      camForm.value.network_interface = res.data.network_interface
      camForm.value.subnet = res.data.subnet
      camForm.value.group = res.data.group
      camForm.value.record_enabled = res.data.record_enabled
      camForm.value.storage_id = res.data.storage_id
    }
  } catch (e) {
    console.error('获取摄像头详情失败:', e)
  }
}

const onBrandChange = () => {
  if (camForm.value.ip) {
    resetStreamURLs()
  }
}

const resetStreamURLs = () => {
  const ip = camForm.value.ip || '192.168.0.x'
  const port = camForm.value.rtsp_port || 554
  const portStr = port !== 554 ? `:${port}` : ''
  const u = camForm.value.username ? `${camForm.value.username}:${camForm.value.password || 'password'}@` : ''
  const brand = camForm.value.brand || 'hikvision'

  switch (brand) {
    case 'onvif':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/onvif-media/media.amp?profile=profile_1`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/onvif-media/media.amp?profile=profile_2`
      break
    case 'rtsp':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/live/ch0`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/live/ch1`
      break
    case 'acti':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/track1`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/track2`
      break
    case 'arecont':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/h264.sdp`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/h264_sub.sdp`
      break
    case 'axis':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/axis-media/media.amp`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/axis-media/media.amp?videocodec=h264&resolution=640x360`
      break
    case 'bosch':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/rtsp_tunnel?h264=1`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/rtsp_tunnel?h264=2`
      break
    case 'brickcom':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/channel1`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/channel2`
      break
    case 'canon':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/live/camera?camera_id=1`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/live/camera?camera_id=1&sub=1`
      break
    case 'hunt':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/live`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/sub`
      break
    case 'panasonic':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/MediaInput/h264/stream_1`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/MediaInput/h264/stream_2`
      break
    case 'pelco':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/stream1`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/stream2`
      break
    case 'samsung':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/profile2/media.smp`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/profile3/media.smp`
      break
    case 'sanyo':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/Live`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/Live_Sub`
      break
    case 'sony':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/media/video1`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/media/video2`
      break
    case 'vivotek':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/live.sdp`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/live2.sdp`
      break
    case 'zavio':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/video.mp4`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/video2.mp4`
      break
    case 'jovision':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/live0.264`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/live1.264`
      break
    case 'dahua':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/cam/realmonitor?channel=1&subtype=0`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/cam/realmonitor?channel=1&subtype=1`
      break
    case 'tplink':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/stream1`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/stream2`
      break
    case 'xiongmai':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/live/ch0`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/live/ch1`
      break
    case 'uniview':
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/media/video1`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/media/video2`
      break
    case 'hikvision':
    default:
      camForm.value.main_stream_url = `rtsp://${u}${ip}${portStr}/Streaming/Channels/101`
      camForm.value.sub_stream_url = `rtsp://${u}${ip}${portStr}/Streaming/Channels/102`
      break
  }
  ElMessage.success('已根据所选接入协议规范重新生成推荐码流地址')
}

const getBrandLabel = (brand?: string) => {
  if (!brand) return '通用 RTSP'
  switch (brand.toLowerCase()) {
    case 'hikvision': return '海康威视 (HIKVISION)'
    case 'onvif': return 'ONVIF (2.5标准)'
    case 'rtsp': return '标准 RTSP'
    case 'acti': return 'ACTi (台湾安讯士)'
    case 'arecont': return 'ARECONT Vision'
    case 'axis': return '安讯士 (AXIS)'
    case 'bosch': return '博世 (BOSCH)'
    case 'brickcom': return '金磚通訊 (BRICKCOM)'
    case 'canon': return '佳能 (CANON)'
    case 'hunt': return '汉特 (HUNT)'
    case 'panasonic': return '松下 (PANASONIC)'
    case 'pelco': return '派尔高 (PELCO)'
    case 'samsung': return '三星 (SAMSUNG)'
    case 'sanyo': return '三洋 (SANYO)'
    case 'sony': return '索尼 (SONY)'
    case 'vivotek': return '晶睿 (VIVOTEK)'
    case 'zavio': return '宏视 (ZAVIO)'
    case 'jovision': return '中维世纪 (Jovision)'
    case 'dahua': return '大华股份 (Dahua)'
    case 'tplink': return 'TP-Link'
    case 'xiongmai': return '雄迈技术 (XM)'
    case 'uniview': return '宇视科技 (Uniview)'
    case 'custom': return '自定义码流'
    default: return brand.toUpperCase()
  }
}

const getBrandTagType = (brand?: string) => {
  if (!brand) return 'info'
  switch (brand.toLowerCase()) {
    case 'hikvision': return 'danger'
    case 'onvif': return 'success'
    case 'rtsp': return 'primary'
    case 'axis': return 'warning'
    case 'pelco': return 'danger'
    case 'bosch': return 'primary'
    case 'sony': return 'success'
    case 'panasonic': return 'primary'
    case 'samsung': return 'warning'
    case 'vivotek': return 'success'
    case 'dahua': return 'warning'
    case 'jovision': return 'primary'
    case 'tplink': return 'success'
    default: return 'info'
  }
}

const syncRealParameters = async () => {
  if (!currentEditId.value) return
  refreshingRealParams.value = true
  try {
    const res: any = await api.refreshCamera(currentEditId.value)
    if (res.code === 0 && res.data) {
      currentDeviceDetails.value = res.data
      if (res.data.brand) {
        camForm.value.brand = res.data.brand
      }
      if (res.data.main_stream_url) {
        camForm.value.main_stream_url = res.data.main_stream_url
      }
      if (res.data.sub_stream_url) {
        camForm.value.sub_stream_url = res.data.sub_stream_url
      }
      if (res.data.rtsp_port > 0) {
        camForm.value.rtsp_port = res.data.rtsp_port
      }
      if (res.data.http_port > 0) {
        camForm.value.http_port = res.data.http_port
      }
      ElMessage.success('已成功从摄像头同步真实硬件与码流参数！')
      loadCameras()
    } else {
      ElMessage.warning(`同步异常: ${res.message || '摄像头未能响应'}`)
    }
  } catch (e: any) {
    ElMessage.error(e.message || '同步失败')
  } finally {
    refreshingRealParams.value = false
  }
}

const testCurrentForm = async () => {
  testLoading.value = true
  try {
    const res: any = await api.testCamera(camForm.value)
    if (res.code === 0 && res.data) {
      ElMessage.success(`连通成功！检测到型号: ${res.data?.model || '海康IPC'}, 编码: ${res.data?.video_codec || 'H.264'}`)
      if (res.data.rtsp_port > 0) {
        camForm.value.rtsp_port = res.data.rtsp_port
      }
      if (res.data.http_port > 0) {
        camForm.value.http_port = res.data.http_port
      }
      if (currentDeviceDetails.value) {
        currentDeviceDetails.value = {
          ...currentDeviceDetails.value,
          ...res.data,
          is_online: true,
        }
      } else {
        currentDeviceDetails.value = {
          ...res.data,
          is_online: true,
        }
      }
    } else {
      ElMessage.warning(`连通异常: ${res.message}`)
      if (currentDeviceDetails.value) {
        currentDeviceDetails.value.is_online = false
        currentDeviceDetails.value.last_offline_reason = res.message
      }
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    testLoading.value = false
  }
}

const testCamera = async (row: any) => {
  try {
    const res: any = await api.testCamera({ ...row, password: '' })
    if (res.code === 0) {
      ElMessage.success(`摄像头 [${row.name}] 在线正常！`)
    } else {
      ElMessage.warning(`连接异常: ${res.message}`)
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const saveCamera = async () => {
  if (!camForm.value.ip) {
    ElMessage.warning('请输入摄像头 IP 地址')
    return
  }
  saveLoading.value = true
  try {
    if (isEdit.value && currentEditId.value) {
      await api.updateCamera(currentEditId.value, camForm.value)
      ElMessage.success('更新摄像头配置成功')
    } else {
      await api.addCamera(camForm.value)
      ElMessage.success('添加摄像头成功')
    }
    dialogVisible.value = false
    loadCameras()
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    saveLoading.value = false
  }
}

const deleteCamera = async (id: number) => {
  try {
    await api.deleteCamera(id)
    ElMessage.success('删除成功')
    loadCameras()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const loadSubnets = async () => {
  try {
    const res: any = await api.getLocalSubnets()
    if (res.code === 0 && res.data && res.data.length > 0) {
      localSubnets.value = res.data
      const lines = res.data.map((s: any) => s.subnet)
      scanSubnetsInput.value = lines.join('\n')
    }
  } catch (e) {
    console.error('获取网段列表失败', e)
  }
}

const resetToLocalSubnets = () => {
  if (localSubnets.value.length > 0) {
    scanSubnetsInput.value = localSubnets.value.map((s: any) => s.subnet).join('\n')
  }
}

const openScanDialog = async () => {
  discoveredDevices.value = []
  selectedDiscovered.value = []
  scanDialogVisible.value = true
  await loadSubnets()
}

const startScan = async () => {
  let subnets: string[] = []
  if (scanMode.value === 'all') {
    subnets = localSubnets.value.map((s: any) => s.subnet)
    if (subnets.length === 0) {
      subnets = ['all']
    }
  } else {
    subnets = scanSubnetsInput.value
      .split('\n')
      .map((s) => s.trim())
      .filter((s) => s.length > 0)
  }

  scanning.value = true
  try {
    const res: any = await api.scanDevices({
      subnets,
      use_multicast: scanUseMulticast.value,
    })
    if (res.code === 0) {
      discoveredDevices.value = res.data.map((d: any) => ({
        ...d,
        rtsp_port: d.rtsp_port || d.port || 554,
        http_port: d.http_port || 80,
        username: batchUsername.value || 'admin',
        password: batchPassword.value || '',
        auth_status: '',
        auth_msg: '',
        testing: false,
      }))
      if (res.data.length === 0) {
        ElMessage.info('未在指定网段中扫描到开放端口的摄像头')
      } else {
        ElMessage.success(`探测完成，成功发现 ${res.data.length} 台设备！`)
      }
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    scanning.value = false
  }
}

const handleDiscoveredSelect = (selection: any[]) => {
  selectedDiscovered.value = selection
}

const applyBatchCredentials = () => {
  if (!batchPassword.value) {
    ElMessage.warning('请输入统一密码后再执行应用')
    return
  }
  for (const dev of discoveredDevices.value) {
    if (batchUsername.value) dev.username = batchUsername.value
    dev.password = batchPassword.value
    dev.auth_status = ''
  }
  ElMessage.success(`已为所有 ${discoveredDevices.value.length} 台探测设备填充访问凭据`)
}

const applyBatchPortsToDiscovered = () => {
  if (!batchRTSPPort.value && !batchHTTPPort.value) {
    ElMessage.warning('请至少输入统一 RTSP 端口或 HTTP 端口')
    return
  }
  for (const dev of discoveredDevices.value) {
    if (batchRTSPPort.value) dev.rtsp_port = batchRTSPPort.value
    if (batchHTTPPort.value) dev.http_port = batchHTTPPort.value
  }
  ElMessage.success(`已为所有 ${discoveredDevices.value.length} 台探测设备填充网络端口`)
}

const testSingleDiscovered = async (row: any) => {
  row.testing = true
  row.auth_status = ''
  try {
    const res: any = await api.testCamera({
      ip: row.ip,
      rtsp_port: row.rtsp_port || row.port || 554,
      http_port: row.http_port || 80,
      username: row.username || 'admin',
      password: row.password || '',
      brand: row.brand || 'hikvision',
    })
    if (res.code === 0) {
      row.auth_status = 'success'
      if (res.data?.model) {
        row.model = res.data.model
      }
      ElMessage.success(`${row.ip} 连通与密码验证通过！`)
    } else {
      row.auth_status = 'failed'
      row.auth_msg = res.message || '密码错误或鉴权失败'
      ElMessage.warning(`${row.ip} 验证失败: ${row.auth_msg}`)
    }
  } catch (e: any) {
    row.auth_status = 'failed'
    row.auth_msg = e.message
    ElMessage.error(`${row.ip} 验证异常: ${e.message}`)
  } finally {
    row.testing = false
  }
}

const testAllDiscoveredPasswords = async () => {
  const targetList = selectedDiscovered.value.length > 0 ? selectedDiscovered.value : discoveredDevices.value
  const toTest = targetList.filter((d: any) => d.password)
  if (toTest.length === 0) {
    ElMessage.warning('请先输入密码后再执行验证')
    return
  }
  batchTesting.value = true
  let successCount = 0
  let failCount = 0
  for (const dev of toTest) {
    dev.testing = true
    try {
      const res: any = await api.testCamera({
        ip: dev.ip,
        rtsp_port: dev.rtsp_port || dev.port || 554,
        http_port: dev.http_port || 80,
        username: dev.username || 'admin',
        password: dev.password || '',
        brand: dev.brand || 'hikvision',
      })
      if (res.code === 0) {
        dev.auth_status = 'success'
        if (res.data?.model) dev.model = res.data.model
        successCount++
      } else {
        dev.auth_status = 'failed'
        dev.auth_msg = res.message || '密码错误'
        failCount++
      }
    } catch (e: any) {
      dev.auth_status = 'failed'
      dev.auth_msg = e.message
      failCount++
    } finally {
      dev.testing = false
    }
  }
  batchTesting.value = false
  ElMessage.info(`批量验证完成: ${successCount} 台通过，${failCount} 台失败`)
}

const importDiscovered = async () => {
  let successCount = 0
  for (const dev of selectedDiscovered.value) {
    try {
      const brandLabel = getBrandLabel(dev.brand || 'hikvision')
      await api.addCamera({
        name: `${brandLabel}-${dev.ip.split('.').slice(-2).join('.')}`,
        ip: dev.ip,
        subnet: dev.subnet || '',
        rtsp_port: dev.rtsp_port || dev.port || 554,
        http_port: dev.http_port || 80,
        username: dev.username || 'admin',
        password: dev.password || '',
        brand: dev.brand || 'hikvision',
        model: dev.model || '',
        storage_id: storages.value[0]?.id || 1,
      })
      successCount++
    } catch (e) {
      console.error(e)
    }
  }
  ElMessage.success(`已成功导入 ${successCount} 台摄像头！`)
  scanDialogVisible.value = false
  loadCameras()
}

// 批量修改密码
const openBatchPasswordDialog = () => {
  if (selectedIds.value.length === 0) {
    ElMessage.warning('请先勾选需要设置密码的摄像头')
    return
  }
  batchPassForm.value = {
    username: 'admin',
    password: '',
  }
  batchPasswordVisible.value = true
}

const openSinglePasswordDialog = (camera: any) => {
  selectedIds.value = [camera.id]
  batchPassForm.value = {
    username: camera.username || 'admin',
    password: '',
  }
  batchPasswordVisible.value = true
}

const confirmBatchPassword = async () => {
  if (!batchPassForm.value.password) {
    ElMessage.warning('请输入访问密码')
    return
  }
  batchPassLoading.value = true
  try {
    const res: any = await api.batchPassword(selectedIds.value, {
      username: batchPassForm.value.username,
      password: batchPassForm.value.password,
    })
    if (res.code === 0) {
      ElMessage.success(`成功为 ${selectedIds.value.length} 台设备更新密码并同步连接！`)
      batchPasswordVisible.value = false
      loadCameras()
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    batchPassLoading.value = false
  }
}

// 批量修改现有摄像头端口
const openBatchPortDialog = () => {
  if (selectedIds.value.length === 0) {
    ElMessage.warning('请先勾选需要修改端口的摄像头')
    return
  }
  batchPortForm.value = {
    updateRTSP: true,
    rtsp_port: 554,
    updateHTTP: false,
    http_port: 80,
  }
  batchPortVisible.value = true
}

const confirmBatchPort = async () => {
  if (!batchPortForm.value.updateRTSP && !batchPortForm.value.updateHTTP) {
    ElMessage.warning('请至少勾选修改 RTSP 端口或 HTTP 端口之一')
    return
  }
  batchPortLoading.value = true
  try {
    const payload: any = {}
    if (batchPortForm.value.updateRTSP && batchPortForm.value.rtsp_port) {
      payload.rtsp_port = batchPortForm.value.rtsp_port
    }
    if (batchPortForm.value.updateHTTP && batchPortForm.value.http_port) {
      payload.http_port = batchPortForm.value.http_port
    }
    const res: any = await api.batchPorts(selectedIds.value, payload)
    if (res.code === 0) {
      ElMessage.success(`成功为 ${selectedIds.value.length} 台设备更新端口并刷新流媒体！`)
      batchPortVisible.value = false
      loadCameras()
    }
  } catch (e: any) {
    ElMessage.error(e.message)
  } finally {
    batchPortLoading.value = false
  }
}

onMounted(async () => {
  try {
    const sRes: any = await api.getSystemStats()
    if (sRes.data?.network_interfaces?.length > 0) {
      availableNICs.value = sRes.data.network_interfaces
    }
    const subRes: any = await api.getSubnets()
    if (subRes.data?.length > 0) {
      scanSubnetsInput.value = subRes.data.map((s: any) => s.subnet).filter(Boolean).join('\n')
    }
  } catch (e) {}
  window.addEventListener('resize', updateIsMobile)
  loadCameras()
  loadStorages()
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', updateIsMobile)
})
</script>

<style scoped>
.action-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background-color: var(--panel-bg);
  padding: 10px 16px;
  border-radius: 6px;
  flex-wrap: wrap;
  gap: 10px;
}

.action-left {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.action-left :deep(.el-button + .el-button) {
  margin-left: 0;
}

.action-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.search-input {
  width: 240px;
}

.mt-12 {
  margin-top: 12px;
}

.ml-auto {
  margin-left: auto;
}

.table-card {
  border-radius: 6px;
}

.status-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.status-dot.online {
  background-color: #10b981;
  box-shadow: 0 0 6px #10b981;
}

.status-dot.offline {
  background-color: #ef4444;
}

.cam-name {
  font-weight: 500;
  color: var(--text-main);
}

.cam-sub {
  font-size: 11px;
  color: var(--text-muted);
}

.cam-ip {
  color: #60a5fa;
  font-family: monospace;
}

.iface-tag, .subnet-tag {
  font-size: 10px;
  color: var(--text-muted);
}

.codec-tag {
  font-size: 11px;
  color: #a78bfa;
}

.scan-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.detected-subnets {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.text-gray {
  color: var(--text-muted);
  font-size: 13px;
}

.scan-action {
  display: flex;
  justify-content: center;
}

.batch-auth-panel {
  background: var(--card-inner-bg);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  padding: 10px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.auth-panel-controls {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.control-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-main);
}

.control-sublabel {
  font-size: 12px;
  color: var(--text-muted);
}

.http-port-tag {
  font-size: 11px;
  color: #38bdf8;
  background: rgba(56, 189, 248, 0.12);
  border: 1px solid rgba(56, 189, 248, 0.25);
  padding: 1px 5px;
  border-radius: 3px;
  line-height: 1.2;
}

.auth-tip {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.4;
}

/* 真实参数面板样式 */
.real-params-box {
  background: var(--card-inner-bg);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  padding: 12px 14px;
  margin-bottom: 16px;
}

.box-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  flex-wrap: wrap;
  gap: 8px;
}

.box-title {
  display: flex;
  align-items: center;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-main);
  flex-wrap: wrap;
  gap: 4px;
}

.title-text {
  margin-right: 4px;
}

.status-badge {
  display: inline-flex;
  align-items: center;
  padding: 2px 7px;
  font-size: 11px;
  border-radius: 4px;
}

.status-badge .dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  margin-right: 5px;
}

.status-badge.online {
  background: rgba(16, 185, 129, 0.15);
  color: #10b981;
}

.status-badge.online .dot {
  background: #10b981;
  box-shadow: 0 0 5px #10b981;
}

.status-badge.offline {
  background: rgba(239, 68, 68, 0.15);
  color: #ef4444;
}

.status-badge.offline .dot {
  background: #ef4444;
}

.params-table {
  background: transparent;
}

.params-table :deep(.el-descriptions__label) {
  background: var(--panel-header) !important;
  color: var(--text-muted) !important;
  font-weight: 500;
}

.params-table :deep(.el-descriptions__content) {
  background: var(--card-inner-bg) !important;
  color: var(--text-main) !important;
}

.param-val.highlight {
  color: #38bdf8;
  font-weight: 600;
}

.serial-code {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
  background: var(--panel-header);
  padding: 2px 6px;
  border-radius: 4px;
  color: var(--text-main);
  word-break: break-all;
}

.url-badge {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 11px;
  color: #60a5fa;
  word-break: break-all;
  display: block;
}

.res-text {
  font-weight: 600;
  color: var(--text-main);
}

.fps-text {
  font-size: 11px;
  color: var(--text-muted);
}

.offline-reason-text {
  color: #f87171;
  font-size: 11px;
}

/* ── 移动端卡片列表与响应式 ── */
.mobile-cam-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.mobile-select-bar {
  background-color: var(--panel-bg);
  border: 1px solid var(--border-color);
  border-radius: 6px;
  padding: 6px 12px;
  display: flex;
  align-items: center;
}

.mobile-cam-card {
  background-color: var(--panel-bg);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  padding: 12px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  transition: border-color 0.2s;
}

.mobile-cam-card.selected {
  border-color: #3b82f6;
}

.m-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
}

.m-header-left {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  cursor: pointer;
}

.m-header-left .cam-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
}

.m-header-right {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.m-card-body {
  background-color: #0f172a;
  border: 1px solid #1e293b;
  border-radius: 6px;
  padding: 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
}

.m-info-row {
  display: flex;
  align-items: center;
  gap: 4px;
}

.m-label {
  color: #64748b;
  flex-shrink: 0;
}

.m-val {
  color: #cbd5e1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.m-card-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-top: 4px;
  border-top: 1px solid #1e293b;
}

.m-rec-switch {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #94a3b8;
}

.m-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.mobile-empty {
  text-align: center;
  padding: 40px 16px;
  color: #64748b;
  font-size: 13px;
  background-color: var(--panel-bg);
  border-radius: 8px;
}

@media (max-width: 768px) {
  .action-bar {
    padding: 10px 12px;
  }

  .action-divider {
    display: none;
  }

  .action-right {
    width: 100%;
  }

  .search-input {
    flex: 1;
    width: auto;
  }
}
</style>

