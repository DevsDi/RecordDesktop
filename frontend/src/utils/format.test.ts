import { describe, it, expect } from 'vitest'
import { formatFileSize, formatDuration } from './format'

describe('formatFileSize', () => {
  // 测试 0 字节
  it('应该正确格式化 0 字节', () => {
    expect(formatFileSize(0)).toBe('0 B')
  })

  // 测试 KB 范围（1024-1048575）
  it('应该正确格式化 KB 范围的文件大小', () => {
    expect(formatFileSize(1024)).toBe('1 KB')
    expect(formatFileSize(1048575)).toBe('1024 KB')
    expect(formatFileSize(5000)).toBe('4.88 KB')
  })

  // 测试 MB 范围（1048576-1073741823）
  it('应该正确格式化 MB 范围的文件大小', () => {
    expect(formatFileSize(1048576)).toBe('1 MB')
    expect(formatFileSize(1073741823)).toBe('1024 MB')
    expect(formatFileSize(5242880)).toBe('5 MB')
  })

  // 测试 GB 范围（>=1073741824）
  it('应该正确格式化 GB 范围的文件大小', () => {
    expect(formatFileSize(1073741824)).toBe('1 GB')
    expect(formatFileSize(5368709120)).toBe('5 GB')
  })

  // 测试小数精度
  it('应该正确处理小数精度', () => {
    expect(formatFileSize(1536)).toBe('1.5 KB')
    expect(formatFileSize(1572864)).toBe('1.5 MB')
    expect(formatFileSize(1610612736)).toBe('1.5 GB')
  })

  // 测试边界值
  it('应该正确处理边界值', () => {
    expect(formatFileSize(1)).toBe('1 B')
    expect(formatFileSize(1023)).toBe('1023 B')
    expect(formatFileSize(1025)).toBe('1 KB')
  })
})

describe('formatDuration', () => {
  // 测试秒数格式化
  it('应该正确格式化秒数', () => {
    expect(formatDuration(0)).toBe('00:00')
    expect(formatDuration(30)).toBe('00:30')
    expect(formatDuration(59)).toBe('00:59')
  })

  // 测试分钟格式化
  it('应该正确格式化分钟', () => {
    expect(formatDuration(60)).toBe('01:00')
    expect(formatDuration(90)).toBe('01:30')
    expect(formatDuration(3599)).toBe('59:59')
  })

  // 测试小时格式化
  it('应该正确格式化小时', () => {
    expect(formatDuration(3600)).toBe('01:00:00')
    expect(formatDuration(3661)).toBe('01:01:01')
    expect(formatDuration(7200)).toBe('02:00:00')
  })

  // 测试边界值
  it('应该正确处理边界值', () => {
    expect(formatDuration(1)).toBe('00:01')
    expect(formatDuration(61)).toBe('01:01')
    expect(formatDuration(3601)).toBe('01:00:01')
  })

  // 测试大数值
  it('应该正确处理大数值', () => {
    expect(formatDuration(86400)).toBe('24:00:00')
    expect(formatDuration(90061)).toBe('25:01:01')
  })
})
