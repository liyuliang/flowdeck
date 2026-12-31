<script lang="ts" setup>
import { ref, watch } from 'vue'
import { ClearMasterPassword, SetMasterPassword } from '../../wailsjs/go/main/App'
import { errText } from '../utils'

const props = defineProps<{ open: boolean; hasPassword: boolean }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'toast', msg: string): void; (e: 'changed'): void }>()

const mode = ref<'set' | 'change' | 'clear'>('set')
const current = ref('')
const next = ref('')
const confirm = ref('')
const error = ref('')
const busy = ref(false)

watch(() => props.open, (v) => {
  if (!v) return
  mode.value = props.hasPassword ? 'change' : 'set'
  current.value = ''; next.value = ''; confirm.value = ''; error.value = ''
})

async function submit() {
  if (busy.value) return
  error.value = ''
  if (mode.value !== 'clear') {
    if ((next.value || '').length < 8) { error.value = '主密码至少 8 位'; return }
    if (next.value !== confirm.value) { error.value = '两次输入不一致'; return }
  }
  busy.value = true
  try {
    if (mode.value === 'clear') {
      await ClearMasterPassword(current.value)
      emit('toast', '已关闭锁屏')
    } else {
      await SetMasterPassword(current.value, next.value)
      emit('toast', mode.value === 'set' ? '主密码已设置' : '主密码已更新')
    }
    emit('changed')
    emit('close')
  } catch (e) { error.value = errText(e) } finally { busy.value = false }
}
</script>

<template>
  <div v-if="open" class="overlay" @click.self="emit('close')">
    <div class="modal" style="width:min(400px,94vw)">
      <div class="modal-head"><h2>{{ mode === 'set' ? '设置主密码' : mode === 'change' ? '修改主密码' : '关闭锁屏' }}</h2>
        <button class="x-btn" @click="emit('close')">×</button></div>
      <form @submit.prevent="submit">
        <div class="modal-body">
          <p class="sec-tip">主密码仅保存在本机，用于锁屏与 10 分钟无操作自动锁屏。</p>
          <label v-if="mode !== 'set'" class="sec-field">当前主密码<input v-model="current" type="password" class="input" autocomplete="current-password" /></label>
          <template v-if="mode !== 'clear'">
            <label class="sec-field">新主密码<input v-model="next" type="password" class="input" placeholder="至少 8 位" autocomplete="new-password" /></label>
            <label class="sec-field">确认主密码<input v-model="confirm" type="password" class="input" autocomplete="new-password" /></label>
          </template>
          <p v-if="error" class="sec-err">{{ error }}</p>
        </div>
        <div class="modal-foot">
          <button v-if="hasPassword && mode !== 'clear'" type="button" class="btn btn-sm btn-ghost" @click="mode = 'clear'; error = ''">关闭锁屏</button>
          <button v-if="hasPassword && mode === 'clear'" type="button" class="btn btn-sm btn-ghost" @click="mode = 'change'; error = ''">返回</button>
          <span class="spacer"></span>
          <button type="button" class="btn btn-sm" @click="emit('close')">取消</button>
          <button type="submit" class="btn btn-sm btn-primary" :disabled="busy">{{ busy ? '保存中…' : mode === 'clear' ? '确认关闭' : '保存' }}</button>
        </div>
      </form>
    </div>
  </div>
</template>

<style scoped>
.sec-tip{font-size:12px;color:var(--muted);margin:0 0 14px;line-height:1.6;}
.sec-field{display:block;font-size:12px;color:var(--text-dim);margin-bottom:11px;}
.sec-field .input{display:block;width:100%;margin-top:5px;}
.sec-err{color:var(--danger);font-size:12px;margin:0;}
.spacer{flex:1;}
</style>
