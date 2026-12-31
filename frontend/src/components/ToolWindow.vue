<script lang="ts" setup>
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { Terminal } from 'xterm'
import { FitAddon } from '@xterm/addon-fit'
import 'xterm/css/xterm.css'
import {
  ListShells, OpenTerminal, WriteTerminal, ResizeTerminal, CloseTerminal,
  ListCommands, SaveCommand, DeleteCommand, RunCommand, CancelCommand, ListCommandHistory,
} from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import type { main, terminal } from '../../wailsjs/go/models'
import { errText } from '../utils'

interface TermInfo { id: string; shell: string; cwd: string }
interface LocalCommandView { id: string; name: string; command: string; cwd: string; envJson: string; shortcut: string; confirm: boolean; showInRun: boolean }
interface HistoryView { id: number; time: number; source: string; command: string; cwd: string; exitCode: number; durationMs: number }

const props = defineProps<{
  open: boolean
  tab: 'terminal' | 'run'
  height: number
  maximized: boolean
  cwd: string
  variables: Record<string, string>
}>()
const emit = defineEmits<{
  (e: 'close'): void
  (e: 'update:tab', tab: 'terminal' | 'run'): void
  (e: 'update:height', height: number): void
  (e: 'update:maximized', maximized: boolean): void
  (e: 'toast', msg: string): void
  (e: 'templates-changed'): void
}>()

const shells = ref<terminal.ShellInfo[]>([])
const shellId = ref('')
const sessions = ref<TermInfo[]>([])
const activeId = ref('')
const buffers = new Map<string, string>()
const termEl = ref<HTMLDivElement | null>(null)
let term: Terminal | null = null
let fit: FitAddon | null = null
let observer: ResizeObserver | null = null
let disposables: { dispose(): void }[] = []
const unsubscribers: (() => void)[] = []

const templates = ref<LocalCommandView[]>([])
const history = ref<HistoryView[]>([])
const tplOpen = ref(false)
const tplForm = ref<LocalCommandView>({ id: '', name: '', command: '', cwd: '', envJson: '', shortcut: '', confirm: false, showInRun: true })
const runInput = ref('')
const runCwd = ref('')
const runOutput = ref('')
const runStatus = ref('')
const activeRunId = ref('')
const running = ref(false)

function decodeBase64(b64: string): string {
  try {
    const bin = atob(b64)
    const bytes = new Uint8Array(bin.length)
    for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i)
    return new TextDecoder('utf-8').decode(bytes)
  } catch {
    return ''
  }
}

function appendBuffer(id: string, text: string) {
  let cur = (buffers.get(id) || '') + text
  if (cur.length > 300000) cur = cur.slice(-200000)
  buffers.set(id, cur)
  if (id === activeId.value && term) term.write(text)
}

function disposeTerm() {
  disposables.forEach(d => d.dispose())
  disposables = []
  observer?.disconnect()
  observer = null
  term?.dispose()
  term = null
  fit = null
}

function mountTerm() {
  disposeTerm()
  const el = termEl.value
  if (!el || !props.open || props.tab !== 'terminal' || !activeId.value) return
  term = new Terminal({
    cursorBlink: true, fontSize: 12.5, lineHeight: 1.35, scrollback: 10000,
    fontFamily: 'Consolas, "Cascadia Mono", "Microsoft YaHei", monospace',
    theme: { background: '#ffffff', foreground: '#1f2937', cursor: '#1668dc', selectionBackground: '#dbeafe' },
  })
  fit = new FitAddon()
  term.loadAddon(fit)
  term.open(el)
  try { fit.fit() } catch { /* 容器尚未可见 */ }
  term.write(buffers.get(activeId.value) || '')
  disposables.push(term.onData(data => {
    if (activeId.value) void WriteTerminal(activeId.value, data).catch(() => {})
  }))
  disposables.push(term.onResize(({ cols, rows }) => {
    if (activeId.value) void ResizeTerminal(activeId.value, cols, rows).catch(() => {})
  }))
  observer = new ResizeObserver(() => { try { fit?.fit() } catch { /* ignore */ } })
  observer.observe(el)
  if (term.cols && term.rows) void ResizeTerminal(activeId.value, term.cols, term.rows).catch(() => {})
}

