<script setup lang="ts">
/**
 * 区域选择器组件
 * 功能：在屏幕上绘制矩形选区，支持拖拽移动和调整大小
 * 用于录屏时选择录制区域
 */

import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { NTag, NSpace } from 'naive-ui'
import { CaptureScreenForRegionSelect } from '../../wailsjs/go/main/App'

/**
 * 选区信息接口
 */
interface Region {
  x: number       // 选区左上角X坐标
  y: number       // 选区左上角Y坐标
  width: number   // 选区宽度
  height: number  // 选区高度
}

/**
 * 组件Props定义
 */
const props = withDefaults(defineProps<{
  /** 是否显示选择器 */
  visible: boolean
  /** 屏幕宽度 */
  screenWidth?: number
  /** 屏幕高度 */
  screenHeight?: number
}>(), {
  screenWidth: 1920,
  screenHeight: 1080
})

/**
 * 组件事件定义
 */
const emit = defineEmits<{
  /** 选区变化事件 */
  (e: 'region-change', region: Region): void
  /** 用户确认选区 */
  (e: 'region-confirm', region: Region): void
  /** 用户取消选区 */
  (e: 'region-cancel'): void
}>()

// ==================== 状态定义 ====================

/** 选区坐标和尺寸 */
const regionX = ref(0)
const regionY = ref(0)
const regionWidth = ref(0)
const regionHeight = ref(0)

/** 是否正在绘制新选区 */
const isDrawing = ref(false)
/** 是否正在移动选区 */
const isMoving = ref(false)
/** 是否正在调整大小 */
const isResizing = ref(false)

/** 拖拽起始点 */
const startX = ref(0)
const startY = ref(0)

/** 移动前的选区位置 */
const moveStartRegionX = ref(0)
const moveStartRegionY = ref(0)

/** 当前调整大小的方向 */
const resizeDirection = ref('')

/** 调整大小前的选区信息 */
const resizeStartRegion = ref<Region>({ x: 0, y: 0, width: 0, height: 0 })

/** 最小选区尺寸 */
const MIN_SIZE = 20

/** 截图Base64数据 */
const screenshotImage = ref('')
/** 截图宽度 */
const screenshotWidth = ref(0)
/** 截图高度 */
const screenshotHeight = ref(0)
/** 是否正在加载截图 */
const isLoadingScreenshot = ref(false)
/** 屏幕实际宽度（用于坐标映射） */
const realScreenWidth = ref(0)
/** 屏幕实际高度（用于坐标映射） */
const realScreenHeight = ref(0)

// ==================== 计算属性 ====================

/** 当前选区信息 */
const currentRegion = computed<Region>(() => ({
  x: regionX.value,
  y: regionY.value,
  width: regionWidth.value,
  height: regionHeight.value
}))

/** 是否已有有效选区 */
const hasRegion = computed(() => regionWidth.value > 0 && regionHeight.value > 0)

/** 选区是否足够大（显示信息标签） */
const isRegionLargeEnough = computed(() => regionWidth.value > 80 && regionHeight.value > 60)

/** 控制点列表：四角 + 四边中点 */
const controlPoints = computed(() => {
  if (!hasRegion.value) return []

  const x = regionX.value
  const y = regionY.value
  const w = regionWidth.value
  const h = regionHeight.value
  const halfW = w / 2
  const halfH = h / 2

  return [
    { direction: 'nw', x: x, y: y, cursor: 'nw-resize' },           // 左上角
    { direction: 'n', x: x + halfW, y: y, cursor: 'n-resize' },     // 上边中点
    { direction: 'ne', x: x + w, y: y, cursor: 'ne-resize' },       // 右上角
    { direction: 'e', x: x + w, y: y + halfH, cursor: 'e-resize' }, // 右边中点
    { direction: 'se', x: x + w, y: y + h, cursor: 'se-resize' },   // 右下角
    { direction: 's', x: x + halfW, y: y + h, cursor: 's-resize' }, // 下边中点
    { direction: 'sw', x: x, y: y + h, cursor: 'sw-resize' },       // 左下角
    { direction: 'w', x: x, y: y + halfH, cursor: 'w-resize' },     // 左边中点
  ]
})

// ==================== 工具函数 ====================

