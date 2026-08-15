<script setup lang="ts">
/**
 * 主内容组件 - 紧凑布局设计
 * 单栏标签页布局，去掉左侧菜单，所有功能通过 Tabs 切换
 */

import { ref, onMounted, watch } from 'vue'
import {
  NButton,
  NText,
  NTag,
  NTooltip,
  NAlert,
  NSpace,
  useMessage
} from 'naive-ui'
import { useSettingsStore } from '../stores/settings'
import { OpenFile, OpenFolder, GetHotkeyRegistrationErrors, ClearHotkeyRegistrationErrors, GetAutoRecordingConfig, MinimiseWindow } from '../../wailsjs/go/main/App'
import { formatFileSize } from '../utils/format'
import { EventsOn } from '../../wailsjs/runtime/runtime'

const settingsStore = useSettingsStore()
const message = useMessage()

// 自动检测的录制配置信息（后端检测硬件后返回的最高质量配置）
const autoConfig = ref<{
  width: number
  height: number
  fps: number
  encoder: string
  bitrate: string
} | null>(null)

// 录制操作加载状态
const isRecordingLoading = ref(false)
// 面板显示状态（通过热键切换）
const isPanelVisible = ref(true)

// ==================== 录制完成提示状态 ====================

/** 是否显示录制完成提示 */
const showCompletionAlert = ref(false)
/** 最近完成的录制文件信息 */
const lastCompletedFile = ref<{
  fileName: string
  filePath: string
  fileSize: number
  duration: string
} | null>(null)

// ==================== 工具函数 ====================

/**
 * 截断路径显示（中间截断，最多显示指定字符数）
 * @param path - 完整路径
 * @param maxLength - 最大显示字符数（默认20，适配360px窄窗口）
 * @returns 截断后的路径字符串
 */
function truncatePath(path: string, maxLength: number = 20): string {
  if (!path || path.length <= maxLength) return path
  const prefixLen = Math.floor((maxLength - 3) / 2)
  const suffixLen = maxLength - 3 - prefixLen
  return path.slice(0, prefixLen) + '...' + path.slice(path.length - suffixLen)
}

/**
 * 获取录制状态中文文本
 * @param state - 录制状态标识
 * @returns 中文状态文本
 */
function getRecordingStateText(state: string): string {
  const stateMap: Record<string, string> = {
    idle: '空闲',
    recording: '录制中',
    paused: '已暂停',
    stopping: '停止中'
  }
  return stateMap[state] || '未知'
}

/**
 * 获取录制状态对应的标签类型
 * @param state - 录制状态标识
 * @returns naive-ui Tag 组件的 type 值
 */
function getRecordingStateType(state: string): 'success' | 'warning' | 'error' | 'info' | 'default' {
  const typeMap: Record<string, 'success' | 'warning' | 'error' | 'info' | 'default'> = {
    idle: 'default',
    recording: 'success',
    paused: 'warning',
    stopping: 'info'
  }
  return typeMap[state] || 'default'
}

/**
 * 获取编码器显示名称（将 FFmpeg 编码器标识转换为中文友好名称）
 * @param encoder - FFmpeg 编码器标识（如 'h264_nvenc'）
 * @returns 编码器中文显示名称
 */
function getEncoderDisplayName(encoder: string): string {
  const map: Record<string, string> = {
    'h264_nvenc': 'H.264 (NVENC)',
    'hevc_nvenc': 'H.265 (NVENC)',
    'h264_qsv': 'H.264 (QSV)',
    'h264_amf': 'H.264 (AMF)',
    'libx264': 'H.264 (软件)'
  }
  return map[encoder] || encoder
}

// ==================== 录制状态监听 ====================

/**
 * 监听录制状态变化，当录制完成时（从录制中/暂停变为idle）记录完成信息
 */
watch(
  () => settingsStore.recordingState,
  (newState, oldState) => {
    if (newState === 'idle' && oldState !== 'idle' && oldState !== undefined) {
      if (settingsStore.recordingHistory.length > 0) {
        const latest = settingsStore.recordingHistory[0]
        lastCompletedFile.value = {
          fileName: latest.fileName,
          filePath: latest.filePath,
          fileSize: latest.fileSize,
          duration: latest.duration
        }
        showCompletionAlert.value = true
      }
    }
  }
)

// ==================== 录制控制方法 ====================

/**
 * 开始录制
 */
async function handleStartRecording() {
  isRecordingLoading.value = true
  try {
    await settingsStore.startRecording()
    message.success('录制已开始')
    // 录制成功后最小化窗口（避免录制到应用自身），通过系统托盘控制
    MinimiseWindow()
  } catch (error: any) {
    message.error(`开始录制失败: ${error.message || error}`)
  } finally {
    isRecordingLoading.value = false
  }
}

