import type { Component } from 'vue'
import {
  CpuChipIcon,
  DocumentTextIcon,
  RectangleGroupIcon,
  ServerStackIcon,
} from '@heroicons/vue/24/outline'

/** A single tool page (one route). */
export interface ToolItem {
  /** Route name, also used as the unique key. */
  id: string
  /** Route path, relative to the `.` root layout. */
  path: string
  label: string
  description: string
  features: string[]
}

/** A toolbar entry: either a direct link or a dropdown of pages. */
export interface ToolGroup {
  id: string
  label: string
  icon: Component
  items: ToolItem[]
}

/** Single source of truth for the toolbar, the router and the status bar. */
export const TOOL_GROUPS: ToolGroup[] = [
  {
    id: 'serial',
    label: '串口助手',
    icon: CpuChipIcon,
    items: [
      {
        id: 'serial',
        path: 'serial',
        label: '串口助手',
        description: '扫描并连接串口设备，实时收发数据，支持十六进制视图与收发日志。',
        features: ['端口扫描', '波特率配置', '自动断帧', '定时发送'],
      },
    ],
  },
  {
    id: 'frame',
    label: '数据帧分析',
    icon: RectangleGroupIcon,
    items: [
      {
        id: 'frame-modbus-rtu',
        path: 'frame/modbus-rtu',
        label: 'Modbus RTU',
        description: '按寄存器规则切分 RTU 报文，校验 CRC16，逐字段解析数值。',
        features: ['字段分区', 'CRC16 校验', '数值解析', '字节序切换'],
      },
      {
        id: 'frame-modbus-tcp',
        path: 'frame/modbus-tcp',
        label: 'Modbus TCP',
        description: '解析 MBAP 报文头与 PDU，展示事务号、协议号、单元标识及寄存器数据。',
        features: ['MBAP 报文头', '功能码解析', '寄存器映射', '十六进制视图'],
      },
    ],
  },
  {
    id: 'network',
    label: 'TCP/UDP',
    icon: ServerStackIcon,
    items: [
      {
        id: 'network',
        path: 'network',
        label: 'TCP/UDP',
        description: '创建 TCP 客户端 / 服务端与 UDP 端点，收发数据并查看十六进制内容。',
        features: ['TCP Client', 'TCP Server', 'UDP', '连接日志'],
      },
    ],
  },
  {
    id: 'markdown',
    label: 'Markdown',
    icon: DocumentTextIcon,
    items: [
      {
        id: 'markdown',
        path: 'markdown',
        label: 'Markdown',
        description: '编写 Markdown 文本，实时预览渲染结果，并转换为 HTML 导出。',
        features: ['实时预览', '代码高亮', 'GFM 表格', '导出 HTML'],
      },
    ],
  },
]

export const ALL_ITEMS: ToolItem[] = TOOL_GROUPS.flatMap((group) => group.items)
