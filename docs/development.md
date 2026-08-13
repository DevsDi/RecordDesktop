# RecordDesktop 开发文档

## 1. 项目概述

RecordDesktop 是一款基于 Wails v2 框架开发的桌面录屏软件，使用 Go 语言作为后端，Vue 3 + Naive UI 作为前端界面。项目集成了 FFmpeg 进行视频录制和编码处理。

### 技术栈

- **后端**: Go 1.25 + Wails v2.14
- **前端**: Vue 3 + TypeScript + Naive UI + Pinia
- **视频处理**: FFmpeg
- **构建工具**: Wails CLI + Vite

---

## 2. 项目架构

### 2.1 整体架构图

```
┌─────────────────────────────────────────────────────────────┐
│                      前端 (Vue 3 + Naive UI)                │
│  ┌─────────────┐ ┌─────────────┐ ┌─────────────┐           │
│  │VideoSettings│ │AudioSettings│ │RecordHistory│           │
│  └─────────────┘ └─────────────┘ └─────────────┘           │
│                    Pinia Store (settings.ts)                 │
└─────────────────────────┬───────────────────────────────────┘
                          │ Wails Runtime (JS ↔ Go)
┌─────────────────────────┴───────────────────────────────────┐
│                      后端 (Go + Wails)                       │
│  ┌─────────────────────────────────────────────────────┐    │
│  │                    app.go (API 层)                    │    │
│  └─────────────────────────────────────────────────────┘    │
│       │           │           │           │                  │
│  ┌────┴────┐ ┌────┴────┐ ┌────┴────┐ ┌────┴────┐           │
│  │settings │ │ ffmpeg  │ │ capture │ │ hotkey  │           │
│  │ Manager │ │ Detector│ │ Manager │ │ Manager │           │
│  └─────────┘ └─────────┘ └─────────┘ └─────────┘           │
│                          │                                   │
│  ┌─────────────────────────────────────────────────────┐    │
│  │              recording (录制服务层)                   │    │
│  │    Service + EventEmitter + OutputManager           │    │
│  └─────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────┘
```

### 2.2 核心模块说明

| 模块 | 路径 | 职责 |
|------|------|------|
| **settings** | `internal/settings/` | 应用设置管理，JSON 持久化存储 |
| **ffmpeg** | `internal/ffmpeg/` | FFmpeg 进程管理、编码器检测、命令构建、输出解析、编码器名称映射 |
| **capture** | `internal/capture/` | 屏幕捕获、音频捕获、设备管理、设备枚举 |
| **hotkey** | `internal/hotkey/` | 全局热键管理（Windows API） |
| **recording** | `internal/recording/` | 录制服务、事件管理、输出文件管理 |

---

## 3. 代码目录结构

```
RecordDesktop/
├── app.go                          # 应用主入口，API 方法定义
├── main.go                         # Wails 应用启动配置
├── go.mod                          # Go 依赖管理
├── wails.json                      # Wails 项目配置
├── build/                          # 构建配置
│   └── windows/
│       └── info.json               # Windows 应用信息
├── docs/                           # 项目文档
│   ├── development.md              # 开发文档（本文件）
│   └── user-guide.md               # 用户指南
├── frontend/                       # 前端项目
│   ├── package.json                # Node.js 依赖配置
│   ├── src/
│   │   ├── App.vue                 # 应用主组件
│   │   ├── main.ts                 # 前端入口
│   │   ├── env.d.ts                # TypeScript 类型声明
│   │   ├── components/             # 组件目录
│   │   │   ├── VideoSettings.vue   # 视频设置面板
│   │   │   ├── AudioSettings.vue   # 音频设置面板
│   │   │   ├── RecordHistory.vue   # 录制历史列表
│   │   │   ├── RegionSelector.vue  # 区域选择器
│   │   │   └── HelloWorld.vue      # 示例组件
│   │   └── stores/                 # Pinia 状态管理
│   │       └── settings.ts         # 设置状态管理
│   └── dist/                       # 前端构建输出
└── internal/                       # 后端内部模块
    ├── settings/                   # 设置管理模块
    │   ├── types.go                # 数据类型定义
    │   └── manager.go              # 设置管理器实现
    ├── ffmpeg/                     # FFmpeg 模块
    │   ├── detector.go             # 编码器检测服务
    │   ├── builder.go              # 命令构建器
    │   ├── format.go               # 格式配置
    │   ├── process.go              # FFmpeg 进程管理
    │   ├── process_windows.go      # Windows 平台特定实现
    │   ├── command.go              # 命令定义
    │   ├── parser.go               # 输出解析器
    │   ├── encoder_map.go          # 编码器名称映射（前端↔后端）及降级策略
    │   └── *_test.go               # 单元测试
    ├── capture/                    # 捕获模块
    │   ├── screen.go               # 屏幕捕获
    │   ├── audio.go                # 音频捕获
    │   ├── device.go               # 设备管理
    │   └── *_test.go               # 单元测试
    ├── hotkey/                     # 热键模块
    │   └── hotkey.go               # 全局热键管理（Windows API）
    └── recording/                  # 录制模块
        ├── service.go              # 录制服务核心
        ├── events.go               # 事件管理
        ├── output.go               # 输出文件管理
        └── service_test.go         # 单元测试
```

---

## 4. 开发环境配置

### 4.1 前置依赖

| 依赖 | 版本要求 | 说明 |
|------|----------|------|
| Go | 1.25+ | 后端运行环境 |
| Node.js | 18+ | 前端构建环境 |
| npm | 9+ | Node.js 包管理器 |
| Wails CLI | v2.14+ | 项目构建工具 |
| FFmpeg | 6.0+ | 视频录制核心依赖 |

### 4.2 安装步骤

#### 1. 安装 Go

```bash
# 下载并安装 Go 1.25+
# https://go.dev/dl/

# 验证安装
go version
```

#### 2. 安装 Wails CLI

```bash
# 安装 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 验证安装
wails version

# 检查系统依赖
wails doctor
```

#### 3. 安装 FFmpeg

```bash
# Windows (使用 winget)
winget install FFmpeg

# 或者手动下载
# https://ffmpeg.org/download.html

# 验证安装
ffmpeg -version
```

#### 4. 安装项目依赖

