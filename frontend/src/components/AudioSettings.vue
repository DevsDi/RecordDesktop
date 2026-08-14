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
    </n-card>
  </div>
</template>

<script setup lang="ts">
/**
 * AudioSettings.vue - 音频设置面板组件（简化版）
 *
 * 功能说明：
 * 1. 用户只需选择一个"音频质量预设"，编码参数自动配置
 * 2. 系统音频和麦克风默认全部开启，无需手动开关
 *
 * @author Frontender
 * @date 2026-08-13
 */

import { computed } from 'vue'
import {
  NCard,
  NSelect,
  NText
} from 'naive-ui'
import { useSettingsStore } from '../stores/settings'
import { audioPresetOptions } from '../stores/settings'

/**
 * 初始化设置 Store
 */
const settingsStore = useSettingsStore()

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
 * 音频质量预设选项列表（用于下拉框）
 */
const presetSelectOptions: SelectOption[] = audioPresetOptions.map(preset => ({
  label: preset.label,
  value: preset.value,
  description: preset.description
}))

/**
 * 获取当前预设的详细描述
 */
const currentPresetDescription = computed(() => {
  const preset = settingsStore.currentAudioPreset
  return preset ? preset.description : ''
})

/**
 * 处理音频预设变更
 * 选择预设后自动应用所有编码参数
 * @param value - 预设标识
 */
async function handlePresetChange(value: string) {
  await settingsStore.applyAudioPreset(value)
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

</style>
