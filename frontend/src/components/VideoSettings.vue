<script setup lang="ts">
/**
 * 视频设置面板组件（预设模式）
 *
 * 功能说明：
 * 1. 用户只需选择一个"视频质量预设"，其他参数自动配置
 * 2. 显示当前预设的详细参数（只读）
 * 3. 支持录制模式选择（全屏/窗口/区域）
 * 4. 区域模式下可输入录制区域坐标和尺寸
 *
 * @author Frontender
 * @date 2026-08-13
 */

import { computed, ref } from 'vue'
import { NCard, NSelect, NText, NGrid, NGi, NInputNumber } from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { useSettingsStore } from '../stores/settings'
import { videoPresetOptions } from '../stores/settings'

/**
 * 初始化设置 Store
 */
const settingsStore = useSettingsStore()

/**
 * 视频质量预设选项列表（用于下拉框）
 */
const presetSelectOptions: SelectOption[] = videoPresetOptions.map(preset => ({
  label: preset.label,
  value: preset.value,
  description: preset.description
}))

/**
 * 录制模式选项列表
 * 支持全屏、窗口、区域三种模式
 */
const captureModeOptions: SelectOption[] = [
  { label: '全屏录制', value: 'screen' },
  { label: '窗口录制', value: 'window' },
  { label: '区域录制', value: 'region' }
]

/**
 * 区域录制坐标和尺寸（本地状态）
 * 仅在区域模式下使用，后端 RecordingSettings 暂不支持此字段
 */
const regionSettings = ref({
  x: 0,
  y: 0,
  width: 1920,
  height: 1080
})

/**
 * 获取当前预设的详细描述
 */
const currentPresetDescription = computed(() => {
  const preset = settingsStore.currentVideoPreset
  return preset ? preset.description : ''
})

/**
 * 当前录制模式
 */
const currentCaptureMode = computed(() => {
  return settingsStore.recordingSettings.mode
})

/**
 * 是否为区域录制模式
 */
const isRegionMode = computed(() => {
  return currentCaptureMode.value === 'region'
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
 * 处理录制模式变更
 * 更新录制设置中的模式字段
 * @param value - 模式标识（screen/window/region）
 */
async function handleModeChange(value: string) {
  await settingsStore.updateRecordingSettings({ mode: value })
}
</script>

<template>
  <n-card title="视频设置" class="video-settings-card">
    <!-- 录制模式选择 -->
    <div class="preset-section">
      <div class="preset-row">
        <span class="preset-label">录制模式</span>
        <n-select
          :value="currentCaptureMode"
          :options="captureModeOptions"
          placeholder="选择录制模式"
          style="width: 240px"
          @update:value="handleModeChange"
        />
      </div>
    </div>

    <!-- 区域模式才显示的坐标输入 -->
    <template v-if="isRegionMode">
      <div class="region-section">
        <div class="region-label">录制区域</div>
        <n-grid :cols="2" :x-gap="12" :y-gap="8">
          <n-gi>
            <div class="region-input-wrapper">
              <span class="region-input-label">X 坐标</span>
              <n-input-number
                v-model:value="regionSettings.x"
                placeholder="X坐标"
                :min="0"
                size="small"
              />
            </div>
          </n-gi>
          <n-gi>
            <div class="region-input-wrapper">
              <span class="region-input-label">Y 坐标</span>
              <n-input-number
                v-model:value="regionSettings.y"
                placeholder="Y坐标"
                :min="0"
                size="small"
              />
            </div>
          </n-gi>
          <n-gi>
            <div class="region-input-wrapper">
              <span class="region-input-label">宽度</span>
              <n-input-number
                v-model:value="regionSettings.width"
                placeholder="宽度"
                :min="1"
                size="small"
              />
            </div>
          </n-gi>
          <n-gi>
            <div class="region-input-wrapper">
              <span class="region-input-label">高度</span>
              <n-input-number
                v-model:value="regionSettings.height"
                placeholder="高度"
                :min="1"
                size="small"
              />
            </div>
          </n-gi>
        </n-grid>
      </div>
    </template>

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

      <!-- 预设描述 -->
      <div class="preset-description">
        <n-text depth="3" style="font-size: 12px">
          {{ currentPresetDescription }}
        </n-text>
      </div>
    </div>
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

/* 区域设置区域样式 */
.region-section {
  margin-bottom: 16px;
  padding: 12px;
  background-color: rgba(255, 255, 255, 0.05);
  border-radius: 6px;
}

/* 区域标签样式 */
.region-label {
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 12px;
}

/* 区域输入包装器样式 */
.region-input-wrapper {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

/* 区域输入标签样式 */
.region-input-label {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.6);
}

</style>
