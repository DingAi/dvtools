<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { CheckIcon, ClipboardDocumentIcon } from '@heroicons/vue/24/outline'
import type { DecodeResult } from '../../bindings/dvtools/service/models.js'
import { copyText, toTSV } from '../utils/clipboard.js'
import SheetTable from './SheetTable.vue'

const props = defineProps<{
  result: DecodeResult
}>()

const registers = computed(() => props.result.registers ?? [])
const words32 = computed(() => props.result.words32 ?? [])
const words64 = computed(() => props.result.words64 ?? [])

function hex16(value: number): string {
  return value.toString(16).toUpperCase().padStart(4, '0')
}

// ---------------- 16 位寄存器表 ----------------
const registerColumns = [
  '寄存器',
  'HEX',
  '大端 (AB) 十进制',
  '大端 (AB) HEX',
  '小端 (BA) 十进制',
  '小端 (BA) HEX',
]
const registerColumnClasses = [
  'text-mk-comment',
  'text-mk-yellow',
  'text-mk-cyan',
  'text-mk-comment',
  'text-mk-green',
  'text-mk-comment',
]
const registerRows = computed(() =>
  registers.value.map((reg) => [
    `[${reg.index}]`,
    reg.hex,
    String(reg.be),
    `0x${hex16(reg.be)}`,
    String(reg.le),
    `0x${hex16(reg.le)}`,
  ]),
)

// ---------------- 32 位滑动窗口表 ----------------
const word32Columns = [
  '起始寄存器',
  '窗口 HEX',
  'ABCD 整型',
  'ABCD 浮点',
  'DCBA 整型',
  'DCBA 浮点',
  'CDAB 整型',
  'CDAB 浮点',
  'BADC 整型',
  'BADC 浮点',
]
const word32ColumnClasses = [
  'text-mk-comment',
  'text-mk-yellow',
  'text-mk-foreground',
  'text-mk-green',
  'text-mk-foreground',
  'text-mk-green',
  'text-mk-foreground',
  'text-mk-green',
  'text-mk-foreground',
  'text-mk-green',
]
const word32Rows = computed(() =>
  words32.value.map((word) => [
    `[${word.startRegister}]`,
    word.hex,
    String(word.abcd),
    word.abcdFloat,
    String(word.dcba),
    word.dcbaFloat,
    String(word.cdab),
    word.cdabFloat,
    String(word.badc),
    word.badcFloat,
  ]),
)

// ---------------- 64 位滑动窗口表 ----------------
const word64Columns = [
  '起始寄存器',
  '窗口 HEX',
  'ABCDEFGH 无符号整型',
  'ABCDEFGH 双精度浮点',
  'HGFEDCBA 无符号整型',
  'HGFEDCBA 双精度浮点',
]
const word64ColumnClasses = [
  'text-mk-comment',
  'text-mk-yellow',
  'text-mk-foreground',
  'text-mk-green',
  'text-mk-foreground',
  'text-mk-green',
]
const word64Rows = computed(() =>
  words64.value.map((word) => [
    `[${word.startRegister}]`,
    word.hex,
    word.abcdefgh,
    word.abcdefghFloat,
    word.hgfedcba,
    word.hgfedcbaFloat,
  ]),
)

// ---------------- 复制为 Excel 可用的 TSV ----------------
const copied = ref(false)
let copyTimer: number | undefined

function buildAllTSV(): string {
  const sections: string[] = []
  if (registerRows.value.length > 0) {
    sections.push(
      ['【16 位寄存器】', toTSV(registerColumns, registerRows.value)].join('\r\n'),
    )
  }
  if (word32Rows.value.length > 0) {
    sections.push(
      ['【32 位滑动解析】', toTSV(word32Columns, word32Rows.value)].join('\r\n'),
    )
  }
  if (word64Rows.value.length > 0) {
    sections.push(
      ['【64 位滑动解析】', toTSV(word64Columns, word64Rows.value)].join('\r\n'),
    )
  }
  return sections.join('\r\n\r\n')
}

