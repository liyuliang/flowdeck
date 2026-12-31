<script lang="ts" setup>
import { nextTick, ref, watch } from 'vue'
import { VerifyMasterPassword } from '../../wailsjs/go/main/App'
import { errText } from '../utils'

const props = defineProps<{ open: boolean; autoLockMinutes: number }>()
const emit = defineEmits<{ (e: 'unlocked'): void }>()

const password = ref('')
const error = ref('')
const busy = ref(false)
const input = ref<HTMLInputElement | null>(null)

watch(() => props.open, async (v) => {
  password.value = ''
  error.value = ''
  if (v) {
    await nextTick()
    input.value?.focus()
  }
})

async function unlock() {
  if (busy.value || !password.value) return
  busy.value = true; error.value = ''
  try {
    const ok = await VerifyMasterPassword(password.value)
    if (ok) emit('unlocked')
    else error.value = '密码错误'
  } catch (e) { error.value = errText(e) } finally { busy.value = false }
}
</script>

<template>
  <div v-if="open" class="lock-screen">
    <div class="lock-card">
      <div class="lock-brand">FLOWDECK</div>
      <h2>已锁定</h2>
      <p class="lock-sub">{{ autoLockMinutes }} 分钟无操作自动锁屏</p>
      <form @submit.prevent="unlock">
        <input ref="input" v-model="password" type="password" class="input" placeholder="输入主密码解锁" autocomplete="current-password" />
        <p v-if="error" class="lock-err">{{ error }}</p>
        <button type="submit" class="btn btn-primary btn-lg" :disabled="busy">{{ busy ? '解锁中…' : '解锁' }}</button>
      </form>
    </div>
  </div>
</template>

<style scoped>
.lock-screen{position:fixed;inset:0;z-index:200;background:#f4f6f9;display:flex;align-items:center;justify-content:center;}
.lock-card{width:min(360px,92vw);background:#fff;border:1px solid var(--border);border-radius:6px;padding:28px 26px;box-shadow:0 12px 36px rgba(15,23,42,.1);text-align:center;}
.lock-brand{font-size:12px;font-weight:700;letter-spacing:.14em;color:var(--accent);margin-bottom:14px;}
.lock-card h2{margin:0;font-size:18px;color:#111827;}
.lock-sub{margin:6px 0 18px;font-size:12px;color:var(--muted);}
.lock-card .input{width:100%;margin-bottom:10px;}
.lock-err{color:var(--danger);font-size:12px;margin:0 0 10px;text-align:left;}
</style>
