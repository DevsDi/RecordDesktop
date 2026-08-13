/**
 * 应用入口文件
 * 功能：初始化Vue应用、注册Pinia状态管理、挂载应用
 */

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import './style.css'

// 创建Vue应用实例
const app = createApp(App)

// 创建Pinia状态管理实例
const pinia = createPinia()

// 注册Pinia插件
app.use(pinia)

// 全局错误处理器：捕获未处理的错误，防止应用崩溃
app.config.errorHandler = (err, instance, info) => {
  // 输出错误信息到控制台（生产环境可替换为错误上报服务）
  console.error('[全局错误]', {
    error: err,
    component: instance?.$options?.name || '未知组件',
    info: info,
    timestamp: new Date().toISOString()
  })

  // TODO: 可在此处集成错误上报服务（如 Sentry）
  // reportErrorToService(err, instance, info)
}

// 全局警告处理器（仅开发环境生效）
app.config.warnHandler = (msg, instance, trace) => {
  console.warn('[Vue警告]', msg)
}

// 挂载应用到DOM
app.mount('#app')

// 禁用右键菜单（桌面应用不需要WebView的右键菜单）
document.addEventListener('contextmenu', (e) => {
  e.preventDefault()
})
