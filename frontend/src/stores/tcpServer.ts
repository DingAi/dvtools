import { defineStore } from 'pinia'
import { ref } from 'vue'
import { Events } from '@wailsio/runtime'
import {
  Broadcast,
  DisconnectClient,
  GetServerState,
  SendToClient,
  StartTCPServer,
  StopTCPServer,
} from '../../bindings/dvtools/service/tcpservice.js'
import type {
  TCPClientInfo,
  TCPLogEntry,
  TCPServerConfig,
  TCPServerStatus,
} from '../../bindings/dvtools/service/models.js'
import { errorMessage } from '../utils/error.js'

const MAX_LOGS = 500

export const useTcpServerStore = defineStore('tcpServer', () => {
  const status = ref<TCPServerStatus>({ running: false, listenAddr: '' })
  const clients = ref<TCPClientInfo[]>([])
  const logs = ref<TCPLogEntry[]>([])
  const error = ref('')
  const loaded = ref(false)

  let eventsBound = false

  function appendLog(entry: TCPLogEntry) {
    logs.value.push(entry)
    if (logs.value.length > MAX_LOGS) {
      logs.value.splice(0, logs.value.length - MAX_LOGS)
    }
  }

  function bindEvents() {
    if (eventsBound) return
    eventsBound = true

    Events.On('tcp:server:status', (event) => {
      status.value = event.data
      if (!event.data.running) clients.value = []
    })

    Events.On('tcp:client:connected', (event) => {
      const client = event.data
      if (!clients.value.some((c) => c.id === client.id)) {
        clients.value.push(client)
      }
    })

    Events.On('tcp:client:disconnected', (event) => {
      clients.value = clients.value.filter((c) => c.id !== event.data.id)
    })

    Events.On('tcp:log', (event) => {
      appendLog(event.data)
    })
  }

  async function init() {
    bindEvents()
    if (loaded.value) return
    loaded.value = true
    await refreshState()
  }

  async function refreshState() {
    try {
      const state = await GetServerState()
      status.value = state.status
      clients.value = state.clients ?? []
      logs.value = state.logs ?? []
    } catch (err) {
      error.value = errorMessage(err)
    }
  }

  async function start(cfg: TCPServerConfig) {
    error.value = ''
    try {
      const result = await StartTCPServer(cfg)
      if (result) status.value = result
    } catch (err) {
      error.value = errorMessage(err)
      throw err
    }
  }

  async function stop() {
    error.value = ''
    try {
      await StopTCPServer()
      status.value = { running: false, listenAddr: '' }
      clients.value = []
    } catch (err) {
      error.value = errorMessage(err)
    }
  }

  async function send(targetId: string, data: string, isHex: boolean) {
    if (!targetId || targetId === '__broadcast__') {
      await Broadcast(data, isHex)
    } else {
      await SendToClient(targetId, data, isHex)
    }
  }

  async function disconnect(id: string) {
    error.value = ''
    try {
      await DisconnectClient(id)
    } catch (err) {
      error.value = errorMessage(err)
    }
  }

  function clearLogs() {
    logs.value = []
  }

  return {
    status,
    clients,
    logs,
    error,
    loaded,
    bindEvents,
    init,
    refreshState,
    start,
    stop,
    send,
    disconnect,
    clearLogs,
  }
})
