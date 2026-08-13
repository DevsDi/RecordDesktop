# RecordDesktop

一款基于 Go + Wails + FFmpeg + Vue3 构建的 Windows 桌面录屏应用。

## 项目介绍

RecordDesktop 是一款功能强大、简单易用的桌面录屏工具，专为 Windows 平台设计。它采用 Go 语言作为后端，Vue3 + Naive UI 构建前端界面，通过 Wails 框架实现跨语言通信，并依赖 FFmpeg 进行视频编码和处理。

**主要特点：**

- 高性能录屏：支持硬件加速编码（NVIDIA NVENC、Intel QSV、AMD AMF）
- 多种录制模式：全屏录制、窗口录制、区域录制
- 灵活的音频捕获：支持系统音频和麦克风同时录制
- 全局热键控制：无需切换窗口即可控制录制
- 实时状态监控：录制过程中实时显示帧率、码率、时长等信息
- 深色/浅色主题：跟随系统或手动切换
- 中文界面：原生中文支持

## 功能特性

### 录制功能

- **屏幕录制**
  - 全屏录制：捕获整个屏幕内容
  - 窗口录制：指定窗口进行录制
  - 区域录制：自定义屏幕区域进行录制
  - 鼠标光标录制：可选择是否显示鼠标光标
  - 鼠标高亮效果：支持自定义高亮颜色和大小

- **音频录制**
  - 系统音频捕获：录制系统声音
  - 麦克风录音：录制麦克风输入
  - 音量独立调节：系统音频和麦克风音量可独立控制
  - 多种音频编码器：AAC、MP3、Opus、Vorbis、FLAC 等

- **视频编码**
  - 软件编码：H.264 (libx264)、H.265 (libx265)
  - 硬件加速：NVIDIA NVENC、Intel QSV、AMD AMF
  - 多种输出格式：MP4、MKV
  - 可调参数：帧率、码率、CRF质量值、编码预设

### 预设模式

- **视频质量预设**（5个档位）
  - 标清流畅：720p 30fps，文件小，适合分享
  - 高清推荐：1080p 30fps，平衡质量和大小
  - 高清流畅：1080p 60fps，流畅录制，平衡质量
  - 超清画质：1440p 30fps，高质量录制
  - 4K极致：2160p 30fps，最高质量录制

- **音频质量预设**（3个档位）
  - 标准：128kbps，44.1kHz，立体声，日常使用
  - 高质量：192kbps，48kHz，立体声，推荐
  - 专业级：320kbps，48kHz，立体声，最高质量

### 保存路径管理

- **自定义保存路径**：通过文件夹选择对话框选择录制文件保存位置
- **默认保存路径**：用户视频目录下的 RecordDesktop 文件夹
- **路径记忆**：设置自动保存，下次启动时恢复上次的保存路径

### 热键控制

| 热键 | 功能 | 说明 |
|------|------|------|
| F9 | 开始/停止录制 | 在空闲和录制状态间切换 |
| F10 | 暂停/恢复录制 | 在录制和暂停状态间切换 |
| F11 | 截图 | 截取当前屏幕 |
| F12 | 显示/隐藏面板 | 切换应用面板显示状态 |

> 热键支持自定义配置，可在设置中修改。

### 录制历史

- 自动记录所有录制文件
- 支持文件名、大小、时长、创建时间等信息展示
- 支持打开文件、打开所在文件夹
- 支持删除录制文件

### 设置管理

- **录制设置**：录制模式、帧率、倒计时、自动停止时间
- **视频设置**：编码器、分辨率、码率、CRF值、编码预设、质量预设
- **音频设置**：音频设备、编码器、码率、采样率、声道数、质量预设
- **热键设置**：自定义全局热键
- **输出设置**：输出目录、文件名模板、输出格式、自动分割
- **通用设置**：语言、主题、开机自启、通知

## 系统要求

### 必需环境