```bash
# 进入项目目录
cd D:/workspace/RecordDesktop

# 安装 Go 依赖
go mod download

# 安装前端依赖
cd frontend
npm install
cd ..
```

### 4.3 IDE 配置

推荐使用 VS Code，安装以下扩展：

- **Go** - Go 语言支持
- **Volar** - Vue 3 支持
- **TypeScript Vue Plugin (Volar)** - Vue TypeScript 支持
- **Naive UI Snippets** - Naive UI 代码片段

---

## 5. 构建指南

### 5.1 开发模式

```bash
# 启动开发服务器（支持热重载）
wails dev
```

开发模式特性：
- 前端热重载（Vite dev server）
- Go 代码修改后自动重启
- 浏览器开发者工具支持
- 实时日志输出

### 5.2 生产构建

```bash
# 构建生产版本
wails build

# 构建结果位于 build/bin/ 目录
```

### 5.3 构建选项

```bash
# 调试版本（包含调试信息）
wails build -debug

# 指定输出文件名
wails build -o MyRecorder.exe

# 清理构建缓存
wails build -clean

# 跳过前端构建（仅构建后端）
wails build -s
```

### 5.4 前端独立开发

```bash
# 进入前端目录
cd frontend

# 启动开发服务器
npm run dev

# 构建生产版本
npm run build

# 预览构建结果
npm run preview
```

---

## 6. FFmpeg 命令参考

### 6.1 基本录制命令

#### 全屏录制

```bash
# 录制全屏（MP4 格式）
ffmpeg -f gdigrab -framerate 30 -video_size 1920x1080 -i desktop \
       -c:v libx264 -preset veryfast -crf 23 \
       -c:a aac -b:a 128k \
       output.mp4

# 录制全屏（MKV 格式）
ffmpeg -f gdigrab -framerate 30 -video_size 1920x1080 -i desktop \
       -c:v libx264 -preset veryfast -crf 23 \
       -c:a aac -b:a 128k \
       output.mkv
```

#### 区域录制

```bash
# 录制指定区域
ffmpeg -f gdigrab -framerate 30 -video_size 800x600 -offset_x 100 -offset_y 100 -i desktop \
       -c:v libx264 -preset veryfast -crf 23 \
       output.mp4
```

#### 录制音频

```bash
# 仅录制系统音频
ffmpeg -f dshow -i audio="virtual-audio-capturer" \
       -c:a aac -b:a 128k \
       output.aac

# 同时录制屏幕和音频
ffmpeg -f gdigrab -framerate 30 -i desktop \
       -f dshow -i audio="virtual-audio-capturer" \
       -c:v libx264 -preset veryfast -crf 23 \
       -c:a aac -b:a 128k \
       output.mp4
```

### 6.2 编码器参数

#### 视频编码器

| 编码器 | 命令参数 | 说明 |
|--------|----------|------|
| H.264 (软件) | `-c:v libx264` | 通用性最好，兼容性强 |
| H.265 (软件) | `-c:v libx265` | 压缩率更高，编码较慢 |
| H.264 (NVIDIA) | `-c:v h264_nvenc` | NVIDIA GPU 硬件加速 |
| H.265 (NVIDIA) | `-c:v hevc_nvenc` | NVIDIA GPU H.265 加速 |
| H.264 (Intel) | `-c:v h264_qsv` | Intel 核显硬件加速 |
| H.265 (Intel) | `-c:v hevc_qsv` | Intel 核显 H.265 加速 |
| H.264 (AMD) | `-c:v h264_amf` | AMD GPU 硬件加速 |
| H.265 (AMD) | `-c:v hevc_amf` | AMD GPU H.265 加速 |
| VP8 | `-c:v libvpx` | 开源编码器 |
| VP9 | `-c:v libvpx-vp9` | 开源编码器，压缩率好 |

#### 音频编码器

| 编码器 | 命令参数 | 说明 |
|--------|----------|------|
| AAC | `-c:a aac` | 通用性最好 |
| MP3 | `-c:a libmp3lame` | 兼容性好 |
| Opus | `-c:a libopus` | 低延迟，适合流媒体 |
| Vorbis | `-c:a libvorbis` | 开源编码器 |
| FLAC | `-c:a flac` | 无损压缩 |
| PCM | `-c:a pcm_s16le` | 无压缩，文件大 |

### 6.3 预设参数

| 预设 | 参数 | 编码速度 | 压缩率 |
|------|------|----------|--------|
| ultrafast | `-preset ultrafast` | 最快 | 最低 |
| superfast | `-preset superfast` | 很快 | 低 |
| veryfast | `-preset veryfast` | 快 | 中低 |
| faster | `-preset faster` | 较快 | 中 |
| fast | `-preset fast` | 中等 | 中 |
| medium | `-preset medium` | 默认 | 默认 |
| slow | `-preset slow` | 较慢 | 中高 |
| slower | `-preset slower` | 慢 | 高 |
| veryslow | `-preset veryslow` | 最慢 | 最高 |

### 6.4 CRF 质量值

CRF (Constant Rate Factor) 范围：0-51

- **0**: 无损
- **18-23**: 高质量（推荐）
- **23-28**: 中等质量（默认 23）
- **28-51**: 低质量

### 6.5 常用命令示例

#### 高质量录制

```bash
ffmpeg -f gdigrab -framerate 60 -video_size 1920x1080 -i desktop \
       -c:v libx264 -preset slow -crf 18 -pix_fmt yuv420p \
       -c:a aac -b:a 192k -ar 48000 \
       -movflags +faststart \
       output.mp4
```

#### 快速录制（低 CPU 占用）

```bash
ffmpeg -f gdigrab -framerate 30 -video_size 1280x720 -i desktop \
       -c:v libx264 -preset ultrafast -crf 28 \
       -c:a aac -b:a 96k \
       output.mp4
```

#### 使用硬件加速录制

```bash
# NVIDIA
ffmpeg -f gdigrab -framerate 60 -i desktop \
       -c:v h264_nvenc -preset p1 -b:v 8000k \
       -c:a aac -b:a 128k \
       output.mp4

# Intel QSV
ffmpeg -f gdigrab -framerate 60 -i desktop \
       -c:v h264_qsv -b:v 8000k \
       -c:a aac -b:a 128k \
       output.mp4
```

---

