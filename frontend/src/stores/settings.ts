import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
// 导入 Wails 绑定方法
import {
  StartRecording,
  PauseRecording,
  ResumeRecording,
  StopRecording,
  GetRecordingState,
  GetSettings,
  UpdateSettings,
  GetVideoSettings as backendGetVideoSettings,
  UpdateVideoSettings as backendUpdateVideoSettings,
  GetAudioSettings as backendGetAudioSettings,
  UpdateAudioSettings as backendUpdateAudioSettings,
  GetRecordingSettings as backendGetRecordingSettings,
  UpdateRecordingSettings as backendUpdateRecordingSettings,
  GetOutputSettings as backendGetOutputSettings,
  UpdateOutputSettings as backendUpdateOutputSettings,
  GetGeneralSettings as backendGetGeneralSettings,
  UpdateGeneralSettings as backendUpdateGeneralSettings,
  GetHotkeySettings as backendGetHotkeySettings,
  UpdateHotkeySettings as backendUpdateHotkeySettings,
  ResetSettingsToDefault as backendResetSettingsToDefault,
  SelectFolder,
  GetCurrentOutputDir
} from '../../wailsjs/go/main/App'
// 导入 Wails 事件监听
import { EventsOn } from '../../wailsjs/runtime/runtime'
// 导入 naive-ui 独立消息API（可在Vue组件外使用）
import { createDiscreteApi } from 'naive-ui'
// 导入后端类型定义（与 Go 结构体一一对应，字段名和类型保持一致）
import type {
  RecordingInfo,
  OutputFileInfo,
  RecordingRequest,
  VideoSettings as BackendVideoSettings,
  AudioSettings as BackendAudioSettings,
  RecordingSettings as BackendRecordingSettings,
  OutputSettings as BackendOutputSettings,
  GeneralSettings as BackendGeneralSettings,
  HotkeySettings as BackendHotkeySettings
} from '../../wailsjs/go/main/App'

// 创建独立的消息API（可在Vue组件外使用，用于事件回调中的通知）
const { message: discreteMessage } = createDiscreteApi(['message'])

// ==================== 预设类型定义 ====================

// 注：用户音视频设置界面已移除，改为后端自动检测硬件并按最高质量录制，
// 预设相关代码（VideoPreset/AudioPreset/resolutionMap/预设列表/预设方法）已删除。
// 保留录制控制核心状态与方法（startRecording 等）。

// 录制历史记录接口定义（仅前端使用，后端不存储）
interface RecordingHistory {
  // 记录唯一标识
  id: string
  // 文件名
  fileName: string
  // 文件路径
  filePath: string
  // 文件大小（字节）
  fileSize: number
  // 文件格式
  format: string
  // 创建时间（ISO 8601格式）
  createdAt: string
  // 录制时长（格式化字符串，如 "00:01:30"）
  duration: string
  // 文件是否可用
  isAvailable: boolean
}

// 主题类型
type ThemeType = 'light' | 'dark' | 'system'

// 录制状态类型
type RecordingState = 'idle' | 'recording' | 'paused' | 'stopping'

