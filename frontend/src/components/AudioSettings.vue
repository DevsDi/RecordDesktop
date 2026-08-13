<template>
  <!-- 音频设置面板组件（预设模式） -->
  <div class="audio-settings">
    <n-card title="音频设置" size="small" :bordered="false" class="settings-card">
      <!-- 音频质量预设选择 -->
      <div class="preset-section">
        <div class="preset-row">
          <span class="preset-label">音频质量</span>
          <n-select
            :value="settingsStore.selectedAudioPreset"
            :options="presetSelectOptions"
            placeholder="选择音频质量预设"
            style="width: 240px"
            @update:value="handlePresetChange"
          />
        </div>

        <!-- 预设摘要信息 -->
        <div class="preset-summary">
          <n-text depth="3" style="font-size: 13px">
            {{ settingsStore.audioPresetSummaryText }}
          </n-text>
        </div>

        <!-- 预设描述 -->
        <div class="preset-description">
          <n-text depth="3" style="font-size: 12px">
            {{ currentPresetDescription }}
          </n-text>
        </div>
      </div>

      <!-- 系统音频设置 -->
      <div class="setting-row">
        <div class="setting-label">
          <span>启用系统音频</span>
          <n-text depth="3" style="font-size: 12px;">录制电脑播放的声音</n-text>
        </div>
        <n-switch
          :value="props.systemAudioEnabled"
          @update:value="handleSystemAudioToggle"
        />
      </div>

      <!-- 麦克风设置 -->
      <div class="setting-row">
        <div class="setting-label">
          <span>启用麦克风</span>
          <n-text depth="3" style="font-size: 12px;">录制麦克风输入的声音</n-text>
        </div>
        <n-switch
          :value="props.micEnabled"
          @update:value="handleMicToggle"
        />
      </div>

      <!-- 高级编码设置（折叠） -->
      <div class="advanced-toggle">
        <n-button
          text
          type="primary"
          @click="showAdvancedSettings = !showAdvancedSettings"
        >
          {{ showAdvancedSettings ? '收起高级编码设置' : '展开高级编码设置' }}
          <template #icon>
            <span>{{ showAdvancedSettings ? '▲' : '▼' }}</span>
          </template>
        </n-button>
      </div>

      <n-collapse-transition :show="showAdvancedSettings">
        <n-divider title-placement="left">音频编码</n-divider>

        <div class="advanced-settings">
          <n-text depth="3" style="font-size: 12px; margin-bottom: 8px; display: block">
            修改以下参数将自动切换为"自定义"模式
          </n-text>

          <!-- 音频编码格式 -->
          <div class="setting-row">
            <span class="setting-label">编码格式</span>
            <n-select
              :value="props.audioCodec"
              :options="audioCodecOptions"
              style="width: 240px;"
              @update:value="handleAudioCodecChange"
            />
          </div>

          <!-- 比特率设置 -->
          <div class="setting-row">
            <span class="setting-label">比特率</span>
            <n-select
              :value="props.audioBitrate"
              :options="audioBitrateOptions"
              style="width: 240px;"
              @update:value="handleAudioBitrateChange"
            />
          </div>

          <!-- 采样率设置 -->
          <div class="setting-row">
            <span class="setting-label">采样率</span>
            <n-select
              :value="props.audioSampleRate"
              :options="audioSampleRateOptions"
              style="width: 240px;"
              @update:value="handleAudioSampleRateChange"
            />
          </div>

          <!-- 声道设置 -->
          <div class="setting-row">
            <span class="setting-label">声道</span>
            <n-select
              :value="props.audioChannels"
              :options="audioChannelsOptions"
              style="width: 240px;"
              @update:value="handleAudioChannelsChange"
            />
          </div>
        </div>
      </n-collapse-transition>
    </n-card>
  </div>
</template>

<script setup lang="ts">
/**
 * AudioSettings.vue - 音频设置面板组件（简化版）
 *
 * 功能说明：
 * 1. 用户只需选择一个"音频质量预设"，编码参数自动配置
 * 2. 提供系统音频和麦克风的开关控制
 * 3. 提供"展开高级编码设置"按钮，供高级用户自定义编码参数
 * 4. 修改高级参数时，预设自动变为"自定义"
 *
 * @author Frontender
 * @date 2026-08-13
 */

import { ref, computed } from 'vue'
import {
  NCard,
  NDivider,
  NSwitch,
  NSelect,
  NText,
  NButton,
  NCollapseTransition
} from 'naive-ui'
import { useSettingsStore } from '../stores/settings'
import { audioPresetOptions } from '../stores/settings'

/**
 * 初始化设置 Store
 */
const settingsStore = useSettingsStore()

/**
 * 高级编码设置是否展开（默认折叠）
 */
const showAdvancedSettings = ref(false)

/**
 * 选择选项接口定义
 */
interface SelectOption {
  /** 选项标签 */
  label: string
  /** 选项值 */
  value: string | number
}

/**
 * 组件Props定义
 */
const props = withDefaults(defineProps<{
  /** 是否启用系统音频 */
  systemAudioEnabled: boolean
  /** 是否启用麦克风 */
  micEnabled: boolean
  /** 音频编码格式 */
  audioCodec?: string
  /** 音频比特率（如 '192k'） */
  audioBitrate?: string
  /** 音频采样率（Hz） */
  audioSampleRate?: number
  /** 音频声道数 */
  audioChannels?: number
}>(), {
  audioCodec: 'aac',
  audioBitrate: '192k',
  audioSampleRate: 48000,
  audioChannels: 2
})

