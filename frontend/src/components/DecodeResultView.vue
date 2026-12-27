<script setup lang="ts">
import { computed } from 'vue'
import type { DecodeResult, Word32, Word64 } from '../../bindings/dvtools/service/models.js'

const props = defineProps<{
  result: DecodeResult
}>()

const registers = computed(() => props.result.registers ?? [])
const words32 = computed(() => props.result.words32 ?? [])
const words64 = computed(() => props.result.words64 ?? [])

function hex16(value: number): string {
  return value.toString(16).toUpperCase().padStart(4, '0')
}

function rows32(word: Word32) {
  return [
    { name: 'ABCD', desc: '大端', uint: word.abcd, float: word.abcdFloat, tone: 'text-mk-cyan' },
    { name: 'DCBA', desc: '小端', uint: word.dcba, float: word.dcbaFloat, tone: 'text-mk-green' },
    { name: 'CDAB', desc: '字交换', uint: word.cdab, float: word.cdabFloat, tone: 'text-mk-yellow' },
    { name: 'BADC', desc: '字节交换', uint: word.badc, float: word.badcFloat, tone: 'text-mk-pink' },
  ]
}

function rows64(word: Word64) {
  return [
    { name: 'ABCDEFGH', desc: '大端', uint: word.abcdefgh, float: word.abcdefghFloat, tone: 'text-mk-cyan' },
    { name: 'HGFEDCBA', desc: '小端', uint: word.hgfedcba, float: word.hgfedcbaFloat, tone: 'text-mk-green' },
  ]
}
</script>

<template>
  <div class="space-y-4">
    <!-- 原始数据摘要 -->
    <div class="rounded-lg border border-mk-comment/40 bg-mk-input p-3">
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
        <span class="text-mk-comment">原始 HEX</span>
        <span class="selectable break-all font-mono text-mk-yellow">{{ result.rawHex }}</span>
        <span class="rounded border border-mk-comment/60 px-1.5 py-0.5 font-mono text-mk-comment">
          {{ result.byteLength }} 字节
        </span>
      </div>
      <p v-if="result.trailingByte" class="mt-2 text-xs text-mk-pink">
        末尾单字节 {{ result.trailingByte }} 无法组成 16 位寄存器，已在 16/32/64 位解析中忽略。
      </p>
    </div>

    <!-- 16 位寄存器 -->
    <section>
      <h4 class="mb-2 flex items-center gap-2 text-sm font-medium text-mk-cyan">
        16 位寄存器
        <span class="text-xs font-normal text-mk-comment">{{ registers.length }} 个</span>
      </h4>
      <div
        v-if="registers.length"
        class="overflow-x-auto rounded-lg border border-mk-comment/40"
      >
        <table class="w-full min-w-[480px] text-left font-mono text-xs">
          <thead class="bg-mk-input text-mk-comment">
            <tr>
              <th class="px-3 py-2 font-normal">寄存器</th>
              <th class="px-3 py-2 font-normal">HEX</th>
              <th class="px-3 py-2 font-normal">大端 (AB)</th>
              <th class="px-3 py-2 font-normal">小端 (BA)</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="reg in registers"
              :key="reg.index"
              class="border-t border-mk-comment/25"
            >
              <td class="px-3 py-1.5 text-mk-comment">[{{ reg.index }}]</td>
              <td class="px-3 py-1.5 text-mk-yellow">{{ reg.hex }}</td>
              <td class="px-3 py-1.5 text-mk-cyan">
                {{ reg.be }}
                <span class="text-mk-comment">(0x{{ hex16(reg.be) }})</span>
              </td>
              <td class="px-3 py-1.5 text-mk-green">
                {{ reg.le }}
                <span class="text-mk-comment">(0x{{ hex16(reg.le) }})</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else class="text-xs text-mk-comment">至少需要 2 字节才能解析 16 位寄存器。</p>
    </section>

    <!-- 32 位滑动窗口 -->
    <section>
      <h4 class="mb-2 flex items-center gap-2 text-sm font-medium text-mk-cyan">
        32 位滑动解析
        <span class="text-xs font-normal text-mk-comment">
          每次跨 1 个寄存器 · {{ words32.length }} 组
        </span>
      </h4>
      <div v-if="words32.length" class="space-y-2">
        <div
          v-for="word in words32"
          :key="word.startRegister"
          class="overflow-hidden rounded-lg border border-mk-comment/40"
        >
          <div
            class="flex flex-wrap items-center justify-between gap-2 bg-mk-input px-3 py-1.5 font-mono text-xs"
          >
            <span class="text-mk-foreground">起始寄存器 [{{ word.startRegister }}]</span>
            <span class="text-mk-yellow">{{ word.hex }}</span>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full min-w-[460px] text-left font-mono text-xs">
              <thead class="text-mk-comment">
                <tr class="border-b border-mk-comment/25">
                  <th class="px-3 py-1.5 font-normal">字节序</th>
                  <th class="px-3 py-1.5 font-normal">无符号整型</th>
                  <th class="px-3 py-1.5 font-normal">浮点数</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="row in rows32(word)"
                  :key="row.name"
                  class="border-b border-mk-comment/15 last:border-b-0"
                >
                  <td class="whitespace-nowrap px-3 py-1.5">
                    <span :class="row.tone">{{ row.name }}</span>
                    <span class="ml-1 text-mk-comment">{{ row.desc }}</span>
                  </td>
                  <td class="selectable px-3 py-1.5 text-mk-foreground">{{ row.uint }}</td>
                  <td class="selectable px-3 py-1.5 text-mk-green">{{ row.float }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
      <p v-else class="text-xs text-mk-comment">至少需要 4 字节才能解析 32 位数据。</p>
    </section>

    <!-- 64 位滑动窗口 -->
    <section>
      <h4 class="mb-2 flex items-center gap-2 text-sm font-medium text-mk-cyan">
        64 位滑动解析
        <span class="text-xs font-normal text-mk-comment">
          每次跨 1 个寄存器 · {{ words64.length }} 组
        </span>
      </h4>
      <div v-if="words64.length" class="space-y-2">
        <div
          v-for="word in words64"
          :key="word.startRegister"
          class="overflow-hidden rounded-lg border border-mk-comment/40"
        >
          <div
            class="flex flex-wrap items-center justify-between gap-2 bg-mk-input px-3 py-1.5 font-mono text-xs"
          >
            <span class="text-mk-foreground">起始寄存器 [{{ word.startRegister }}]</span>
            <span class="text-mk-yellow">{{ word.hex }}</span>
          </div>
          <div class="overflow-x-auto">
            <table class="w-full min-w-[460px] text-left font-mono text-xs">
              <thead class="text-mk-comment">
                <tr class="border-b border-mk-comment/25">
                  <th class="px-3 py-1.5 font-normal">字节序</th>
                  <th class="px-3 py-1.5 font-normal">无符号整型</th>
                  <th class="px-3 py-1.5 font-normal">双精度浮点数</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="row in rows64(word)"
                  :key="row.name"
                  class="border-b border-mk-comment/15 last:border-b-0"
                >
                  <td class="whitespace-nowrap px-3 py-1.5">
                    <span :class="row.tone">{{ row.name }}</span>
                    <span class="ml-1 text-mk-comment">{{ row.desc }}</span>
                  </td>
                  <td class="selectable px-3 py-1.5 text-mk-foreground">{{ row.uint }}</td>
                  <td class="selectable px-3 py-1.5 text-mk-green">{{ row.float }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
      <p v-else class="text-xs text-mk-comment">至少需要 8 字节才能解析 64 位数据。</p>
    </section>
  </div>
</template>
