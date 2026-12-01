<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import type { ToolItem } from '../config/tools'

const route = useRoute()
const tool = computed(() => route.meta.item as ToolItem)

const sampleBytes = [
  { hex: '01', tone: 'text-mk-green' },
  { hex: '03', tone: 'text-mk-cyan' },
  { hex: '00', tone: 'text-mk-yellow' },
  { hex: '00', tone: 'text-mk-yellow' },
  { hex: '00', tone: 'text-mk-yellow' },
  { hex: '01', tone: 'text-mk-yellow' },
  { hex: '94', tone: 'text-mk-pink' },
  { hex: '0B', tone: 'text-mk-pink' },
]
</script>

<template>
  <section class="flex flex-col bg-mk-bg text-mk-foreground">
    <header
      class="flex shrink-0 items-start justify-between gap-6 border-b border-mk-comment bg-mk-surface px-4 py-3"
    >
      <div class="min-w-0">
        <h2 class="text-lg font-medium text-mk-cyan">{{ tool.label }}</h2>
        <p class="mt-0.5 text-sm text-mk-comment">{{ tool.description }}</p>
      </div>
      <span class="mk-badge self-center">开发中</span>
    </header>

    <div class="grid gap-4 p-4 md:grid-cols-2">
      <!-- Style kit: the controls every tool panel is built from. -->
      <div class="mk-card">
        <h3 class="mk-card-title">样式参考</h3>
        <div class="space-y-3">
          <div class="flex items-center gap-2">
            <span class="mk-label w-16">端口名</span>
            <select class="mk-select flex-1">
              <option>COM3</option>
              <option>ttyUSB0</option>
            </select>
          </div>
          <div class="flex items-center gap-2">
            <span class="mk-label w-16">波特率</span>
            <select class="mk-select flex-1">
              <option>115200</option>
              <option>9600</option>
            </select>
          </div>
          <div class="flex items-center gap-2">
            <span class="mk-label w-16">帧内容</span>
            <input class="mk-input flex-1 font-mono" value="01 03 00 00 00 01 94 0B" />
          </div>
          <div class="flex flex-wrap gap-2 pt-1">
            <button class="mk-btn mk-btn-primary">打开串口</button>
            <button class="mk-btn mk-btn-ghost">清空数据</button>
            <button class="mk-btn mk-btn-danger">关闭串口</button>
          </div>
        </div>
      </div>

      <!-- Data view: monospace block with per-field colors. -->
      <div class="mk-card">
        <h3 class="mk-card-title">数据视图</h3>
        <div
          class="rounded-lg border border-mk-comment/40 bg-mk-input p-3 font-mono text-sm"
        >
          <div class="flex flex-wrap gap-1.5">
            <span
              v-for="(byte, idx) in sampleBytes"
              :key="idx"
              class="grid h-8 w-10 place-items-center rounded border border-mk-comment/50 bg-mk-bg/40"
              :class="byte.tone"
            >
              {{ byte.hex }}
            </span>
          </div>
          <div class="mt-3 space-y-1 border-t border-mk-comment/30 pt-2 text-xs">
            <div class="flex justify-between">
              <span class="text-mk-comment">设备地址</span>
              <span class="text-mk-green">0x01</span>
            </div>
            <div class="flex justify-between">
              <span class="text-mk-comment">功能码</span>
              <span class="text-mk-cyan">0x03 读保持寄存器</span>
            </div>
            <div class="flex justify-between">
              <span class="text-mk-comment">CRC16</span>
              <span class="text-mk-pink">0x0B94 ✓</span>
            </div>
          </div>
        </div>
        <ul class="mt-3 flex flex-wrap gap-1.5">
          <li
            v-for="feature in tool.features"
            :key="feature"
            class="rounded border border-mk-comment/60 px-2 py-0.5 text-xs text-mk-comment"
          >
            {{ feature }}
          </li>
        </ul>
      </div>
    </div>

    <p class="px-4 pb-4 text-xs text-mk-comment">
      面板内容待实现：替换 <span class="font-mono text-mk-yellow">views/ToolPlaceholder.vue</span>
      即可，上面的控件样式与配色可直接复用。
    </p>
  </section>
</template>
