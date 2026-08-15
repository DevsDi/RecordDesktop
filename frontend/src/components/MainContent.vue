<script setup lang="ts">
/**
 * 主内容组件 - 紧凑布局设计
 * 单栏标签页布局，去掉左侧菜单，所有功能通过 Tabs 切换
 */

import { ref, onMounted } from 'vue'
import {
  NButton,
  NTag,
  NTooltip,
  useMessage
} from 'naive-ui'
import { useSettingsStore } from '../stores/settings'
import { GetHotkeyRegistrationErrors, ClearHotkeyRegistrationErrors, GetAutoRecordingConfig, MinimiseWindow } from '../../wailsjs/go/main/App'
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

// ==================== 工具函数 ====================

/**
 * 截断路径显示（中间截断，最多显示指定字符数）
 * @param path - 完整路径
 * @param maxLength - 最大显示字符数（默认22，适配330px扁平窗口）
 * @returns 截断后的路径字符串
 */
function truncatePath(path: string, maxLength: number = 22): string {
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

// ==================== 录制控制方法 ====================

/**
 * 开始录制
 */
async function handleStartRecording() {
  isRecordingLoading.value = true
  try {
    await settingsStore.startRecording()
    message.success('录制已开始，窗口已最小化')
    await MinimiseWindow()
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
    <!-- ==================== 第1行：顶部栏 ==================== -->
    <header class="top-bar">
      <span class="app-title">🎬 录屏助手</span>
      <span class="hotkey-hint">
        {{ settingsStore.hotkeySettings.startStop }}:录制 {{ settingsStore.hotkeySettings.pauseResume }}:暂停
      </span>
      <n-tag
        :type="getRecordingStateType(settingsStore.recordingState)"
        size="small"
        round
      >
        {{ getRecordingStateText(settingsStore.recordingState) }}
      </n-tag>
    </header>

    <!-- ==================== 第2行：主操作区 ==================== -->
    <div class="main-actions">
      <!-- 录制中/暂停时：实时信息 + 控制按钮（同一行） -->
      <template v-if="settingsStore.isRecording">
        <div class="info-items">
          <!-- 录制时长 -->
          <div class="info-item">
            <span class="info-label">时长</span>
            <span class="info-value">
              <span class="recording-pulse-dot"></span>
              {{ settingsStore.formattedRecordingDuration }}
            </span>
          </div>
          <!-- 帧率 -->
          <div class="info-item">
            <span class="info-label">帧率</span>
            <span class="info-value">{{ Math.round(settingsStore.recordingInfo.fps) }}</span>
          </div>
        </div>
        <!-- 控制按钮 -->
        <div class="action-buttons">
          <n-button
            v-if="settingsStore.canPauseRecording"
            size="small"
            type="warning"
            :loading="isRecordingLoading"
            @click="handlePauseRecording"
          >
            暂停
          </n-button>
          <n-button
            v-if="settingsStore.canResumeRecording"
            size="small"
            type="success"
            :loading="isRecordingLoading"
            @click="handleResumeRecording"
          >
            恢复
          </n-button>
          <n-button
            v-if="settingsStore.canStopRecording"
            size="small"
            type="error"
            :loading="isRecordingLoading"
            class="recording-btn-pulse"
            @click="handleStopRecording"
          >
            停止
          </n-button>
        </div>
      </template>

      <!-- 空闲时：选择路径按钮 + 路径文本 + 开始（同一行） -->
      <template v-else>
        <n-button
          size="small"
          type="info"
          @click="settingsStore.selectOutputFolder()"
        >
          路径
        </n-button>
        <div class="path-text-wrapper">
          <!-- 路径为空时显示灰色提示 -->
          <span v-if="!settingsStore.outputSettings.outputDir" class="path-empty">
            未选择保存路径
          </span>
          <!-- 路径非空时，tooltip 显示完整路径，页面截断显示 -->
          <n-tooltip v-else trigger="hover" placement="top">
            <template #trigger>
              <span class="path-text">{{ truncatePath(settingsStore.outputSettings.outputDir) }}</span>
            </template>
            {{ settingsStore.outputSettings.outputDir }}
          </n-tooltip>
        </div>
        <n-button
          v-if="settingsStore.canStartRecording"
          type="success"
          size="small"
          :loading="isRecordingLoading"
          class="start-recording-btn"
          @click="handleStartRecording"
        >
          开始
        </n-button>
      </template>
    </div>

    <!-- ==================== 第3行：底部状态栏 ==================== -->
    <footer class="status-bar">
      <span class="status-right">
        <template v-if="autoConfig">
          {{ autoConfig.width }}x{{ autoConfig.height }} {{ autoConfig.fps }}fps · {{ getEncoderDisplayName(autoConfig.encoder) }} · {{ autoConfig.bitrate }}
        </template>
        <template v-else>
          {{ settingsStore.videoSettings.width }}x{{ settingsStore.videoSettings.height }} {{ settingsStore.recordingSettings.frameRate }}fps
        </template>
        · v1.0.0
      </span>
    </footer>
  </div>
</template>

<style scoped>
/* ==================== 整体布局 ==================== */
.main-layout {
  position: relative;
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  background: var(--n-color, #fff);
  color: var(--n-text-color-1, #333);
}

/* ==================== 第1行：顶部栏（24px） ==================== */
.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 12px;
  height: 24px;
  min-height: 24px;
  border-bottom: 1px solid var(--n-border-color, #efeff5);
  background: var(--n-color, #fff);
  flex-shrink: 0;
}

.app-title {
  font-size: 13px;
  font-weight: 700;
  letter-spacing: 0.5px;
  color: var(--n-text-color-1, #333);
}

/* ==================== 第2行：主操作区（flex:1，垂直居中） ==================== */
.main-actions {
  flex: 1;
  min-height: 0;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 12px;
}

/* 空闲：路径文本区域 */
/* flex: 0 1 auto —— 不吸收剩余空间，短路径时按钮紧跟文本靠左；
   保留 flex-shrink: 1 + min-width: 0，长路径时路径可收缩触发省略号，按钮不出界 */
.path-text-wrapper {
  flex: 0 1 auto;
  min-width: 0;
  display: flex;
  align-items: center;
}

.path-empty {
  width: 100%;
  font-size: 11px;
  color: var(--n-text-color-3, #999);
  font-style: italic;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  min-width: 0;
}

.path-text {
  flex: 1;
  min-width: 0;
  font-size: 11px;
  font-weight: 500;
  color: var(--n-text-color-1, #333);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 录制中：信息项（横向排列） */
.info-items {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 2px;
}

.info-item {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 2px;
  white-space: nowrap;
}

.info-label {
  font-size: 11px;
  color: var(--n-text-color-3, #999);
}

.info-value {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  font-weight: 600;
  font-family: monospace;
  color: var(--n-text-color-1, #333);
  white-space: nowrap;
}

/* 控制按钮组 */
.action-buttons {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

/* 按钮字体 12px */
.main-actions :deep(.n-button) {
  font-size: 12px;
}

/* 开始按钮：绿色，宽度内容自适应（"开始"两字 + 按钮内边距），不浪费空间
   margin-left: auto —— 吸收剩余空间，将按钮锚定到最右，
   与录制态「暂停/停止」按钮位置对称；路径文本仍靠左并支持省略号收缩 */
.start-recording-btn {
  width: auto;
  flex-shrink: 0;
  margin-left: auto;
}

/* ==================== 第3行：底部状态栏（20px） ==================== */
.status-bar {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  padding: 0 12px;
  height: 20px;
  min-height: 20px;
  border-top: 1px solid var(--n-border-color, #efeff5);
  background: var(--n-color, #fff);
  flex-shrink: 0;
}

.hotkey-hint {
  font-size: 10px;
  color: var(--n-text-color-3, #999);
  white-space: nowrap;
  margin: 0 8px;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}

.status-right {
  flex-shrink: 0;
  white-space: nowrap;
  font-size: 10px;
  color: var(--n-text-color-3, #999);
}

/* ==================== 动画效果 ==================== */

/* 录制中红色脉冲圆点动画 */
.recording-pulse-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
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
