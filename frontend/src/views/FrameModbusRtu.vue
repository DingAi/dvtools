<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowPathIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { ParseFrameHex, ParseHex } from '../../bindings/dvtools/service/codecservice.js'
import type {
  DecodeResult,
  RTUFrameInfo,
} from '../../bindings/dvtools/service/models.js'
import DecodeResultView from '../components/DecodeResultView.vue'
import RTUFrameView from '../components/RTUFrameView.vue'
import { errorMessage } from '../utils/error.js'

const DATA_EXAMPLE = '41 19 9F F8 00 00 00 00 40 C3 2B 80 00 00'
const FRAME_EXAMPLE = '01 03 0E 41 19 9F F8 00 00 00 00 40 C3 2B 80 00 00 31 26'

type InputMode = 'frame' | 'data'

const mode = ref<InputMode>('frame')
const input = ref('')
const frameResult = ref<RTUFrameInfo | null>(null)
const dataResult = ref<DecodeResult | null>(null)
const error = ref('')
const loading = ref(false)

const placeholder = computed(() => (mode.value === 'frame' ? FRAME_EXAMPLE : DATA_EXAMPLE))

async function parse() {
  if (loading.value) return
  const text = input.value.trim()
  if (!text) {
    error.value =
      mode.value === 'frame' ? '请输入完整的 Modbus RTU 返回帧' : '请输入要解析的十六进制数据'
    frameResult.value = null
    dataResult.value = null
    return
  }

  loading.value = true
  error.value = ''
  try {
    if (mode.value === 'frame') {
      frameResult.value = await ParseFrameHex(text)
      dataResult.value = null
    } else {
      dataResult.value = await ParseHex(text)
      frameResult.value = null
    }
  } catch (err) {
    frameResult.value = null
    dataResult.value = null
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

function fillExample() {
  input.value = mode.value === 'frame' ? FRAME_EXAMPLE : DATA_EXAMPLE
  void parse()
}

function clearAll() {
  input.value = ''
  frameResult.value = null
  dataResult.value = null
  error.value = ''
}

watch(mode, () => {
  error.value = ''
  frameResult.value = null
  dataResult.value = null
  const current = input.value.trim()
  if (current === DATA_EXAMPLE || current === FRAME_EXAMPLE) {
    input.value = ''
  }
})
</script>

<template>
  <section class="flex min-h-full flex-col bg-mk-bg text-mk-foreground">
    <header
      class="flex shrink-0 items-start justify-between gap-6 border-b border-mk-comment bg-mk-surface px-4 py-3"
    >
      <div class="min-w-0">
        <h2 class="text-lg font-medium text-mk-cyan">Modbus RTU 数据解析</h2>
        <p class="mt-0.5 text-sm text-mk-comment">
          粘贴完整返回帧或寄存器数据区，拆分字段并以 Excel 式表格列出 16 / 32 / 64 位数值。
        </p>
      </div>
      <span class="mk-badge self-center">返回帧 / HEX</span>
    </header>

    <div class="space-y-4 p-4">
      <div class="mk-card space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="mk-card-title mb-0">输入十六进制数据</h3>
          <div
            class="inline-flex overflow-hidden rounded-lg border border-mk-comment/60 text-xs"
          >
            <button
              type="button"
              class="px-2.5 py-1 transition-colors"
              :class="
                mode === 'frame'
                  ? 'bg-mk-green font-medium text-mk-bg'
                  : 'bg-mk-input text-mk-comment hover:text-mk-foreground'
              "
              @click="mode = 'frame'"
            >
              完整返回帧
            </button>
            <button
              type="button"
              class="px-2.5 py-1 transition-colors"
              :class="
                mode === 'data'
                  ? 'bg-mk-green font-medium text-mk-bg'
                  : 'bg-mk-input text-mk-comment hover:text-mk-foreground'
              "
              @click="mode = 'data'"
            >
              数据区 HEX
            </button>
          </div>
        </div>

        <p class="text-xs leading-5 text-mk-comment">
          <template v-if="mode === 'frame'">
            粘贴从站返回的完整 RTU 响应帧（从站地址 + 功能码 + 字节数 + 数据区 + CRC）。
            解析时会校验 CRC16、拆出数据区，再按脚本逻辑生成数值表。
          </template>
          <template v-else>
            只粘贴数据区字节（不包含从站地址、功能码、字节数和 CRC），
            直接按 16 / 32 / 64 位及不同字节序解析。支持空格、换行、逗号、冒号分隔与 0x 前缀。
          </template>
        </p>

        <textarea
          v-model="input"
          class="mk-textarea h-24 w-full"
          spellcheck="false"
          :placeholder="placeholder"
          @keydown.ctrl.enter.prevent="parse"
          @keydown.meta.enter.prevent="parse"
        ></textarea>

        <div class="flex flex-wrap items-center gap-2">
          <button class="mk-btn mk-btn-primary" :disabled="loading" @click="parse">
            <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loading }" />
            {{ loading ? '解析中...' : mode === 'frame' ? '解析返回帧' : '解析数据' }}
          </button>
          <button class="mk-btn mk-btn-ghost" :disabled="loading" @click="fillExample">
            填入示例
          </button>
          <button class="mk-btn mk-btn-ghost" :disabled="loading" @click="clearAll">
            <TrashIcon class="h-4 w-4" />
            清空
          </button>
          <span class="ml-auto hidden text-xs text-mk-comment sm:inline">
            快捷键 Ctrl + Enter
          </span>
        </div>

        <div
          v-if="error"
          class="rounded-lg border border-mk-pink/50 bg-mk-pink/10 px-3 py-2 text-sm text-mk-pink"
        >
          {{ error }}
        </div>
      </div>

      <div v-if="frameResult" class="mk-card space-y-3">
        <h3 class="mk-card-title">返回帧解析结果</h3>
        <RTUFrameView :frame="frameResult" />
      </div>

      <div v-else-if="dataResult" class="mk-card space-y-3">
        <h3 class="mk-card-title">数据解析结果</h3>
        <DecodeResultView :result="dataResult" />
      </div>

      <div v-else-if="!error" class="mk-card text-sm leading-6 text-mk-comment">
        <p class="text-mk-foreground">解析内容说明</p>
        <ul class="mt-2 list-inside list-disc space-y-1">
          <li>
            完整返回帧：拆分从站地址、功能码、字节数、数据区与 CRC，校验 CRC16 后对数据区做数值解析；
            异常响应会显示异常码。
          </li>
          <li>16 位寄存器：逐个列出 HEX 与大端(AB) / 小端(BA) 无符号整数。</li>
          <li>
            32 位滑动窗口：每次步进 1 个寄存器，列出 ABCD / DCBA / CDAB / BADC 四种字节序的整型与单精度浮点数。
          </li>
          <li>
            64 位滑动窗口：每次步进 1 个寄存器，列出 ABCDEFGH / HGFEDCBA 的无符号整型与双精度浮点数。
          </li>
          <li>每张数值表都可以直接复制（TSV 格式），粘贴到 Excel 中按列展开。</li>
        </ul>
      </div>
    </div>
  </section>
</template>
