<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  ArrowPathIcon,
  BoltIcon,
  PlayIcon,
  StopIcon,
} from '@heroicons/vue/24/outline'
import { ListSerialPorts, ReadRegisters } from '../../bindings/dvtools/service/modbusservice.js'
import type {
  RTUReadResult,
  SerialPortInfo,
} from '../../bindings/dvtools/service/models.js'
import DecodeResultView from '../components/DecodeResultView.vue'
import RTUFrameView from '../components/RTUFrameView.vue'
import { useModbusScanStore } from '../stores/modbusScan.js'
import { errorMessage } from '../utils/error.js'

const BAUD_OPTIONS = [1200, 2400, 4800, 9600, 19200, 38400, 57600, 115200]
const DATA_BIT_OPTIONS = [5, 6, 7, 8]

const activeTab = ref<'read' | 'scan'>('read')

// ---------------- 串口参数 ----------------
const portName = ref('')
const ports = ref<SerialPortInfo[]>([])
const portsLoading = ref(false)
const portsError = ref('')

const baudRate = ref(4800)
const dataBits = ref(8)
const parity = ref('N')
const stopBits = ref(1)

const selectedPort = computed(() => ports.value.find((p) => p.name === portName.value))

function portDescription(port: SerialPortInfo): string {
  if (port.description) return port.description
  if (port.vid || port.pid) return `USB VID:${port.vid || '-'} PID:${port.pid || '-'}`
  return port.isUsb ? 'USB 串口' : '串口'
}

async function refreshPorts() {
  if (portsLoading.value) return
  portsLoading.value = true
  portsError.value = ''
  try {
    ports.value = (await ListSerialPorts()) ?? []
    if (ports.value.length > 0 && !ports.value.some((p) => p.name === portName.value)) {
      portName.value = ports.value[0].name
    }
  } catch (err) {
    portsError.value = errorMessage(err)
  } finally {
    portsLoading.value = false
  }
}

onMounted(() => {
  void refreshPorts()
})

function serialConfig() {
  return {
    portName: portName.value.trim(),
    baudRate: baudRate.value,
    dataBits: dataBits.value,
    parity: parity.value,
    stopBits: stopBits.value,
  }
}

// ---------------- 寄存器读取 (modbus-rtu-tr.go) ----------------
const slaveId = ref(1)
const funcCode = ref(3)
const startAddr = ref(0)
const regCount = ref(1)
const readTimeoutMs = ref(500)

const reading = ref(false)
const readError = ref('')
const readResult = ref<RTUReadResult | null>(null)

async function doRead() {
  if (reading.value || scan.running) return
  readError.value = ''
  readResult.value = null

  if (!portName.value.trim()) {
    readError.value = '请先选择或填写串口名称'
    return
  }

  reading.value = true
  try {
    readResult.value = await ReadRegisters({
      ...serialConfig(),
      slaveId: slaveId.value,
      funcCode: funcCode.value,
      startAddr: startAddr.value,
      regCount: regCount.value,
      timeoutMs: readTimeoutMs.value,
    })
  } catch (err) {
    readError.value = errorMessage(err)
  } finally {
    reading.value = false
  }
}

// ---------------- 从站地址扫描 (modbus-scan.go) ----------------
const scan = useModbusScanStore()
scan.bindEvents()

const scanStart = ref(1)
const scanEnd = ref(247)
const scanTimeoutMs = ref(300)
const frameGapMs = ref(50)
const retryCount = ref(1)
const scanLocalError = ref('')

const scanError = computed(() => scanLocalError.value || scan.error)

const scanProgressPercent = computed(() => {
  const progress = scan.progress
  if (!progress || progress.total <= 0) return 0
  return Math.min(100, Math.round((progress.current / progress.total) * 100))
})