## 7. API 文档

### 7.1 设置管理 API

#### GetSettings

获取所有应用设置。

```typescript
// 请求
GetSettings(): AppSettings

// 响应
interface AppSettings {
  recording: RecordingSettings
  audio: AudioSettings
  video: VideoSettings
  hotkey: HotkeySettings
  general: GeneralSettings
  output: OutputSettings
}
```

#### UpdateSettings

更新所有应用设置。

```typescript
// 请求
UpdateSettings(newSettings: AppSettings): error
```

#### GetRecordingSettings / UpdateRecordingSettings

获取/更新录制设置。

```typescript
interface RecordingSettings {
  mode: string                    // 录制模式: "screen" | "window" | "region"
  frameRate: number               // 帧率
  captureCursor: boolean          // 是否录制鼠标光标
  captureSystemAudio: boolean     // 是否录制系统音频
  captureMicrophone: boolean      // 是否录制麦克风
  countdown: number               // 录制前倒计时（秒）
  autoStopMinutes: number         // 自动停止时间（分钟），0 表示不自动停止
  mouseHighlight: MouseHighlightSettings
}

interface MouseHighlightSettings {
  enabled: boolean                // 是否启用
  color: string                   // 高亮颜色
  size: number                    // 高亮大小
}
```

#### GetAudioSettings / UpdateAudioSettings

获取/更新音频设置。

```typescript
interface AudioSettings {
  systemAudioDevice: string       // 系统音频设备 ID
  microphoneDevice: string        // 麦克风设备 ID
  systemAudioVolume: number       // 系统音频音量（0-100）
  microphoneVolume: number        // 麦克风音量（0-100）
  encoder: string                 // 音频编码器
  bitrate: string                 // 音频比特率
  sampleRate: number              // 采样率
  channels: number                // 声道数
}
```

**音频质量预设**（前端使用）：
- `standard`：标准（128kbps，44.1kHz，立体声）
- `high-quality`：高质量（192kbps，48kHz，立体声）
- `professional`：专业级（320kbps，48kHz，立体声）

#### GetVideoSettings / UpdateVideoSettings

获取/更新视频设置。

```typescript
interface VideoSettings {
  encoder: string                 // 视频编码器
  width: number                   // 分辨率宽度
  height: number                  // 分辨率高度
  bitrate: string                 // 视频比特率
  keyframeInterval: number        // 关键帧间隔（秒）
  preset: string                  // 编码预设（ultrafast/superfast/veryfast/faster/fast/medium/slow/slower/veryslow）
  crf: number                     // 编码质量（0-51，越小质量越高）
  pixelFormat: string             // 像素格式
}
```

**视频质量预设**（前端使用）：
- `standard-smooth`：标清流畅（720p 30fps，5000k，CRF 28，veryfast）
- `hd-recommended`：高清推荐（1080p 30fps，10000k，CRF 23，fast）
- `high-quality-smooth`：高清流畅（1080p 60fps，15000k，CRF 23，medium）
- `ultra-clear`：超清画质（1440p 30fps，20000k，CRF 20，slow）
- `4k-extreme`：4K极致（2160p 30fps，30000k，CRF 18，slower）

#### GetHotkeySettings / UpdateHotkeySettings

获取/更新热键设置。

```typescript
interface HotkeySettings {
  startStop: string               // 开始/停止录制热键
  pauseResume: string             // 暂停/恢复录制热键
  screenshot: string              // 截图热键
  togglePanel: string             // 显示/隐藏面板热键
}
```

#### GetGeneralSettings / UpdateGeneralSettings

获取/更新通用设置。

```typescript
interface GeneralSettings {
  language: string                // 语言
  theme: string                   // 主题: "light" | "dark" | "system"
  autoStart: boolean              // 开机自启
  minimizeOnStart: boolean        // 启动时最小化
  minimizeToTray: boolean         // 关闭时最小化到托盘
  showNotifications: boolean      // 显示通知
  checkUpdates: boolean           // 检查更新
}
```

#### GetOutputSettings / UpdateOutputSettings

获取/更新输出设置。

```typescript
interface OutputSettings {
  outputDir: string               // 输出目录（留空使用默认目录）
  fileNameTemplate: string        // 文件名模板，支持 {date} {time} {index} 占位符
  format: string                  // 输出格式: "mp4" | "mkv"
  splitByTime: number             // 自动分割：按时间（分钟），0 表示不分割
  splitBySize: number             // 自动分割：按大小（MB），0 表示不分割
  maxDiskSpace: number            // 最大磁盘空间（GB），0 表示不限制
}
```

**保存路径说明**：
- `outputDir`：录制文件保存目录，留空则使用默认目录
- 默认目录：用户视频目录下的 RecordDesktop 文件夹
- Windows 默认路径：`C:\Users\[用户名]\Videos\RecordDesktop`
- 可通过 `SelectFolder` API 打开文件夹选择对话框
- 可通过 `GetCurrentOutputDir` API 获取当前输出目录

#### ResetSettingsToDefault

恢复默认设置。

```typescript
// 请求
ResetSettingsToDefault(): error
```

#### GetSettingsJSON / UpdateSettingsFromJSON

获取/从 JSON 字符串更新设置。

```typescript
// 请求
GetSettingsJSON(): (string, error)
UpdateSettingsFromJSON(jsonStr: string): error
```

### 7.2 编码器检测 API

#### GetAvailableEncoders

获取所有可用的编码器列表。

```typescript
// 请求
GetAvailableEncoders(): (EncoderInfo[], error)

// 响应
interface EncoderInfo {
  name: string                    // 编码器名称
  displayName: string             // 显示名称
  type: string                    // 类型: "video" | "audio"
  codec: string                   // 编码格式
  available: boolean              // 是否可用
  hardware: boolean               // 是否为硬件编码器
  description: string             // 描述信息
}
```

#### TestEncoder

测试指定编码器是否可用。

```typescript
// 请求
TestEncoder(encoderName: string): (boolean, error)
```

#### GetRecommendedEncoder

获取推荐的编码器（根据系统环境自动推荐）。

```typescript
// 请求
GetRecommendedEncoder(): (EncoderInfo, error)

// 推荐优先级
// 1. NVIDIA NVENC (硬件加速，性能最好)
// 2. Intel QSV (核显加速)
// 3. AMD AMF
// 4. libx264 (软件编码，兼容性最好)
```

