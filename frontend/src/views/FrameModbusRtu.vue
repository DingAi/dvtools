<script setup lang="ts">
import { ref } from 'vue'
import { ArrowPathIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { ParseHex } from '../../bindings/dvtools/service/codecservice.js'
import type { DecodeResult } from '../../bindings/dvtools/service/models.js'
import DecodeResultView from '../components/DecodeResultView.vue'
import { errorMessage } from '../utils/error.js'

const EXAMPLE = '41 19 9F F8 00 00 00 00 40 C3 2B 80 00 00'

const input = ref('')
const result = ref<DecodeResult | null>(null)
const error = ref('')
const loading = ref(false)

async function parse() {
  if (loading.value) return
  if (!input.value.trim()) {
    error.value = '请输入要解析的十六进制数据'
    result.value = null
    return
  }

  loading.value = true
  error.value = ''
  try {
    result.value = await ParseHex(input.value)
  } catch (err) {
    result.value = null
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

function fillExample() {
  input.value = EXAMPLE
  void parse()
}

function clearAll() {
  input.value = ''
  result.value = null
  error.value = ''
}
</script>

<template>
  <section class="flex min-h-full flex-col bg-mk-bg text-mk-foreground">
    <header
      class="flex shrink-0 items-start justify-between gap-6 border-b border-mk-comment bg-mk-surface px-4 py-3"
    >
      <div class="min-w-0">
        <h2 class="text-lg font-medium text-mk-cyan">Modbus RTU 数据解析</h2>
        <p class="mt-0.5 text-sm text-mk-comment">
          粘贴十六进制报文或寄存器数据，按 16 / 32 / 64 位及不同字节序解析为整数与浮点数。
        </p>
      </div>
      <span class="mk-badge self-center">HEX 解析</span>
    </header>

    <div class="space-y-4 p-4">
      <div class="mk-card space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="mk-card-title mb-0">输入十六进制数据</h3>
          <span class="text-xs text-mk-comment">
            支持空格、换行、逗号、冒号分隔与 0x 前缀
          </span>
        </div>

        <textarea
          v-model="input"
          class="mk-textarea h-24 w-full"
          spellcheck="false"
          :placeholder="EXAMPLE"
          @keydown.ctrl.enter.prevent="parse"
          @keydown.meta.enter.prevent="parse"
        ></textarea>

        <div class="flex flex-wrap items-center gap-2">
          <button class="mk-btn mk-btn-primary" :disabled="loading" @click="parse">
            <ArrowPathIcon class="h-4 w-4" :class="{ 'animate-spin': loading }" />
            {{ loading ? '解析中...' : '解析数据' }}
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

      <div v-if="result" class="mk-card">
        <h3 class="mk-card-title">解析结果</h3>
        <DecodeResultView :result="result" />
      </div>

      <div
        v-else-if="!error"
        class="mk-card text-sm leading-6 text-mk-comment"
      >
        <p class="text-mk-foreground">解析内容说明</p>
        <ul class="mt-2 list-inside list-disc space-y-1">
          <li>16 位寄存器：逐个输出 HEX 与大端(AB) / 小端(BA) 无符号整数。</li>
          <li>32 位滑动窗口：每次步进 1 个寄存器，输出 ABCD / DCBA / CDAB / BADC 四种字节序的整型与单精度浮点数。</li>
          <li>64 位滑动窗口：每次步进 1 个寄存器，输出 ABCDEFGH / HGFEDCBA 的整型与双精度浮点数。</li>
        </ul>
      </div>
    </div>
  </section>
</template>