// 定义设置 Store
export const useSettingsStore = defineStore('settings', () => {
  // ==================== 状态定义 ====================

  // 视频设置状态 - 与后端 settings.VideoSettings 结构完全一致
  const videoSettings = ref<BackendVideoSettings>({
    encoder: 'libx264',
    width: 1920,
    height: 1080,
    bitrate: '5000k',
    keyframeInterval: 2,
    preset: 'veryfast',
    crf: 23,
    pixelFormat: 'yuv420p'
  })

  // 音频设置状态 - 与后端 settings.AudioSettings 结构完全一致
  const audioSettings = ref<BackendAudioSettings>({
    systemAudioDevice: 'core_audio',
    microphoneDevice: 'default',
    systemAudioVolume: 100,
    microphoneVolume: 80,
    encoder: 'aac',
    bitrate: '128k',
    sampleRate: 44100,
    channels: 2
  })

  // 录制设置状态 - 与后端 settings.RecordingSettings 结构完全一致
  const recordingSettings = ref<BackendRecordingSettings>({
    mode: 'screen',
    frameRate: 30,
    captureCursor: true,
    captureSystemAudio: true,
    captureMicrophone: false,
    countdown: 3,
    autoStopMinutes: 0,
    mouseHighlight: {
      enabled: false,
      color: '#FF0000',
      size: 20
    }
  })

  // 输出设置状态 - 与后端 settings.OutputSettings 结构完全一致
  const outputSettings = ref<BackendOutputSettings>({
    outputDir: '',
    fileNameTemplate: 'RecordDesktop_{date}_{time}',
    format: 'mp4',
    splitByTime: 0,
    splitBySize: 0,
    maxDiskSpace: 0
  })

  // 通用设置状态 - 与后端 settings.GeneralSettings 结构完全一致
  const generalSettings = ref<BackendGeneralSettings>({
    language: 'zh-CN',
    theme: 'system',
    autoStart: false,
    minimizeOnStart: false,
    minimizeToTray: true,
    showNotifications: true,
    checkUpdates: true
  })

  // 热键设置状态 - 与后端 settings.HotkeySettings 结构完全一致
  const hotkeySettings = ref<BackendHotkeySettings>({
    startStop: 'F9',
    pauseResume: 'F10',
    screenshot: 'F11',
    togglePanel: 'F12'
  })

  // 录制历史记录列表（仅前端维护，不同步到后端）
  const recordingHistory = ref<RecordingHistory[]>([])

  // ==================== 预设状态定义 ====================

  // 注：视频/音频预设状态已移除（用户设置界面已删除，改为后端自动检测）

  // 是否正在录制
  const isRecording = ref(false)

  // 录制状态：idle/recording/paused/stopping
  const recordingState = ref<RecordingState>('idle')

  // 录制信息（与后端 RecordingInfo 结构一致，通过 recording:progress 事件更新）
  const recordingInfo = ref<RecordingInfo>({
    state: 'idle',
    startTime: '',
    duration: '00:00:00',
    frame: 0,
    fps: 0,
    bitrate: 0,
    size: 0,
    speed: 0,
    outputPath: '',
    format: ''
  })

  // ==================== 计算属性（Getters） ====================

  // 获取视频分辨率文本（前端显示用，如 '1920x1080'）
  const videoResolutionText = computed(() => {
    return `${videoSettings.value.width}x${videoSettings.value.height}`
  })

  // 获取视频设置摘要
  const videoSettingsSummary = computed(() => {
    const { width, height, bitrate, encoder, preset } = videoSettings.value
    return `${width}x${height} | ${bitrate} | ${encoder} | ${preset}`
  })

  // 获取音频设置摘要
  const audioSettingsSummary = computed(() => {
    const { encoder, bitrate, sampleRate, channels } = audioSettings.value
    const channelText = channels === 1 ? '单声道' : '立体声'
    return `${encoder.toUpperCase()} | ${bitrate} | ${sampleRate / 1000}kHz | ${channelText}`
  })

  // 获取录音源描述（根据设备ID是否为空判断是否启用）
  const audioSourceDescription = computed(() => {
    const sources: string[] = []
    if (audioSettings.value.systemAudioDevice && audioSettings.value.systemAudioDevice !== '') {
      sources.push('系统音频')
    }
    if (audioSettings.value.microphoneDevice && audioSettings.value.microphoneDevice !== '') {
      sources.push('麦克风')
    }
    return sources.length > 0 ? sources.join(' + ') : '无音频'
  })

  // 是否启用系统音频（根据设备ID是否为空判断）
  const isSystemAudioEnabled = computed(() => {
    return audioSettings.value.systemAudioDevice !== ''
  })

  // 是否启用麦克风（根据设备ID是否为空判断）
  const isMicrophoneEnabled = computed(() => {
    return audioSettings.value.microphoneDevice !== ''
  })

  // ==================== 预设相关计算属性 ====================

  // 注：预设相关计算属性已移除（视频/音频预设界面已删除）

  // 获取当前主题（从通用设置中读取）
  const currentTheme = computed<ThemeType>(() => {
    return generalSettings.value.theme as ThemeType
  })

  // 获取录制历史记录数量
  const historyCount = computed(() => recordingHistory.value.length)

  // 解析时长字符串（如 "00:01:30"）为秒数
  function parseDurationToSeconds(durationStr: string): number {
    if (!durationStr) return 0
    const parts = durationStr.split(':')
    if (parts.length === 3) {
      return parseInt(parts[0]) * 3600 + parseInt(parts[1]) * 60 + parseInt(parts[2])
    }
    if (parts.length === 2) {
      return parseInt(parts[0]) * 60 + parseInt(parts[1])
    }
    return parseInt(durationStr) || 0
  }

  // 获取总录制时长（秒）
  const totalRecordingDuration = computed(() => {
    return recordingHistory.value.reduce((total, record) => total + parseDurationToSeconds(record.duration), 0)
  })

  // 获取总录制文件大小（字节）
  const totalRecordingSize = computed(() => {
    return recordingHistory.value.reduce((total, record) => total + record.fileSize, 0)
  })

  // 格式化的总录制时长
  const formattedTotalDuration = computed(() => {
    const totalSeconds = totalRecordingDuration.value
    const hours = Math.floor(totalSeconds / 3600)
    const minutes = Math.floor((totalSeconds % 3600) / 60)
    const seconds = totalSeconds % 60
    return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`
  })

  // 格式化的总录制文件大小
  const formattedTotalSize = computed(() => {
    const bytes = totalRecordingSize.value
    if (bytes === 0) return '0 B'
    const units = ['B', 'KB', 'MB', 'GB', 'TB']
    const k = 1024
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + units[i]
  })

  // 是否为深色主题
  const isDarkTheme = computed(() => {
    if (generalSettings.value.theme === 'system') {
      // 跟随系统主题
      return window.matchMedia('(prefers-color-scheme: dark)').matches
    }
    return generalSettings.value.theme === 'dark'
  })

  // 格式化的录制时长（HH:MM:SS，直接使用后端返回的格式化字符串）
  const formattedRecordingDuration = computed(() => {
    return recordingInfo.value.duration || '00:00:00'
  })

  // 格式化的录制文件大小
  const formattedRecordingFileSize = computed(() => {
    const bytes = recordingInfo.value.size
    if (bytes === 0) return '0 B'
    const units = ['B', 'KB', 'MB', 'GB', 'TB']
    const k = 1024
    const i = Math.floor(Math.log(bytes) / Math.log(k))
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + units[i]
  })

  // 是否可以开始录制（当前状态为空闲）
  const canStartRecording = computed(() => recordingState.value === 'idle')

  // 是否可以暂停录制（当前状态为录制中）
  const canPauseRecording = computed(() => recordingState.value === 'recording')

  // 是否可以恢复录制（当前状态为暂停）
  const canResumeRecording = computed(() => recordingState.value === 'paused')

  // 是否可以停止录制（当前状态为录制中或暂停）
  const canStopRecording = computed(() => recordingState.value === 'recording' || recordingState.value === 'paused')

  // ==================== 操作方法（Actions） ====================

  // 注：视频/音频预设应用方法已移除（用户设置界面已删除，改为后端自动检测）

  // 更新视频设置并同步到后端
  async function updateVideoSettings(settings: Partial<BackendVideoSettings>) {
    videoSettings.value = { ...videoSettings.value, ...settings }
    // 调用后端API保存设置
    try {
      await backendUpdateVideoSettings(videoSettings.value)
      saveSettingsToLocalStorage()
    } catch (error) {
      console.error('更新视频设置失败:', error)
      // 失败时仍保存到 localStorage
      saveSettingsToLocalStorage()
    }
  }

  // 更新音频设置并同步到后端
  async function updateAudioSettings(settings: Partial<BackendAudioSettings>) {
    audioSettings.value = { ...audioSettings.value, ...settings }
    // 调用后端API保存设置
    try {
      await backendUpdateAudioSettings(audioSettings.value)
      saveSettingsToLocalStorage()
    } catch (error) {
      console.error('更新音频设置失败:', error)
      saveSettingsToLocalStorage()
    }
  }

  // 更新录制设置并同步到后端
  async function updateRecordingSettings(settings: Partial<BackendRecordingSettings>) {
    recordingSettings.value = { ...recordingSettings.value, ...settings }
    try {
      await backendUpdateRecordingSettings(recordingSettings.value)
      saveSettingsToLocalStorage()
    } catch (error) {
      console.error('更新录制设置失败:', error)
      saveSettingsToLocalStorage()
    }
  }

  // 更新输出设置并同步到后端
  async function updateOutputSettings(settings: Partial<BackendOutputSettings>) {
    outputSettings.value = { ...outputSettings.value, ...settings }
    try {
      await backendUpdateOutputSettings(outputSettings.value)
      saveSettingsToLocalStorage()
    } catch (error) {
      console.error('更新输出设置失败:', error)
      saveSettingsToLocalStorage()
    }
  }

  // 更新通用设置并同步到后端
  async function updateGeneralSettings(settings: Partial<BackendGeneralSettings>) {
    generalSettings.value = { ...generalSettings.value, ...settings }
    try {
      await backendUpdateGeneralSettings(generalSettings.value)
      saveSettingsToLocalStorage()
    } catch (error) {
      console.error('更新通用设置失败:', error)
      saveSettingsToLocalStorage()
    }
  }

  // 更新热键设置并同步到后端
  async function updateHotkeySettings(settings: Partial<BackendHotkeySettings>) {
    hotkeySettings.value = { ...hotkeySettings.value, ...settings }
    try {
      await backendUpdateHotkeySettings(hotkeySettings.value)
      saveSettingsToLocalStorage()
    } catch (error) {
      console.error('更新热键设置失败:', error)
      saveSettingsToLocalStorage()
    }
  }

  // ---- 视频设置便捷方法 ----

  // 设置视频分辨率（通过宽高）
  async function setResolution(width: number, height: number) {
    await updateVideoSettings({ width, height })
  }

  // 设置视频码率（如 '5000k'）
  async function setVideoBitrate(bitrate: string) {
    await updateVideoSettings({ bitrate })
  }

  // 设置视频编码器
  async function setVideoEncoder(encoder: string) {
    await updateVideoSettings({ encoder })
  }

  // 设置CRF值
  async function setVideoCRF(crf: number) {
    await updateVideoSettings({ crf })
  }

  // ---- 音频设置便捷方法 ----

  // 切换系统音频录制（通过设置/清空设备ID）
  async function toggleSystemAudio() {
    if (audioSettings.value.systemAudioDevice) {
      // 关闭系统音频
      await updateAudioSettings({ systemAudioDevice: '' })
    } else {
      // 开启系统音频 - 需要用户选择设备，先设为空让UI显示设备选择
      await updateAudioSettings({ systemAudioDevice: 'enabled' })
    }
  }

  // 切换麦克风录制（通过设置/清空设备ID）
  async function toggleMicrophone() {
    if (audioSettings.value.microphoneDevice) {
      // 关闭麦克风
      await updateAudioSettings({ microphoneDevice: '' })
    } else {
      // 开启麦克风 - 需要用户选择设备，先设为空让UI显示设备选择
      await updateAudioSettings({ microphoneDevice: 'enabled' })
    }
  }

  // 设置系统音频音量
  async function setSystemVolume(volume: number) {
    await updateAudioSettings({ systemAudioVolume: Math.max(0, Math.min(100, volume)) })
  }

  // 设置麦克风音量
  async function setMicrophoneVolume(volume: number) {
    await updateAudioSettings({ microphoneVolume: Math.max(0, Math.min(100, volume)) })
  }

  // 设置音频编码器
  async function setAudioEncoder(encoder: string) {
    await updateAudioSettings({ encoder })
  }

  // 设置音频码率（如 '128k'）
  async function setAudioBitrate(bitrate: string) {
    await updateAudioSettings({ bitrate })
  }

  // 设置音频采样率
  async function setSampleRate(sampleRate: number) {
    await updateAudioSettings({ sampleRate })
  }

  // 设置音频声道数
  async function setChannels(channels: number) {
    await updateAudioSettings({ channels })
  }

  // ---- 输出路径方法 ----

  // 选择输出文件夹
  async function selectOutputFolder() {
    try {
      const folder = await SelectFolder()
      if (folder) {
        await updateOutputSettings({ outputDir: folder })
        discreteMessage.success(`保存路径已更新: ${folder}`)
      }
      return folder
    } catch (error: any) {
      discreteMessage.error(`选择文件夹失败: ${error.message || error}`)
      return ''
    }
  }

  // 获取当前输出目录
  async function getCurrentOutputDir() {
    try {
      return await GetCurrentOutputDir()
    } catch (error) {
      console.error('获取输出目录失败:', error)
      return ''
    }
  }

  // ---- 主题方法 ----

  // 设置主题
  async function setTheme(newTheme: ThemeType) {
    await updateGeneralSettings({ theme: newTheme })
    applyTheme()
  }

  // 切换深色/浅色主题
  async function toggleTheme() {
    if (generalSettings.value.theme === 'light') {
      await setTheme('dark')
    } else {
      await setTheme('light')
    }
  }

  // 应用主题到 DOM
  function applyTheme() {
    const html = document.documentElement
    if (isDarkTheme.value) {
      html.classList.add('dark')
      html.classList.remove('light')
    } else {
      html.classList.add('light')
      html.classList.remove('dark')
    }
  }

  // 添加录制历史记录
  function addRecordingHistory(record: Omit<RecordingHistory, 'id'>) {
    const newRecord: RecordingHistory = {
      id: generateId(),
      ...record
    }
    recordingHistory.value.unshift(newRecord)
    // 持久化存储
    saveSettingsToLocalStorage()
  }

  // 删除录制历史记录
  function removeRecordingHistory(id: string) {
    const index = recordingHistory.value.findIndex(record => record.id === id)
    if (index !== -1) {
      recordingHistory.value.splice(index, 1)
      saveSettingsToLocalStorage()
    }
  }

  // 清空录制历史
  function clearRecordingHistory() {
    recordingHistory.value = []
    saveSettingsToLocalStorage()
  }

  // 设置录制状态
  function setRecordingState(recording: boolean) {
    isRecording.value = recording
  }

  // ==================== 录制控制方法 ====================

  /**
   * 开始录制
   * 调用后端API开始录制，传入用户配置的录制参数
   * 系统音频设备为 'core_audio' 时使用 Core Audio API 捕获，否则使用 dshow 捕获
   */
  async function startRecording() {
    try {
      // 判断系统音频是否使用 Core Audio API 模式
      const isCoreAudio = audioSettings.value.systemAudioDevice === 'core_audio'
      // Core Audio 模式下 audioOutput 传 'default'，dshow 模式传设备名称
      const audioOutputValue = isCoreAudio ? 'default' : (audioSettings.value.systemAudioDevice || '')

      // 构建录制请求参数，从当前设置中读取
      const req: RecordingRequest = {
        fps: recordingSettings.value.frameRate,
        format: outputSettings.value.format,
        screenDevice: '',  // 由UI层设置或使用默认值
        audioInput: audioSettings.value.microphoneDevice || '',
        audioOutput: audioOutputValue,
        captureMode: recordingSettings.value.mode,
        windowTitle: ''
      }
      const result = await StartRecording(req)
      recordingState.value = 'recording'
      isRecording.value = true
      console.log('录制已开始:', result)
      return result
    } catch (error) {
      console.error('开始录制失败:', error)
      throw error
    }
  }

  /**
   * 暂停录制
   * 调用后端API暂停录制
   */
  async function pauseRecording() {
    try {
      const result = await PauseRecording()
      recordingState.value = 'paused'
      console.log('录制已暂停:', result)
      return result
    } catch (error) {
      console.error('暂停录制失败:', error)
      throw error
    }
  }

  /**
   * 恢复录制
   * 调用后端API恢复录制
   */
  async function resumeRecording() {
    try {
      const result = await ResumeRecording()
      recordingState.value = 'recording'
      console.log('录制已恢复:', result)
      return result
    } catch (error) {
      console.error('恢复录制失败:', error)
      throw error
    }
  }

  /**
   * 停止录制
   * 调用后端API停止录制
   */
  async function stopRecording() {
    try {
      recordingState.value = 'stopping'
      const result = await StopRecording()
      recordingState.value = 'idle'
      isRecording.value = false
      // 重置录制信息
      recordingInfo.value = { state: 'idle', startTime: '', duration: '00:00:00', frame: 0, fps: 0, bitrate: 0, size: 0, speed: 0, outputPath: '', format: '' }
      console.log('录制已停止:', result)
      return result
    } catch (error) {
      console.error('停止录制失败:', error)
      recordingState.value = 'idle'
      isRecording.value = false
      throw error
    }
  }

  /**
   * 同步录制状态
   * 从后端获取当前录制状态并更新前端状态
   */
  async function syncRecordingState() {
    try {
      const state = await GetRecordingState()
      recordingState.value = state as RecordingState
      isRecording.value = state === 'recording' || state === 'paused'
      // 录制进度通过 recording:progress 事件实时更新，无需轮询
    } catch (error) {
      console.error('同步录制状态失败:', error)
    }
  }

  // ==================== 设置管理方法 ====================

  // 重置所有设置为默认值（调用后端API）
  async function resetAllSettings() {
    try {
      await backendResetSettingsToDefault()
      // 重新从后端加载
      await loadSettingsFromBackend()
      console.log('[设置] 已恢复默认设置')
    } catch (error) {
      console.error('[设置] 恢复默认设置失败:', error)
      // 降级：使用本地默认值
      videoSettings.value = {
        encoder: 'libx264',
        width: 1920,
        height: 1080,
        bitrate: '5000k',
        keyframeInterval: 2,
        preset: 'veryfast',
        crf: 23,
        pixelFormat: 'yuv420p'
      }
      audioSettings.value = {
        systemAudioDevice: 'core_audio',
        microphoneDevice: 'default',
        systemAudioVolume: 100,
        microphoneVolume: 80,
        encoder: 'aac',
        bitrate: '128k',
        sampleRate: 44100,
        channels: 2
      }
      generalSettings.value = {
        language: 'zh-CN',
        theme: 'system',
        autoStart: false,
        minimizeOnStart: false,
        minimizeToTray: true,
        showNotifications: true,
        checkUpdates: true
      }
      applyTheme()
      saveSettingsToLocalStorage()
    }
  }

  // 重置视频设置为默认值
  async function resetVideoSettings() {
    await updateVideoSettings({
      encoder: 'libx264',
      width: 1920,
      height: 1080,
      bitrate: '5000k',
      keyframeInterval: 2,
      preset: 'veryfast',
      crf: 23,
      pixelFormat: 'yuv420p'
    })
  }

  // 重置音频设置为默认值
  async function resetAudioSettings() {
    await updateAudioSettings({
      systemAudioDevice: 'core_audio',
      microphoneDevice: 'default',
      systemAudioVolume: 100,
      microphoneVolume: 80,
      encoder: 'aac',
      bitrate: '128k',
      sampleRate: 44100,
      channels: 2
    })
  }

  /**
   * 从后端加载所有设置（应用启动时调用）
   * 优先使用后端数据，后端不可用时使用 localStorage 缓存
   */
  async function loadSettingsFromBackend() {
    try {
      // 并行加载所有设置
      const [video, audio, recording, output, general, hotkey] = await Promise.all([
        backendGetVideoSettings(),
        backendGetAudioSettings(),
        backendGetRecordingSettings(),
        backendGetOutputSettings(),
        backendGetGeneralSettings(),
        backendGetHotkeySettings()
      ])

      // 更新本地状态
      videoSettings.value = video
      audioSettings.value = audio
      recordingSettings.value = recording
      outputSettings.value = output
      generalSettings.value = general
      hotkeySettings.value = hotkey

      // 同步主题到 DOM
      applyTheme()

      // 缓存到 localStorage（作为离线备份）
      saveSettingsToLocalStorage()

      console.log('[设置] 从后端加载设置成功')
    } catch (error) {
      console.warn('[设置] 从后端加载设置失败，使用本地缓存:', error)
      // 后端不可用时，从 localStorage 恢复
      loadSettingsFromLocalStorage()
    }
  }

  // 从本地存储加载设置（后端不可用时的降级方案）
  function loadSettingsFromLocalStorage() {
    try {
      const savedSettings = localStorage.getItem('recorder-settings')
      if (savedSettings) {
        const parsed = JSON.parse(savedSettings)
        // 恢复视频设置
        if (parsed.videoSettings) {
          videoSettings.value = { ...videoSettings.value, ...parsed.videoSettings }
        }
        // 恢复音频设置
        if (parsed.audioSettings) {
          audioSettings.value = { ...audioSettings.value, ...parsed.audioSettings }
        }
        // 恢复录制设置
        if (parsed.recordingSettings) {
          recordingSettings.value = { ...recordingSettings.value, ...parsed.recordingSettings }
        }
        // 恢复输出设置
        if (parsed.outputSettings) {
          outputSettings.value = { ...outputSettings.value, ...parsed.outputSettings }
        }
        // 恢复通用设置
        if (parsed.generalSettings) {
          generalSettings.value = { ...generalSettings.value, ...parsed.generalSettings }
        }
        // 恢复热键设置
        if (parsed.hotkeySettings) {
          hotkeySettings.value = { ...hotkeySettings.value, ...parsed.hotkeySettings }
        }
        // 恢复录制历史
        if (parsed.recordingHistory) {
          recordingHistory.value = parsed.recordingHistory
        }
        // 应用主题
        applyTheme()
        console.log('[设置] 从本地缓存加载设置成功')
      }
    } catch (error) {
      console.error('[设置] 从本地缓存加载设置失败:', error)
    }
  }

  // 保存设置到本地存储（作为离线备份）
  function saveSettingsToLocalStorage() {
    try {
      const settingsToSave = {
        videoSettings: videoSettings.value,
        audioSettings: audioSettings.value,
        recordingSettings: recordingSettings.value,
        outputSettings: outputSettings.value,
        generalSettings: generalSettings.value,
        hotkeySettings: hotkeySettings.value,
        recordingHistory: recordingHistory.value
      }
      localStorage.setItem('recorder-settings', JSON.stringify(settingsToSave))
    } catch (error) {
      console.error('[设置] 保存设置到本地缓存失败:', error)
    }
  }

  // ==================== Wails事件监听 ====================

  /**
   * 初始化Wails事件监听
   * 监听后端发送的各种事件
   */
  function initWailsEventListeners() {
    // 监听录制状态变更事件 - 后端发送 RecordingInfo 对象（IN-08）
    EventsOn('recording:state', (info: RecordingInfo) => {
      console.log('录制状态变更:', info.state)
      recordingState.value = info.state as RecordingState
      isRecording.value = info.state === 'recording' || info.state === 'paused'
      // 如果停止录制，重置录制信息
      if (info.state === 'idle') {
        recordingInfo.value = { state: 'idle', startTime: '', duration: '00:00:00', frame: 0, fps: 0, bitrate: 0, size: 0, speed: 0, outputPath: '', format: '' }
      }
    })

    // 监听录制进度更新事件 - 通过事件实时更新，替代轮询（PE-01）
    EventsOn('recording:progress', (info: RecordingInfo) => {
      recordingInfo.value = info
    })

    // 监听录制完成事件 - 适配后端 OutputFileInfo 实际字段（CQ-10）
    EventsOn('recording:complete', (fileInfo: OutputFileInfo) => {
      console.log('录制完成:', fileInfo)
      // 重置录制状态
      recordingState.value = 'idle'
      isRecording.value = false
      recordingInfo.value = { state: 'idle', startTime: '', duration: '00:00:00', frame: 0, fps: 0, bitrate: 0, size: 0, speed: 0, outputPath: '', format: '' }
      // 将完成的录制添加到历史记录（使用后端实际字段）
      addRecordingHistory({
        fileName: fileInfo.fileName,
        filePath: fileInfo.filePath,
        fileSize: fileInfo.fileSize,
        format: fileInfo.format,
        createdAt: fileInfo.createdAt,
        duration: fileInfo.duration,
        isAvailable: fileInfo.isAvailable
      })
    })

    // 监听录制错误事件 - 使用 message.error 显示通知，不再 throw（EH-03）
    EventsOn('recording:error', (errorInfo: { error: string }) => {
      const errorMsg = typeof errorInfo === 'string' ? errorInfo : (errorInfo?.error || '未知录制错误')
      console.error('录制错误:', errorMsg)
      // 重置录制状态
      recordingState.value = 'idle'
      isRecording.value = false
      recordingInfo.value = { state: 'idle', startTime: '', duration: '00:00:00', frame: 0, fps: 0, bitrate: 0, size: 0, speed: 0, outputPath: '', format: '' }
      // 显示错误通知
      discreteMessage.error(`录制错误: ${errorMsg}`)
    })

    // 监听热键注册失败事件（IN-07）
    EventsOn('hotkey:error', (errorInfo: { action: string; hotkey: string; error: string }) => {
      console.error('热键注册失败:', errorInfo)
      discreteMessage.warning(`热键 ${errorInfo.hotkey} 注册失败: ${errorInfo.error}`)
    })

    // 监听编码器降级事件（IN-07）
    EventsOn('encoder:fallback', (info: { original: string; fallback: string; reason: string }) => {
      console.warn('编码器降级:', info)
      discreteMessage.warning(`编码器从 ${info.original} 降级为 ${info.fallback}: ${info.reason}`)
    })

    // 监听设备枚举错误事件（IN-07）
    EventsOn('device:error', (errorInfo: { deviceType: string; error: string; partialData?: any }) => {
      console.error('设备错误:', errorInfo)
      discreteMessage.warning(`设备枚举警告: ${errorInfo.error}`)
    })
  }

  // 生成唯一 ID
  function generateId(): string {
    return Date.now().toString(36) + Math.random().toString(36).substr(2, 9)
  }

  // 导出设置为 JSON
  function exportSettings(): string {
    return JSON.stringify({
      videoSettings: videoSettings.value,
      audioSettings: audioSettings.value,
      generalSettings: generalSettings.value
    }, null, 2)
  }

  // 导入设置
  function importSettings(jsonString: string): boolean {
    try {
      const parsed = JSON.parse(jsonString)

      // 验证并合并视频设置
      if (parsed.videoSettings) {
        const validatedVideo = validateVideoSettings(parsed.videoSettings)
        if (validatedVideo) {
          videoSettings.value = { ...videoSettings.value, ...validatedVideo }
        }
      }

      // 验证并合并音频设置
      if (parsed.audioSettings) {
        const validatedAudio = validateAudioSettings(parsed.audioSettings)
        if (validatedAudio) {
          audioSettings.value = { ...audioSettings.value, ...validatedAudio }
        }
      }

      // 验证并设置主题（兼容旧格式 theme 字段和新格式 generalSettings 对象）
      if (parsed.generalSettings?.theme) {
        const validThemes: ThemeType[] = ['light', 'dark', 'system']
        if (validThemes.includes(parsed.generalSettings.theme)) {
          generalSettings.value.theme = parsed.generalSettings.theme
          applyTheme()
        }
      } else if (parsed.theme) {
        // 兼容旧格式：直接导出 theme 字段
        const validThemes: ThemeType[] = ['light', 'dark', 'system']
        if (validThemes.includes(parsed.theme)) {
          generalSettings.value.theme = parsed.theme
          applyTheme()
        }
      }

      saveSettingsToLocalStorage()
      return true
    } catch (error) {
      console.error('导入设置失败:', error)
      return false
    }
  }

  /**
   * 验证视频设置的有效性（与后端 VideoSettings 结构对齐）
   * 后端字段：encoder(string)、width(int)、height(int)、bitrate(string)、keyframeInterval(int)、preset(string)、crf(int)、pixelFormat(string)
   * @param settings 待验证的视频设置对象
   * @returns 验证通过返回部分有效设置，否则返回 null
   */
  function validateVideoSettings(settings: Record<string, any>): Partial<BackendVideoSettings> | null {
    const result: Partial<BackendVideoSettings> = {}

    // 验证视频编码器（必须为有效的 FFmpeg 编码器名称）
    const validVideoEncoders = ['libx264', 'libx265', 'libvpx-vp9', 'h264_nvenc', 'hevc_nvenc']
    if (settings.encoder && typeof settings.encoder === 'string') {
      if (validVideoEncoders.includes(settings.encoder)) {
        result.encoder = settings.encoder
      }
    }

    // 验证分辨率宽度（必须为正整数，范围 320-7680）
    if (typeof settings.width === 'number' && Number.isInteger(settings.width)) {
      if (settings.width >= 320 && settings.width <= 7680) {
        result.width = settings.width
      }
    }

    // 验证分辨率高度（必须为正整数，范围 240-4320）
    if (typeof settings.height === 'number' && Number.isInteger(settings.height)) {
      if (settings.height >= 240 && settings.height <= 4320) {
        result.height = settings.height
      }
    }

    // 验证视频码率（必须为字符串格式，如 '5000k'）
    if (settings.bitrate && typeof settings.bitrate === 'string') {
      const bitrateMatch = settings.bitrate.match(/^(\d+)(k|m)?$/)
      if (bitrateMatch) {
        result.bitrate = settings.bitrate
      }
    }

    // 验证关键帧间隔（必须为正整数，范围 1-10）
    if (typeof settings.keyframeInterval === 'number' && Number.isInteger(settings.keyframeInterval)) {
      if (settings.keyframeInterval >= 1 && settings.keyframeInterval <= 10) {
        result.keyframeInterval = settings.keyframeInterval
      }
    }

    // 验证编码预设（必须为 FFmpeg 支持的预设值）
    const validPresets = ['ultrafast', 'superfast', 'veryfast', 'faster', 'fast', 'medium', 'slow', 'slower', 'veryslow']
    if (settings.preset && typeof settings.preset === 'string') {
      if (validPresets.includes(settings.preset)) {
        result.preset = settings.preset
      }
    }

    // 验证 CRF 值（范围 0-51，越小质量越高）
    if (typeof settings.crf === 'number' && Number.isInteger(settings.crf)) {
      if (settings.crf >= 0 && settings.crf <= 51) {
        result.crf = settings.crf
      }
    }

    // 验证像素格式
    const validPixelFormats = ['yuv420p', 'yuv422p', 'yuv444p', 'nv12']
    if (settings.pixelFormat && typeof settings.pixelFormat === 'string') {
      if (validPixelFormats.includes(settings.pixelFormat)) {
        result.pixelFormat = settings.pixelFormat
      }
    }

    // 如果没有有效字段则返回 null
    return Object.keys(result).length > 0 ? result : null
  }

  /**
   * 验证音频设置的有效性（与后端 AudioSettings 结构对齐）
   * 后端字段：systemAudioDevice(string)、microphoneDevice(string)、systemAudioVolume(int)、microphoneVolume(int)、encoder(string)、bitrate(string)、sampleRate(int)、channels(int)
   * @param settings 待验证的音频设置对象
   * @returns 验证通过返回部分有效设置，否则返回 null
   */
  function validateAudioSettings(settings: Record<string, any>): Partial<BackendAudioSettings> | null {
    const result: Partial<BackendAudioSettings> = {}

    // 验证系统音频设备ID（字符串）
    if (settings.systemAudioDevice && typeof settings.systemAudioDevice === 'string') {
      result.systemAudioDevice = settings.systemAudioDevice
    }

    // 验证麦克风设备ID（字符串）
    if (settings.microphoneDevice && typeof settings.microphoneDevice === 'string') {
      result.microphoneDevice = settings.microphoneDevice
    }

    // 验证系统音频音量（0-100）
    if (typeof settings.systemAudioVolume === 'number') {
      if (settings.systemAudioVolume >= 0 && settings.systemAudioVolume <= 100) {
        result.systemAudioVolume = settings.systemAudioVolume
      }
    }

    // 验证麦克风音量（0-100）
    if (typeof settings.microphoneVolume === 'number') {
      if (settings.microphoneVolume >= 0 && settings.microphoneVolume <= 100) {
        result.microphoneVolume = settings.microphoneVolume
      }
    }

    // 验证音频编码器（必须为预定义的有效值）
    const validAudioEncoders = ['aac', 'opus', 'mp3', 'libopus', 'libmp3lame']
    if (settings.encoder && typeof settings.encoder === 'string') {
      if (validAudioEncoders.includes(settings.encoder)) {
        result.encoder = settings.encoder
      }
    }

    // 验证音频码率（必须为字符串格式，如 '128k'）
    if (settings.bitrate && typeof settings.bitrate === 'string') {
      const bitrateMatch = settings.bitrate.match(/^(\d+)(k|m)?$/)
      if (bitrateMatch) {
        result.bitrate = settings.bitrate
      }
    }

    // 验证采样率（常见采样率值）
    const validSampleRates = [22050, 44100, 48000, 96000]
    if (typeof settings.sampleRate === 'number') {
      if (validSampleRates.includes(settings.sampleRate)) {
        result.sampleRate = settings.sampleRate
      }
    }

    // 验证声道数（1=单声道，2=立体声）
    if (typeof settings.channels === 'number' && Number.isInteger(settings.channels)) {
      if (settings.channels === 1 || settings.channels === 2) {
        result.channels = settings.channels
      }
    }

    // 如果没有有效字段则返回 null
    return Object.keys(result).length > 0 ? result : null
  }

  // ==================== 初始化 ====================

  // 初始化Wails事件监听
  initWailsEventListeners()

  // 同步录制状态
  syncRecordingState()

  // 监听系统主题变化
  if (typeof window !== 'undefined') {
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
      if (generalSettings.value.theme === 'system') {
        applyTheme()
      }
    })
  }

  // ==================== 返回状态和方法 ====================
  return {
    // 状态
    videoSettings,
    audioSettings,
    recordingSettings,
    outputSettings,
    generalSettings,
    hotkeySettings,
    recordingHistory,
    isRecording,
    recordingState,
    recordingInfo,

    // 计算属性
    videoResolutionText,
    videoSettingsSummary,
    audioSettingsSummary,
    audioSourceDescription,
    isSystemAudioEnabled,
    isMicrophoneEnabled,
    currentTheme,
    historyCount,
    totalRecordingDuration,
    totalRecordingSize,
    formattedTotalDuration,
    formattedTotalSize,
    isDarkTheme,
    formattedRecordingDuration,
    formattedRecordingFileSize,
    canStartRecording,
    canPauseRecording,
    canResumeRecording,
    canStopRecording,

    // 后端同步方法
    loadSettingsFromBackend,

    // 视频设置方法
    updateVideoSettings,
    setResolution,
    setVideoBitrate,
    setVideoEncoder,
    setVideoCRF,
    resetVideoSettings,

    // 音频设置方法
    updateAudioSettings,
    toggleSystemAudio,
    toggleMicrophone,
    setSystemVolume,
    setMicrophoneVolume,
    setAudioEncoder,
    setAudioBitrate,
    setSampleRate,
    setChannels,
    resetAudioSettings,

    // 录制设置方法
    updateRecordingSettings,

    // 输出设置方法
    updateOutputSettings,
    selectOutputFolder,
    getCurrentOutputDir,

    // 通用设置方法
    updateGeneralSettings,

    // 热键设置方法
    updateHotkeySettings,

    // 主题方法
    setTheme,
    toggleTheme,
    applyTheme,

    // 历史记录方法
    addRecordingHistory,
    removeRecordingHistory,
    clearRecordingHistory,

    // 录制控制方法
    startRecording,
    pauseRecording,
    resumeRecording,
    stopRecording,
    syncRecordingState,
    setRecordingState,

    // 通用方法
    resetAllSettings,
    loadSettingsFromLocalStorage,
    saveSettingsToLocalStorage,
    exportSettings,
    importSettings
  }
})

// 导出类型供其他组件使用
export type { RecordingHistory, ThemeType, RecordingState }
// 导出后端类型别名，方便其他组件引用
export type {
  BackendVideoSettings as VideoSettings,
  BackendAudioSettings as AudioSettings,
  BackendRecordingSettings as RecordingSettings,
  BackendOutputSettings as OutputSettings,
  BackendGeneralSettings as GeneralSettings,
  BackendHotkeySettings as HotkeySettings
}