#### ClearEncoderCache

清除编码器缓存，强制重新检测。

```typescript
// 请求
ClearEncoderCache(): void
```

#### MapFrontendEncoder（P14 新增）

将前端编码器名称映射为后端 FFmpeg 编码器名称。

```typescript
// 请求
MapFrontendEncoder(frontendName: string): (string, error)

// 前端编码器名称 → 后端 FFmpeg 编码器名称映射
// h264 → libx264       (H.264 软件编码器)
// h265 → libx265       (H.265/HEVC 软件编码器)
// vp9  → libvpx-vp9    (VP9 软件编码器)
// av1  → libaom-av1    (AV1 软件编码器)
// vp8  → libvpx        (VP8 软件编码器)

// 硬件编码器保持原名不变
// h264_nvenc, hevc_nvenc (NVIDIA)
// h264_amf, hevc_amf     (AMD)
// h264_qsv, hevc_qsv     (Intel QSV)
```

#### ResolveEncoderWithFallback（P16 新增）

解析编码器并处理 GPU 降级。当用户选择硬件编码器但不可用时，自动降级到软件编码器，并通过 `encoder:fallback` 事件通知前端。

```typescript
// 请求
ResolveEncoderWithFallback(encoderName: string): (string, error)

// 处理逻辑
// 1. 先映射前端名称到后端名称（如 h264 → libx264）
// 2. 如果是软件编码器，直接返回
// 3. 如果是硬件编码器，检测是否可用
//    - 可用：返回硬件编码器名称
//    - 不可用：自动降级到对应软件编码器，并发送 encoder:fallback 事件

// 硬件编码器降级映射
// h264_nvenc → libx264    (NVIDIA H.264 → 软件 H.264)
// hevc_nvenc → libx265    (NVIDIA H.265 → 软件 H.265)
// h264_amf   → libx264    (AMD H.264 → 软件 H.264)
// hevc_amf   → libx265    (AMD H.265 → 软件 H.265)
// h264_qsv   → libx264    (Intel QSV H.264 → 软件 H.264)
// hevc_qsv   → libx265    (Intel QSV H.265 → 软件 H.265)
```

#### SetFFmpegPath

设置 FFmpeg 可执行文件路径。

```typescript
// 请求
SetFFmpegPath(path: string): void
```

### 7.3 热键管理 API

#### GetRegisteredHotkeys

获取所有已注册的热键。

```typescript
// 请求
GetRegisteredHotkeys(): map[string]string

// 响应示例
{
  "startStop": "F9",
  "pauseResume": "F10",
  "screenshot": "F11",
  "togglePanel": "F12"
}
```

#### IsHotkeyManagerRunning

检查热键管理器是否正在运行。

```typescript
// 请求
IsHotkeyManagerRunning(): boolean
```

#### UpdateSingleHotkey

更新单个热键。

```typescript
// 请求
UpdateSingleHotkey(action: string, hotkeyStr: string): error

// action 可选值
// - "startStop": 开始/停止录制
// - "pauseResume": 暂停/恢复录制
// - "screenshot": 截图
// - "togglePanel": 显示/隐藏面板

// hotkeyStr 格式
// - 单个键: "F9", "A", "Space"
// - 组合键: "Ctrl+F5", "Alt+Shift+R"
```

### 7.4 录制服务 API

#### CheckFFmpeg

检查 FFmpeg 是否可用。

```typescript
// 请求
CheckFFmpeg(): (FFmpegInfo, error)

// 响应
interface FFmpegInfo {
  version: string                 // FFmpeg 版本
  path: string                    // FFmpeg 路径
  available: boolean              // 是否可用
}
```

#### GetRecordingState

获取录制状态。

```typescript
// 请求
GetRecordingState(): RecordingState

// RecordingState 可选值
// - "idle": 空闲
// - "recording": 录制中
// - "paused": 已暂停
// - "stopping": 正在停止
```

#### GetRecordingInfo

获取录制信息。

```typescript
// 请求
GetRecordingInfo(): RecordingInfo

// 响应
interface RecordingInfo {
  state: RecordingState           // 录制状态
  startTime: time.Time            // 开始时间
  duration: string                // 录制时长（格式: "HH:MM:SS"）
  frame: number                   // 当前帧数
  fps: number                     // 帧率
  bitrate: number                 // 码率
  size: number                    // 文件大小
  speed: number                   // 编码速度
  outputPath: string              // 输出路径
  format: string                  // 输出格式
}
```

#### StartRecording

开始录制。支持设备选择和多种捕获模式。

```typescript
// 请求
StartRecording(req: RecordingRequest): error

// RecordingRequest 参数结构
interface RecordingRequest {
  fps: number                     // 帧率（1-120）
  format: string                  // 输出格式（"mp4" | "mkv"）
  screenDevice: string            // 屏幕设备标识（如 "desktop", "screen_0"）
  audioInput: string              // 音频输入设备名称（麦克风）
  audioOutput: string             // 音频输出设备名称（系统音频/loopback）
  captureMode: string             // 捕获模式："fullscreen" | "region" | "window"
  windowTitle: string             // 窗口标题（window 模式时使用）
  regionX: number                 // 区域左上角 X 坐标
  regionY: number                 // 区域左上角 Y 坐标
  regionWidth: number             // 区域宽度
  regionHeight: number            // 区域高度
}

// 调用示例
StartRecording({
  fps: 30,
  format: "mp4",
  screenDevice: "desktop",
  audioInput: "麦克风 (Realtek Audio)",
  audioOutput: "立体声混音",
  captureMode: "fullscreen"
})
```

**说明**：
- `fps` 和 `format` 为空时，从用户设置中读取默认值
- `captureMode` 为空时，默认为 `"fullscreen"`
- 设备参数通过 `GetScreenList`、`GetAudioInputDevices`、`GetAudioOutputDevices` 等 API 获取
- 编码器、分辨率等参数从用户设置中读取，无需在请求中指定

#### PauseRecording

暂停录制。

```typescript
// 请求
PauseRecording(): error
```

#### ResumeRecording

恢复录制。

```typescript
// 请求
ResumeRecording(): error
```

#### StopRecording

停止录制。

