<script setup lang="ts">
/**
 * 应用主组件（Provider壳）
 * 功能：提供 Naive UI 消息/对话框上下文
 */

import {
  NConfigProvider,
  NMessageProvider,
  NDialogProvider
} from 'naive-ui'
import MainContent from './components/MainContent.vue'
</script>

<template>
  <n-config-provider>
    <n-message-provider>
      <n-dialog-provider>
        <MainContent />
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<style>
/* 全局样式重置 */
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  -webkit-app-region: no-drag;
}
</style>
