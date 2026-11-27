<script setup lang="ts">
import type { ToolIcon } from '../config/tools'

const props = withDefaults(
  defineProps<{
    name: ToolIcon
    size?: number
  }>(),
  { size: 16 },
)

let maskSeq = 0
const maskId = `icon-clip-${++maskSeq}`
</script>

<template>
  <!-- Solid glyphs: the silhouette carries the shape, cut-outs carry the detail. -->
  <svg
    :width="props.size"
    :height="props.size"
    viewBox="0 0 24 24"
    fill="currentColor"
    aria-hidden="true"
    focusable="false"
  >
    <path
      v-if="props.name === 'terminal'"
      fill-rule="evenodd"
      d="M5.5 3h13A3.5 3.5 0 0 1 22 6.5v11a3.5 3.5 0 0 1-3.5 3.5h-13A3.5 3.5 0 0 1 2 17.5v-11A3.5 3.5 0 0 1 5.5 3Zm2 4.8 4.8 3.9a1.1 1.1 0 0 1 0 1.6L7.5 17.2a1.1 1.1 0 0 1-1.4-1.7l3.7-3-3.7-3a1.1 1.1 0 0 1 1.4-1.7ZM13 15.6a1.1 1.1 0 0 1 1.1-1.1h4.2a1.1 1.1 0 0 1 0 2.2h-4.2a1.1 1.1 0 0 1-1.1-1.1Z"
    />
    <g v-else-if="props.name === 'cpu'">
      <path
        fill-rule="evenodd"
        d="M8.5 3h7A3.5 3.5 0 0 1 19 6.5v11a3.5 3.5 0 0 1-3.5 3.5h-7A3.5 3.5 0 0 1 5 17.5v-11A3.5 3.5 0 0 1 8.5 3Zm1.2 4.7a1.1 1.1 0 0 0-1.1 1.1v4.5a1.1 1.1 0 0 0 1.1 1.1h4.6a1.1 1.1 0 0 0 1.1-1.1V8.8a1.1 1.1 0 0 0-1.1-1.1H9.7Z"
      />
      <rect x="7.1" y="0.9" width="2.1" height="3.1" rx="1.05" />
      <rect x="10.95" y="0.9" width="2.1" height="3.1" rx="1.05" />
      <rect x="14.8" y="0.9" width="2.1" height="3.1" rx="1.05" />
      <rect x="7.1" y="20" width="2.1" height="3.1" rx="1.05" />
      <rect x="10.95" y="20" width="2.1" height="3.1" rx="1.05" />
      <rect x="14.8" y="20" width="2.1" height="3.1" rx="1.05" />
    </g>
    <g v-else-if="props.name === 'layers'">
      <path d="M12 1.7 22.3 6.5 12 11.3 1.7 6.5 12 1.7Z" />
      <path d="M2.5 10.4 12 15l9.5-4.6v3.3L12 18.4 2.5 13.7v-3.3Z" />
      <path d="M2.5 16.3 12 20.9l9.5-4.6V19L12 23.6 2.5 19v-2.7Z" />
    </g>
    <g v-else-if="props.name === 'globe'">
      <defs>
        <mask :id="maskId">
          <circle cx="12" cy="12" r="9.7" fill="#fff" />
          <g fill="none" stroke="#000" stroke-width="1.7">
            <path d="M12 2.3c3 2.5 4.5 5.7 4.5 9.7s-1.5 7.2-4.5 9.7" />
            <path d="M12 2.3c-3 2.5-4.5 5.7-4.5 9.7s1.5 7.2 4.5 9.7" />
            <path d="M2.5 8.9h19M2.5 15.1h19" />
          </g>
        </mask>
      </defs>
      <circle cx="12" cy="12" r="9.7" :mask="`url(#${maskId})`" />
    </g>
    <g v-else-if="props.name === 'file-text'">
      <path
        fill-rule="evenodd"
        d="M6.6 2h6.3a2 2 0 0 1 1.4.6l4.7 4.7a2 2 0 0 1 .6 1.4V20a2 2 0 0 1-2 2H6.6a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2Zm1.8 8.4a1.1 1.1 0 1 0 0 2.2h7.2a1.1 1.1 0 1 0 0-2.2H8.4Zm0 4a1.1 1.1 0 1 0 0 2.2h4.6a1.1 1.1 0 1 0 0-2.2H8.4Z"
      />
      <path d="M14.1 2.5V7a1 1 0 0 0 1 1h4.4a2 2 0 0 0-.5-1.1l-3.7-3.7a2 2 0 0 0-1.2-.7Z" />
    </g>
    <g v-else-if="props.name === 'sun'">
      <circle cx="12" cy="12" r="4.4" />
      <rect x="11.05" y="1" width="1.9" height="3.2" rx="0.95" />
      <rect x="11.05" y="1" width="1.9" height="3.2" rx="0.95" transform="rotate(45 12 12)" />
      <rect x="11.05" y="1" width="1.9" height="3.2" rx="0.95" transform="rotate(90 12 12)" />
      <rect x="11.05" y="1" width="1.9" height="3.2" rx="0.95" transform="rotate(135 12 12)" />
      <rect x="11.05" y="1" width="1.9" height="3.2" rx="0.95" transform="rotate(180 12 12)" />
      <rect x="11.05" y="1" width="1.9" height="3.2" rx="0.95" transform="rotate(225 12 12)" />
      <rect x="11.05" y="1" width="1.9" height="3.2" rx="0.95" transform="rotate(270 12 12)" />
      <rect x="11.05" y="1" width="1.9" height="3.2" rx="0.95" transform="rotate(315 12 12)" />
    </g>
    <path v-else-if="props.name === 'moon'" d="M20.9 13.2a9 9 0 1 1-9.6-11 7 7 0 0 0 9.6 11Z" />
  </svg>
</template>