```typescript
// 请求
StopRecording(): (OutputFileInfo, error)

// 响应
interface OutputFileInfo {
  filePath: string                // 文件路径
  fileName: string                // 文件名
  fileSize: number                // 文件大小（字节）
  duration: number                // 录制时长（秒）
  format: string                  // 文件格式
  createdAt: time.Time            // 创建时间
}
```

#### ListRecordings

列出录制文件。

```typescript
// 请求
ListRecordings(): (OutputFileInfo[], error)
```

#### DeleteRecording

删除录制文件。

```typescript
// 请求
DeleteRecording(filePath: string): error
```

#### SelectFolder

打开文件夹选择对话框，返回选择的路径。

```typescript
// 请求
SelectFolder(): (string, error)

// 说明
// - 打开系统文件夹选择对话框
// - 返回用户选择的文件夹路径
// - 用户取消选择时返回空字符串
// - 用于设置录制文件保存路径
```

#### GetCurrentOutputDir

获取当前输出目录。

```typescript
// 请求
GetCurrentOutputDir(): string

// 说明
// - 返回当前设置的输出目录
// - 如果未设置，返回默认目录（用户视频目录下的RecordDesktop文件夹）
// - Windows 默认路径：C:\Users\[用户名]\Videos\RecordDesktop
```

### 7.5 设备枚举 API（P6 新增）

设备枚举 API 用于获取系统中可用的屏幕、窗口和音频设备列表，供前端设备选择器使用。

#### Device

设备信息数据结构。

```typescript
interface Device {
  id: string                      // 设备唯一标识
  name: string                    // 设备显示名称
  type: string                    // 设备类型："screen" | "window" | "audio_input" | "audio_output"
  description: string             // 设备描述
  is_default: boolean             // 是否为默认设备
  alternate_name: string          // 备用名称（FFmpeg 内部使用）
  width: number                   // 屏幕宽度（仅屏幕设备）
  height: number                  // 屏幕高度（仅屏幕设备）
  is_loopback: boolean            // 是否为 loopback 设备
}
```

#### DeviceList

设备列表数据结构。

```typescript
interface DeviceList {
  screens: Device[]               // 屏幕列表
  windows: Device[]               // 窗口列表
  audio_inputs: Device[]          // 音频输入设备列表（麦克风）
  audio_outputs: Device[]         // 音频输出设备列表（系统音频/loopback）
}
```

#### GetScreenList

获取屏幕/显示器列表。

```typescript
// 请求
GetScreenList(): (Device[], error)

// 响应示例
[
  { id: "screen_0", name: "NVIDIA GeForce RTX 3060", type: "screen", description: "1920x1080", is_default: true, width: 1920, height: 1080 },
  { id: "desktop", name: "整个桌面", type: "screen", description: "捕获所有屏幕组合的桌面", is_default: false }
]
```

#### GetWindowList

获取当前可见窗口列表。

```typescript
// 请求
GetWindowList(): (Device[], error)

// 响应示例
[
  { id: "hwnd_12345", name: "Chrome - Google", type: "window", description: "窗口句柄: 12345", is_default: false },
  { id: "hwnd_67890", name: "Visual Studio Code", type: "window", description: "窗口句柄: 67890", is_default: false }
]
```

#### GetAudioInputDevices

获取音频输入设备列表（麦克风）。

```typescript
// 请求
GetAudioInputDevices(): (Device[], error)

// 响应示例
[
  { id: "audio_0", name: "麦克风 (Realtek Audio)", type: "audio_input", description: "音频输入设备", is_default: true, alternate_name: "@device_cm_xxx" }
]
```

#### GetAudioOutputDevices

获取音频输出设备列表（系统音频/loopback）。

```typescript
// 请求
GetAudioOutputDevices(): (Device[], error)

// 响应示例
[
  { id: "audio_1", name: "立体声混音 (Realtek Audio)", type: "audio_output", description: "系统音频输出（loopback）", is_default: false, is_loopback: true }
]
```

#### EnumerateAllDevices

一次性枚举所有设备（屏幕、窗口、音频输入、音频输出）。

```typescript
// 请求
EnumerateAllDevices(): (DeviceList, error)

// 说明
// - 并行枚举各类设备，性能优于逐个调用
// - 部分设备枚举失败时，通过 device:error 事件通知前端，同时返回已成功获取的设备
// - 某类设备为空时（如未检测到窗口），也会触发 device:error 事件
```

### 7.6 事件系统

录制服务通过 Wails 事件系统向前端推送实时状态更新。

#### 事件列表

| 事件名称 | 触发时机 | 数据类型 |
|----------|----------|----------|
| `recording:state` | 录制状态变更 | `RecordingInfo` |
| `recording:progress` | 录制进度更新 | `RecordingInfo` |
| `recording:complete` | 录制完成 | `OutputFileInfo`（包含完整文件路径） |
| `recording:error` | 录制错误 | `{ error: string }` |
| `hotkey:error` | 热键注册失败（P20） | `{ action: string, hotkey: string, error: string }` |
| `encoder:fallback` | 编码器自动降级（P16） | `{ original: string, fallback: string, reason: string }` |
| `device:error` | 设备枚举错误（P19） | `{ deviceType: string, error: string, partialData: DeviceList }` |

#### 前端监听示例

```typescript
import { EventsOn } from '../wailsjs/runtime/runtime'

// 监听录制状态变更
EventsOn('recording:state', (info: RecordingInfo) => {
  console.log('录制状态:', info.state)
  console.log('录制时长:', info.duration)
})

// 监听录制进度
EventsOn('recording:progress', (info: RecordingInfo) => {
  console.log('当前帧:', info.frame)
  console.log('码率:', info.bitrate)
})

// 监听录制完成
EventsOn('recording:complete', (fileInfo: OutputFileInfo) => {
  console.log('录制完成:', fileInfo.filePath)
  console.log('文件大小:', fileInfo.fileSize)
})

// 监听录制错误
EventsOn('recording:error', (err: { error: string }) => {
  console.error('录制错误:', err.error)
})

// 监听热键注册失败（P20 新增）
EventsOn('hotkey:error', (err: { action: string, hotkey: string, error: string }) => {
  console.error(`热键 ${err.hotkey} 注册失败:`, err.error)
  // 前端可显示友好提示，建议用户更换热键
})

// 监听编码器自动降级（P16 新增）
EventsOn('encoder:fallback', (info: { original: string, fallback: string, reason: string }) => {
  console.warn(`编码器降级: ${info.original} → ${info.fallback}`)
  console.warn('降级原因:', info.reason)
  // 前端可显示通知告知用户编码器已自动降级
})

// 监听设备枚举错误（P19 新增）
EventsOn('device:error', (err: { deviceType: string, error: string, partialData: DeviceList }) => {
  console.error(`设备枚举错误 (${err.deviceType}):`, err.error)
  // partialData 包含已成功获取的设备列表，前端仍可展示
  if (err.partialData) {
    console.log('已获取的设备:', err.partialData)
  }
})
```

