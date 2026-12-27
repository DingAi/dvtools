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
        description: '配置串口参数，执行 Modbus RTU 寄存器读取与从站地址扫描，并解析返回帧数值。',
        features: ['串口枚举', 'RTU 读取', '返回帧处理', 'Excel 数值表', '从站扫描'],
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
        description: '解析完整 RTU 返回帧或十六进制数据区，按脚本逻辑输出 Excel 式数值表。',
        features: ['返回帧拆解', 'CRC16 校验', '16 位寄存器', '32 位浮点', 'Excel 导出'],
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
        description: '创建 TCP 服务端监听端口，管理客户端连接，实时查看收发日志与十六进制数据。',
        features: ['TCP Server', '客户端管理', '收发日志', 'HEX 视图'],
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
