<script lang="ts" setup>
import { ref } from 'vue'
import { Login } from '../../wailsjs/go/main/App'
import { errText } from '../utils'

const emit = defineEmits<{ (e: 'logged-in'): void }>()

const busy = ref(false)
const error = ref('')

async function startLogin() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await Login()
    emit('logged-in')
  } catch (e) {
    error.value = errText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="login-screen">
    <div class="login-card">
      <svg class="logo" viewBox="0 0 48 48" aria-hidden="true">
        <defs>
          <linearGradient id="fd-logo" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0" stop-color="#38bdf8"/>
            <stop offset="1" stop-color="#6366f1"/>
          </linearGradient>
        </defs>
        <rect x="2" y="2" width="44" height="44" rx="12" fill="url(#fd-logo)" opacity="0.16"/>
        <rect x="2.5" y="2.5" width="43" height="43" rx="11.5" fill="none" stroke="url(#fd-logo)" stroke-opacity="0.65"/>
        <path d="M18 16 L29.5 23 M18 32 L29.5 25" stroke="#7dd3fc" stroke-width="2" stroke-linecap="round"/>
        <circle cx="15" cy="16" r="3.2" fill="#38bdf8"/>
        <circle cx="15" cy="32" r="3.2" fill="#818cf8"/>
        <circle cx="33" cy="24" r="3.6" fill="#e0f2fe"/>
      </svg>
      <h1 class="login-title">云舵 <span>FlowDeck</span></h1>
      <p class="login-sub">云效流水线本地控制台</p>
      <ul class="login-points">
        <li>浏览器登录云效，自动回调</li>
        <li>凭据仅存本机</li>
        <li>批量运行 · 卡点 · 报表（P1）</li>
      </ul>
      <button class="btn btn-primary btn-lg" :disabled="busy" @click="startLogin">
        <span v-if="busy" class="spinner spinner-sm"></span>
        {{ busy ? '等待授权…' : '云效账号登录' }}
      </button>
      <p v-if="busy" class="login-hint">
        请在浏览器中完成授权。
      </p>
      <p v-if="error" class="alert alert-error">{{ error }}</p>
      <p class="login-foot">OAuth 2.0 · 令牌自动续期</p>
    </div>
  </div>
</template>
