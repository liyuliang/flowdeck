<script lang="ts" setup>
import { ref, watch } from 'vue'
import { ExportReport } from '../../wailsjs/go/main/App'
import type { main } from '../../wailsjs/go/models'
import { errText } from '../utils'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'toast', msg: string): void }>()

const type = ref('runs')
const path = ref('')
const busy = ref(false)
const error = ref('')
const result = ref<main.ExportResult | null>(null)
const TYPES = [{ id: 'runs', label: '运行记录' }, { id: 'batches', label: '批次' }, { id: 'audit', label: '操作记录' }]
watch(() => props.open, v => { if (v) { error.value = ''; result.value = null } })
async function doExport() {
  busy.value = true; error.value = ''
  try {
    result.value = await ExportReport({
      type: type.value, format: 'csv', path: path.value.trim() || ('flowdeck-' + type.value + '.csv'),
    } as main.ExportReportRequest)
    emit('toast', '已导出 ' + result.value.rows + ' 条')
  } catch (e) { error.value = errText(e) } finally { busy.value = false }
}
function copyPath() {
  if (!result.value) return
  try { void navigator.clipboard.writeText(result.value.path) } catch { /* ignore */ }
  emit('toast', '已复制路径')
}
</script>

<template>
  <div v-if="props.open" class="overlay" @click.self="emit('close')">
    <div class="modal" style="width:min(520px,96vw)">
      <div class="modal-head"><h2>导出报表 <span class="muted">CSV</span></h2><button class="x-btn" @click="emit('close')">✕</button></div>
      <div class="modal-body">
        <div class="field"><label class="fl">类型</label>
          <div class="chips"><button v-for="t in TYPES" :key="t.id" class="chip" :class="{ on: type === t.id }" @click="type = t.id">{{ t.label }}</button></div>
        </div>
        <div class="field"><label class="fl">路径</label><input v-model="path" class="input" placeholder="留空则导出到程序目录" /></div>
        <p v-if="error" class="err">{{ error }}</p>
        <p v-if="result" class="muted">已导出 {{ result.rows }} 条 · {{ result.path }}</p>
      </div>
      <div class="modal-foot">
        <button v-if="result" class="btn btn-sm" @click="copyPath">复制路径</button>
        <span class="mf-left">仅导出本地记录</span>
        <button class="btn btn-sm" @click="emit('close')">取消</button>
        <button class="btn btn-sm btn-primary" :disabled="busy" @click="doExport">{{ busy ? '导出中…' : '导出' }}</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.field{margin-bottom:12px;}
.fl{display:block;font-size:12.5px;color:var(--text-dim);font-weight:600;margin-bottom:5px;}
.chips{display:flex;gap:6px;flex-wrap:wrap;}
.chip{border:1px solid var(--border-2);background:#fff;color:var(--text-dim);border-radius:4px;padding:3px 10px;font-size:12px;cursor:pointer;font-family:inherit;}
.chip.on{background:#eaf2ff;border-color:#a9cbf7;color:var(--accent);}
.err{color:var(--red);font-size:12.5px;}
.input{width:100%;}
</style>