async function loadShells() {
  try {
    shells.value = (await ListShells()) || []
    if (!shellId.value && shells.value.length) shellId.value = shells.value[0].id
  } catch { shells.value = [] }
}

async function newTerminal(cwd?: string) {
  if (!shells.value.length) await loadShells()
  try {
    const s = await OpenTerminal(shellId.value, cwd ?? props.cwd) as unknown as TermInfo
    sessions.value.push(s)
    buffers.set(s.id, '')
    activeId.value = s.id
    await nextTick()
    mountTerm()
  } catch (e) { emit('toast', errText(e)) }
}

async function closeTerminal(id: string) {
  try { await CloseTerminal(id) } catch { /* ignore */ }
  sessions.value = sessions.value.filter(s => s.id !== id)
  buffers.delete(id)
  if (activeId.value === id) {
    activeId.value = sessions.value[sessions.value.length - 1]?.id || ''
    await nextTick()
    mountTerm()
  }
}

function clearTerminal() {
  if (!activeId.value) return
  buffers.set(activeId.value, '')
  term?.clear()
}

function switchTerminal(id: string) {
  activeId.value = id
  void nextTick(() => mountTerm())
}

async function loadTemplates() {
  try { templates.value = (await ListCommands() || []) as unknown as LocalCommandView[] } catch { templates.value = [] }
  emit('templates-changed')
}

async function loadHistory() {
  try { history.value = (await ListCommandHistory(30) || []) as unknown as HistoryView[] } catch { history.value = [] }
}

function newTemplate() {
  tplForm.value = { id: '', name: '', command: runInput.value, cwd: runCwd.value, envJson: '', shortcut: '', confirm: false, showInRun: true }
  tplOpen.value = true
}

function editTemplate(t: LocalCommandView) {
  tplForm.value = { ...t }
  tplOpen.value = true
}

async function saveTemplate() {
  if (!tplForm.value.name.trim() || !tplForm.value.command.trim()) return
  try {
    await SaveCommand(tplForm.value as any)
    tplOpen.value = false
    await loadTemplates()
    emit('toast', '已保存命令')
  } catch (e) { emit('toast', errText(e)) }
}

async function removeTemplate(id: string) {
  if (!window.confirm('删除该命令模板？')) return
  try {
    await DeleteCommand(id)
    await loadTemplates()
    emit('toast', '已删除命令')
  } catch (e) { emit('toast', errText(e)) }
}

async function executeCommand(command: string, opts: { commandId?: string; cwd?: string; confirm?: boolean; confirmDangerous?: boolean } = {}) {
  const cmd = command.trim()
  if (!cmd || running.value) return
  emit('update:tab', 'run')
  const req: any = {
    commandId: opts.commandId || '',
    command: cmd,
    cwd: opts.cwd ?? runCwd.value ?? props.cwd,
    variables: props.variables,
    confirmDangerous: !!opts.confirmDangerous,
  }
  try {
    let res = await RunCommand(req) as unknown as main.RunCommandResult
    if (res.requiresConfirm || (opts.confirm && !opts.confirmDangerous)) {
      if (!window.confirm('确认执行本地命令？\n\n' + res.command)) return
      res = await RunCommand({ ...req, confirmDangerous: true }) as unknown as main.RunCommandResult
    }
    if (!res.runId) return
    activeRunId.value = res.runId
    runOutput.value = '$ ' + res.command + '\n'
    runStatus.value = '运行中…'
    running.value = true
    void loadHistory()
  } catch (e) {
    runStatus.value = errText(e)
  }
}

async function cancelRun() {
  if (!activeRunId.value) return
  try { await CancelCommand(activeRunId.value) } catch (e) { emit('toast', errText(e)) }
}