/**
 * 暂停录制
 */
async function handlePauseRecording() {
  isRecordingLoading.value = true
  try {
    await settingsStore.pauseRecording()
    message.info('录制已暂停')
  } catch (error: any) {
    message.error(`暂停录制失败: ${error.message || error}`)
  } finally {
    isRecordingLoading.value = false
  }
}

/**
 * 恢复录制
 */
async function handleResumeRecording() {
  isRecordingLoading.value = true
  try {
    await settingsStore.resumeRecording()
    message.success('录制已恢复')
  } catch (error: any) {
    message.error(`恢复录制失败: ${error.message || error}`)
  } finally {
    isRecordingLoading.value = false
  }
}

/**
 * 停止录制
 */
async function handleStopRecording() {
  isRecordingLoading.value = true
  try {
    await settingsStore.stopRecording()
    message.success('录制已停止')
  } catch (error: any) {
    message.error(`停止录制失败: ${error.message || error}`)
  } finally {
    isRecordingLoading.value = false
  }
}

// ==================== 录制完成提示方法 ====================

/**
 * 打开最近录制完成的文件
 */
async function handleOpenCompletedFile() {
  if (!lastCompletedFile.value) return
  try {
    await OpenFile(lastCompletedFile.value.filePath)
  } catch (error: any) {
    message.error(`打开文件失败: ${error.message || error}`)
  }
}

/**
 * 打开最近录制完成文件所在的文件夹
 */
async function handleOpenCompletedFolder() {
  if (!lastCompletedFile.value) return
  try {
    const dirPath = lastCompletedFile.value.filePath.replace(/[\\/][^\\/]+$/, '')
    await OpenFolder(dirPath)
  } catch (error: any) {
    message.error(`打开文件夹失败: ${error.message || error}`)
  }
}

/**
 * 关闭录制完成提示
 */
function handleCloseCompletionAlert() {
  showCompletionAlert.value = false
}

/**
 * 打开当前保存路径的文件夹
 */
async function handleOpenOutputFolder() {
  if (!settingsStore.outputSettings.outputDir) return
  try {
    await OpenFolder(settingsStore.outputSettings.outputDir)
  } catch (error: any) {
    message.error(`打开文件夹失败: ${error.message || error}`)
  }
}

// ==================== 生命周期 ====================

onMounted(async () => {
  try {
    await settingsStore.loadSettingsFromBackend()
  } catch (error) {
    console.error('从后端加载设置失败，使用本地设置:', error)
  }

  // 获取自动检测的录制配置信息
  try {
    autoConfig.value = await GetAutoRecordingConfig()
    console.log('[自动检测] 录制配置:', autoConfig.value)
  } catch (error) {
    console.error('获取自动检测配置失败:', error)
  }

  // E-05修复：查询启动时热键注册失败的状态
  // startup() 中 loadAndRegisterHotkeys() 可能在前端挂载前就执行了，
  // 事件可能丢失，因此在前端挂载后主动查询并展示警告
  try {
    const hotkeyErrors = await GetHotkeyRegistrationErrors()
    if (hotkeyErrors && hotkeyErrors.length > 0) {
      for (const err of hotkeyErrors) {
        message.warning(`热键注册失败: ${err.error}`, { duration: 6000 })
      }
      // 查询后清除，避免重复提示
      await ClearHotkeyRegistrationErrors()
    }
  } catch (error) {
    console.error('查询热键注册状态失败:', error)
  }

  // 监听面板显示/隐藏热键事件
  EventsOn('toggle-panel', () => {
    isPanelVisible.value = !isPanelVisible.value
  })
})
</script>