- **操作系统**：Windows 10 / Windows 11（64位）
- **FFmpeg**：需要预先安装并添加到系统 PATH 环境变量

### 推荐配置

- **处理器**：Intel Core i5 / AMD Ryzen 5 或更高
- **内存**：8GB 或更高
- **显卡**：支持硬件加速的独立显卡（可选，用于提升编码性能）
- **磁盘空间**：至少 1GB 可用空间（用于存储录制文件）

### FFmpeg 安装

FFmpeg 是本应用的核心依赖，用于视频编码和处理。

**安装步骤：**

1. 访问 [FFmpeg 官网](https://ffmpeg.org/download.html) 下载 Windows 版本
2. 解压到任意目录（如 `C:\ffmpeg`）
3. 将 FFmpeg 的 `bin` 目录添加到系统 PATH：
   - 右键"此电脑" → "属性" → "高级系统设置"
   - 点击"环境变量"
   - 在"系统变量"中找到"Path"，点击"编辑"
   - 添加 FFmpeg 的 bin 目录路径（如 `C:\ffmpeg\bin`）
4. 打开命令提示符，运行 `ffmpeg -version` 验证安装

## 安装说明

### 方式一：下载预编译版本（推荐）

1. 前往 [Releases](https://github.com/your-username/RecordDesktop/releases) 页面
2. 下载最新版本的安装包
3. 运行安装程序，按照提示完成安装
4. 确保 FFmpeg 已安装并添加到 PATH

### 方式二：从源码构建

**环境准备：**

1. 安装 Go 1.25 或更高版本：https://golang.org/dl/
2. 安装 Node.js 18 或更高版本：https://nodejs.org/
3. 安装 Wails CLI：
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@latest
   ```
4. 安装 FFmpeg 并添加到 PATH

**构建步骤：**

```bash
# 克隆项目
git clone https://github.com/your-username/RecordDesktop.git
cd RecordDesktop

# 安装前端依赖
cd frontend
npm install
cd ..

# 构建项目
wails build
```

构建完成后，可执行文件将生成在 `build/bin/` 目录下。

## 快速开始

### 启动应用

1. 双击运行 `RecordDesktop.exe`
2. 应用启动后将显示主界面

### 开始录制

1. **选择录制模式**
   - 全屏录制：默认模式，录制整个屏幕
   - 窗口录制：在设置中选择目标窗口
   - 区域录制：点击"区域选择"菜单，拖拽选择录制区域

2. **配置录制参数**（可选）
   - 点击左侧菜单"视频设置"调整视频参数
   - 点击"音频设置"调整音频参数
   - 使用预设模式快速配置：选择"标清流畅"、"高清推荐"、"高清流畅"、"超清画质"或"4K极致"

3. **设置保存路径**（可选）
   - 点击"输出设置"
   - 点击"选择文件夹"按钮选择自定义保存路径
   - 留空则使用默认目录（用户视频目录下的RecordDesktop文件夹）

4. **开始录制**
   - 按下 `F9` 键或点击界面按钮开始录制
   - 录制开始前可设置倒计时（默认3秒）

5. **暂停/恢复录制**
   - 按下 `F10` 键暂停录制
   - 再次按下 `F10` 键恢复录制

6. **停止录制**
   - 按下 `F9` 键停止录制
   - 录制文件将自动保存到输出目录

### 查看录制历史

1. 点击左侧菜单"录制历史"
2. 查看所有录制文件列表
3. 点击文件可打开播放
4. 点击"打开文件夹"可查看文件所在目录

### 自定义设置

1. 点击左侧菜单进入各设置页面
2. 修改参数后点击"保存"按钮
3. 部分设置（如热键）修改后立即生效

## 截图说明

> 截图待添加：应用主界面截图

> 截图待添加：视频设置页面截图（含预设模式选择）

> 截图待添加：音频设置页面截图（含预设模式选择）

> 截图待添加：录制历史页面截图

> 截图待添加：区域选择功能截图

> 截图待添加：保存路径选择对话框截图

> 截图待添加：深色主题截图

## 开发指南

### 项目结构

```
RecordDesktop/
├── app.go                 # 应用主入口，定义Wails绑定方法
├── main.go                # 程序入口，Wails应用配置
├── go.mod                 # Go模块定义
├── go.sum                 # Go依赖校验
├── wails.json             # Wails项目配置
├── internal/              # 内部包
│   ├── capture/           # 屏幕捕获模块
│   │   ├── screen.go      # 屏幕捕获实现
│   │   ├── audio.go       # 音频捕获实现
│   │   └── device.go      # 设备管理
│   ├── ffmpeg/            # FFmpeg相关模块
│   │   ├── builder.go     # FFmpeg命令构建器
│   │   ├── command.go     # FFmpeg命令执行
│   │   ├── detector.go    # 编码器检测服务
│   │   ├── format.go      # 输出格式管理
│   │   ├── parser.go      # FFmpeg输出解析
│   │   └── process.go     # FFmpeg进程管理
│   ├── hotkey/            # 热键管理模块
│   │   └── hotkey.go      # 全局热键实现
│   ├── recording/         # 录制服务模块
│   │   ├── service.go     # 录制服务核心
│   │   ├── events.go      # 事件推送服务
│   │   └── output.go      # 输出文件管理
│   └── settings/          # 设置管理模块
│       ├── manager.go     # 设置管理器
│       └── types.go       # 设置数据结构
├── frontend/              # 前端代码
│   ├── src/
│   │   ├── App.vue        # 应用主组件
│   │   ├── components/    # Vue组件
│   │   │   ├── VideoSettings.vue    # 视频设置组件
│   │   │   ├── AudioSettings.vue    # 音频设置组件
│   │   │   ├── RecordHistory.vue    # 录制历史组件
│   │   │   └── RegionSelector.vue   # 区域选择器组件
│   │   └── stores/        # Pinia状态管理
│   ├── wailsjs/           # Wails JS绑定（自动生成）
│   ├── package.json       # 前端依赖配置
│   └── index.html         # HTML入口
└── build/                 # 构建资源
    ├── appicon.png        # 应用图标
    └── windows/           # Windows构建配置
```

### 技术栈

| 类别 | 技术 | 版本 | 说明 |
|------|------|------|------|
| 后端语言 | Go | 1.25+ | 主要开发语言 |
| 桌面框架 | Wails | v2.14.0 | Go + Web技术栈桌面应用框架 |
| 前端框架 | Vue | 3.5+ | 渐进式JavaScript框架 |
| UI组件库 | Naive UI | 2.44+ | Vue3组件库 |
| 状态管理 | Pinia | 4.0+ | Vue状态管理库 |
| 构建工具 | Vite | 7.0+ | 前端构建工具 |
| 视频处理 | FFmpeg | - | 音视频编码工具 |

### 开发环境搭建

1. **安装依赖**
   ```bash
   # 安装Go依赖
   go mod download
   
   # 安装前端依赖
   cd frontend
   npm install
   cd ..
   ```

2. **启动开发服务器**
   ```bash
   wails dev
   ```
   此命令将同时启动Go后端和Vite前端开发服务器，支持热重载。

3. **访问开发服务器**
   - 前端：http://localhost:5173（默认Vite端口）
   - 后端API：通过Wails绑定直接调用

### 编码规范

- **Go代码**
  - 遵循Go官方编码规范
  - 使用中文注释说明函数用途
  - 错误处理必须明确，不能忽略
  - 并发操作使用sync包保护共享资源

- **Vue代码**
  - 使用Composition API（setup语法糖）
  - 组件命名采用PascalCase
  - 使用TypeScript进行类型定义
  - 遵循Naive UI组件使用规范

### 构建发布

```bash
# 开发构建
wails build

# 生产构建（带优化）
wails build -clean -upx

# 构建调试版本
wails build -debug
```

构建产物位于 `build/bin/` 目录。

### 运行测试

```bash
# 运行Go测试
go test ./...

# 运行前端测试（如有配置）
cd frontend
npm run test
cd ..
```

## 常见问题

### Q: 启动时提示"FFmpeg未找到"

A: 请确保FFmpeg已正确安装并添加到系统PATH环境变量。可以在命令提示符中运行 `ffmpeg -version` 验证。

### Q: 录制的视频没有声音

A: 请检查：
1. 音频设置中是否启用了系统音频或麦克风录制
2. 音频设备是否正确选择
3. 系统音量是否静音

### Q: 硬件编码器不可用

A: 硬件编码器需要对应的GPU支持：
- NVIDIA NVENC：需要NVIDIA显卡（GTX 600系列或更高）
- Intel QSV：需要Intel核显（第4代酷睿或更高）
- AMD AMF：需要AMD显卡（RX 400系列或更高）

**自动降级**：如果选择了硬件编码器但系统不支持，应用会自动降级到对应的软件编码器，并弹出通知提醒用户。

### Q: 热键不生效

A: 可能原因：
1. 热键被其他应用占用
2. 应用未获得管理员权限（某些热键需要）
3. 热键配置错误，请检查设置

**热键注册失败提示**：如果热键注册失败，应用会通过事件通知显示友好提示。

### Q: 如何修改录制文件保存位置

A: 在"输出设置"中点击"选择文件夹"按钮，选择新的保存目录。留空则使用默认目录（用户视频目录下的RecordDesktop文件夹）。

### Q: 预设模式有什么作用？

A: 预设模式提供了一键配置录制参数的功能：
- **视频预设**：标清流畅、高清推荐、高清流畅、超清画质、4K极致
- **音频预设**：标准、高质量、专业级

选择预设后，对应的分辨率、帧率、码率、编码器等参数会自动配置，无需手动调整。

### Q: 如何选择最佳录制质量？

A: 根据使用场景选择：
- **日常录制**：选择"高清推荐"预设（1080p 30fps）
- **游戏录制**：选择"高清流畅"预设（1080p 60fps）
- **分享视频**：选择"标清流畅"预设（720p 30fps，文件小）
- **专业录制**：选择"超清画质"或"4K极致"预设

## 更新日志

### v1.2.0
- 新增视频质量预设：5个档位（标清流畅、高清推荐、高清流畅、超清画质、4K极致）
- 新增音频质量预设：3个档位（标准、高质量、专业级）
- 新增保存路径选择功能：通过文件夹选择对话框设置保存路径
- 优化录制完成事件：包含完整文件路径信息

### v1.1.0
- 新增设备选择功能：支持选择屏幕、窗口、音频输入/输出设备
- 新增编码器自动降级：硬件编码器不可用时自动降级到软件编码器
- 新增热键注册失败提示：热键被占用时显示友好提示
- 新增设备枚举错误提示：设备检测失败时显示错误信息
- 优化编码器选择：支持 NVIDIA/Intel/AMD 硬件加速编码器

### v1.0.0
- 初始版本发布
- 支持视频录制功能
- 支持音频录制功能
- 支持区域选择功能
- 支持热键操作
- 支持录制历史管理

## 许可证

本项目采用 MIT 许可证。

```
MIT License

Copyright (c) 2024 戴文 (daiwen@shboka.com)

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## 作者

**戴文**
- 邮箱：daiwen@shboka.com

## 致谢

- [Wails](https://wails.io/) - Go桌面应用框架
- [Vue.js](https://vuejs.org/) - 前端框架
- [Naive UI](https://www.naiveui.com/) - Vue3组件库
- [FFmpeg](https://ffmpeg.org/) - 音视频处理工具

---

如有问题或建议，欢迎提交 Issue 或联系作者。
