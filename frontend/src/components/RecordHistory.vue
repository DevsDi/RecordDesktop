<script setup lang="ts">
/**
 * 录制历史列表组件
 * 功能：展示已完成的录制文件列表，支持分页、打开文件、打开所在文件夹
 */
import { ref, computed, h } from 'vue'
import { NDataTable, NButton, NSpace, NEmpty } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'

/** 录制文件数据接口 */
interface RecordFile {
  /** 文件唯一标识 */
  id: string
  /** 文件名 */
  fileName: string
  /** 文件完整路径 */
  filePath: string
  /** 录制时长（秒） */
  duration: number
  /** 文件大小（字节） */
  fileSize: number
  /** 分辨率宽度 */
  width: number
  /** 分辨率高度 */
  height: number
  /** 录制时间戳 */
  createdAt: string
}

/** 组件Props接口定义 */
interface RecordHistoryProps {
  /** 录制文件列表数据 */
  records: RecordFile[]
  /** 是否正在加载 */
  loading?: boolean
}

// 定义Props，默认值
const props = withDefaults(defineProps<RecordHistoryProps>(), {
  loading: false,
})

/** 定义组件事件 */
const emit = defineEmits<{
  /** 打开文件事件 */
  (e: 'open-file', filePath: string): void
  /** 打开文件所在文件夹事件 */
  (e: 'open-folder', filePath: string): void
}>()

/** 当前页码 */
const currentPage = ref(1)

/** 每页显示条数 */
const pageSize = ref(10)

/** 分页后的数据 */
const paginatedData = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return props.records.slice(start, end)
})

/** 总条数 */
const totalItems = computed(() => props.records.length)

/**
 * 格式化文件时长
 * @param seconds 秒数
 * @returns 格式化后的时长字符串 HH:MM:SS
 */
function formatDuration(seconds: number): string {
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  const s = Math.floor(seconds % 60)
  const parts: string[] = []
  if (h > 0) parts.push(String(h).padStart(2, '0'))
  parts.push(String(m).padStart(2, '0'))
  parts.push(String(s).padStart(2, '0'))
  return parts.join(':')
}

/**
 * 格式化文件大小
 * @param bytes 字节数
 * @returns 格式化后的文件大小字符串
 */
function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  const k = 1024
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  const size = (bytes / Math.pow(k, i)).toFixed(2)
  return `${size} ${units[i]}`
}

/**
 * 格式化分辨率
 * @param width 宽度
 * @param height 高度
 * @returns 分辨率字符串，如 1920x1080
 */
function formatResolution(width: number, height: number): string {
  return `${width} x ${height}`
}

/**
 * 处理打开文件
 * @param filePath 文件路径
 */
function handleOpenFile(filePath: string): void {
  emit('open-file', filePath)
}

/**
 * 处理打开文件所在文件夹
 * @param filePath 文件路径
 */
function handleOpenFolder(filePath: string): void {
  emit('open-folder', filePath)
}

/**
 * 处理分页变化
 * @param page 目标页码
 */
function handlePageChange(page: number): void {
  currentPage.value = page
}

/**
 * 处理每页条数变化
 * @param size 每页条数
 */
function handlePageSizeChange(size: number): void {
  pageSize.value = size
  currentPage.value = 1 // 切换每页条数时重置到第一页
}

