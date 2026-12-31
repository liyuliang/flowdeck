<script lang="ts" setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'

export interface PaletteCommand { id: string; label: string; category: string; hint?: string }
export interface ShortcutGroup { name: string; items: { label: string; key: string }[] }

const props = defineProps<{
  open: boolean
  helpOpen: boolean
  commands: PaletteCommand[]
  shortcuts: ShortcutGroup[]
}>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'run', id: string): void; (e: 'close-help'): void }>()

const query = ref('')
const active = ref(0)
const inputEl = ref<HTMLInputElement | null>(null)

const matched = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return props.commands.slice(0, 30)
  return props.commands.filter(c => (c.label + ' ' + c.category + ' ' + (c.hint || '')).toLowerCase().includes(q)).slice(0, 30)
})
watch(() => props.open, async v => {
  if (v) { query.value = ''; active.value = 0; await nextTick(); inputEl.value?.focus() }
})
watch(matched, () => { active.value = 0 })

function onKey(ev: KeyboardEvent) {
  if (props.open) {
    if (ev.key === 'Escape') { ev.preventDefault(); emit('close'); return }
    if (ev.key === 'ArrowDown') { ev.preventDefault(); active.value = Math.min(matched.value.length - 1, active.value + 1); return }
    if (ev.key === 'ArrowUp') { ev.preventDefault(); active.value = Math.max(0, active.value - 1); return }
    if (ev.key === 'Enter' && matched.value[active.value]) { ev.preventDefault(); emit('run', matched.value[active.value].id) }
  } else if (props.helpOpen && ev.key === 'Escape') {
    ev.preventDefault(); emit('close-help')
  }
}
onMounted(() => window.addEventListener('keydown', onKey))
onUnmounted(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <div v-if="props.open" class="overlay pal-overlay" @click.self="emit('close')">
    <div class="modal pal-modal">
      <div class="pal-head"><span class="pico">⌕</span><input ref="inputEl" v-model="query" placeholder="搜索命令或流水线" /><span class="esc">Esc</span></div>
      <div class="pal-list">
        <button v-for="(c, i) in matched" :key="c.id" class="pal-item" :class="{ active: i === active }" @mouseenter="active = i" @click="emit('run', c.id)">
          <span class="pal-cat">{{ c.category }}</span><span class="pal-title">{{ c.label }}</span><span v-if="c.hint" class="pal-hint">{{ c.hint }}</span>
        </button>
        <div v-if="!matched.length" class="pal-empty">无匹配命令</div>
      </div>
      <div class="pal-foot"><span>↑↓ 选择</span><span>Enter 执行</span><span class="sp">Ctrl+Shift+A 打开</span></div>
    </div>
  </div>

  <div v-if="props.helpOpen" class="overlay" @click.self="emit('close-help')">
    <div class="modal" style="width:min(560px,96vw)">
      <div class="modal-head"><h2>快捷键参考</h2><button class="x-btn" @click="emit('close-help')">✕</button></div>
      <div class="modal-body">
        <template v-for="g in props.shortcuts" :key="g.name">
          <h3 class="kbd-group">{{ g.name }}</h3>
          <table class="kbd-table"><tbody>
            <tr v-for="s in g.items" :key="s.label"><td>{{ s.label }}</td><td><kbd>{{ s.key }}</kbd></td></tr>
          </tbody></table>
        </template>
      </div>
      <div class="modal-foot"><span class="mf-left">快捷键参考</span><button class="btn btn-sm btn-primary" @click="emit('close-help')">关闭</button></div>
    </div>
  </div>
</template>

<style scoped>
.pal-overlay{padding-top:76px;}
.pal-modal{width:min(620px,94vw);max-height:74vh;}
.pal-head{display:flex;align-items:center;gap:9px;padding:10px 14px;border-bottom:1px solid var(--border);}
.pal-head .pico{color:var(--muted);font-size:14px;}
.pal-head input{flex:1;background:none;border:none;outline:none;color:var(--text);font-size:13.5px;padding:3px 0;}
.pal-head input::placeholder{color:#9aa5b6;font-size:12.5px;}
.pal-head .esc{font-size:10.5px;color:var(--muted);border:1px solid var(--border-2);border-radius:3px;padding:1px 6px;}
.pal-list{overflow:auto;padding:5px;max-height:52vh;min-height:140px;}
.pal-item{display:flex;align-items:center;gap:9px;width:100%;padding:6px 9px;border:none;background:none;border-radius:4px;color:var(--text-dim);font-size:12.5px;cursor:pointer;text-align:left;}
.pal-item:hover{background:#f3f6fa;color:var(--text);}
.pal-item.active{background:#eaf2ff;color:var(--accent);}
.pal-cat{font-size:10.5px;border-radius:3px;padding:0 6px;line-height:17px;border:1px solid var(--border);color:var(--muted);flex-shrink:0;min-width:44px;text-align:center;background:#f8fafc;}
.pal-title{flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}
.pal-hint{font-size:11px;color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;max-width:200px;}
.pal-empty{padding:28px 16px;text-align:center;color:var(--muted);font-size:12.5px;}
.pal-foot{display:flex;align-items:center;gap:14px;padding:7px 14px;border-top:1px solid var(--border);font-size:11.5px;color:var(--muted);background:#fafbfc;}
.pal-foot .sp{margin-left:auto;}
.kbd-group{margin:12px 0 5px;font-size:11px;color:var(--muted);font-weight:600;}
.kbd-group:first-child{margin-top:0;}
.kbd-table{width:100%;border-collapse:collapse;}
.kbd-table td{padding:6px 8px;border-bottom:1px solid #eef1f6;font-size:12.5px;color:var(--text-dim);}
.kbd-table td:last-child{text-align:right;white-space:nowrap;}
kbd{font-family:inherit;background:#f1f4f8;border:1px solid var(--border-2);border-radius:3px;padding:1px 6px;font-size:11px;color:var(--text-dim);}
</style>
