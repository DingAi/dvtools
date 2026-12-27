<script setup lang="ts">
import { computed } from 'vue'
import type { RTUFrameInfo } from '../../bindings/dvtools/service/models.js'
import DecodeResultView from './DecodeResultView.vue'
import SheetTable from './SheetTable.vue'

const props = defineProps<{
  frame: RTUFrameInfo
}>()

function hex2(value: number): string {
  return value.toString(16).toUpperCase().padStart(2, '0')
}

const fieldColumns = ['返回帧字段', '解析值']
const fieldColumnClasses = ['text-mk-comment', 'text-mk-yellow']

const fieldRows = computed(() => {
  const frame = props.frame
  const rows: string[][] = [
    ['原始返回帧 HEX', frame.rawHex],
    ['帧长度', `${frame.byteLength} 字节`],
    ['从站地址', String(frame.address)],
    [
      '功能码',
      `0x${hex2(frame.funcCode)}${
        frame.isException ? `（${hex2(frame.funcCode & 0x7f)} 的异常响应）` : ''
      }`,
    ],
    ['响应类型', frame.isException ? '异常响应' : '正常响应'],
  ]

  if (frame.isException) {
    rows.push(['异常码', `0x${hex2(frame.exceptionCode ?? 0)}`])
  } else {
    rows.push(['字节数', `${frame.byteCount ?? 0} 字节`])
    rows.push(['数据区 HEX', frame.dataHex ?? ''])
    rows.push(['数据区长度', `${frame.dataLength ?? 0} 字节`])
  }

  rows.push(['CRC（低字节在前）', frame.crcHex])
  rows.push(['CRC 校验', frame.crcValid ? '通过' : '失败'])
  return rows
})
</script>

<template>
  <div class="space-y-4">
    <!-- 返回帧字段拆解 -->
    <section class="space-y-1.5">
      <h4 class="flex flex-wrap items-center gap-2 text-sm font-medium text-mk-cyan">
        返回帧字段
        <span class="text-xs font-normal text-mk-comment">
          从站地址 / 功能码 / 字节数 / 数据区 / CRC
        </span>
      </h4>
      <SheetTable
        :columns="fieldColumns"
        :rows="fieldRows"
        :column-classes="fieldColumnClasses"
      />
    </section>

    <!-- 异常响应 -->
    <div
      v-if="frame.isException"
      class="rounded-lg border border-mk-yellow/50 bg-mk-yellow/10 px-3 py-2 text-sm leading-6 text-mk-yellow"
    >
      异常响应帧不包含数据区，无法按 16 / 32 / 64 位解析数值。
      Modbus 异常码：0x{{ hex2(frame.exceptionCode ?? 0) }}。
    </div>

    <!-- 数据区数值表 -->
    <section v-else-if="frame.decoded" class="space-y-1.5">
      <h4 class="flex flex-wrap items-center gap-2 text-sm font-medium text-mk-cyan">
        返回数据数值表
        <span class="text-xs font-normal text-mk-comment">
          按 modbus-data-handle.go 逻辑生成，可复制后粘贴到 Excel
        </span>
      </h4>
      <DecodeResultView :result="frame.decoded" />
    </section>
  </div>
</template>