/** 表格列定义 */
const columns: DataTableColumns<RecordFile> = [
  {
    title: '文件名',
    key: 'fileName',
    ellipsis: {
      tooltip: true,
    },
    minWidth: 200,
  },
  {
    title: '时长',
    key: 'duration',
    width: 100,
    align: 'center',
    render(row) {
      return formatDuration(row.duration)
    },
  },
  {
    title: '文件大小',
    key: 'fileSize',
    width: 100,
    align: 'center',
    render(row) {
      return formatFileSize(row.fileSize)
    },
  },
  {
    title: '分辨率',
    key: 'resolution',
    width: 130,
    align: 'center',
    render(row) {
      return formatResolution(row.width, row.height)
    },
  },
  {
    title: '录制时间',
    key: 'createdAt',
    width: 180,
    align: 'center',
  },
  {
    title: '操作',
    key: 'actions',
    width: 160,
    align: 'center',
    fixed: 'right',
    render(row) {
      return h(NSpace, { justify: 'center', size: 'small' }, {
        default: () => [
          h(
            NButton,
            {
              size: 'small',
              type: 'primary',
              quaternary: true,
              onClick: () => handleOpenFile(row.filePath),
            },
            { default: () => '打开文件' }
          ),
          h(
            NButton,
            {
              size: 'small',
              type: 'info',
              quaternary: true,
              onClick: () => handleOpenFolder(row.filePath),
            },
            { default: () => '打开目录' }
          ),
        ],
      })
    },
  },
]
</script>

<template>
  <div class="record-history">
    <!-- 列表标题区域 -->
    <div class="record-history__header">
      <h3 class="record-history__title">录制历史</h3>
      <span class="record-history__count">共 {{ totalItems }} 条记录</span>
    </div>

    <!-- 数据表格区域 -->
    <div class="record-history__content">
      <!-- 空状态 -->
      <NEmpty
        v-if="!loading && records.length === 0"
        description="暂无录制记录"
        class="record-history__empty"
      />

      <!-- 数据表格 -->
      <NDataTable
        v-else
        :columns="columns"
        :data="paginatedData"
        :loading="loading"
        :bordered="false"
        :single-line="false"
        :row-key="(row: RecordFile) => row.id"
        striped
        size="small"
        max-height="500"
      />
    </div>

    <!-- 分页区域 -->
    <div
      v-if="records.length > 0"
      class="record-history__footer"
    >
      <NSpace align="center" justify="space-between" style="width: 100%">
        <!-- 每页条数选择 -->
        <NSpace align="center" size="small">
          <span class="record-history__page-info">每页</span>
          <NButton
            v-for="size in [10, 20, 50]"
            :key="size"
            :type="pageSize === size ? 'primary' : 'default'"
            size="tiny"
            quaternary
            @click="handlePageSizeChange(size)"
          >
            {{ size }}
          </NButton>
          <span class="record-history__page-info">条</span>
        </NSpace>

        <!-- 分页信息与翻页 -->
        <NSpace align="center" size="small">
          <span class="record-history__page-info">
            第 {{ currentPage }} / {{ Math.ceil(totalItems / pageSize) }} 页
          </span>
          <NButton
            size="small"
            :disabled="currentPage <= 1"
            quaternary
            @click="handlePageChange(currentPage - 1)"
          >
            上一页
          </NButton>
          <NButton
            size="small"
            :disabled="currentPage >= Math.ceil(totalItems / pageSize)"
            quaternary
            @click="handlePageChange(currentPage + 1)"
          >
            下一页
          </NButton>
        </NSpace>
      </NSpace>
    </div>
  </div>
</template>

<style scoped>
/* 录制历史容器 */
.record-history {
  display: flex;
  flex-direction: column;
  width: 100%;
  padding: 16px;
  box-sizing: border-box;
}

/* 头部标题区域 */
.record-history__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

/* 标题文字 */
.record-history__title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: #333;
}

/* 记录总数 */
.record-history__count {
  font-size: 13px;
  color: #999;
}

/* 内容区域 */
.record-history__content {
  flex: 1;
  min-height: 200px;
}

/* 空状态 */
.record-history__empty {
  padding: 60px 0;
}

/* 底部分页区域 */
.record-history__footer {
  margin-top: 16px;
  padding-top: 12px;
  border-top: 1px solid #efeff5;
}

/* 分页信息文字 */
.record-history__page-info {
  font-size: 13px;
  color: #666;
}
</style>