/**
 * 组件Emits定义
 */
const emit = defineEmits<{
  /** 更新系统音频启用状态 */
  (e: 'update:systemAudioEnabled', value: boolean): void
  /** 更新麦克风启用状态 */
  (e: 'update:micEnabled', value: boolean): void
  /** 更新音频编码格式 */
  (e: 'update:audioCodec', value: string): void
  /** 更新音频比特率 */
  (e: 'update:audioBitrate', value: string): void
  /** 更新音频采样率 */
  (e: 'update:audioSampleRate', value: number): void
  /** 更新音频声道数 */
  (e: 'update:audioChannels', value: number): void
}>()

/**
 * 音频质量预设选项列表（用于下拉框）
 */
const presetSelectOptions: SelectOption[] = audioPresetOptions.map(preset => ({
  label: preset.label,
  value: preset.value,
  description: preset.description
}))

/**
 * 获取当前预设的详细描述
 * 如果是自定义设置则显示自定义提示
 */
const currentPresetDescription = computed(() => {
  if (settingsStore.isCustomAudioSettings) {
    return '您已自定义音频编码参数，如需恢复预设请选择上方预设选项'
  }
  const preset = settingsStore.currentAudioPreset
  return preset ? preset.description : ''
})

/**
 * 音频编码格式选项
 */
const audioCodecOptions: SelectOption[] = [
  { label: 'AAC', value: 'aac' },
  { label: 'Opus', value: 'opus' },
  { label: 'MP3', value: 'mp3' },
  { label: 'FLAC (无损)', value: 'flac' },
  { label: 'PCM (无压缩)', value: 'pcm' }
]

/**
 * 音频比特率选项
 */
const audioBitrateOptions: SelectOption[] = [
  { label: '64 kbps (低质量)', value: '64k' },
  { label: '128 kbps (标准)', value: '128k' },
  { label: '192 kbps (高质量)', value: '192k' },
  { label: '256 kbps (很高质量)', value: '256k' },
  { label: '320 kbps (最高质量)', value: '320k' }
]

/**
 * 音频采样率选项
 */
const audioSampleRateOptions: SelectOption[] = [
  { label: '22050 Hz', value: 22050 },
  { label: '44100 Hz (CD质量)', value: 44100 },
  { label: '48000 Hz (专业质量)', value: 48000 }
]

/**
 * 音频声道选项
 */
const audioChannelsOptions: SelectOption[] = [
  { label: '1 (单声道)', value: 1 },
  { label: '2 (立体声)', value: 2 }
]

/**
 * 处理音频预设变更
 * 选择预设后自动应用所有编码参数
 * @param value - 预设标识
 */
async function handlePresetChange(value: string) {
  await settingsStore.applyAudioPreset(value)
}

/**
 * 处理系统音频开关切换
 * @param value - 开关状态
 */
const handleSystemAudioToggle = (value: boolean): void => {
  emit('update:systemAudioEnabled', value)
}

/**
 * 处理麦克风开关切换
 * @param value - 开关状态
 */
const handleMicToggle = (value: boolean): void => {
  emit('update:micEnabled', value)
}

/**
 * 处理音频编码格式变更
 * 修改后标记为自定义设置
 * @param value - 编码格式
 */
const handleAudioCodecChange = (value: string): void => {
  settingsStore.markAudioAsCustom()
  emit('update:audioCodec', value)
}

/**
 * 处理音频比特率变更
 * 修改后标记为自定义设置
 * @param value - 比特率（如 '192k'）
 */
const handleAudioBitrateChange = (value: string): void => {
  settingsStore.markAudioAsCustom()
  emit('update:audioBitrate', value)
}

/**
 * 处理音频采样率变更
 * 修改后标记为自定义设置
 * @param value - 采样率（Hz）
 */
const handleAudioSampleRateChange = (value: number): void => {
  settingsStore.markAudioAsCustom()
  emit('update:audioSampleRate', value)
}

/**
 * 处理音频声道数变更
 * 修改后标记为自定义设置
 * @param value - 声道数
 */
const handleAudioChannelsChange = (value: number): void => {
  settingsStore.markAudioAsCustom()
  emit('update:audioChannels', value)
}
</script>

<style scoped>
/* 音频设置面板样式 */
.audio-settings {
  width: 100%;
  max-width: 500px;
}

.settings-card {
  margin-bottom: 16px;
}

/* 预设区域样式 */
.preset-section {
  margin-bottom: 16px;
}

/* 预设行样式（标签 + 下拉框） */
.preset-row {
  display: flex;
  align-items: center;
  gap: 16px;
}

/* 预设标签样式 */
.preset-label {
  min-width: 80px;
  font-size: 14px;
  font-weight: 500;
}

/* 预设摘要样式 */
.preset-summary {
  margin-top: 8px;
  padding-left: 96px;
}

/* 预设描述样式 */
.preset-description {
  margin-top: 4px;
  padding-left: 96px;
}

/* 高级设置切换按钮样式 */
.advanced-toggle {
  margin-top: 12px;
  text-align: center;
}

/* 高级设置区域样式 */
.advanced-settings {
  padding: 8px 0;
}

/* 设置行样式 */
.setting-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 0;
}

/* 设置标签样式 */
.setting-label {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 14px;
}

/* 分割线样式 */
:deep(.n-divider) {
  margin: 16px 0 8px 0;
}

:deep(.n-divider .n-divider__title) {
  font-size: 13px;
  font-weight: 500;
  color: var(--n-text-color-3);
}
</style>
