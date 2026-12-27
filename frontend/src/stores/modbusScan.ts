import { defineStore } from 'pinia'
import { ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { StartScan, StopScan } from '../../bindings/dvtools/service/modbusservice.js'
import type {
  ScanConfig,
  ScanDone,
  ScanFound,
  ScanProgress,
} from '../../bindings/dvtools/service/models.js'
import { errorMessage } from '../utils/error.js'

export const useModbusScanStore = defineStore('modbusScan', () => {
  const running = ref(false)
  const stopping = ref(false)
  const progress = ref<ScanProgress | null>(null)
  const found = ref<ScanFound[]>([])
  const done = ref<ScanDone | null>(null)
  const error = ref('')

  let eventsBound = false

  function bindEvents() {
    if (eventsBound) return
    eventsBound = true

    Events.On('modbus:scan:progress', (event) => {
      progress.value = event.data
    })

    Events.On('modbus:scan:found', (event) => {
      const item = event.data
      const index = found.value.findIndex((x) => x.address === item.address)
      if (index === -1) found.value.push(item)
      else found.value[index] = item
    })

    Events.On('modbus:scan:done', (event) => {
      done.value = event.data
      found.value = event.data.found ?? []
      progress.value = {
        current: event.data.scanned,
        total: event.data.total,
        address: progress.value?.address ?? 0,
        foundCount: found.value.length,
      }
      running.value = false
      stopping.value = false
    })
  }

  function reset() {
    progress.value = null
    found.value = []
    done.value = null
    error.value = ''
    stopping.value = false
  }

  async function start(cfg: ScanConfig) {
    bindEvents()
    if (running.value) return
    reset()

    const total = Math.max(0, cfg.slaveEnd - cfg.slaveStart + 1)
    running.value = true
    progress.value = {
      current: 0,
      total,
      address: cfg.slaveStart,
      foundCount: 0,
    }

    try {
      await StartScan(cfg)
    } catch (err) {
      running.value = false
      error.value = errorMessage(err)
      throw err
    }
  }

  async function stop() {
    if (!running.value || stopping.value) return
    stopping.value = true
    try {
      await StopScan()
    } catch (err) {
      stopping.value = false
      error.value = errorMessage(err)
    }
  }

  return {
    running,
    stopping,
    progress,
    found,
    done,
    error,
    bindEvents,
    start,
    stop,
  }
})