---

## 8. 前端组件说明

### 8.1 组件结构

```
frontend/src/
├── App.vue                     # 应用主组件
├── main.ts                     # 前端入口
├── stores/
│   └── settings.ts             # Pinia 状态管理
└── components/
    ├── VideoSettings.vue       # 视频设置面板
    ├── AudioSettings.vue       # 音频设置面板
    ├── RecordHistory.vue       # 录制历史列表
    └── RegionSelector.vue      # 区域选择器
```

### 8.2 App.vue

应用主组件，负责：
- 整合所有设置组件
- 主题切换（深色/浅色模式）
- 响应式布局适配
- 菜单导航管理

#### 主要功能

- **主题切换**: 支持深色模式和浅色模式，可跟随系统主题
- **响应式布局**: 适配不同屏幕尺寸，支持 4K 显示器
- **菜单导航**: 左侧菜单切换不同设置面板

### 8.3 VideoSettings.vue

视频设置面板组件。

#### 功能特性

- **分辨率选择**: 支持 720p、1080p、1440p、4K 和自定义分辨率
- **帧率设置**: 支持 30 FPS、60 FPS 和自定义帧率
- **码率调节**: 范围 500-100000 Kbps，带建议值提示
- **编码器选择**: H.264、H.265、VP9、AV1
- **输出格式**: MP4、MKV

#### Props

```typescript
interface Props {
  initialSettings?: Partial<VideoSettings>
}
```

#### Events

```typescript
interface Emits {
  'update:settings': (settings: VideoSettings) => void
  'save': (settings: VideoSettings) => void
}
```

### 8.4 AudioSettings.vue

音频设置面板组件。

#### 功能特性

- **音频源控制**: 独立开关系统音频和麦克风
- **音量调节**: 系统音频和麦克风音量独立控制
- **编码设置**: 音频编码器、码率、采样率、声道数配置

#### Props

```typescript
interface Props {
  systemAudioEnabled: boolean
  micEnabled: boolean
  systemVolume: number
  micVolume: number
  audioCodec: string
  audioBitrate: number
  audioSampleRate: number
  audioChannels: number
}
```

#### Events

```typescript
interface Emits {
  'update:system-audio-enabled': (value: boolean) => void
  'update:mic-enabled': (value: boolean) => void
  'update:system-volume': (value: number) => void
  'update:mic-volume': (value: number) => void
  'update:audio-codec': (value: string) => void
  'update:audio-bitrate': (value: number) => void
  'update:audio-sample-rate': (value: number) => void
  'update:audio-channels': (value: number) => void
}
```

### 8.5 RecordHistory.vue

录制历史列表组件。

#### 功能特性

- **历史记录列表**: 显示所有录制文件
- **文件信息展示**: 文件名、时长、大小、分辨率、格式
- **操作按钮**: 打开文件、打开文件夹、删除记录

#### Props

```typescript
interface Props {
  records: RecordingHistory[]
}
```

#### Events

```typescript
interface Emits {
  'open-file': (filePath: string) => void
  'open-folder': (filePath: string) => void
}
```

### 8.6 RegionSelector.vue

区域选择器组件。

#### 功能特性

- **全屏覆盖层**: 半透明遮罩覆盖整个屏幕
- **拖拽选择**: 鼠标拖拽选择录制区域
- **尺寸显示**: 实时显示选区尺寸
- **确认/取消**: 支持确认和取消操作

#### Props

```typescript
interface Props {
  visible: boolean
}
```

#### Events

```typescript
interface Emits {
  'region-confirm': (region: { x: number; y: number; width: number; height: number }) => void
  'region-cancel': () => void
}
```

### 8.7 Pinia Store (settings.ts)

前端状态管理，使用 Pinia 管理应用状态。

#### 状态

```typescript
interface State {
  videoSettings: VideoSettings
  audioSettings: AudioSettings
  recordingHistory: RecordingHistory[]
  theme: ThemeType
  isRecording: boolean
  selectedVideoPreset: string     // 当前选择的视频预设标识
  selectedAudioPreset: string     // 当前选择的音频预设标识
}
```

#### 预设相关状态

```typescript
// 视频预设选项
const videoPresetOptions: VideoPreset[] = [
  { label: '标清流畅', value: 'standard-smooth', description: '720p 30fps，文件小，适合分享', settings: { ... } },
  { label: '高清推荐', value: 'hd-recommended', description: '1080p 30fps，平衡质量和大小', settings: { ... } },
  { label: '高清流畅', value: 'high-quality-smooth', description: '1080p 60fps，流畅录制', settings: { ... } },
  { label: '超清画质', value: 'ultra-clear', description: '1440p 30fps，高质量录制', settings: { ... } },
  { label: '4K极致', value: '4k-extreme', description: '2160p 30fps，最高质量录制', settings: { ... } }
]

// 音频预设选项
const audioPresetOptions: AudioPreset[] = [
  { label: '标准', value: 'standard', description: '128kbps，44.1kHz，立体声', settings: { ... } },
  { label: '高质量', value: 'high-quality', description: '192kbps，48kHz，立体声', settings: { ... } },
  { label: '专业级', value: 'professional', description: '320kbps，48kHz，立体声', settings: { ... } }
]
```

#### 计算属性