/**
 * 限制坐标在屏幕范围内
 * @param value 坐标值
 * @param max 最大值
 * @returns 限制后的坐标值
 */
function clamp(value: number, max: number): number {
  return Math.max(0, Math.min(value, max))
}

/**
 * 触发选区变化事件
 */
function emitRegionChange() {
  if (hasRegion.value) {
    emit('region-change', currentRegion.value)
  }
}

/**
 * 处理鼠标按下事件 - 开始绘制新选区
 * @param event 鼠标事件
 */
function handleMouseDown(event: MouseEvent) {
  // 如果点击在控制点上，不处理
  if ((event.target as HTMLElement).dataset.direction) {
    return
  }

  // 如果点击在选区内，开始移动
  if (hasRegion.value && isInRegion(event.clientX, event.clientY)) {
    startMoving(event)
    return
  }

  // 开始绘制新选区
  isDrawing.value = true
  startX.value = event.clientX
  startY.value = event.clientY
  regionX.value = event.clientX
  regionY.value = event.clientY
  regionWidth.value = 0
  regionHeight.value = 0
}

/**
 * 判断点是否在选区内
 * @param x X坐标
 * @param y Y坐标
 * @returns 是否在选区内
 */
function isInRegion(x: number, y: number): boolean {
  return (
    x >= regionX.value &&
    x <= regionX.value + regionWidth.value &&
    y >= regionY.value &&
    y <= regionY.value + regionHeight.value
  )
}

/**
 * 开始移动选区
 * @param event 鼠标事件
 */
function startMoving(event: MouseEvent) {
  isMoving.value = true
  startX.value = event.clientX
  startY.value = event.clientY
  moveStartRegionX.value = regionX.value
  moveStartRegionY.value = regionY.value
}

/**
 * 处理鼠标移动事件
 * @param event 鼠标事件
 */
function handleMouseMove(event: MouseEvent) {
  if (isDrawing.value) {
    // 正在绘制新选区
    handleDrawing(event)
  } else if (isMoving.value) {
    // 正在移动选区
    handleMoving(event)
  } else if (isResizing.value) {
    // 正在调整大小
    handleResizing(event)
  }
}

/**
 * 处理绘制选区
 * @param event 鼠标事件
 */
function handleDrawing(event: MouseEvent) {
  const currentX = clamp(event.clientX, realScreenWidth.value)
  const currentY = clamp(event.clientY, realScreenHeight.value)

  // 计算选区位置和尺寸（支持反向拖拽）
  regionX.value = Math.min(startX.value, currentX)
  regionY.value = Math.min(startY.value, currentY)
  regionWidth.value = Math.abs(currentX - startX.value)
  regionHeight.value = Math.abs(currentY - startY.value)

  emitRegionChange()
}

/**
 * 处理移动选区
 * @param event 鼠标事件
 */
function handleMoving(event: MouseEvent) {
  const deltaX = event.clientX - startX.value
  const deltaY = event.clientY - startY.value

  // 计算新位置，确保不超出屏幕
  const newX = clamp(moveStartRegionX.value + deltaX, realScreenWidth.value - regionWidth.value)
  const newY = clamp(moveStartRegionY.value + deltaY, realScreenHeight.value - regionHeight.value)

  regionX.value = newX
  regionY.value = newY

  emitRegionChange()
}

/**
 * 处理调整选区大小
 * @param event 鼠标事件
 */
function handleResizing(event: MouseEvent) {
  const currentX = clamp(event.clientX, realScreenWidth.value)
  const currentY = clamp(event.clientY, realScreenHeight.value)
  const deltaX = currentX - startX.value
  const deltaY = currentY - startY.value
  const start = resizeStartRegion.value

  // 根据调整方向计算新选区
  let newX = start.x
  let newY = start.y
  let newW = start.width
  let newH = start.height

  // 水平方向调整
  if (resizeDirection.value.includes('w')) {
    // 向左调整
    newX = Math.max(0, start.x + deltaX)
    newW = start.width - (newX - start.x)
  } else if (resizeDirection.value.includes('e')) {
    // 向右调整
    newW = Math.min(start.width + deltaX, realScreenWidth.value - start.x)
  }

  // 垂直方向调整
  if (resizeDirection.value.includes('n')) {
    // 向上调整
    newY = Math.max(0, start.y + deltaY)
    newH = start.height - (newY - start.y)
  } else if (resizeDirection.value.includes('s')) {
    // 向下调整
    newH = Math.min(start.height + deltaY, realScreenHeight.value - start.y)
  }

  // 确保最小尺寸
  if (newW >= MIN_SIZE && newH >= MIN_SIZE) {
    regionX.value = newX
    regionY.value = newY
    regionWidth.value = newW
    regionHeight.value = newH
    emitRegionChange()
  }
}