<template>
  <div v-show="isPanelVisible" class="main-layout">
    <!-- ==================== 顶部标题栏 ==================== -->
    <header class="top-bar">
      <!-- 左侧：标题 + 录制状态标签 -->
      <div class="top-bar-left">
        <span class="app-title">🎬 录屏助手</span>
        <n-tag
          :type="getRecordingStateType(settingsStore.recordingState)"
          size="small"
          round
        >
          {{ getRecordingStateText(settingsStore.recordingState) }}
        </n-tag>
      </div>
    </header>

    <!-- ==================== 保存路径栏 ==================== -->
    <div class="path-bar">
      <span class="path-label">保存路径：</span>
      <!-- 路径为空时显示灰色提示 -->
      <span v-if="!settingsStore.outputSettings.outputDir" class="path-empty">
        请选择保存路径
      </span>
      <!-- 路径非空时，tooltip 显示完整路径，页面截断显示 -->
      <n-tooltip v-else trigger="hover" placement="top">
        <template #trigger>
          <span class="path-text">{{ truncatePath(settingsStore.outputSettings.outputDir) }}</span>
        </template>
        {{ settingsStore.outputSettings.outputDir }}
      </n-tooltip>
      <!-- 操作按钮 -->
      <n-button size="small" type="primary" @click="settingsStore.selectOutputFolder()">
        选择
      </n-button>
      <n-button
        v-if="settingsStore.outputSettings.outputDir"
        size="small"
        quaternary
        type="default"
        @click="handleOpenOutputFolder"
      >
        打开
      </n-button>
    </div>

    <!-- ==================== 录制完成提示 ==================== -->
    <n-alert
      v-if="showCompletionAlert && lastCompletedFile"
      title="录制完成"
      type="success"
      :closable="true"
      class="completion-alert"
      @close="handleCloseCompletionAlert"
    >
      <n-space vertical :size="8">
        <n-text>文件名：{{ lastCompletedFile.fileName }}</n-text>
        <n-text depth="3">
          大小：{{ formatFileSize(lastCompletedFile.fileSize) }}　时长：{{ lastCompletedFile.duration }}
        </n-text>
        <n-space :size="8" style="margin-top: 4px">
          <n-button size="small" type="primary" @click="handleOpenCompletedFile">
            打开文件
          </n-button>
          <n-button size="small" type="default" @click="handleOpenCompletedFolder">
            打开文件夹
          </n-button>
        </n-space>
      </n-space>
    </n-alert>

    <!-- ==================== 录制控制面板 ==================== -->
    <div class="recording-panel">
      <!-- 录制中/暂停时：显示实时信息 + 暂停/停止按钮 -->
      <template v-if="settingsStore.isRecording">
        <div class="recording-info-row">
          <!-- 录制时长 -->
          <div class="recording-info-item">
            <span class="info-label">录制时长</span>
            <span class="info-value">
              <span class="recording-pulse-dot"></span>
              {{ settingsStore.formattedRecordingDuration }}
            </span>
          </div>
          <!-- 帧率 -->
          <div class="recording-info-item">
            <span class="info-label">帧率</span>
            <span class="info-value">{{ settingsStore.recordingInfo.fps.toFixed(1) }} FPS</span>
          </div>
          <!-- 码率 -->
          <div class="recording-info-item">
            <span class="info-label">码率</span>
            <span class="info-value">{{ (settingsStore.recordingInfo.bitrate / 1000).toFixed(1) }} Mbps</span>
          </div>
          <!-- 文件大小 -->
          <div class="recording-info-item">
            <span class="info-label">大小</span>
            <span class="info-value">{{ settingsStore.formattedRecordingFileSize }}</span>
          </div>
        </div>
        <!-- 暂停/恢复 + 停止按钮 -->
        <div class="recording-controls-row">
          <n-button
            v-if="settingsStore.canPauseRecording"
            type="warning"
            :loading="isRecordingLoading"
            @click="handlePauseRecording"
          >
            暂停
          </n-button>
          <n-button
            v-if="settingsStore.canResumeRecording"
            type="success"
            :loading="isRecordingLoading"
            @click="handleResumeRecording"
          >
            恢复
          </n-button>
          <n-button
            v-if="settingsStore.canStopRecording"
            type="error"
            :loading="isRecordingLoading"
            class="recording-btn-pulse"
            @click="handleStopRecording"
          >
            停止录制
          </n-button>
        </div>
      </template>

      <!-- 空闲时：显示大号"开始录制"按钮 -->
      <div v-else class="start-recording-section">
        <n-button
          v-if="settingsStore.canStartRecording"
          type="success"
          size="large"
          :loading="isRecordingLoading"
          class="start-recording-btn"
          @click="handleStartRecording"
        >
          开始录制
        </n-button>
      </div>
    </div>

    <!-- ==================== 自动检测信息显示 ==================== -->
    <div class="preset-section" v-if="autoConfig">
      <div class="preset-row">
        <span class="preset-label">自动检测</span>
        <span class="auto-config-text">
          {{ autoConfig.width }}x{{ autoConfig.height }} · {{ autoConfig.fps }}fps · {{ getEncoderDisplayName(autoConfig.encoder) }} · {{ autoConfig.bitrate }}
        </span>
      </div>
    </div>

    <!-- ==================== 底部状态栏 ==================== -->
    <footer class="status-bar">
      <span class="hotkey-hint">
        {{ settingsStore.hotkeySettings.startStop }}:开始/停止 {{ settingsStore.hotkeySettings.pauseResume }}:暂停/恢复
      </span>
      <span class="version-text">v1.0.0</span>
    </footer>
  </div>