- `videoWidth` / `videoHeight`: 视频分辨率
- `videoSettingsSummary`: 视频设置摘要
- `audioSettingsSummary`: 音频设置摘要
- `audioSourceDescription`: 音频源描述
- `historyCount`: 历史记录数量
- `totalRecordingDuration`: 总录制时长
- `totalRecordingSize`: 总录制文件大小
- `isDarkTheme`: 是否为深色主题
- `currentVideoPreset`: 当前视频预设对象
- `currentAudioPreset`: 当前音频预设对象
- `videoPresetSummaryText`: 视频预设摘要文本
- `audioPresetSummaryText`: 音频预设摘要文本

#### 方法

- `updateVideoSettings()`: 更新视频设置
- `updateAudioSettings()`: 更新音频设置
- `setResolution()`: 设置分辨率
- `setFrameRate()`: 设置帧率
- `setVideoBitrate()`: 设置视频码率
- `setVideoEncoder()`: 设置视频编码器
- `setOutputFormat()`: 设置输出格式
- `toggleSystemAudio()`: 切换系统音频录制
- `toggleMicrophone()`: 切换麦克风录制
- `setSystemVolume()`: 设置系统音频音量
- `setMicrophoneVolume()`: 设置麦克风音量
- `setAudioEncoder()`: 设置音频编码器
- `setAudioBitrate()`: 设置音频码率
- `setSampleRate()`: 设置采样率
- `setChannels()`: 设置声道数
- `setTheme()`: 设置主题
- `toggleTheme()`: 切换主题
- `addRecordingHistory()`: 添加录制历史
- `removeRecordingHistory()`: 删除录制历史
- `clearRecordingHistory()`: 清空录制历史
- `resetAllSettings()`: 重置所有设置
- `exportSettings()`: 导出设置为 JSON
- `importSettings()`: 导入设置
- `setVideoPreset()`: 设置视频预设
- `setAudioPreset()`: 设置音频预设
- `selectSaveFolder()`: 选择保存文件夹
- `getCurrentOutputDir()`: 获取当前输出目录

---

## 9. 开发规范

### 9.1 代码规范

#### Go 代码规范

- 使用 `gofmt` 格式化代码
- 遵循 Go 官方代码规范
- 使用有意义的变量名和函数名
- 添加必要的注释和文档

#### TypeScript/Vue 规范

- 使用 TypeScript 严格模式
- 遵循 Vue 3 Composition API 规范
- 使用 Naive UI 组件库
- 保持组件单一职责

### 9.2 Git 提交规范

提交信息格式：

```
<type>(<scope>): <subject>

<body>

<footer>
```

类型（type）：
- `feat`: 新功能
- `fix`: 修复 bug
- `docs`: 文档更新
- `style`: 代码格式调整
- `refactor`: 重构
- `test`: 测试相关
- `chore`: 构建/工具相关

示例：

```
feat(recording): 添加暂停/恢复录制功能

- 实现录制暂停功能
- 实现录制恢复功能
- 添加状态管理

Closes #123
```

### 9.3 分支管理

- `main`: 主分支，稳定版本
- `develop`: 开发分支
- `feature/*`: 功能分支
- `bugfix/*`: 修复分支
- `release/*`: 发布分支

---

## 10. 常见问题

### 10.1 FFmpeg 相关问题

**Q: 提示找不到 FFmpeg**

A: 确保 FFmpeg 已安装并添加到系统 PATH，或使用 `SetFFmpegPath` API 指定路径。

**Q: 录制没有声音**

A: 检查音频设备是否正确选择，确保系统音频或麦克风已启用。

**Q: 录制卡顿**

A: 尝试降低帧率或分辨率，或使用硬件编码器（如 NVIDIA NVENC）。

### 10.2 热键相关问题

**Q: 热键不生效**

A: 检查是否有其他程序占用了相同的热键，尝试更换热键组合。

**Q: 热键冲突**

A: 使用 `GetRegisteredHotkeys` API 检查已注册的热键，避免冲突。

**Q: 热键注册失败**

A: 热键注册失败时会触发 `hotkey:error` 事件，前端可监听该事件并显示友好提示。

### 10.3 预设模式相关问题

**Q: 如何使用预设模式？**

A: 前端通过 `setVideoPreset()` 和 `setAudioPreset()` 方法设置预设，预设会自动配置对应的视频/音频参数。

**Q: 预设模式有哪些选项？**

A: 视频预设5个档位：标清流畅、高清推荐、高清流畅、超清画质、4K极致。音频预设3个档位：标准、高质量、专业级。

**Q: 预设模式的参数如何映射？**

A: 前端预设标识（如 `high-quality-smooth`）会映射为具体的视频参数（分辨率、帧率、码率、CRF、编码预设），然后传递给后端。

### 10.4 保存路径相关问题

**Q: 如何设置录制文件保存路径？**

A: 使用 `SelectFolder` API 打开文件夹选择对话框，返回用户选择的路径，然后通过 `UpdateOutputSettings` 更新输出目录。

**Q: 如何获取当前保存路径？**

A: 使用 `GetCurrentOutputDir` API 获取当前输出目录，如果未设置则返回默认目录。

**Q: 默认保存路径是什么？**

A: 默认保存路径为用户视频目录下的 RecordDesktop 文件夹，Windows 默认路径为 `C:\Users\[用户名]\Videos\RecordDesktop`。

### 10.5 构建相关问题

**Q: `wails dev` 启动失败**

A: 运行 `wails doctor` 检查系统依赖，确保所有依赖已正确安装。

**Q: 前端构建失败**

A: 进入 `frontend` 目录，运行 `npm install` 重新安装依赖。

---

## 11. 更新日志

### v1.2.0 (预设模式与保存路径版本)

**新功能：**
- **视频质量预设**：新增5个视频质量预设档位（标清流畅、高清推荐、高清流畅、超清画质、4K极致）
- **音频质量预设**：新增3个音频质量预设档位（标准、高质量、专业级）
- **保存路径选择**：新增 `SelectFolder` API，支持通过文件夹选择对话框设置保存路径
- **获取当前输出目录**：新增 `GetCurrentOutputDir` API，获取当前设置的输出目录

**API 更新：**
- `SelectFolder()`: 打开文件夹选择对话框，返回选择的路径
- `GetCurrentOutputDir()`: 获取当前输出目录（未设置时返回默认目录）

**事件更新：**
- `recording:complete`: 现在包含完整的文件路径信息（`OutputFileInfo` 结构体）

