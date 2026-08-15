# 贡献指南

感谢你对 RecordDesktop 项目的关注！本文档将帮助你了解项目的技术栈、开发环境搭建和贡献流程。

## 技术栈

| 类别 | 技术 | 版本 | 说明 |
|------|------|------|------|
| 后端语言 | Go | 1.25+ | 主要开发语言 |
| 桌面框架 | Wails | v2.14.0 | Go + Web 技术栈桌面应用框架 |
| 前端框架 | Vue | 3.5+ | 渐进式 JavaScript 框架 |
| UI 组件库 | Naive UI | 2.44+ | Vue 3 组件库 |
| 状态管理 | Pinia | 4.0+ | Vue 状态管理库 |
| 构建工具 | Vite | 7.0+ | 前端构建工具 |
| 视频处理 | FFmpeg | - | 音视频编码工具（需系统安装） |

## 开发环境搭建

### 前置依赖

1. **Go 1.25+**：https://golang.org/dl/
2. **Node.js 18+**：https://nodejs.org/
3. **FFmpeg**：需安装并添加到系统 PATH
4. **Wails CLI**：
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@latest
   ```

### 项目初始化

```bash
# 克隆项目
git clone https://github.com/your-username/RecordDesktop.git
cd RecordDesktop

# 安装 Go 依赖
go mod download

# 安装前端依赖
cd frontend
npm install
cd ..
```

### 常用命令

| 命令 | 说明 |
|------|------|
| `wails dev` | 启动开发模式（支持热重载） |
| `wails build` | 构建生产版本 |
| `wails build -debug` | 构建调试版本 |
| `go test ./...` | 运行 Go 单元测试 |
| `cd frontend && npm run build` | 仅构建前端 |

## 项目结构

```
RecordDesktop/
├── app.go                 # Wails 绑定方法定义
├── main.go                # 程序入口
├── internal/              # 后端内部包
│   ├── capture/           # 屏幕/音频捕获
│   ├── ffmpeg/            # FFmpeg 命令构建与执行
│   ├── hotkey/            # 全局热键管理
│   ├── recording/         # 录制服务核心逻辑
│   └── settings/          # 设置管理
├── frontend/              # 前端代码
│   ├── src/
│   │   ├── components/    # Vue 组件
│   │   └── stores/        # Pinia 状态管理
│   └── wailsjs/           # Wails JS 绑定（自动生成）
└── build/                 # 构建资源（图标等）
```

## 代码规范

### Go 代码

- 遵循 Go 官方编码规范（`gofmt` 格式化）
- 使用中文注释说明函数用途、参数和返回值
- 错误处理必须明确，不能忽略返回的 error
- 并发操作使用 `sync` 包保护共享资源
- 空指针防护：判空、Map 检查存在性、切片检查长度

### Vue 代码

- 使用 Composition API（`<script setup>` 语法）
- 组件命名采用 PascalCase
- 使用 TypeScript 进行类型定义
- 遵循 Naive UI 组件使用规范

## 提交规范

使用中文 commit message，格式：`类型: 描述`

| 类型 | 说明 | 示例 |
|------|------|------|
| 新增 | 新功能 | 新增: 视频质量预设功能 |
| 修复 | Bug 修复 | 修复: 热键失效问题 |
| 优化 | 性能/体验改进 | 优化: 音画同步精度 |
| 重构 | 代码结构调整 | 重构: 录制服务模块拆分 |
| 文档 | 文档变更 | 文档: 更新 README 安装说明 |
| 更新 | 依赖/配置更新 | 更新: Wails 版本升级到 v2.14 |

### 提交前检查

- [ ] 代码已通过 `go fmt` 格式化
- [ ] 新增功能有对应的测试用例
- [ ] 调试代码（console.log / print）已删除
- [ ] 错误处理完整，无忽略的 error
- [ ] 中文注释清晰

## 提交流程

1. Fork 项目到自己的 GitHub 账号
2. 创建功能分支：`git checkout -b feature/功能名称`
3. 提交代码：`git commit -m "新增: 功能描述"`
4. 推送到远程：`git push origin feature/功能名称`
5. 在 GitHub 上创建 Pull Request

## 问题反馈

- 使用 GitHub Issues 提交 Bug 报告或功能建议
- Bug 报告请包含：复现步骤、预期行为、实际行为、系统环境
- 如有疑问，欢迎联系作者：daiwen@shboka.com