</template>

<style scoped>
/* ==================== 整体布局 ==================== */
.main-layout {
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  background: var(--n-color, #fff);
  color: var(--n-text-color-1, #333);
}

/* ==================== 顶部标题栏 ==================== */
.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 12px;
  height: 28px;
  min-height: 28px;
  border-bottom: 1px solid var(--n-border-color, #efeff5);
  background: var(--n-color, #fff);
}

.top-bar-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.app-title {
  font-size: 13px;
  font-weight: 700;
  letter-spacing: 0.5px;
  color: var(--n-text-color-1, #333);
}

.top-bar-right {
  display: flex;
  align-items: center;
}

/* ==================== 保存路径栏 ==================== */
.path-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 2px 10px;
  min-height: 24px;
  border-bottom: 1px solid var(--n-border-color, #efeff5);
  background: var(--n-color, #fff);
}

.path-label {
  font-size: 12px;
  color: var(--n-text-color-3, #999);
  white-space: nowrap;
}

.path-empty {
  font-size: 12px;
  color: var(--n-text-color-3, #999);
  font-style: italic;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.path-text {
  flex: 1;
  font-size: 12px;
  font-weight: 500;
  color: var(--n-text-color-1, #333);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

/* ==================== 录制完成提示 ==================== */
.completion-alert {
  margin: 4px 10px 0;
  flex-shrink: 0;
}

/* ==================== 录制控制面板 ==================== */
/* 录制控制面板 - 占据剩余空间，内容垂直居中 */
.recording-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 4px 10px;
  border-bottom: 1px solid var(--n-border-color, #efeff5);
  background: var(--n-color, #fff);
}

/* 录制中的实时信息行 */
.recording-info-row {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 10px;
}

.recording-info-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  flex: 1;
  min-width: 0;
}

.info-label {
  font-size: 11px;
  color: var(--n-text-color-3, #999);
}

.info-value {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  font-family: monospace;
  color: var(--n-text-color-1, #333);
  white-space: nowrap;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 录制中的控制按钮行 */
.recording-controls-row {
  display: flex;
  justify-content: center;
  gap: 12px;
}

/* 空闲时的开始录制区域 */
.start-recording-section {
  display: flex;
  justify-content: center;
  padding: 8px 0;
}

.start-recording-btn {
  min-width: 120px;
  height: 32px;
  font-size: 13px;
  font-weight: 600;
  border-radius: 8px;
}

/* ==================== 自动检测信息区域 ==================== */
.preset-section {
  padding: 2px 10px;
  border-bottom: 1px solid var(--n-border-color, #efeff5);
  background: var(--n-color, #fff);
  flex-shrink: 0;
}

.preset-row {
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 20px;
}

.preset-label {
  font-size: 10px;
  color: var(--n-text-color-3, #999);
  white-space: nowrap;
}

.auto-config-text {
  flex: 1;
  min-width: 0;
  font-size: 11px;
  font-weight: 500;
  color: var(--n-text-color-1, #333);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ==================== 底部状态栏 ==================== */
.status-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2px 10px;
  min-height: 20px;
  border-top: 1px solid var(--n-border-color, #efeff5);
  background: var(--n-color, #fff);
}

.hotkey-hint {
  flex: 1;
  min-width: 0;
  font-size: 10px;
  color: var(--n-text-color-3, #999);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.version-text {
  flex-shrink: 0;
  white-space: nowrap;
  font-size: 10px;
  color: var(--n-text-color-3, #999);
}

/* ==================== 动画效果 ==================== */

/* 录制中红色脉冲圆点动画 */
.recording-pulse-dot {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background-color: #e53935;
  animation: pulse-dot 1.2s ease-in-out infinite;
  flex-shrink: 0;
}

@keyframes pulse-dot {
  0% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.4;
    transform: scale(0.75);
  }
  100% {
    opacity: 1;
    transform: scale(1);
  }
}

/* 录制中停止按钮红色脉冲动画 */
.recording-btn-pulse {
  animation: btn-pulse 1.5s ease-in-out infinite;
}

@keyframes btn-pulse {
  0% {
    box-shadow: 0 0 0 0 rgba(229, 57, 53, 0.7);
  }
  50% {
    box-shadow: 0 0 12px 4px rgba(229, 57, 53, 0.3);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(229, 57, 53, 0);
  }
}
</style>