async function copyAll() {
  const ok = await copyText(buildAllTSV())
  if (!ok) return
  copied.value = true
  window.clearTimeout(copyTimer)
  copyTimer = window.setTimeout(() => {
    copied.value = false
  }, 1600)
}

onBeforeUnmount(() => window.clearTimeout(copyTimer))
</script>

<template>
  <div class="space-y-4">
    <!-- 原始数据摘要 -->
    <div class="rounded-lg border border-mk-comment/40 bg-mk-input p-3">
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1.5 text-xs">
        <span class="text-mk-comment">数据区 HEX</span>
        <span class="selectable break-all font-mono text-mk-yellow">{{ result.rawHex }}</span>
        <span class="rounded border border-mk-comment/60 px-1.5 py-0.5 font-mono text-mk-comment">
          {{ result.byteLength }} 字节
        </span>
        <button
          type="button"
          class="mk-btn mk-btn-ghost ml-auto !px-2 !py-1 text-xs"
          title="复制三张表格（TSV），可直接粘贴到 Excel"
          @click="copyAll"
        >
          <CheckIcon v-if="copied" class="h-3.5 w-3.5 text-mk-green" />
          <ClipboardDocumentIcon v-else class="h-3.5 w-3.5" />
          {{ copied ? '已复制，可粘贴到 Excel' : '复制全部表格 (Excel)' }}
        </button>
      </div>
      <p v-if="result.trailingByte" class="mt-2 text-xs text-mk-pink">
        末尾单字节 {{ result.trailingByte }} 无法组成 16 位寄存器，已在 16/32/64 位解析中忽略。
      </p>
    </div>

    <!-- 16 位寄存器 -->
    <section class="space-y-1.5">
      <h4 class="flex flex-wrap items-center gap-2 text-sm font-medium text-mk-cyan">
        16 位寄存器
        <span class="text-xs font-normal text-mk-comment">
          {{ registers.length }} 个 · 每个寄存器按大端 (AB) / 小端 (BA) 独立解析
        </span>
      </h4>
      <SheetTable
        v-if="registerRows.length"
        :columns="registerColumns"
        :rows="registerRows"
        :column-classes="registerColumnClasses"
      />
      <p v-else class="text-xs text-mk-comment">至少需要 2 字节数据才能解析 16 位寄存器。</p>
    </section>

    <!-- 32 位滑动窗口 -->
    <section class="space-y-1.5">
      <h4 class="flex flex-wrap items-center gap-2 text-sm font-medium text-mk-cyan">
        32 位滑动解析
        <span class="text-xs font-normal text-mk-comment">
          每次跨 1 个寄存器 · {{ words32.length }} 组 · 四种字节序的整型与单精度浮点
        </span>
      </h4>
      <SheetTable
        v-if="word32Rows.length"
        :columns="word32Columns"
        :rows="word32Rows"
        :column-classes="word32ColumnClasses"
      />
      <p v-else class="text-xs text-mk-comment">至少需要 4 字节数据才能解析 32 位数据。</p>
    </section>

    <!-- 64 位滑动窗口 -->
    <section class="space-y-1.5">
      <h4 class="flex flex-wrap items-center gap-2 text-sm font-medium text-mk-cyan">
        64 位滑动解析
        <span class="text-xs font-normal text-mk-comment">
          每次跨 1 个寄存器 · {{ words64.length }} 组 · 大端 / 小端无符号整型与双精度浮点
        </span>
      </h4>
      <SheetTable
        v-if="word64Rows.length"
        :columns="word64Columns"
        :rows="word64Rows"
        :column-classes="word64ColumnClasses"
      />
      <p v-else class="text-xs text-mk-comment">至少需要 8 字节数据才能解析 64 位数据。</p>
    </section>
  </div>
</template>
