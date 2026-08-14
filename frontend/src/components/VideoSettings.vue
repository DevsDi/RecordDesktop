<script setup lang="ts">
/**
 * 视频设置面板组件（预设模式）
 *
 * 功能说明：
 * 1. 用户只需选择一个"视频质量预设"，其他参数自动配置
 * 2. 显示当前预设的详细参数（只读）
 *
 * @author Frontender
 * @date 2026-08-13
 */

import { computed } from 'vue'
import { NCard, NSelect, NText } from 'naive-ui'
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
 * 获取当前预设的详细描述
 */
const currentPresetDescription = computed(() => {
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

</style>