/**
 * 处理鼠标释放事件
 */
function handleMouseUp() {
  isDrawing.value = false
  isMoving.value = false
  isResizing.value = false
  resizeDirection.value = ''

  // 如果选区太小，重置
  if (regionWidth.value < MIN_SIZE || regionHeight.value < MIN_SIZE) {
    regionWidth.value = 0
    regionHeight.value = 0
  }
}

/**
 * 控制点鼠标按下事件 - 开始调整大小
 * @param direction 调整方向
 * @param event 鼠标事件
 */
function handleControlPointMouseDown(direction: string, event: MouseEvent) {
  event.stopPropagation()
  isResizing.value = true
  resizeDirection.value = direction
  startX.value = event.clientX
  startY.value = event.clientY
  resizeStartRegion.value = { ...currentRegion.value }
}

/**
 * 处理键盘事件
 * @param event 键盘事件
 */
function handleKeyDown(event: KeyboardEvent) {
  switch (event.key) {
    case 'Escape':
      // ESC取消选区（无论是否有选区都可以取消）
      cancelRegion()
      break
    case 'Enter':
    case ' ':
      // 回车或空格确认选区
      if (hasRegion.value) {
        event.preventDefault()
        confirmRegion()
      }
      break
  }
}

/**
 * 确认选区
 */
function confirmRegion() {
  if (hasRegion.value) {
    emit('region-confirm', currentRegion.value)
  }
}

/**
 * 取消选区
 */
function cancelRegion() {
  regionX.value = 0
  regionY.value = 0
  regionWidth.value = 0
  regionHeight.value = 0
  emit('region-cancel')
}

// ==================== 生命周期 ====================

/**
 * 加载截图
 * 调用后端截图API获取全屏截图
 */
async function loadScreenshot() {
  isLoadingScreenshot.value = true
  try {
    const result = await CaptureScreenForRegionSelect()
    screenshotImage.value = 'data:image/png;base64,' + result.base64Image
    screenshotWidth.value = result.width
    screenshotHeight.value = result.height
    realScreenWidth.value = result.width
    realScreenHeight.value = result.height
  } catch (error) {
    console.error('截图失败:', error)
  } finally {
    isLoadingScreenshot.value = false
  }
}

/**
 * 清除截图数据释放内存
 */
function clearScreenshot() {
  screenshotImage.value = ''
  screenshotWidth.value = 0
  screenshotHeight.value = 0
}

/** 监听visible变化，加载截图或重置选区 */
watch(() => props.visible, async (newVal) => {
  if (newVal) {
    // 显示时加载截图
    await loadScreenshot()
  } else {
    // 隐藏时重置选区并清除截图
    regionWidth.value = 0
    regionHeight.value = 0
    clearScreenshot()
  }
})

/** 组件挂载时添加键盘事件监听 */
onMounted(() => {
  document.addEventListener('keydown', handleKeyDown)
})

/** 组件卸载时移除键盘事件监听 */
onUnmounted(() => {
  document.removeEventListener('keydown', handleKeyDown)
})
</script>

