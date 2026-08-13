<script setup lang="ts">
/**
 * 主内容组件 - 紧凑布局设计
 * 单栏标签页布局，去掉左侧菜单，所有功能通过 Tabs 切换
 */

import { ref, onMounted, watch } from 'vue'
import {
  NTabs,
  NTabPane,
  NButton,
  NText,
  NTag,
  NTooltip,
  NAlert,
  NSpace,
  useMessage
} from 'naive-ui'
import { useSettingsStore } from '../stores/settings'
import { OpenFile, OpenFolder } from '../../wailsjs/go/main/App'
import VideoSettings from './VideoSettings.vue'
import AudioSettings from './AudioSettings.vue'
import RegionSelector from './RegionSelector.vue'

const settingsStore = useSettingsStore()
const message = useMessage()

// 当前激活的标签页
const activeTab = ref('video')
// 区域选择器是否显示
const showRegionSelector = ref(false)
// 录制操作加载状态
const isRecordingLoading = ref(false)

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
 * @param maxLength - 最大显示字符数（默认50）
 * @returns 截断后的路径字符串
 */
function truncatePath(path: string, maxLength: number = 50): string {
  if (!path || path.length <= maxLength) return path
  const prefixLen = Math.floor((maxLength - 3) / 2)
  const suffixLen = maxLength - 3 - prefixLen
  return path.slice(0, prefixLen) + '...' + path.slice(path.length - suffixLen)
}

/**
 * 格式化文件大小（字节转可读字符串）
 * @param bytes - 文件大小（字节）
 * @returns 格式化后的文件大小字符串
 */
function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const k = 1024
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + units[i]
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

// ==================== 区域选择方法 ====================

/**
 * 区域选择确认回调
 */
function handleRegionConfirm(_region: { x: number; y: number; width: number; height: number }) {
  showRegionSelector.value = false
}

/**
 * 区域选择取消回调
 */
function handleRegionCancel() {
  showRegionSelector.value = false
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
})
</script>

<template>
  <div class="main-layout">
    <!-- ==================== 顶部标题栏 ==================== -->
    <header class="top-bar">
      <!-- 左侧：标题 + 录制状态标签 -->
      <div class="top-bar-left">
        <span class="app-title">🎬 RecordDesktop</span>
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

    <!-- ==================== 设置标签页 ==================== -->
    <div class="tabs-section">
      <n-tabs v-model:value="activeTab" type="line" animated>
        <!-- 视频设置标签页 -->
        <n-tab-pane name="video" tab="视频设置">
          <div class="tab-content">
            <VideoSettings />
          </div>
        </n-tab-pane>

        <!-- 音频设置标签页 -->
        <n-tab-pane name="audio" tab="音频设置">
          <div class="tab-content">
            <AudioSettings
              :system-audio-enabled="settingsStore.isSystemAudioEnabled"
              :mic-enabled="settingsStore.isMicrophoneEnabled"
              :audio-codec="settingsStore.audioSettings.encoder"
              :audio-bitrate="settingsStore.audioSettings.bitrate"
              :audio-sample-rate="settingsStore.audioSettings.sampleRate"
              :audio-channels="settingsStore.audioSettings.channels"
              @update:system-audio-enabled="settingsStore.toggleSystemAudio()"
              @update:mic-enabled="settingsStore.toggleMicrophone()"
              @update:audio-codec="settingsStore.setAudioEncoder($event)"
              @update:audio-bitrate="settingsStore.setAudioBitrate($event)"
              @update:audio-sample-rate="settingsStore.setSampleRate($event)"
              @update:audio-channels="settingsStore.setChannels($event)"
            />
          </div>
        </n-tab-pane>

        <!-- 区域选择标签页 -->
        <n-tab-pane name="region" tab="区域选择">
          <div class="tab-content region-content">
            <p class="region-hint">点击下方按钮开始选择录制区域</p>
            <n-button type="primary" @click="showRegionSelector = true">
              开始选择区域
            </n-button>
          </div>
        </n-tab-pane>
      </n-tabs>
    </div>

    <!-- ==================== 底部状态栏 ==================== -->
    <footer class="status-bar">
      <span class="hotkey-hint">
        {{ settingsStore.hotkeySettings.startStop }}: 开始/停止　{{ settingsStore.hotkeySettings.pauseResume }}: 暂停/恢复　ESC: 取消选区
      </span>
      <span class="version-text">RecordDesktop v1.0.0</span>
    </footer>
  </div>

  <!-- 区域选择器覆盖层 -->
  <RegionSelector
    :visible="showRegionSelector"
    @region-confirm="handleRegionConfirm"
    @region-cancel="handleRegionCancel"
  />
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
  padding: 0 16px;
  height: 48px;
  min-height: 48px;
  border-bottom: 1px solid var(--n-border-color, #efeff5);
  background: var(--n-color, #fff);
}

.top-bar-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.app-title {
  font-size: 16px;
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
  gap: 8px;
  padding: 8px 16px;
  min-height: 40px;
  border-bottom: 1px solid var(--n-border-color, #efeff5);
  background: var(--n-color, #fff);
}

.path-label {
  font-size: 13px;
  color: var(--n-text-color-3, #999);
  white-space: nowrap;
}

.path-empty {
  font-size: 13px;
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
  font-size: 13px;
  font-weight: 500;
  color: var(--n-text-color-1, #333);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

/* ==================== 录制完成提示 ==================== */
.completion-alert {
  margin: 8px 16px 0;
  flex-shrink: 0;
}

/* ==================== 录制控制面板 ==================== */
.recording-panel {
  padding: 12px 16px;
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
}

.info-label {
  font-size: 11px;
  color: var(--n-text-color-3, #999);
}

.info-value {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 16px;
  font-weight: 600;
  font-family: monospace;
  color: var(--n-text-color-1, #333);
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
  min-width: 200px;
  height: 44px;
  font-size: 16px;
  font-weight: 600;
  border-radius: 8px;
}

/* ==================== 标签页区域 ==================== */
.tabs-section {
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  background: var(--n-color, #fff);
}

.tabs-section :deep(.n-tabs) {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.tabs-section :deep(.n-tabs-nav) {
  padding: 0 16px;
  flex-shrink: 0;
}

.tabs-section :deep(.n-tab-pane) {
  flex: 1;
  overflow: auto;
}

.tab-content {
  padding: 12px 16px;
}

/* 区域选择标签页内容 */
.region-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 16px;
  gap: 16px;
}

.region-hint {
  font-size: 14px;
  color: var(--n-text-color-3, #999);
  margin: 0;
}

/* ==================== 底部状态栏 ==================== */
.status-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 16px;
  min-height: 32px;
  border-top: 1px solid var(--n-border-color, #efeff5);
  background: var(--n-color, #fff);
}

.hotkey-hint {
  font-size: 11px;
  color: var(--n-text-color-3, #999);
}

.version-text {
  font-size: 11px;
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