async function runTemplate(t: LocalCommandView) {
  emit('update:tab', 'run')
  runInput.value = t.command
  runCwd.value = t.cwd || props.cwd
  await executeCommand(t.command, { commandId: t.id, cwd: t.cwd || props.cwd, confirm: t.confirm })
}

function startResize(ev: PointerEvent) {
  if (props.maximized) return
  const startY = ev.clientY
  const startH = props.height
  const onMove = (e: PointerEvent) => {
    const h = Math.max(140, Math.min(Math.round(window.innerHeight * 0.6), startH + startY - e.clientY))
    emit('update:height', h)
  }
  const onUp = () => {
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onUp)
  }
  window.addEventListener('pointermove', onMove)
  window.addEventListener('pointerup', onUp)
}

defineExpose({ newTerminal, runTemplate, focusRun: () => emit('update:tab', 'run'), loadTemplates })

onMounted(async () => {
  unsubscribers.push(EventsOn('terminal:output', (p: { id: string; data: string }) => {
    if (p?.id) appendBuffer(p.id, decodeBase64(p.data || ''))
  }))
  unsubscribers.push(EventsOn('terminal:exit', (p: { id: string; code: number }) => {
    if (!p?.id) return
    appendBuffer(p.id, '\r\n[已退出 · 代码 ' + p.code + ']\r\n')
    sessions.value = sessions.value.filter(s => s.id !== p.id)
    if (activeId.value === p.id) {
      activeId.value = sessions.value[sessions.value.length - 1]?.id || ''
      void nextTick(() => mountTerm())
    }
  }))
  unsubscribers.push(EventsOn('command:output', (p: { runId: string; data: string }) => {
    if (p?.runId === activeRunId.value) runOutput.value += p.data || ''
  }))
  unsubscribers.push(EventsOn('command:done', (p: { runId: string; exitCode: number; durationMs: number; error: string }) => {
    if (p?.runId !== activeRunId.value) return
    running.value = false
    activeRunId.value = ''
    runStatus.value = p.error || ('退出码 ' + p.exitCode + ' · ' + p.durationMs + ' ms')
    void loadHistory()
  }))
  await Promise.all([loadShells(), loadTemplates(), loadHistory()])
  if (props.open && props.tab === 'terminal' && !sessions.value.length) await newTerminal()
  else if (props.open) await nextTick(() => mountTerm())
})

watch(() => [props.open, props.tab], async ([open, tab]) => {
  await nextTick()
  if (open && tab === 'terminal') mountTerm()
  else disposeTerm()
})

onUnmounted(() => {
  unsubscribers.forEach(fn => fn())
  disposeTerm()
  sessions.value.forEach(s => { void CloseTerminal(s.id) })
})
</script>