<template>
  <!-- 区域选择器覆盖层 -->
  <div
    v-if="visible"
    class="region-selector"
    :style="{
      backgroundImage: screenshotImage ? `url(${screenshotImage})` : 'none',
      backgroundSize: '100% 100%',
      backgroundRepeat: 'no-repeat',
      backgroundPosition: 'center'
    }"
    @mousedown="handleMouseDown"
    @mousemove="handleMouseMove"
    @mouseup="handleMouseUp"
  >
    <!-- 半透明遮罩层 - 使用四个矩形覆盖选区外区域 -->
    <template v-if="hasRegion">
      <!-- 上方遮罩 -->
      <div
        class="mask"
        :style="{
          top: 0,
          left: 0,
          right: 0,
          height: regionY + 'px'
        }"
      />
      <!-- 下方遮罩 -->
      <div
        class="mask"
        :style="{
          top: (regionY + regionHeight) + 'px',
          left: 0,
          right: 0,
          bottom: 0
        }"
      />
      <!-- 左侧遮罩 -->
      <div
        class="mask"
        :style="{
          top: regionY + 'px',
          left: 0,
          width: regionX + 'px',
          height: regionHeight + 'px'
        }"
      />
      <!-- 右侧遮罩 -->
      <div
        class="mask"
        :style="{
          top: regionY + 'px',
          left: (regionX + regionWidth) + 'px',
          right: 0,
          height: regionHeight + 'px'
        }"
      />

      <!-- 选区边框 -->
      <div
        class="region-border"
        :style="{
          left: regionX + 'px',
          top: regionY + 'px',
          width: regionWidth + 'px',
          height: regionHeight + 'px',
          cursor: isMoving ? 'grabbing' : 'grab'
        }"
      >
        <!-- 选区尺寸信息 -->
        <NSpace
          v-if="isRegionLargeEnough"
          class="region-info"
          :size="4"
          justify="center"
          align="center"
        >
          <NTag size="small" type="info">
            {{ Math.round(regionWidth) }} × {{ Math.round(regionHeight) }}
          </NTag>
          <NTag size="small" type="success">
            ({{ Math.round(regionX) }}, {{ Math.round(regionY) }})
          </NTag>
        </NSpace>
      </div>

      <!-- 控制点：四角 + 四边中点 -->
      <div
        v-for="point in controlPoints"
        :key="point.direction"
        class="control-point"
        :data-direction="point.direction"
        :style="{
          left: (point.x - 4) + 'px',
          top: (point.y - 4) + 'px',
          cursor: point.cursor
        }"
        @mousedown="handleControlPointMouseDown(point.direction, $event)"
      />
    </template>

    <!-- 加载截图提示 -->
    <div v-if="isLoadingScreenshot" class="hint-text">
      正在加载截图...
    </div>

    <!-- 提示文字（未选区时显示，且截图已加载完成） -->
    <div v-if="!hasRegion && !isLoadingScreenshot" class="hint-text">
      拖拽鼠标选择录制区域
    </div>

    <!-- 取消按钮（始终显示在右上角） -->
    <div class="cancel-button" @click="cancelRegion">
      ✕ 取消
    </div>

    <!-- 操作提示（已有选区时显示） -->
    <div v-if="hasRegion" class="action-hint">
      <NTag size="small">Enter 确认</NTag>
      <NTag size="small" style="margin-left: 8px;">ESC 取消</NTag>
    </div>
  </div>
</template>

<style scoped>
/* 区域选择器覆盖层 */
.region-selector {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  z-index: 99999;
  cursor: crosshair;
  user-select: none;
}

/* 半透明遮罩 */
.mask {
  position: absolute;
  background-color: rgba(0, 0, 0, 0.5);
  pointer-events: none;
}

/* 选区边框 */
.region-border {
  position: absolute;
  border: 2px dashed #18a058;
  box-shadow: 0 0 0 1px rgba(24, 160, 88, 0.3);
}

/* 选区尺寸信息 */
.region-info {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  pointer-events: none;
}

/* 控制点 */
.control-point {
  position: absolute;
  width: 8px;
  height: 8px;
  background-color: #ffffff;
  border: 2px solid #18a058;
  border-radius: 2px;
  z-index: 10;
}

.control-point:hover {
  background-color: #18a058;
}

/* 提示文字 */
.hint-text {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  color: #ffffff;
  font-size: 18px;
  text-shadow: 0 1px 3px rgba(0, 0, 0, 0.5);
  pointer-events: none;
}

/* 操作提示 */
.action-hint {
  position: absolute;
  bottom: 40px;
  left: 50%;
  transform: translateX(-50%);
  pointer-events: none;
}

/* 取消按钮 */
.cancel-button {
  position: absolute;
  top: 20px;
  right: 20px;
  background-color: rgba(0, 0, 0, 0.6);
  color: #ffffff;
  padding: 8px 16px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  z-index: 10;
  transition: background-color 0.2s;
}

.cancel-button:hover {
  background-color: rgba(220, 53, 69, 0.8);
}
</style>
