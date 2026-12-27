<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    /** Column titles shown in the first spreadsheet row. */
    columns: string[]
    /** Cell text; each inner array is one row. */
    rows: string[][]
    /** Optional Tailwind text-color classes per column. */
    columnClasses?: string[]
  }>(),
  { columnClasses: () => [] },
)

const letters = computed(() => props.columns.map((_, index) => columnLetter(index)))

function columnLetter(index: number): string {
  let n = index
  let result = ''
  do {
    result = String.fromCharCode(65 + (n % 26)) + result
    n = Math.floor(n / 26) - 1
  } while (n >= 0)
  return result
}
</script>

<template>
  <div class="overflow-x-auto rounded-lg border border-mk-comment/50 bg-mk-bg">
    <table class="w-max min-w-full border-separate border-spacing-0 font-mono text-xs">
      <thead>
        <!-- Excel-style column letters -->
        <tr>
          <th
            class="sticky left-0 z-20 w-10 border-b border-r border-mk-comment/50 bg-mk-input px-2 py-0.5 text-center font-normal text-mk-comment"
          ></th>
          <th
            v-for="(letter, index) in letters"
            :key="letter"
            class="border-b border-r border-mk-comment/50 bg-mk-input px-2 py-0.5 text-center font-normal text-mk-comment last:border-r-0"
          >
            {{ letter }}
          </th>
        </tr>
        <!-- Column titles -->
        <tr>
          <th
            class="sticky left-0 z-20 w-10 border-b border-r border-mk-comment/50 bg-mk-input px-2 py-1 text-center font-normal text-mk-comment"
          >
            1
          </th>
          <th
            v-for="(column, index) in columns"
            :key="column"
            class="whitespace-nowrap border-b border-r border-mk-comment/50 bg-mk-surface px-2.5 py-1 text-left font-medium text-mk-cyan last:border-r-0"
          >
            {{ column }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(row, rowIndex) in rows" :key="rowIndex">
          <td
            class="sticky left-0 z-10 w-10 border-b border-r border-mk-comment/40 bg-mk-input px-2 py-1 text-center text-mk-comment"
          >
            {{ rowIndex + 2 }}
          </td>
          <td
            v-for="(cell, columnIndex) in row"
            :key="columnIndex"
            class="selectable whitespace-nowrap border-b border-r border-mk-comment/25 px-2.5 py-1 text-mk-foreground last:border-r-0"
            :class="props.columnClasses[columnIndex] ?? ''"
          >
            {{ cell }}
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
