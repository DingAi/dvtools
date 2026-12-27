<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import {
  PaperAirplaneIcon,
  PlayIcon,
  StopIcon,
  TrashIcon,
} from '@heroicons/vue/24/outline'
import type { TCPLogEntry } from '../../bindings/dvtools/service/models.js'
import { useTcpServerStore } from '../stores/tcpServer.js'
import { errorMessage } from '../utils/error.js'

const store = useTcpServerStore()

const host = ref('')
const port = ref(60001)
const starting = ref(false)
const localError = ref('')

const sendTarget = ref('__broadcast__')
const sendData = ref('')
const sendHex = ref(false)
const sendError = ref('')

const logFormat = ref<'hex' | 'text'>('hex')
const autoScroll = ref(true)
const logContainer = ref<HTMLElement | null>(null)

const running = computed(() => store.status.running)
const pageError = computed(() => localError.value || store.error)

onMounted(async () => {
  await store.init()
})

watch(
  () => store.logs.length,
  async () => {
    if (!autoScroll.value) return
    await nextTick()
    const el = logContainer.value
    if (el) el.scrollTop = el.scrollHeight
  },
)

watch(
  () => store.clients.map((c) => c.id).join(','),
  () => {
    if (
      sendTarget.value !== '__broadcast__' &&
      !store.clients.some((c) => c.id === sendTarget.value)
    ) {
      sendTarget.value = '__broadcast__'
    }
  },
)

async function start() {
  if (starting.value || running.value) return
  localError.value = ''

  if (!Number.isInteger(port.value) || port.value < 1 || port.value > 65535) {
    localError.value = '端口必须是 1 ~ 65535 之间的整数'
    return
  }

  starting.value = true
  try {
    await store.start({ host: host.value.trim(), port: port.value })
  } catch {
    // 错误已写入 store.error
  } finally {
    starting.value = false
  }
}

async function stop() {
  localError.value = ''
  await store.stop()
}

async function send() {
  sendError.value = ''
  if (!running.value) {
    sendError.value = 'TCP 服务尚未启动'
    return
  }
  if (!sendData.value.trim()) {
    sendError.value = '请输入发送内容'
    return
  }
  if (sendTarget.value === '__broadcast__' && store.clients.length === 0) {
    sendError.value = '当前没有已连接的客户端'
    return
  }

  try {
    await store.send(sendTarget.value, sendData.value, sendHex.value)
    sendData.value = ''
  } catch (err) {
    sendError.value = errorMessage(err)
  }
}

function formatContent(entry: TCPLogEntry): string {
  if (entry.direction === 'system') return entry.text
  return logFormat.value === 'hex' ? entry.hex ?? '' : entry.text
}

function directionLabel(direction: string): string {
  if (direction === 'in') return '收'
  if (direction === 'out') return '发'
  return '系统'
}

function directionClass(direction: string): string {
  if (direction === 'in') return 'border-mk-cyan/50 text-mk-cyan'
  if (direction === 'out') return 'border-mk-yellow/50 text-mk-yellow'
  return 'border-mk-comment/60 text-mk-comment'
}
</script>

