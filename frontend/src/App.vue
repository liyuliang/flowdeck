<script lang="ts" setup>
import { onMounted, ref } from 'vue'
import { GetState } from '../wailsjs/go/main/App'
import type { main } from '../wailsjs/go/models'
import { errText } from './utils'
import LoginView from './components/LoginView.vue'
import ConsoleView from './components/ConsoleView.vue'

const state = ref<main.AppState | null>(null)
const bootError = ref('')

async function refreshState() {
  bootError.value = ''
  try {
    state.value = await GetState()
  } catch (e) {
    bootError.value = errText(e)
  }
}

onMounted(refreshState)
</script>

<template>
  <div class="app-shell">
    <div v-if="!state && !bootError" class="boot-screen">
      <div class="spinner"></div>
      <span>启动中…</span>
    </div>
    <div v-else-if="bootError" class="boot-screen">
      <p class="boot-error">启动失败：{{ bootError }}</p>
      <button class="btn" @click="refreshState">重试</button>
    </div>
    <LoginView v-else-if="state && !state.loggedIn" @logged-in="refreshState" />
    <ConsoleView v-else-if="state" :state="state" @state-changed="refreshState" @logged-out="refreshState" />
  </div>
</template>