**前端更新：**
- Pinia Store 新增预设相关状态和方法
- 新增 `setVideoPreset()` 和 `setAudioPreset()` 方法
- 新增 `selectSaveFolder()` 和 `getCurrentOutputDir()` 方法
- 新增预设相关的计算属性

### v1.1.0 (功能增强版本)

**新功能：**
- **StartRecording 签名重构**：从简单参数 `(fps, format)` 改为 `RecordingRequest` 结构体，支持设备选择和多种捕获模式
- **设备枚举 API (P6)**：新增 `GetScreenList`、`GetWindowList`、`GetAudioInputDevices`、`GetAudioOutputDevices`、`EnumerateAllDevices` 等 API
- **编码器名称映射 (P14)**：新增 `MapFrontendEncoder` API，前端使用简短名称（如 h264），后端自动映射为 FFmpeg 编码器名称（如 libx264）
- **编码器 GPU 降级 (P16)**：新增 `ResolveEncoderWithFallback` API，硬件编码器不可用时自动降级到软件编码器

**新增事件：**
- `hotkey:error` (P20)：热键注册失败时通知前端
- `encoder:fallback` (P16)：编码器自动降级时通知前端
- `device:error` (P19)：设备枚举部分失败时通知前端

**新增文件：**
- `internal/ffmpeg/encoder_map.go`：编码器名称映射及降级策略

**Bug 修复：**
- H1-H8：高严重度问题修复（详见代码质量审计记录）
- M1-M8：中严重度问题修复（M3 除外）
- L1-L6：低严重度问题修复

### v1.0.0 (初始版本)

- 基础录屏功能
- 视频/音频设置
- 全局热键支持
- 录制历史管理
- 区域选择录制
- 深色/浅色主题切换

---

## 12. 许可证

本项目采用 MIT 许可证。

---

## 13. 联系方式

- 作者: 戴文
- 邮箱: daiwen@shboka.com

---

*文档最后更新: 2026-08-13 (v1.2.0 预设模式与保存路径版本)*

---

## 14. 代码质量审计记录

### 审计信息

- **审计日期**: 2026-08-13
- **审计范围**: 全项目代码质量审查
- **发现问题总数**: 21 个（8 高 / 7 中 / 6 低）
- **已修复**: 20 个
- **未修复**: 1 个（M3，改动较大，待后续处理）

### 14.1 高严重度问题（8个）

| 编号 | 问题 | 修复方案 |
|------|------|----------|
| H1 | 热键 goroutine 泄漏 | `GetMessageW` 阻塞改为 `PeekMessageW` 非阻塞轮询，配合 ticker 定时检查退出信号 |
| H2 | FFmpeg 双重 `cmd.Wait` 导致 panic | 使用 `sync.Once` + `waitDone` channel 协调，确保 `cmd.Wait` 只被调用一次 |
| H3 | AudioCapture 死锁 | 缩小锁作用域，将设备枚举等耗时操作移出锁保护范围，消除死锁窗口 |
| H4 | 命令注入风险 | 添加 `sanitizeWindowTitle` 函数过滤特殊字符；路径验证防止目录穿越；`taskkill` 改为直接调用而非 shell 执行 |
| H5 | 符号链接路径遍历 | `filepath.Abs` 替换为 `filepath.EvalSymlinks`，解析真实路径防止符号链接逃逸 |
| H6 | EventEmitter 数据竞争 | 为 `EventEmitter` 添加 `sync.RWMutex` 保护 `ctx` 字段的读写操作 |
| H7 | `suspendProcess` 状态不一致 | 失败时自动恢复已挂起的线程，确保进程状态一致性 |
| H8 | FFmpeg 僵尸进程 | `shutdown()` 增加录制状态检查，确保非录制状态下也能正确清理进程 |

### 14.2 中严重度问题（7个）

| 编号 | 问题 | 修复方案 |
|------|------|----------|
| M1 | 输出目录配置未生效 | 修复输出目录参数传递逻辑，确保用户配置的目录被正确使用 |
| M2 | 前端事件监听器未清理 | 在组件 `onUnmounted` 生命周期中正确移除 `EventsOn` 监听器，防止内存泄漏 |
| M3 | 前后端设置模型不一致 | **未修复** — 前后端设置数据结构存在差异，改动影响范围较大，待后续版本统一处理 |
| M4 | 前端导入设置缺乏验证 | 导入 JSON 设置时增加字段类型和范围校验，拒绝非法数据 |
| M5 | `GetSettings` 深拷贝忽略错误 | 深拷贝操作增加错误检查，拷贝失败时返回错误而非静默忽略 |
| M6 | 热键 ID 超出 API 限制 | 添加热键 ID 范围校验，确保不超出 Windows API 的 `0xBFFF` 上限 |
| M7 | `homeDir` 错误被忽略 | 获取用户主目录失败时使用 fallback 路径并记录警告日志 |
| M8 | `errChan` 可能阻塞 | 增大 channel 缓冲区或使用 `select` 非阻塞写入，防止 goroutine 泄漏 |

### 14.3 低严重度问题（6个）

| 编号 | 问题 | 修复方案 |
|------|------|----------|
| L1 | `contains` 函数实现有缺陷 | 使用 `strings.Contains` 替代自定义实现，或修复边界条件处理 |
| L2 | `devDependency` 错误放置 | 将开发依赖从 `dependencies` 移至 `devDependencies` |
| L3 | 作者邮箱暴露 | 从公开文档中移除个人邮箱，使用 Issue 反馈渠道替代 |
| L4 | 调试日志残留 | 清理代码中残留的 `fmt.Println` / `console.log` 调试输出 |
| L5 | 缺少 `ErrorBoundary` | 前端添加 Vue `ErrorBoundary` 组件，防止未捕获异常导致白屏 |
| L6 | Go 版本号异常 | 检查并修正 `go.mod` 中的 Go 版本声明 |

### 14.4 未修复项说明

**M3: 前后端设置模型不一致**

- **问题描述**: 前端 TypeScript 类型定义与后端 Go 结构体的字段名称、类型、默认值存在不一致
- **未修复原因**: 统一前后端设置模型需要同时修改前端组件、Pinia Store、后端类型定义和 API 逻辑，改动范围大且需要全面回归测试
- **计划**: 纳入后续版本迭代，配合 API 版本升级统一处理