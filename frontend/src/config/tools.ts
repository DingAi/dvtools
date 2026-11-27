export type ToolIcon =
  | 'terminal'
  | 'cpu'
  | 'layers'
  | 'globe'
  | 'file-text'
  | 'sun'
  | 'moon'
  | 'database'

export interface ToolDef {
  /** Also used as the route name and path segment. */
  id: string
  label: string
  description: string
  icon: ToolIcon
  features: string[]
}

/** Single source of truth: the toolbar, the router and the tool pages all read this. */
export const TOOLS: ToolDef[] = [
  {
    id: 'serial',
    label: 'Serial',
    icon: 'cpu',
    description: '扫描并连接串口设备，实时收发原始数据，支持十六进制视图与收发日志。',
    features: ['端口扫描', '波特率配置', '十六进制收发', '收发日志'],
  },
  {
    id: 'frame',
    label: 'Frame',
    icon: 'layers',
    description: '解析 Modbus RTU / TCP 报文，校验功能码与 CRC，输出可读的字段明细。',
    features: ['Modbus RTU', 'Modbus TCP', 'CRC 校验', '字段解析'],
  },
  {
    id: 'network',
    label: 'Network',
    icon: 'globe',
    description: '创建 TCP 客户端 / 服务端与 UDP 端点，收发数据并查看十六进制内容。',
    features: ['TCP Client', 'TCP Server', 'UDP', '连接日志'],
  },
  {
    id: 'markdown',
    label: 'Markdown',
    icon: 'file-text',
    description: '编写 Markdown 文本，实时预览渲染结果，并转换为 HTML 导出。',
    features: ['实时预览', '代码高亮', 'GFM 表格', '导出 HTML'],
  },
  {
    id: 'database',
    label: 'Database',
    icon: 'file-text',
    description: '连接MYSQL数据库，执行SQL语句，查看表结构与数据。',
    features: ['表查询', '数据查询', '数据可视化', '数据导入导出'],
  },
]
