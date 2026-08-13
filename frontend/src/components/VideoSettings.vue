<script setup lang="ts">
/**
 * 视频设置面板组件（预设模式）
 *
 * 功能说明：
 * 1. 用户只需选择一个"视频质量预设"，其他参数自动配置
 * 2. 显示当前预设的详细参数（只读）
 * 3. 提供"展开高级设置"按钮，供高级用户自定义参数
 * 4. 修改高级参数时，预设自动变为"自定义"
 *
 * @author Frontender
 * @date 2026-08-13
 */

import { ref, computed } from 'vue'
import { NCard, NSelect, NDivider, NButton, NText, NCollapseTransition } from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { useSettingsStore } from '../stores/settings'
import { videoPresetOptions } from '../stores/settings'

/**
 * 初始化设置 Store
 */
const settingsStore = useSettingsStore()

/**
 * 高级设置是否展开（默认折叠）
 */
const showAdvancedSettings = ref(false)

/**
 * 视频质量预设选项列表（用于下拉框）
 */
const presetSelectOptions: SelectOption[] = videoPresetOptions.map(preset => ({
  label: preset.label,
  value: preset.value,
  description: preset.description
}))

/**
 * 分辨率选项列表（高级设置用）
 */
const resolutionOptions: SelectOption[] = [
  { label: '720p (1280x720)', value: '720p' },
  { label: '1080p (1920x1080)', value: '1080p' },
  { label: '1440p (2560x1440)', value: '1440p' },
  { label: '4K (3840x2160)', value: '2160p' }
]

/**
 * 帧率选项列表（高级设置用）
 */
const frameRateOptions: SelectOption[] = [
  { label: '30 FPS', value: 30 },
  { label: '60 FPS', value: 60 }
]

/**
 * 编码预设选项列表（高级设置用，FFmpeg 预设）
 */
const encoderPresetOptions: SelectOption[] = [
  { label: 'ultrafast (最快)', value: 'ultrafast' },
  { label: 'superfast', value: 'superfast' },
  { label: 'veryfast', value: 'veryfast' },
  { label: 'faster', value: 'faster' },
  { label: 'fast', value: 'fast' },
  { label: 'medium', value: 'medium' },
  { label: 'slow (高质量)', value: 'slow' },
  { label: 'slower', value: 'slower' },
  { label: 'veryslow (最高质量)', value: 'veryslow' }
]

/**
 * CRF 选项列表（高级设置用）
 */
const crfOptions: SelectOption[] = [
  { label: '18 (高质量/近无损)', value: 18 },
  { label: '20 (高质量)', value: 20 },
  { label: '23 (默认)', value: 23 },
  { label: '28 (中等质量)', value: 28 },
  { label: '33 (低质量)', value: 33 }
]

/**
 * 码率选项列表（高级设置用）
 */
const bitrateOptions: SelectOption[] = [
  { label: '5 Mbps (标清)', value: '5000k' },
  { label: '10 Mbps (高清)', value: '10000k' },
  { label: '15 Mbps (全高清)', value: '15000k' },
  { label: '20 Mbps (2K)', value: '20000k' },
  { label: '25 Mbps', value: '25000k' },
  { label: '30 Mbps (4K)', value: '30000k' }
]

/**
 * 分辨率映射表（将分辨率标识转换为宽高）
 */
const resolutionMap: Record<string, { width: number; height: number }> = {
  '720p': { width: 1280, height: 720 },
  '1080p': { width: 1920, height: 1080 },
  '1440p': { width: 2560, height: 1440 },
  '2160p': { width: 3840, height: 2160 }
}

/**
 * 根据当前视频设置反推分辨率标识
 * 如果宽高匹配某个预设则返回对应值，否则返回 'custom'
 */
const currentResolution = computed(() => {
  const { width, height } = settingsStore.videoSettings
  for (const [key, preset] of Object.entries(resolutionMap)) {
    if (preset.width === width && preset.height === height) {
      return key
    }
  }
  return 'custom'
})

/**
 * 获取当前预设的详细描述
 * 如果是自定义设置则显示自定义提示
 */
const currentPresetDescription = computed(() => {
  if (settingsStore.isCustomVideoSettings) {
    return '您已自定义视频参数，如需恢复预设请选择上方预设选项'
  }
  const preset = settingsStore.currentVideoPreset
  return preset ? preset.description : ''
})

/**
 * 处理视频预设变更
 * 选择预设后自动应用所有参数
 * @param value - 预设标识
 */
async function handlePresetChange(value: string) {
  await settingsStore.applyVideoPreset(value)
}

/**
 * 处理高级设置中的分辨率变更
 * 修改后标记为自定义设置
 * @param value - 分辨率标识
 */
async function handleResolutionChange(value: string) {
  const resolution = resolutionMap[value]
  if (resolution) {
    settingsStore.markVideoAsCustom()
    await settingsStore.updateVideoSettings({
      width: resolution.width,
      height: resolution.height
    })
  }
}

/**
 * 处理高级设置中的帧率变更
 * 修改后标记为自定义设置
 * @param value - 帧率值
 */
async function handleFrameRateChange(value: number) {
  settingsStore.markVideoAsCustom()
  await settingsStore.updateVideoSettings({ frameRate: value })
}