<template>
  <div v-if="open" class="tool-window" :class="{ maximized }" :style="maximized ? {} : { height: height + 'px' }">
    <div class="resize-bar" title="拖拽调整高度" @pointerdown="startResize" />
    <div class="tw-head">
      <div class="tw-tabs">
        <button class="tw-tab" :class="{ on: tab === 'terminal' }" @click="emit('update:tab', 'terminal'); void nextTick(() => mountTerm())">终端</button>
        <button class="tw-tab" :class="{ on: tab === 'run' }" @click="emit('update:tab', 'run'); void disposeTerm()">运行</button>
      </div>
      <div class="tw-actions">
        <template v-if="tab === 'terminal'">
          <select v-if="shells.length" class="select select-xs" v-model="shellId" title="默认 Shell">
            <option v-for="s in shells" :key="s.id" :value="s.id">{{ s.name }}</option>
          </select>
          <button class="btn btn-xs btn-ghost" title="新建终端 (Ctrl+Shift+T)" @click="newTerminal()">＋ 新建终端</button>
          <button class="btn btn-xs btn-ghost" @click="clearTerminal">清空</button>
        </template>
        <template v-else>
          <button class="btn btn-xs btn-ghost" @click="tplOpen = !tplOpen">模板 {{ templates.length }}</button>
          <button class="btn btn-xs btn-ghost" @click="runOutput = ''; runStatus = ''">清空</button>
        </template>
        <button class="btn btn-xs btn-ghost" :title="maximized ? '还原' : '最大化'" @click="emit('update:maximized', !maximized)">{{ maximized ? '还原' : '最大化' }}</button>
        <button class="btn btn-xs btn-ghost" title="隐藏" @click="emit('close')">✕</button>
      </div>
    </div>

    <div v-if="tab === 'terminal'" class="terminal-area">
      <div class="term-tabs">
        <span v-for="s in sessions" :key="s.id" class="term-tab" :class="{ on: s.id === activeId }" @click="switchTerminal(s.id)">
          {{ s.shell }} · {{ s.id }}
          <button class="term-x" title="关闭标签" @click.stop="closeTerminal(s.id)">×</button>
        </span>
        <span v-if="!sessions.length" class="muted term-empty">暂无终端</span>
        <span v-else class="muted term-cwd">{{ sessions.find(s => s.id === activeId)?.cwd }}</span>
      </div>
      <div ref="termEl" class="term-body" />
    </div>

    <div v-else class="run-area">
      <div v-if="tplOpen" class="tpl-bar">
        <span class="muted">模板</span>
        <button v-for="t in templates" :key="t.id" class="btn btn-xs" @click="runTemplate(t)">{{ t.name }}</button>
        <button class="btn btn-xs btn-ghost" @click="newTemplate">＋ 新建</button>
        <span class="spacer" />
        <button v-for="t in templates" :key="t.id + '-edit'" class="btn btn-xs btn-ghost" @click="editTemplate(t)">编辑</button>
      </div>
      <div class="run-input-row">
        <span class="prompt">$</span>
        <input v-model="runInput" class="input run-input" placeholder="输入本地命令，回车执行" @keydown.enter="executeCommand(runInput)">
        <input v-model="runCwd" class="input run-cwd" :placeholder="props.cwd || '工作目录'">
        <button class="btn btn-sm btn-primary" :disabled="running || !runInput.trim()" @click="executeCommand(runInput)">运行</button>
        <button v-if="running" class="btn btn-sm btn-danger" @click="cancelRun">终止</button>
      </div>
      <pre class="run-output">{{ runOutput }}</pre>
      <div class="run-foot">
        <span :class="{ err: !!runStatus && runStatus.includes('失败') }">{{ runStatus || '就绪' }}</span>
        <span class="spacer" />
        <span v-if="history.length" class="muted">最近执行 {{ history[0].command.slice(0, 60) }}</span>
      </div>
    </div>

    <div v-if="tplOpen" class="tpl-panel">
      <div class="tpl-panel-head"><strong>{{ tplForm.id ? '编辑命令' : '新建命令' }}</strong><button class="btn btn-xs btn-ghost" @click="tplOpen = false">✕</button></div>
      <div class="tpl-panel-body">
        <label>名称<input v-model="tplForm.name" class="input" placeholder="查看最近运行日志"></label>
        <label>命令<input v-model="tplForm.command" class="input" placeholder="flowdeck runs list --pipeline $PIPELINE_ID"></label>
        <label>工作目录<input v-model="tplForm.cwd" class="input" placeholder="可选"></label>
        <label>环境变量 JSON<input v-model="tplForm.envJson" class="input" placeholder='{"KEY":"value"}'></label>
        <label class="inline"><input type="checkbox" v-model="tplForm.confirm"> 执行前确认</label>
        <div class="tpl-panel-foot">
          <button v-if="tplForm.id" class="btn btn-sm btn-danger" @click="removeTemplate(tplForm.id)">删除</button>
          <span class="spacer" />
          <button class="btn btn-sm" @click="tplOpen = false">取消</button>
          <button class="btn btn-sm btn-primary" @click="saveTemplate">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tool-window{position:relative;flex-shrink:0;display:flex;flex-direction:column;background:#fff;border-top:1px solid var(--border-strong);min-height:140px;z-index:5;}
.tool-window.maximized{height:56vh;}
.resize-bar{position:absolute;top:-3px;left:0;right:0;height:6px;cursor:ns-resize;}
.tw-head{flex-shrink:0;display:flex;align-items:center;justify-content:space-between;padding:0 10px;height:32px;background:#f7f9fc;border-bottom:1px solid var(--border);}
.tw-tabs{display:flex;gap:2px;height:100%;align-items:stretch;}
.tw-tab{border:0;border-bottom:2px solid transparent;background:transparent;padding:0 14px;font-size:12px;font-weight:500;color:var(--muted);cursor:pointer;}
.tw-tab.on{color:var(--accent);border-bottom-color:var(--accent);background:#fff;}
.tw-actions{display:flex;align-items:center;gap:4px;}
.select-xs{padding:2px 6px;font-size:11.5px;height:22px;}
.terminal-area,.run-area{flex:1;min-height:0;display:flex;flex-direction:column;}
.term-tabs{display:flex;align-items:center;gap:2px;padding:2px 10px;background:#fbfcfe;border-bottom:1px solid var(--border);min-height:26px;overflow:auto;}
.term-tab{display:inline-flex;align-items:center;gap:6px;padding:2px 8px;font-size:11.5px;color:var(--text-dim);cursor:pointer;border:1px solid transparent;border-radius:3px;white-space:nowrap;}
.term-tab.on{background:#eaf2ff;border-color:#c7ddff;color:var(--accent);}
.term-x{border:0;background:transparent;color:var(--muted);cursor:pointer;padding:0 2px;font-size:13px;line-height:1;}
.term-x:hover{color:var(--danger);}
.term-cwd{margin-left:auto;font-size:11px;white-space:nowrap;}
.term-empty{font-size:11.5px;}
.term-body{flex:1;min-height:0;padding:4px 8px;overflow:hidden;}
.run-area{padding:6px 10px;gap:6px;}
.tpl-bar,.run-input-row,.run-foot{display:flex;align-items:center;gap:6px;min-height:26px;}
.tpl-bar{overflow:auto;flex-wrap:wrap;}
.spacer{flex:1;}
.prompt{color:var(--accent);font-family:Consolas,monospace;font-weight:700;}
.run-input{flex:1;min-width:120px;padding:4px 8px;font-size:12px;font-family:Consolas,"Microsoft YaHei",monospace;}
.run-cwd{width:190px;padding:4px 8px;font-size:12px;}
.run-output{flex:1;min-height:0;margin:0;overflow:auto;background:#fbfcfe;border:1px solid var(--border);border-radius:4px;padding:8px 10px;font-size:12px;line-height:1.5;font-family:Consolas,"Microsoft YaHei",monospace;white-space:pre-wrap;word-break:break-all;}
.run-foot{font-size:11.5px;color:var(--muted);}
.run-foot .err{color:var(--danger);}
.tpl-panel{position:absolute;right:12px;bottom:12px;width:360px;background:#fff;border:1px solid var(--border-strong);border-radius:6px;box-shadow:0 8px 24px rgba(15,23,42,.14);z-index:10;}
.tpl-panel-head{display:flex;align-items:center;justify-content:space-between;padding:8px 12px;border-bottom:1px solid var(--border);font-size:13px;}
.tpl-panel-body{display:flex;flex-direction:column;gap:8px;padding:10px 12px;}
.tpl-panel-body label{display:flex;flex-direction:column;gap:4px;font-size:11.5px;color:var(--muted);}
.tpl-panel-body label.inline{flex-direction:row;align-items:center;color:var(--text);}
.tpl-panel-foot{display:flex;align-items:center;gap:6px;margin-top:4px;}
</style>