async function startScan() {
  if (scan.running || reading.value) return
  scanLocalError.value = ''

  if (!portName.value.trim()) {
    scanLocalError.value = '请先选择或填写串口名称'
    return
  }

  try {
    await scan.start({
      ...serialConfig(),
      slaveStart: scanStart.value,
      slaveEnd: scanEnd.value,
      timeoutMs: scanTimeoutMs.value,
      frameGapMs: frameGapMs.value,
      retryCount: retryCount.value,
    })
  } catch {
    // 错误已写入 scan.error
  }
}

async function stopScan() {
  await scan.stop()
}
</script>

<template>
  <section class="flex min-h-full flex-col bg-mk-bg text-mk-foreground">
    <header
      class="flex shrink-0 items-start justify-between gap-6 border-b border-mk-comment bg-mk-surface px-4 py-3"
    >
      <div class="min-w-0">
        <h2 class="text-lg font-medium text-mk-cyan">串口助手 · Modbus RTU</h2>
        <p class="mt-0.5 text-sm text-mk-comment">
          配置串口，执行 Modbus RTU 寄存器读取（0x03 / 0x04）与从站地址扫描（1 ~ 247）。
        </p>
      </div>
      <span class="mk-badge self-center">Modbus RTU</span>
    </header>

    <div class="grid gap-4 p-4 lg:grid-cols-[300px_minmax(0,1fr)]">
      <!-- 左侧：串口参数 -->
      <aside class="mk-card h-fit space-y-3">
        <div class="flex items-center justify-between gap-2">
          <h3 class="mk-card-title mb-0">串口参数</h3>
          <button
            type="button"
            class="mk-btn mk-btn-ghost !px-2 !py-1 text-xs"
            :disabled="portsLoading"
            @click="refreshPorts"
          >
            <ArrowPathIcon class="h-3.5 w-3.5" :class="{ 'animate-spin': portsLoading }" />
            刷新
          </button>
        </div>

        <label class="block space-y-1">
          <span class="text-xs text-mk-green">串口端口</span>
          <input
            v-model="portName"
            class="mk-input font-mono"
            list="serial-port-list"
            placeholder="COM4 或 /dev/ttyUSB0"
            spellcheck="false"
          />
          <datalist id="serial-port-list">
            <option v-for="port in ports" :key="port.name" :value="port.name">
              {{ portDescription(port) }}
            </option>
          </datalist>
        </label>

        <p v-if="selectedPort" class="truncate text-xs text-mk-comment">
          {{ portDescription(selectedPort) }}
        </p>
        <p v-else-if="portsError" class="text-xs text-mk-pink">{{ portsError }}</p>
        <p v-else-if="!portsLoading && ports.length === 0" class="text-xs text-mk-comment">
          未检测到串口，可手动输入端口名。
        </p>

        <div class="grid grid-cols-2 gap-3">
          <label class="block space-y-1">
            <span class="text-xs text-mk-green">波特率</span>
            <select v-model.number="baudRate" class="mk-select font-mono">
              <option v-for="baud in BAUD_OPTIONS" :key="baud" :value="baud">{{ baud }}</option>
            </select>
          </label>

          <label class="block space-y-1">
            <span class="text-xs text-mk-green">数据位</span>
            <select v-model.number="dataBits" class="mk-select font-mono">
              <option v-for="bits in DATA_BIT_OPTIONS" :key="bits" :value="bits">{{ bits }}</option>
            </select>
          </label>

          <label class="block space-y-1">
            <span class="text-xs text-mk-green">校验位</span>
            <select v-model="parity" class="mk-select font-mono">
              <option value="N">N · 无校验</option>
              <option value="E">E · 偶校验</option>
              <option value="O">O · 奇校验</option>
            </select>
          </label>

          <label class="block space-y-1">
            <span class="text-xs text-mk-green">停止位</span>
            <select v-model.number="stopBits" class="mk-select font-mono">
              <option :value="1">1</option>
              <option :value="2">2</option>
            </select>
          </label>
        </div>

        <p class="text-xs leading-5 text-mk-comment">
          修改参数只影响下一次读取或扫描；扫描进行中请先停止再读取。
        </p>
      </aside>

      <!-- 右侧：功能面板 -->
      <div class="min-w-0 space-y-4">
        <div class="flex items-center gap-1 border-b border-mk-comment/60">
          <button
            type="button"
            class="-mb-px border-b-2 px-3 py-2 text-sm transition-colors"
            :class="
              activeTab === 'read'
                ? 'border-mk-green font-medium text-mk-green'
                : 'border-transparent text-mk-comment hover:text-mk-foreground'
            "
            @click="activeTab = 'read'"
          >
            寄存器读取
          </button>
          <button
            type="button"
            class="-mb-px flex items-center gap-1.5 border-b-2 px-3 py-2 text-sm transition-colors"
            :class="
              activeTab === 'scan'
                ? 'border-mk-green font-medium text-mk-green'
                : 'border-transparent text-mk-comment hover:text-mk-foreground'
            "
            @click="activeTab = 'scan'"
          >
            从站扫描
            <span
              v-if="scan.running"
              class="inline-block h-2 w-2 animate-pulse rounded-full bg-mk-green"
            ></span>
          </button>
        </div>

        <!-- 寄存器读取 -->
        <div v-if="activeTab === 'read'" class="space-y-4">
          <div class="mk-card space-y-3">
            <h3 class="mk-card-title">读取配置</h3>

            <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
              <label class="block space-y-1">
                <span class="text-xs text-mk-green">从站地址 (1-247)</span>
                <input
                  v-model.number="slaveId"
                  type="number"
                  min="1"
                  max="247"
                  class="mk-input font-mono"
                />
              </label>

              <label class="block space-y-1">
                <span class="text-xs text-mk-green">功能码</span>
                <select v-model.number="funcCode" class="mk-select font-mono">
                  <option :value="3">0x03 读保持寄存器</option>
                  <option :value="4">0x04 读输入寄存器</option>
                </select>
              </label>

              <label class="block space-y-1">
                <span class="text-xs text-mk-green">起始地址 (0-65535)</span>
                <input
                  v-model.number="startAddr"
                  type="number"
                  min="0"
                  max="65535"
                  class="mk-input font-mono"
                />
              </label>

              <label class="block space-y-1">
                <span class="text-xs text-mk-green">寄存器数量 (1-125)</span>
                <input
                  v-model.number="regCount"
                  type="number"
                  min="1"
                  max="125"
                  class="mk-input font-mono"
                />
              </label>

              <label class="block space-y-1">
                <span class="text-xs text-mk-green">读超时 (ms)</span>
                <input
                  v-model.number="readTimeoutMs"
                  type="number"
                  min="50"
                  max="10000"
                  class="mk-input font-mono"
                />
              </label>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="mk-btn mk-btn-primary"
                :disabled="reading || scan.running"
                @click="doRead"
              >
                <BoltIcon class="h-4 w-4" />
                {{ reading ? '读取中...' : '读取寄存器' }}
              </button>
              <span v-if="scan.running" class="text-xs text-mk-yellow">
                扫描进行中，请先在「从站扫描」中停止
              </span>
              <span v-else class="text-xs text-mk-comment">
                将发送 {{ funcCode === 4 ? '0x04' : '0x03' }} 请求并校验 CRC16
              </span>
            </div>

            <div
              v-if="readError"
              class="rounded-lg border border-mk-pink/50 bg-mk-pink/10 px-3 py-2 text-sm text-mk-pink"
            >
              {{ readError }}
            </div>
          </div>

          <template v-if="readResult">
            <div class="mk-card space-y-3">
              <h3 class="mk-card-title">通信报文</h3>
              <div class="space-y-2 rounded-lg border border-mk-comment/40 bg-mk-input p-3 font-mono text-xs">
                <div class="flex gap-2">
                  <span class="w-16 shrink-0 text-mk-comment">发送请求</span>
                  <span class="selectable break-all text-mk-yellow">{{ readResult.requestHex }}</span>
                </div>
                <div class="flex gap-2">
                  <span class="w-16 shrink-0 text-mk-comment">接收响应</span>
                  <span class="selectable break-all text-mk-cyan">{{ readResult.responseHex }}</span>
                </div>
              </div>
              <div class="flex flex-wrap gap-1.5 text-xs">
                <span class="rounded border border-mk-green/40 bg-mk-green/10 px-2 py-0.5 text-mk-green">
                  CRC 校验通过
                </span>
                <span class="rounded border border-mk-comment/60 px-2 py-0.5 text-mk-comment">
                  数据长度 {{ readResult.dataLength }} 字节
                </span>
                <span class="selectable rounded border border-mk-comment/60 px-2 py-0.5 font-mono text-mk-yellow">
                  {{ readResult.dataHex }}
                </span>
              </div>
            </div>

            <div v-if="readResult.frame" class="mk-card space-y-3">
              <h3 class="mk-card-title">返回帧数据处理</h3>
              <RTUFrameView :frame="readResult.frame" />
            </div>
            <div v-else-if="readResult.decoded" class="mk-card space-y-3">
              <h3 class="mk-card-title">数据解析</h3>
              <DecodeResultView :result="readResult.decoded" />
            </div>
          </template>

          <div
            v-else-if="!reading"
            class="mk-card text-sm leading-6 text-mk-comment"
          >
            配置好串口与读取参数后点击「读取寄存器」，这里会显示请求/响应报文、返回帧字段拆解，以及 16 / 32 / 64 位 Excel 式数值表。
          </div>
        </div>

        <!-- 从站地址扫描 -->
        <div v-else class="space-y-4">
          <div class="mk-card space-y-3">
            <h3 class="mk-card-title">扫描配置</h3>

            <div class="grid grid-cols-2 gap-3 sm:grid-cols-3">
              <label class="block space-y-1">
                <span class="text-xs text-mk-green">起始从站地址</span>
                <input
                  v-model.number="scanStart"
                  type="number"
                  min="1"
                  max="247"
                  class="mk-input font-mono"
                  :disabled="scan.running"
                />
              </label>

              <label class="block space-y-1">
                <span class="text-xs text-mk-green">结束从站地址</span>
                <input
                  v-model.number="scanEnd"
                  type="number"
                  min="1"
                  max="247"
                  class="mk-input font-mono"
                  :disabled="scan.running"
                />
              </label>

              <label class="block space-y-1">
                <span class="text-xs text-mk-green">单次读超时 (ms)</span>
                <input
                  v-model.number="scanTimeoutMs"
                  type="number"
                  min="30"
                  max="5000"
                  class="mk-input font-mono"
                  :disabled="scan.running"
                />
              </label>

              <label class="block space-y-1">
                <span class="text-xs text-mk-green">帧间延迟 (ms)</span>
                <input
                  v-model.number="frameGapMs"
                  type="number"
                  min="0"
                  max="2000"
                  class="mk-input font-mono"
                  :disabled="scan.running"
                />
              </label>

              <label class="block space-y-1">
                <span class="text-xs text-mk-green">重试次数 (0-5)</span>
                <input
                  v-model.number="retryCount"
                  type="number"
                  min="0"
                  max="5"
                  class="mk-input font-mono"
                  :disabled="scan.running"
                />
              </label>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="mk-btn mk-btn-primary"
                :disabled="scan.running || reading"
                @click="startScan"
              >
                <PlayIcon class="h-4 w-4" />
                {{ scan.running ? '扫描中...' : '开始扫描' }}
              </button>
              <button
                type="button"
                class="mk-btn mk-btn-danger"
                :disabled="!scan.running || scan.stopping"
                @click="stopScan"
              >
                <StopIcon class="h-4 w-4" />
                {{ scan.stopping ? '正在停止...' : '停止扫描' }}
              </button>
              <span class="text-xs text-mk-comment">
                使用功能码 0x03 逐个探测从站地址并校验 CRC
              </span>
            </div>

            <div
              v-if="scanError"
              class="rounded-lg border border-mk-pink/50 bg-mk-pink/10 px-3 py-2 text-sm text-mk-pink"
            >
              {{ scanError }}
            </div>
          </div>

          <div v-if="scan.progress" class="mk-card space-y-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h3 class="mk-card-title mb-0">扫描进度</h3>
              <span class="text-xs text-mk-comment">
                {{ scan.progress.current }} / {{ scan.progress.total }} · 已发现
                {{ scan.found.length }} 个
              </span>
            </div>

            <div class="h-2 overflow-hidden rounded-full bg-mk-input">
              <div
                class="h-full rounded-full bg-mk-green transition-all duration-150"
                :style="{ width: `${scanProgressPercent}%` }"
              ></div>
            </div>

            <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
              <span class="text-mk-foreground">
                当前地址
                <span class="font-mono text-mk-cyan">{{ scan.progress.address }}</span>
              </span>
              <span v-if="scan.running" class="text-mk-yellow">
                {{ scan.stopping ? '正在停止...' : '扫描中...' }}
              </span>
              <span
                v-else-if="scan.done"
                :class="scan.done.stopped ? 'text-mk-yellow' : 'text-mk-green'"
              >
                {{ scan.done.stopped ? '已停止' : '扫描完成' }} · 用时
                {{ (scan.done.elapsedMs / 1000).toFixed(2) }} s · 已扫描
                {{ scan.done.scanned }}/{{ scan.done.total }}
              </span>
            </div>
          </div>

          <div v-if="scan.found.length > 0 || scan.done" class="mk-card">
            <h3 class="mk-card-title">
              在线设备
              <span class="ml-1 text-xs font-normal text-mk-comment">
                {{ scan.found.length }} 个
              </span>
            </h3>

            <div
              v-if="scan.found.length > 0"
              class="overflow-x-auto rounded-lg border border-mk-comment/40"
            >
              <table class="w-full min-w-[620px] text-left font-mono text-xs">
                <thead class="bg-mk-input text-mk-comment">
                  <tr>
                    <th class="px-3 py-2 font-normal">从站地址</th>
                    <th class="px-3 py-2 font-normal">响应类型</th>
                    <th class="px-3 py-2 font-normal">寄存器 [0] 值（大端 / 小端）</th>
                    <th class="px-3 py-2 font-normal">响应帧 / 异常码</th>
                    <th class="px-3 py-2 font-normal">时间</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="item in scan.found"
                    :key="item.address"
                    class="border-t border-mk-comment/25"
                  >
                    <td class="px-3 py-1.5 font-bold text-mk-green">{{ item.address }}</td>
                    <td class="px-3 py-1.5">
                      <span
                        v-if="item.exception"
                        class="rounded border border-mk-yellow/40 bg-mk-yellow/10 px-1.5 py-0.5 text-mk-yellow"
                      >
                        异常响应 0x{{ item.exceptionCode?.toString(16).toUpperCase().padStart(2, '0') }}
                      </span>
                      <span v-else class="text-mk-cyan">正常响应 0x03</span>
                    </td>
                    <td class="selectable whitespace-nowrap px-3 py-1.5">
                      <template v-if="item.decoded?.registers?.length">
                        <span class="text-mk-cyan">{{ item.decoded.registers[0].be }}</span>
                        <span class="text-mk-comment"> / </span>
                        <span class="text-mk-green">{{ item.decoded.registers[0].le }}</span>
                      </template>
                      <span v-else class="text-mk-comment">-</span>
                    </td>
                    <td class="selectable break-all px-3 py-1.5 text-mk-foreground">
                      {{ item.responseHex }}
                    </td>
                    <td class="px-3 py-1.5 text-mk-comment">{{ item.time }}</td>
                  </tr>
                </tbody>
              </table>
            </div>

            <p v-else class="text-sm leading-6 text-mk-comment">
              本次扫描未发现任何在线设备。请检查 485 A/B 线是否接反、终端电阻、供电，以及串口参数与从站地址范围。
            </p>
          </div>

          <div
            v-else-if="!scan.running"
            class="mk-card text-sm leading-6 text-mk-comment"
          >
            开始扫描后会逐个探测从站地址，发现设备时立即显示在下方列表，并实时更新进度。
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
