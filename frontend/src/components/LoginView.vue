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
        <rect x="2" y="2" width="44" height="44" rx="6" fill="#1668dc"/>
        <path d="M14 17 L29 24 M14 31 L29 24" stroke="#dbeafe" stroke-width="2" stroke-linecap="round"/>
        <circle cx="13" cy="17" r="3" fill="#fff"/>
        <circle cx="13" cy="31" r="3" fill="#fff"/>
        <circle cx="32" cy="24" r="3.5" fill="#fff"/>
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