<template>
  <section class="flex min-h-full flex-col bg-mk-bg text-mk-foreground">
    <header
      class="flex shrink-0 items-start justify-between gap-6 border-b border-mk-comment bg-mk-surface px-4 py-3"
    >
      <div class="min-w-0">
        <h2 class="text-lg font-medium text-mk-cyan">TCP 服务端</h2>
        <p class="mt-0.5 text-sm text-mk-comment">
          启动 TCP 监听，管理客户端连接，实时查看收发的十六进制 / 文本数据并主动发送。
        </p>
      </div>
      <span
        class="self-center rounded-md border px-2 py-0.5 text-xs"
        :class="
          running
            ? 'border-mk-green/50 bg-mk-green/10 text-mk-green'
            : 'border-mk-comment text-mk-comment'
        "
      >
        {{ running ? '运行中' : '未启动' }}
      </span>
    </header>

    <div class="space-y-4 p-4">
      <!-- 服务配置 -->
      <div class="mk-card space-y-3">
        <h3 class="mk-card-title">监听配置</h3>

        <div class="flex flex-wrap items-end gap-3">
          <label class="block w-48 space-y-1">
            <span class="text-xs text-mk-green">监听地址</span>
            <input
              v-model="host"
              class="mk-input font-mono"
              placeholder="0.0.0.0（留空表示全部网卡）"
              spellcheck="false"
              :disabled="running"
            />
          </label>

          <label class="block w-32 space-y-1">
            <span class="text-xs text-mk-green">监听端口</span>
            <input
              v-model.number="port"
              type="number"
              min="1"
              max="65535"
              class="mk-input font-mono"
              :disabled="running"
            />
          </label>

          <div class="flex gap-2">
            <button
              type="button"
              class="mk-btn mk-btn-primary"
              :disabled="running || starting"
              @click="start"
            >
              <PlayIcon class="h-4 w-4" />
              {{ starting ? '启动中...' : '启动服务' }}
            </button>
            <button
              type="button"
              class="mk-btn mk-btn-danger"
              :disabled="!running"
              @click="stop"
            >
              <StopIcon class="h-4 w-4" />
              停止服务
            </button>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
          <span class="text-mk-comment">状态</span>
          <span :class="running ? 'text-mk-green' : 'text-mk-comment'">
            {{ running ? '监听中' : '未启动' }}
          </span>
          <span v-if="running" class="selectable font-mono text-mk-cyan">
            {{ store.status.listenAddr }}
          </span>
          <span v-if="running" class="text-mk-comment">
            已连接客户端 {{ store.clients.length }} 个
          </span>
          <span v-if="!running" class="text-mk-comment">默认端口 60001</span>
        </div>

        <div
          v-if="pageError"
          class="rounded-lg border border-mk-pink/50 bg-mk-pink/10 px-3 py-2 text-sm text-mk-pink"
        >
          {{ pageError }}
        </div>
      </div>

      <div class="grid gap-4 lg:grid-cols-[280px_minmax(0,1fr)]">
        <!-- 客户端列表 -->
        <div class="mk-card h-fit space-y-3">
          <div class="flex items-center justify-between gap-2">
            <h3 class="mk-card-title mb-0">客户端</h3>
            <span class="rounded border border-mk-comment/60 px-1.5 py-0.5 text-xs text-mk-comment">
              {{ store.clients.length }}
            </span>
          </div>

          <div v-if="store.clients.length > 0" class="space-y-2">
            <div
              v-for="client in store.clients"
              :key="client.id"
              class="rounded-lg border border-mk-comment/40 bg-mk-input p-2.5"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="font-mono text-xs font-medium text-mk-green">{{ client.id }}</span>
                <button
                  type="button"
                  class="text-xs text-mk-comment transition-colors hover:text-mk-pink"
                  @click="store.disconnect(client.id)"
                >
                  断开
                </button>
              </div>
              <p class="selectable mt-1 break-all font-mono text-xs text-mk-foreground">
                {{ client.remoteAddr }}
              </p>
              <p class="mt-0.5 text-[11px] text-mk-comment">
                连接时间 {{ client.connectedAt }}
              </p>
            </div>
          </div>
          <p v-else class="text-xs leading-5 text-mk-comment">
            {{
              running
                ? '等待客户端连接...'
                : '启动服务后，客户端连接会显示在这里。'
            }}
          </p>
        </div>

        <!-- 日志与发送 -->
        <div class="mk-card min-w-0 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <h3 class="mk-card-title mb-0">通信日志</h3>
              <span class="text-xs text-mk-comment">{{ store.logs.length }} 条</span>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <div class="inline-flex overflow-hidden rounded-lg border border-mk-comment/60 text-xs">
                <button
                  type="button"
                  class="px-2 py-1 transition-colors"
                  :class="
                    logFormat === 'hex'
                      ? 'bg-mk-green font-medium text-mk-bg'
                      : 'bg-mk-input text-mk-comment hover:text-mk-foreground'
                  "
                  @click="logFormat = 'hex'"
                >
                  HEX
                </button>
                <button
                  type="button"
                  class="px-2 py-1 transition-colors"
                  :class="
                    logFormat === 'text'
                      ? 'bg-mk-green font-medium text-mk-bg'
                      : 'bg-mk-input text-mk-comment hover:text-mk-foreground'
                  "
                  @click="logFormat = 'text'"
                >
                  文本
                </button>
              </div>

              <label class="flex cursor-pointer items-center gap-1 text-xs text-mk-comment">
                <input v-model="autoScroll" type="checkbox" class="accent-mk-green" />
                自动滚动
              </label>

              <button
                type="button"
                class="mk-btn mk-btn-ghost !px-2 !py-1 text-xs"
                :disabled="store.logs.length === 0"
                @click="store.clearLogs"
              >
                <TrashIcon class="h-3.5 w-3.5" />
                清空
              </button>
            </div>
          </div>

          <div
            ref="logContainer"
            class="custom-scrollbar h-72 space-y-0.5 overflow-y-auto rounded-lg border border-mk-comment/40 bg-mk-input p-2 font-mono text-xs"
          >
            <p v-if="store.logs.length === 0" class="p-2 leading-5 text-mk-comment">
              暂无日志。启动服务并连接客户端后，收发数据会实时显示在这里。
            </p>

            <div
              v-for="(entry, index) in store.logs"
              :key="index"
              class="flex gap-2 rounded px-1.5 py-1 hover:bg-mk-bg/30"
            >
              <span class="shrink-0 text-mk-comment">{{ entry.time }}</span>
              <span
                class="shrink-0 self-start rounded border px-1 text-[11px]"
                :class="directionClass(entry.direction)"
              >
                {{ directionLabel(entry.direction) }}
              </span>
              <span v-if="entry.connId" class="shrink-0 text-mk-comment">
                {{ entry.connId }}
              </span>
              <span
                class="selectable min-w-0 flex-1 whitespace-pre-wrap break-all"
                :class="
                  entry.direction === 'system'
                    ? entry.level === 'error'
                      ? 'text-mk-pink'
                      : 'text-mk-comment'
                    : entry.direction === 'in'
                      ? 'text-mk-cyan'
                      : 'text-mk-yellow'
                "
              >
                {{ formatContent(entry) }}
              </span>
              <span
                v-if="entry.direction !== 'system'"
                class="shrink-0 text-mk-comment"
              >
                {{ entry.length }}B
              </span>
            </div>
          </div>

          <!-- 发送区 -->
          <div class="space-y-2">
            <div class="flex flex-wrap items-center gap-2">
              <select
                v-model="sendTarget"
                class="mk-select w-44 font-mono text-xs"
                :disabled="!running"
              >
                <option value="__broadcast__">广播 · 全部客户端</option>
                <option v-for="client in store.clients" :key="client.id" :value="client.id">
                  {{ client.id }} · {{ client.remoteAddr }}
                </option>
              </select>

              <div class="inline-flex overflow-hidden rounded-lg border border-mk-comment/60 text-xs">
                <button
                  type="button"
                  class="px-2 py-1 transition-colors"
                  :class="
                    !sendHex
                      ? 'bg-mk-green font-medium text-mk-bg'
                      : 'bg-mk-input text-mk-comment hover:text-mk-foreground'
                  "
                  @click="sendHex = false"
                >
                  文本
                </button>
                <button
                  type="button"
                  class="px-2 py-1 transition-colors"
                  :class="
                    sendHex
                      ? 'bg-mk-green font-medium text-mk-bg'
                      : 'bg-mk-input text-mk-comment hover:text-mk-foreground'
                  "
                  @click="sendHex = true"
                >
                  HEX
                </button>
              </div>

              <input
                v-model="sendData"
                class="mk-input min-w-0 flex-1 font-mono"
                :placeholder="sendHex ? '01 03 00 00 00 01 84 0A' : '输入要发送的文本'"
                :disabled="!running"
                spellcheck="false"
                @keydown.enter.prevent="send"
              />

              <button
                type="button"
                class="mk-btn mk-btn-primary"
                :disabled="!running"
                @click="send"
              >
                <PaperAirplaneIcon class="h-4 w-4" />
                发送
              </button>
            </div>

            <p v-if="sendError" class="text-xs text-mk-pink">{{ sendError }}</p>
            <p v-else class="text-xs text-mk-comment">
              HEX 模式支持空格分隔与 0x 前缀；断开的客户端会自动从列表移除。
            </p>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