/**
 * 处理高级设置中的编码预设变更
 * 修改后标记为自定义设置
 * @param value - 编码预设标识
 */
async function handleEncoderPresetChange(value: string) {
  settingsStore.markVideoAsCustom()
  await settingsStore.updateVideoSettings({ preset: value })
}

/**
 * 处理高级设置中的 CRF 值变更
 * 修改后标记为自定义设置
 * @param value - CRF 值
 */
async function handleCrfChange(value: number) {
  settingsStore.markVideoAsCustom()
  await settingsStore.updateVideoSettings({ crf: value })
}

/**
 * 处理高级设置中的码率变更
 * 修改后标记为自定义设置
 * @param value - 码率值（Kbps）
 */
async function handleBitrateChange(value: string) {
  settingsStore.markVideoAsCustom()
  await settingsStore.updateVideoSettings({ bitrate: value })
}
</script>

<template>
  <n-card title="视频设置" class="video-settings-card">
    <!-- 视频质量预设选择 -->
    <div class="preset-section">
      <div class="preset-row">
        <span class="preset-label">视频质量</span>
        <n-select
          :value="settingsStore.selectedVideoPreset"
          :options="presetSelectOptions"
          placeholder="选择视频质量预设"
          style="width: 240px"
          @update:value="handlePresetChange"
        />
      </div>

      <!-- 预设摘要信息 -->
      <div class="preset-summary">
        <n-text depth="3" style="font-size: 13px">
          {{ settingsStore.videoPresetSummaryText }}
        </n-text>
      </div>

      <!-- 预设描述 -->
      <div class="preset-description">
        <n-text depth="3" style="font-size: 12px">
          {{ currentPresetDescription }}
        </n-text>
      </div>
    </div>

    <!-- 展开/折叠高级设置按钮 -->
    <div class="advanced-toggle">
      <n-button
        text
        type="primary"
        @click="showAdvancedSettings = !showAdvancedSettings"
      >
        {{ showAdvancedSettings ? '收起高级设置' : '展开高级设置' }}
        <template #icon>
          <span>{{ showAdvancedSettings ? '▲' : '▼' }}</span>
        </template>
      </n-button>
    </div>

    <!-- 高级设置区域（默认折叠） -->
    <n-collapse-transition :show="showAdvancedSettings">
      <n-divider />

      <div class="advanced-settings">
        <n-text depth="2" style="font-size: 13px; margin-bottom: 12px; display: block">
          高级设置：修改以下参数将自动切换为"自定义"模式
        </n-text>

        <!-- 分辨率选择 -->
        <div class="setting-row">
          <span class="setting-label">分辨率</span>
          <n-select
            :value="currentResolution"
            :options="resolutionOptions"
            style="width: 240px"
            @update:value="handleResolutionChange"
          />
        </div>

        <!-- 帧率选择 -->
        <div class="setting-row">
          <span class="setting-label">帧率</span>
          <n-select
            :value="settingsStore.videoSettings.frameRate"
            :options="frameRateOptions"
            style="width: 240px"
            @update:value="handleFrameRateChange"
          />
        </div>

        <!-- 码率选择 -->
        <div class="setting-row">
          <span class="setting-label">码率</span>
          <n-select
            :value="settingsStore.videoSettings.bitrate"
            :options="bitrateOptions"
            style="width: 240px"
            @update:value="handleBitrateChange"
          />
        </div>

        <!-- CRF 质量 -->
        <div class="setting-row">
          <span class="setting-label">CRF 质量</span>
          <n-select
            :value="settingsStore.videoSettings.crf"
            :options="crfOptions"
            style="width: 240px"
            @update:value="handleCrfChange"
          />
        </div>

        <!-- 编码预设 -->
        <div class="setting-row">
          <span class="setting-label">编码预设</span>
          <n-select
            :value="settingsStore.videoSettings.preset"
            :options="encoderPresetOptions"
            style="width: 240px"
            @update:value="handleEncoderPresetChange"
          />
        </div>

        <!-- 当前参数摘要（只读） -->
        <div class="params-summary">
          <n-text depth="3" style="font-size: 12px">
            当前参数：{{ settingsStore.videoSettings.width }}x{{ settingsStore.videoSettings.height }}
            | {{ settingsStore.videoSettings.frameRate }}fps
            | {{ settingsStore.videoSettings.bitrate }}
            | CRF {{ settingsStore.videoSettings.crf }}
            | {{ settingsStore.videoSettings.preset }}
          </n-text>
        </div>
      </div>
    </n-collapse-transition>
  </n-card>
</template>

<style scoped>
/* 视频设置卡片样式 */
.video-settings-card {
  max-width: 600px;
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
  padding-left: 96px; /* 与标签宽度对齐 */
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

/* 设置行样式（标签 + 控件） */
.setting-row {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 8px 0;
}

/* 设置标签样式 */
.setting-label {
  min-width: 80px;
  font-size: 14px;
}

/* 参数摘要样式 */
.params-summary {
  margin-top: 12px;
  padding: 8px 12px;
  background-color: var(--n-border-color);
  border-radius: 4px;
}
</style>
