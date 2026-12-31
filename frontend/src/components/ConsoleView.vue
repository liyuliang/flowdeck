<script lang="ts" setup>
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import {
  BatchRun, GetLatestRun, GetPipelineDetail, Logout,
  RefreshLatestRuns, SetOrganization, SyncAll, ListOrganizations,
  ListTagSummaries, ListPipelineTagsMap, GetPipelineTags, AddPipelineTag, RemovePipelineTag,
  RestoreAutoTag, RefreshAutoTags, SyncReleases, SyncProdReleases,
  SearchPipelines, ListActionableJobs, ListJobsByAction, BatchJobAction, RetryLatestFailed,
  ListWaitingValidations, GetAllowSkip, SetAllowSkip,
  GetCheckConfig, SaveCheckConfig, ImportCheckConfig, SaveCheckAPIKey, ClearCheckAPIKey,
  GenerateCheckReport, ListCheckReports, OpenCheckReportDir,
  SyncRepositories, SyncRelations, ListRelations,
  GetVersion, CheckForUpdate, DownloadAndInstallUpdate, OpenUpdatePage, ListCommands,
  GetSecurityStatus, Lock,
} from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import type { main } from '../../wailsjs/go/models'
import { errText, formatTime } from '../utils'
import ConsoleSidebar from './ConsoleSidebar.vue'
import CommandPalette from './CommandPalette.vue'
import ReposView from './ReposView.vue'
import RelationDrawer from './RelationDrawer.vue'
import ExportDialog from './ExportDialog.vue'
import ToolWindow from './ToolWindow.vue'
import UpdateDialog from './UpdateDialog.vue'
import LockScreen from './LockScreen.vue'
import SecurityDialog from './SecurityDialog.vue'
import type { PaletteCommand, ShortcutGroup } from './CommandPalette.vue'

const props = defineProps<{ state: main.AppState }>()
const emit = defineEmits<{ (e: 'state-changed'): void; (e: 'logged-out'): void }>()

interface PipeInfo { pipelineId: number; name: string; creator: string; createTime: number; groupId: number; groupName: string; envId: number; envName: string; type: string; tags: string[]; denied: boolean; syncedAt: number }
interface RunInfo { pipelineId: number; pipelineRunId: number; status: string; startTime: number; endTime: number; triggerMode: number; creatorAccountId: string; branch: string; commitId: string }
interface ParamDef { key: string; description: string; value: string; defaultValue: string; encrypted: boolean; runningConfig: boolean; type: string; optionType: string; metaData: string; options?: string[] }
interface SourceDef { sign: string; label: string; repo: string; branch: string; type: string }
interface DetailInfo { pipelineId: number; name: string; envName: string; type: string; params: ParamDef[]; sources: SourceDef[] }
interface RunParam { key: string; value: string; description: string; encrypted: boolean; masked: boolean }
interface LatestInfo { hasRun: boolean; run: RunInfo; params: RunParam[]; branch: string; commit: string }
interface BatchItem { idx: number; label: string; status: string; message: string; runId: number }
interface TagView { tag: string; source: string; state: string; reason: string }
interface TagSummary { tag: string; count: number }
interface ReleaseRec { pipelineId: number; runId: number; version: string; refType: string; commitId: string; repoUrl: string; status: string; triggerMode: number; creator: string; comment: string; startedAt: number; finishedAt: number }
interface Range { start: number; end: number }
interface ActionableJobView { action: string; pipelineId: number; runId: number; jobId: number; jobName: string; stageName: string; status: string; waitMs: number; pipelineName: string }
interface CheckConfig { ai: { provider: string; baseUrl: string; apiKeyEnv: string; model: string; maxTokens: number; systemPrompt?: string }; schedule: { periodDays: number; alignToMonday: boolean }; projects: { name: string; repoPath: string; outputDir: string; branches: string; excludeMerges: boolean }[]; authorMap: Record<string, string>; report: { language: string; title: string } }
interface CheckConfigView { config: CheckConfig; hasKey: boolean }
interface CheckReportView { markdown: string; path: string; since: string; until: string; commitCount: number; fallback: boolean; message: string }

const PAGE_SIZE = 20
const ACTIVE = ['INIT', 'READY', 'QUEUED', 'RUNNING', 'WAITING', 'PAUSE', 'PAUSED', 'CANCELING']
const STATUS_TEXT: Record<string, string> = { SUCCESS: '成功', FAIL: '失败', RUNNING: '运行中', WAITING: '等待中', CANCELED: '已终止', INIT: '初始化', READY: '就绪', QUEUED: '排队中', PAUSE: '暂停', PAUSED: '已暂停', SKIP: '已跳过' }

const orgs = ref<{ id: string; name: string }[]>([])
const pipelines = ref<PipeInfo[]>([])
const latest = reactive<Record<number, RunInfo>>({})
const loading = ref(false)
const syncing = ref(false)
const error = ref('')
const keyword = ref('')
const appliedKeyword = ref('')
const searchMode = ref<'fuzzy' | 'regex'>('fuzzy')
const regexFullText = ref(false)
const searchError = ref('')
const hlRanges = reactive<Record<number, Range[]>>({})
const matchCount = ref(0)
const allowSkip = ref(false)
const page = ref(1)
const selected = ref<number[]>([])
const loggingOut = ref(false)
const loadingLatest = ref(false)

const paramsOpen = ref(false)
const paramsLoading = ref(false)
const paramsData = ref<LatestInfo | null>(null)
const paramsPipe = ref<PipeInfo | null>(null)
const paramsError = ref('')

const runOpen = ref(false)
const runLoading = ref(false)
const runPipe = ref<PipeInfo | null>(null)
const detail = ref<DetailInfo | null>(null)
const runBranch = ref('master')
const runValues = reactive<Record<string, string[]>>({})
const runTexts = reactive<Record<string, string>>({})
const runComment = ref('')
const runStopOnError = ref(true)
const runRunning = ref(false)
const runError = ref('')
const runResults = ref<BatchItem[] | null>(null)
const tagsMap = reactive<Record<number, TagView[]>>({})
const tagSummaries = ref<TagSummary[]>([])
const activeTag = ref('')
const tagOpen = ref(false)
const tagPipe = ref<PipeInfo | null>(null)
const tagList = ref<TagView[]>([])
const newTag = ref('')
const tagError = ref('')
const relOpen = ref(false)
const relPipe = ref<PipeInfo | null>(null)
const releases = ref<ReleaseRec[]>([])
const relPage = ref(1)
const relHasMore = ref(false)
const relLoading = ref(false)
const relError = ref('')

const actionOpen = ref(false)
const actionType = ref<'retry' | 'skip' | 'stop' | 'pass' | 'refuse'>('retry')
const actionItems = ref<ActionableJobView[]>([])
const actionLoading = ref(false)
const actionConfirm = ref(false)
const actionComment = ref('')
const actionError = ref('')
const actionRunning = ref(false)
const actionResult = ref<BatchItem[] | null>(null)

const checkOpen = ref(false)
const checkCfg = ref<CheckConfigView | null>(null)
const checkRepo = ref('')
const checkSince = ref('')
const checkUntil = ref('')
const checkBranch = ref('--all')
const checkExcludeMerges = ref(true)
const checkOutput = ref('')
const checkRunning = ref(false)
const checkReport = ref<CheckReportView | null>(null)
const checkError = ref('')
const checkKey = ref('')
const checkKeyBase = ref('')
const checkReports = ref<{ name: string; path: string; size: number; modTime: number }[]>([])
let searchTimer: ReturnType<typeof setTimeout> | null = null

const ACTION_NAMES: Record<string, string> = { retry: '重试', skip: '跳过', stop: '终止', pass: '通过', refuse: '拒绝' }
const ACTION_DANGER = ['skip', 'refuse']
const QUICK_FILTERS = [
  { id: 'running', label: '运行中' },
  { id: 'waiting', label: '等待中' },
  { id: 'failed', label: '失败' },
  { id: 'fav', label: '收藏' },
  { id: 'grouped', label: '有分组' },
]
type ViewMode = 'list' | 'group' | 'service'
type NavKind = 'all' | 'fav' | 'recent' | 'waiting' | 'group' | 'tag'
const viewMode = ref<ViewMode>('list')
const nav = ref<NavKind>('all')
const navValue = ref('')
const quick = ref('')
const sidebarOpen = ref(true)
const paletteOpen = ref(false)
const helpOpen = ref(false)
const menuOpen = ref('')
const domain = ref<'pipelines' | 'repos'>('pipelines')
const relationOpen = ref(false)
const relationPipe = ref<PipeInfo | null>(null)
const relGraph = ref<main.RelationGraph | null>(null)
const relationLoading = ref(false)
const exportOpen = ref(false)
const securityOpen = ref(false)
const hasMasterPassword = ref(false)
const locked = ref(false)
const autoLockMinutes = ref(10)
let idleTimer: number | undefined
let lastActivity = 0

async function loadSecurity() {
  try {
    const s = await GetSecurityStatus()
    hasMasterPassword.value = !!s.hasMasterPassword
    autoLockMinutes.value = s.autoLockMinutes || 10
    locked.value = !!s.locked
  } catch { /* 忽略安全状态读取失败 */ }
  resetIdle()
}
function resetIdle() {
  if (idleTimer) window.clearTimeout(idleTimer)
  idleTimer = undefined
  if (!hasMasterPassword.value || locked.value) return
  idleTimer = window.setTimeout(() => { void doLock() }, autoLockMinutes.value * 60 * 1000)
}
function onUserActivity() {
  if (locked.value || !hasMasterPassword.value) return
  const now = Date.now()
  if (now - lastActivity < 2000) return
  lastActivity = now
  resetIdle()
}
async function doLock() {
  if (locked.value || !hasMasterPassword.value) return
  try {
    await Lock()
    locked.value = true
    paletteOpen.value = false; menuOpen.value = ''; securityOpen.value = false
    if (idleTimer) window.clearTimeout(idleTimer)
  } catch (e) { toast(errText(e)) }
}
function onUnlocked() {
  locked.value = false
  lastActivity = Date.now()
  resetIdle()
}

const tool = ref<InstanceType<typeof ToolWindow> | null>(null)
const toolOpen = ref(localStorage.getItem('flowdeck.toolOpen') === '1')
const toolTab = ref<'terminal' | 'run'>(localStorage.getItem('flowdeck.toolTab') === 'run' ? 'run' : 'terminal')
const toolHeight = ref(Number(localStorage.getItem('flowdeck.toolHeight')) || 220)
const toolMax = ref(localStorage.getItem('flowdeck.toolMax') === '1')
const toolCwd = ref(localStorage.getItem('flowdeck.toolCwd') || '')
const templates = ref<main.LocalCommand[]>([])
const version = ref('')
const updateOpen = ref(false)
const updateInfo = ref<main.UpdateInfo | null>(null)
const updateChecking = ref(false)
const updateDownloading = ref(false)
const updatePercent = ref(0)
const updateError = ref('')
let unsubUpdateAvailable: (() => void) | null = null
let unsubUpdateProgress: (() => void) | null = null

const selectedPipe = computed(() => pipelines.value.find(p => p.pipelineId === selected.value[0]) || null)
const toolVariables = computed<Record<string, string>>(() => ({
  PIPELINE_ID: selectedPipe.value ? String(selectedPipe.value.pipelineId) : '',
  PIPELINE_NAME: selectedPipe.value?.name || '',
  RUN_ID: selectedPipe.value && latest[selectedPipe.value.pipelineId] ? String(latest[selectedPipe.value.pipelineId].pipelineRunId) : '',
  BRANCH: selectedPipe.value ? (latest[selectedPipe.value.pipelineId]?.branch || '') : '',
  REPO_PATH: toolCwd.value,
  WORKSPACE: toolCwd.value,
  SELECTION: selected.value.join(','),
}))
watch([toolOpen, toolTab, toolHeight, toolMax, toolCwd], () => {
  try {
    localStorage.setItem('flowdeck.toolOpen', toolOpen.value ? '1' : '0')
    localStorage.setItem('flowdeck.toolTab', toolTab.value)
    localStorage.setItem('flowdeck.toolHeight', String(toolHeight.value))
    localStorage.setItem('flowdeck.toolMax', toolMax.value ? '1' : '0')
    localStorage.setItem('flowdeck.toolCwd', toolCwd.value)
  } catch { /* ignore */ }
})
async function loadTemplates() {
  try { templates.value = (await ListCommands()) || [] } catch { templates.value = [] }
}
async function checkUpdateManual() {
  updateOpen.value = true; updateChecking.value = true; updateError.value = ''
  try { updateInfo.value = await CheckForUpdate(true) }
  catch (e) { updateError.value = errText(e) }
  finally { updateChecking.value = false }
}
async function downloadUpdate() {
  if (updateDownloading.value) return
  updateDownloading.value = true; updateError.value = ''; updatePercent.value = 0
  try { await DownloadAndInstallUpdate() }
  catch (e) { updateError.value = errText(e) }
  finally { updateDownloading.value = false }
}
async function openUpdatePage() { await OpenUpdatePage() }

function loadLocalIds(key: string): number[] {
  try { const v = JSON.parse(localStorage.getItem(key) || '[]'); return Array.isArray(v) ? v.filter((x): x is number => typeof x === 'number') : [] } catch { return [] }
}
function saveLocalIds(key: string, ids: number[]) { try { localStorage.setItem(key, JSON.stringify(ids)) } catch { /* ignore */ } }
const favIds = ref<number[]>(loadLocalIds('flowdeck.favs'))
const recentIds = ref<number[]>(loadLocalIds('flowdeck.recent'))
function toggleFav(id: number) {
  favIds.value = favIds.value.includes(id) ? favIds.value.filter(x => x !== id) : [id, ...favIds.value]
  saveLocalIds('flowdeck.favs', favIds.value)
}
function markRecent(id: number) {
  recentIds.value = [id, ...recentIds.value.filter(x => x !== id)].slice(0, 30)
  saveLocalIds('flowdeck.recent', recentIds.value)
}
function matchQuick(p: PipeInfo): boolean {
  const st = latest[p.pipelineId]?.status
  switch (quick.value) {
    case 'running': return st === 'RUNNING'
    case 'waiting': return st === 'WAITING'
    case 'failed': return st === 'FAIL'
    case 'fav': return favIds.value.includes(p.pipelineId)
    case 'grouped': return !!p.groupName
    default: return true
  }
}
function hasTag(p: PipeInfo, tag: string): boolean {
  return (tagsMap[p.pipelineId] || []).some(t => t.tag === tag && t.state === 'active')
}

const filtered = computed(() => pipelines.value.filter(p => {
  if (nav.value === 'fav' && !favIds.value.includes(p.pipelineId)) return false
  if (nav.value === 'recent' && !recentIds.value.includes(p.pipelineId)) return false
  if (nav.value === 'waiting' && latest[p.pipelineId]?.status !== 'WAITING') return false
  if (nav.value === 'group' && p.groupName !== navValue.value) return false
  if (nav.value === 'tag' && !hasTag(p, navValue.value)) return false
  if (activeTag.value && !hasTag(p, activeTag.value)) return false
  return matchQuick(p)
}))
function hlParts(name: string, id: number): { text: string; hl: boolean }[] {
  const chars = Array.from(name)
  const ranges = hlRanges[id] || []
  if (!ranges.length) return [{ text: name, hl: false }]
  const flag = new Array<boolean>(chars.length).fill(false)
  for (const r of ranges) for (let i = r.start; i < r.end && i < chars.length; i++) flag[i] = true
  const out: { text: string; hl: boolean }[] = []
  let cur = '', prev = false
  chars.forEach((ch, i) => {
    if (flag[i] !== prev) { if (cur) out.push({ text: cur, hl: prev }); cur = '', prev = flag[i] }
    cur += ch
  })
  if (cur) out.push({ text: cur, hl: prev })
  return out
}
const totalPages = computed(() => Math.max(1, Math.ceil(filtered.value.length / PAGE_SIZE)))
const pageItems = computed(() => filtered.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE))
const allChecked = computed(() => pageItems.value.length > 0 && pageItems.value.every(p => selected.value.includes(p.pipelineId)))
const selectedActive = computed(() => selected.value.map(id => ({ id, run: latest[id] })).filter(x => x.run && ACTIVE.includes(x.run.status)))
const sidebarCounts = computed(() => {
  const groups: Record<string, number> = {}
  pipelines.value.forEach(p => { if (p.groupName) groups[p.groupName] = (groups[p.groupName] || 0) + 1 })
  return {
    all: pipelines.value.length,
    fav: pipelines.value.filter(p => favIds.value.includes(p.pipelineId)).length,
    recent: pipelines.value.filter(p => recentIds.value.includes(p.pipelineId)).length,
    waiting: pipelines.value.filter(p => latest[p.pipelineId]?.status === 'WAITING').length,
    groups,
  }
})
const groupBlocks = computed(() => {
  const m = new Map<string, PipeInfo[]>()
  pageItems.value.forEach(p => { const g = p.groupName || '未分组'; if (!m.has(g)) m.set(g, []); m.get(g)!.push(p) })
  return Array.from(m, ([name, items]) => ({ name, items }))
})
function serviceOf(p: PipeInfo): string { return p.name.replace(/-(prod|staging|test|dev|smoke)$/i, '') }
const serviceBlocks = computed(() => {
  const m = new Map<string, PipeInfo[]>()
  pageItems.value.forEach(p => { const s = serviceOf(p); if (!m.has(s)) m.set(s, []); m.get(s)!.push(p) })
  return Array.from(m, ([name, items]) => ({ name, items }))
})
function onNav(value: string) {
  const i = value.indexOf(':')
  nav.value = (i < 0 ? value : value.slice(0, i)) as NavKind
  navValue.value = i < 0 ? '' : value.slice(i + 1)
  activeTag.value = ''; quick.value = ''; page.value = 1; selected.value = []
  void refreshLatestForPage()
}
function onRowClick(p: PipeInfo) { toggleOne(p.pipelineId); markRecent(p.pipelineId) }
function resetFilters() {
  nav.value = 'all'; navValue.value = ''; activeTag.value = ''; quick.value = ''
  void clearSearch()
}
async function openWaiting() {
  actionOpen.value = true; actionType.value = 'pass'; actionItems.value = []
  actionConfirm.value = false; actionComment.value = ''; actionError.value = ''; actionResult.value = null
  actionLoading.value = true
  try { actionItems.value = (await ListWaitingValidations(100)) as unknown as ActionableJobView[] }
  catch (e) { actionError.value = errText(e) } finally { actionLoading.value = false }
}
function runSelected() {
  const p = pipelines.value.find(x => x.pipelineId === selected.value[0]) || pageItems.value[0]
  if (!p) { toast('无可用流水线'); return }
  if (p.denied) { toast('无权限'); return }
  void openRun(p)
}
async function loadRelations() {
  try { relGraph.value = (await ListRelations({} as main.RelationFilter)) || null }
  catch { relGraph.value = null }
}
function relSummary(id: number): string {
  const node = (relGraph.value?.nodes || []).find(n => n.pipelineId === id)
  if (!node) return ''
  const parts: string[] = []
  if (node.upstream) parts.push('上' + node.upstream)
  if (node.downstream) parts.push('下' + node.downstream)
  if (node.cycle) parts.push('环')
  return parts.join(' ')
}
async function openRelation(p: PipeInfo) {
  relationPipe.value = p; relationOpen.value = true; relationLoading.value = true
  await loadRelations()
  relationLoading.value = false
}
async function syncAllRelations() {
  relationLoading.value = true
  try {
    const res = await SyncRelations([])
    await loadRelations()
    toast('已同步 ' + res.relations + ' 条关系')
  } catch (e) { error.value = errText(e) } finally { relationLoading.value = false }
}
async function syncAllRepos() {
  try { const res = await SyncRepositories(); toast('已同步 ' + res.repositories + ' 个代码仓') }
  catch (e) { error.value = errText(e) }
}
function onRepoOpenPipeline(id: number) {
  domain.value = 'pipelines'
  const p = pipelines.value.find(x => x.pipelineId === id)
  if (p) { markRecent(p.pipelineId); void openRun(p) }
  else toast('未找到关联流水线')
}
function onRelationSelect(id: number) {
  relationOpen.value = false; domain.value = 'pipelines'
  const p = pipelines.value.find(x => x.pipelineId === id)
  if (p) { markRecent(p.pipelineId); void openParams(p) }
  else toast('未找到流水线')
}
interface CmdDef { id: string; label: string; category: string; hint?: string; run: () => void }
const commandDefs = computed<CmdDef[]>(() => [
  { id: 'refresh', label: '刷新', category: '动作', run: () => void reload() },
  { id: 'sync', label: '同步', category: '动作', run: () => void doSync(false) },
  { id: 'waiting', label: '待审批', category: '动作', run: () => { onNav('waiting'); void openWaiting() } },
  { id: 'summary', label: '提交总结', category: '动作', run: openCheck },
  { id: 'clear', label: '清除筛选', category: '动作', run: resetFilters },
  { id: 'run-selected', label: '运行所选', category: '运行', hint: selected.value.length ? '已选 ' + selected.value.length : '当前第一条', run: runSelected },
  { id: 'view-list', label: '列表', category: '视图', run: () => { viewMode.value = 'list' } },
  { id: 'view-group', label: '分组', category: '视图', run: () => { viewMode.value = 'group' } },
  { id: 'view-service', label: '服务', category: '视图', run: () => { viewMode.value = 'service' } },
  { id: 'sidebar', label: sidebarOpen.value ? '隐藏侧栏' : '显示侧栏', category: '视图', run: () => { sidebarOpen.value = !sidebarOpen.value } },
  { id: 'palette', label: '命令面板', category: '工具', hint: 'Ctrl+Shift+A', run: () => { paletteOpen.value = true } },
  { id: 'shortcuts', label: '快捷键参考', category: '帮助', run: () => { helpOpen.value = true } },
  { id: 'domain-pipelines', label: '流水线', category: '导航', run: () => { domain.value = 'pipelines' } },
  { id: 'domain-repos', label: '代码仓', category: '导航', run: () => { domain.value = 'repos' } },
  { id: 'sync-repos', label: '同步代码仓', category: '动作', run: () => { domain.value = 'repos'; void syncAllRepos() } },
  { id: 'sync-relations', label: '同步关系', category: '动作', run: () => void syncAllRelations() },
  { id: 'relations', label: '调用关系', category: '工具', run: () => { const p = pipelines.value.find(x => x.pipelineId === selected.value[0]) || pageItems.value[0]; if (p) void openRelation(p); else toast('无可用流水线') } },
  { id: 'export-report', label: '导出报表', category: '工具', run: () => { exportOpen.value = true } },
  { id: 'toggle-terminal', label: '终端', category: '视图', hint: 'Alt+F12', run: () => { toolOpen.value = true; toolTab.value = 'terminal' } },
  { id: 'toggle-run', label: '运行输出', category: '视图', hint: 'Alt+4', run: () => { toolOpen.value = true; toolTab.value = 'run' } },
  { id: 'new-terminal', label: '新建终端', category: '终端', hint: 'Ctrl+Shift+T', run: () => { toolOpen.value = true; toolTab.value = 'terminal'; void tool.value?.newTerminal() } },
  { id: 'quick-command', label: '快捷命令…', category: '工具', run: () => { toolOpen.value = true; toolTab.value = 'run' } },
  { id: 'check-update', label: '检查更新…', category: '帮助', run: () => void checkUpdateManual() },
  { id: 'security-password', label: hasMasterPassword.value ? '修改主密码' : '设置主密码', category: '工具', run: () => { securityOpen.value = true } },
  { id: 'lock-screen', label: '锁定', category: '工具', hint: 'Ctrl+Shift+L', run: () => void doLock() },
  { id: 'logout', label: '退出', category: '动作', run: () => void doLogout() },
  ...templates.value.map(t => ({ id: 'cmd:' + t.id, label: t.name, category: '快捷命令', run: () => void tool.value?.runTemplate(t as any) })),
  ...pageItems.value.slice(0, 30).map(p => ({ id: 'pipe:' + p.pipelineId, label: p.name, category: '流水线', hint: p.envName || undefined, run: () => { markRecent(p.pipelineId); void openParams(p) } })),
])
const paletteCommands = computed<PaletteCommand[]>(() => commandDefs.value.map(({ id, label, category, hint }) => ({ id, label, category, hint })))
const menus = computed(() => [
  { name: '视图', ids: ['view-list', 'view-group', 'view-service', 'domain-pipelines', 'domain-repos', 'sidebar', 'toggle-terminal', 'toggle-run'] },
  { name: '运行', ids: ['run-selected', 'waiting'] },
  { name: '工具', ids: ['refresh', 'sync', 'sync-repos', 'sync-relations', 'relations', 'export-report', 'summary', 'quick-command', 'palette', 'security-password', 'lock-screen'] },
  { name: '终端', ids: ['new-terminal', 'toggle-terminal', 'toggle-run'] },
  { name: '帮助', ids: ['shortcuts', 'check-update'] },
])
const shortcutGroups: ShortcutGroup[] = [
  { name: '全局', items: [{ label: '命令面板', key: 'Ctrl+Shift+A' }, { label: '搜索', key: 'Ctrl+F' }, { label: '锁定', key: 'Ctrl+Shift+L' }] },
  { name: '视图与工具窗口', items: [{ label: '显示 / 隐藏终端', key: 'Alt+F12' }, { label: '显示 / 隐藏运行输出', key: 'Alt+4' }, { label: '新建终端', key: 'Ctrl+Shift+T' }] },
  { name: '命令面板', items: [{ label: '上一项 / 下一项', key: '↑ / ↓' }, { label: '执行', key: 'Enter' }, { label: '关闭', key: 'Esc' }] },
]
function runCommand(id: string) {
  paletteOpen.value = false; menuOpen.value = ''
  commandDefs.value.find(c => c.id === id)?.run()
}

function statusOf(id: number): { text: string; cls: string } {
  const r = latest[id]
  if (!r) return { text: '未运行', cls: 'none' }
  const cls = r.status === 'SUCCESS' ? 'ok' : r.status === 'FAIL' ? 'fail' : r.status === 'RUNNING' ? 'run' : (r.status === 'WAITING' ? 'wait' : 'off')
  return { text: STATUS_TEXT[r.status] || r.status, cls }
}
function runTime(r: RunInfo): string { return r.startTime ? formatTime(r.startTime) : '—' }
function isSystemKey(k: string): boolean { return k.startsWith('CI_') || k.startsWith('BUILD_') || k.startsWith('PIPELINE_') || k === 'DATETIME' || k === 'TIMESTAMP' || k.startsWith('SYSTEM_') }
const userParams = computed(() => (paramsData.value?.params || []).filter(p => !isSystemKey(p.key)))
const sysParams = computed(() => (paramsData.value?.params || []).filter(p => isSystemKey(p.key)))

async function loadCached() {
  loading.value = true; searchError.value = ''
  try {
    const res = await SearchPipelines({
      keyword: appliedKeyword.value, group: '', mode: searchMode.value,
      fullText: regexFullText.value, caseSensitive: false,
    } as any)
    pipelines.value = (res.items || []) as unknown as PipeInfo[]
    const ranges = (res.ranges || {}) as Record<string, Range[]>
    Object.keys(ranges).forEach(k => { hlRanges[Number(k)] = ranges[k] || [] })
    Object.keys(hlRanges).forEach(k => { if (!(k in ranges)) delete hlRanges[Number(k)] })
    matchCount.value = res.count
    error.value = ''
  } catch (e) {
    searchError.value = errText(e)
  } finally { loading.value = false }
}
async function refreshLatestForPage() {
  const ids = pageItems.value.map(p => p.pipelineId)
  if (!ids.length) return
  loadingLatest.value = true
  try {
    const map = await RefreshLatestRuns(ids) as unknown as Record<string, RunInfo>
    Object.keys(map).forEach(k => { latest[Number(k)] = map[Number(k)] })
  } catch { /* 忽略单页刷新失败 */ } finally { loadingLatest.value = false }
  void refreshPageTags(ids)
}
async function refreshPageTags(ids: number[]) {
  if (!ids.length) return
  try {
    await RefreshAutoTags(ids)
    const map = await ListPipelineTagsMap(ids) as unknown as Record<string, TagView[]>
    ids.forEach(id => { tagsMap[id] = map[String(id)] || [] })
    tagSummaries.value = (await ListTagSummaries()) as unknown as TagSummary[]
  } catch { /* 忽略标签刷新失败 */ }
}
async function loadTagsFor(id: number) {
  try { tagList.value = (await GetPipelineTags(id)) as unknown as TagView[] } catch { tagList.value = [] }
}
function tagClick(tag: string) { nav.value = 'all'; navValue.value = ''; activeTag.value = activeTag.value === tag ? '' : tag; page.value = 1; selected.value = [] }
async function openTag(p: PipeInfo) {
  tagOpen.value = true; tagPipe.value = p; newTag.value = ''; tagError.value = ''
  await loadTagsFor(p.pipelineId)
}
async function addTag() {
  const p = tagPipe.value; const t = newTag.value.trim()
  if (!p || !t) return
  tagError.value = ''
  try {
    await AddPipelineTag(p.pipelineId, t)
    newTag.value = ''
    await loadTagsFor(p.pipelineId)
    await refreshPageTags(pageItems.value.map(x => x.pipelineId))
  } catch (e) { tagError.value = errText(e) }
}
async function removeTag(tag: string) {
  const p = tagPipe.value; if (!p) return
  tagError.value = ''
  try {
    await RemovePipelineTag(p.pipelineId, tag)
    await loadTagsFor(p.pipelineId)
    await refreshPageTags(pageItems.value.map(x => x.pipelineId))
  } catch (e) { tagError.value = errText(e) }
}
async function restoreTag(tag: string) {
  const p = tagPipe.value; if (!p) return
  tagError.value = ''
  try {
    await RestoreAutoTag(p.pipelineId, tag)
    await loadTagsFor(p.pipelineId)
    await refreshPageTags(pageItems.value.map(x => x.pipelineId))
  } catch (e) { tagError.value = errText(e) }
}
function closeTag() { tagOpen.value = false; tagPipe.value = null; tagList.value = [] }
async function tagSelected() {
  const t = window.prompt('标签名')?.trim()
  if (!t) return
  let ok = 0
  for (const id of selected.value) { try { await AddPipelineTag(id, t); ok++ } catch { /* ignore */ } }
  toast('已打标 ' + ok + ' 条')
  await refreshPageTags(pageItems.value.map(x => x.pipelineId))
}
async function openReleases(p: PipeInfo) {
  relOpen.value = true; relPipe.value = p; releases.value = []; relPage.value = 1; relHasMore.value = false; relError.value = ''; relLoading.value = true
  try {
    const res = await SyncReleases(p.pipelineId, 1) as unknown as { items: ReleaseRec[]; page: number; hasMore: boolean }
    releases.value = res.items || []; relHasMore.value = !!res.hasMore; relPage.value = 1
  } catch (e) { relError.value = errText(e) } finally { relLoading.value = false }
}
async function loadMoreReleases() {
  const p = relPipe.value; if (!p || relLoading.value) return
  relLoading.value = true; relError.value = ''
  try {
    const next = relPage.value + 1
    const res = await SyncReleases(p.pipelineId, next) as unknown as { items: ReleaseRec[]; page: number; hasMore: boolean }
    releases.value = res.items || []; relHasMore.value = !!res.hasMore; relPage.value = next
  } catch (e) { relError.value = errText(e) } finally { relLoading.value = false }
}
function closeReleases() { relOpen.value = false; relPipe.value = null; releases.value = [] }
function shortSha(s: string): string { return s ? s.slice(0, 7) : '—' }
function copyText(s: string) {
  if (!s) return
  try { void navigator.clipboard.writeText(s) } catch { /* ignore */ }
  toast('已复制')
}
async function loadOrgs() {
  try { orgs.value = (await ListOrganizations()) as unknown as { id: string; name: string }[] } catch { /* ignore */ }
  if (!props.state.orgId && orgs.value.length === 1) {
    await SetOrganization(orgs.value[0].id, orgs.value[0].name)
    emit('state-changed')
  }
}
async function doSync(silent = false) {
  if (syncing.value) return
  syncing.value = true; error.value = ''
  try {
    const res = await SyncAll() as unknown as { pipelines: number; groups: number }
    await loadCached()
    if (!silent) toast('已同步 ' + res.pipelines + ' 条')
    void refreshLatestForPage()
    void SyncProdReleases().catch(() => {})
  } catch (e) { error.value = errText(e) } finally { syncing.value = false }
}
async function reload() { await loadCached(); void refreshLatestForPage() }
async function submitSearch() {
  appliedKeyword.value = keyword.value.trim()
  page.value = 1; selected.value = []
  await loadCached()
  void refreshLatestForPage()
}
async function clearSearch() {
  if (searchTimer) clearTimeout(searchTimer)
  keyword.value = ''; appliedKeyword.value = ''
  searchMode.value = 'fuzzy'; regexFullText.value = false; searchError.value = ''
  page.value = 1; selected.value = []
  await loadCached()
}
watch([keyword, searchMode, regexFullText], () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => { void submitSearch() }, 200)
})
function onGlobalKey(ev: KeyboardEvent) {
  if (locked.value) return
  if (ev.ctrlKey && ev.shiftKey && (ev.key === 'L' || ev.key === 'l')) {
    ev.preventDefault(); void doLock(); return
  }
  if (ev.ctrlKey && ev.shiftKey && (ev.key === 'A' || ev.key === 'a')) {
    ev.preventDefault(); paletteOpen.value = !paletteOpen.value; menuOpen.value = ''; return
  }
  if (ev.altKey && ev.key === 'F12') {
    ev.preventDefault(); toolTab.value = 'terminal'; toolOpen.value = !toolOpen.value; return
  }
  if (ev.altKey && (ev.key === '4' || ev.code === 'Digit4')) {
    ev.preventDefault(); toolTab.value = 'run'; toolOpen.value = !toolOpen.value; return
  }
  if (ev.ctrlKey && ev.shiftKey && (ev.key === 'T' || ev.key === 't')) {
    ev.preventDefault(); toolOpen.value = true; toolTab.value = 'terminal'; void tool.value?.newTerminal(); return
  }
  if (ev.ctrlKey && !ev.shiftKey && !ev.altKey && (ev.key === 'f' || ev.key === 'F')) {
    ev.preventDefault()
    const el = document.getElementById('pipe-search') as HTMLInputElement | null
    el?.focus()
  }
}
function onDocClick(ev: MouseEvent) {
  if (menuOpen.value && !(ev.target as HTMLElement | null)?.closest?.('.menubar')) menuOpen.value = ''
}
function goPage(p: number) { page.value = Math.min(totalPages.value, Math.max(1, p)); selected.value = []; void refreshLatestForPage() }
function toggleOne(id: number) { selected.value = selected.value.includes(id) ? selected.value.filter(x => x !== id) : [...selected.value, id] }
function toggleAll() {
  if (allChecked.value) selected.value = selected.value.filter(id => !pageItems.value.some(p => p.pipelineId === id))
  else selected.value = Array.from(new Set([...selected.value, ...pageItems.value.map(p => p.pipelineId)]))
}
async function onOrgChange(ev: Event) {
  const id = (ev.target as HTMLSelectElement).value
  const o = orgs.value.find(x => x.id === id)
  if (!o) return
  await SetOrganization(o.id, o.name); emit('state-changed'); pipelines.value = []; selected.value = []
  await doSync(true)
}
async function doLogout() {
  if (!window.confirm('退出登录？')) return
  loggingOut.value = true
  try { await Logout(); emit('logged-out') } catch (e) { error.value = errText(e) } finally { loggingOut.value = false }
}
async function openParams(p: PipeInfo) {
  markRecent(p.pipelineId)
  paramsOpen.value = true; paramsPipe.value = p; paramsData.value = null; paramsLoading.value = true; paramsError.value = ''
  try {
    const d = await GetLatestRun(p.pipelineId, true) as unknown as LatestInfo
    paramsData.value = d
    if (d.hasRun && d.run) latest[p.pipelineId] = d.run
  } catch (e) { paramsError.value = errText(e) } finally { paramsLoading.value = false }
}
function closeParams() { paramsOpen.value = false; paramsData.value = null }
async function copyParams() {
  const all = (paramsData.value?.params || []).map(x => x.key + '=' + (x.encrypted ? '***' : x.value)).join('\n')
  try { await navigator.clipboard.writeText(all) } catch { /* ignore */ }
  toast('已复制 ' + (paramsData.value?.params.length || 0) + ' 项')
}
function combosOf(): { values: Record<string, string>[]; empty: string[] } {
  const d = detail.value
  if (!d) return { values: [], empty: [] }
  const dims: { key: string; label: string; vals: string[] }[] = []
  d.params.forEach(pm => {
    const label = pm.description || pm.key
    if (pm.options && pm.options.length) dims.push({ key: pm.key, label, vals: runValues[pm.key] || [] })
    else {
      const raw = (runTexts[pm.key] || '').split(/[\n,]/).map(s => s.trim()).filter(Boolean)
      dims.push({ key: pm.key, label, vals: raw.length ? raw : [''] })
    }
  })
  const empty = dims.filter(x => x.vals.length === 0).map(x => x.label)
  if (empty.length) return { values: [], empty }
  let acc: Record<string, string>[] = [{}]
  for (const dim of dims) {
    const next: Record<string, string>[] = []
    for (const base of acc) for (const v of dim.vals) next.push({ ...base, [dim.key]: v })
    acc = next
  }
  return { values: acc, empty: [] }
}
const comboInfo = computed(() => combosOf())
async function openRun(p: PipeInfo) {
  markRecent(p.pipelineId)
  runOpen.value = true; runPipe.value = p; detail.value = null; runError.value = ''; runResults.value = null; runComment.value = ''; runBranch.value = 'master'; runLoading.value = true
  Object.keys(runValues).forEach(k => delete runValues[k]); Object.keys(runTexts).forEach(k => delete runTexts[k])
  try {
    const d = await GetPipelineDetail(p.pipelineId) as unknown as DetailInfo
    detail.value = d
    if (d.sources && d.sources[0]?.branch) runBranch.value = d.sources[0].branch
    d.params.forEach(pm => {
      if (pm.options && pm.options.length) {
        const def = pm.defaultValue || pm.value || ''
        runValues[pm.key] = def && pm.options.includes(def) ? [def] : []
      } else runTexts[pm.key] = pm.defaultValue || pm.value || ''
    })
  } catch (e) { runError.value = errText(e) } finally { runLoading.value = false }
}
function closeRun() { if (!runRunning.value) { runOpen.value = false; runResults.value = null } }
function toggleOpt(key: string, v: string) { const cur = runValues[key] || []; runValues[key] = cur.includes(v) ? cur.filter(x => x !== v) : [...cur, v] }
function setAllOpts(key: string, opts: string[]) { runValues[key] = [...opts] }
async function startBatch() {
  const d = detail.value; const p = runPipe.value
  if (!d || !p || runRunning.value) return
  const { values } = comboInfo.value
  if (!values.length) return
  runRunning.value = true; runError.value = ''; runResults.value = null
  try {
    const repoURL = d.sources && d.sources[0] ? d.sources[0].repo : ''
    const items = values.map(v => {
      const envs: Record<string, string> = {}
      Object.keys(v).forEach(k => { envs[k] = v[k] })
      const inv: Record<string, unknown> = { envs }
      if (repoURL && runBranch.value.trim()) inv.runningBranchs = { [repoURL]: runBranch.value.trim() }
      const label = Object.values(v).filter(x => x !== '').join(' · ') || runBranch.value.trim() || '默认'
      return { label, inv }
    })
    const comment = runComment.value.trim()
    if (comment) items.forEach(it => { it.inv.comment = comment })
    const res = await BatchRun({ pipelineId: p.pipelineId, items, delayMs: 200, stopOnError: runStopOnError.value, title: p.name } as any) as unknown as { batchId: string; items: BatchItem[] }
    runResults.value = res.items || []
    toast('完成 · 成功 ' + (res.items || []).filter(x => x.status === 'success').length + ' 条')
  } catch (e) { runError.value = errText(e) } finally { runRunning.value = false }
}
function clearSelection() { selected.value = [] }
async function loadAllowSkip() {
  try { allowSkip.value = await GetAllowSkip() } catch { allowSkip.value = false }
}
async function toggleAllowSkip() {
  const next = !allowSkip.value
  try { await SetAllowSkip(next); allowSkip.value = next; toast(next ? '已允许跳过任务' : '已禁止跳过任务') }
  catch (e) { error.value = errText(e) }
}
async function openAction(type: 'retry' | 'skip' | 'stop' | 'pass' | 'refuse') {
  if (type === 'skip' && !allowSkip.value) { toast('跳过未开启'); return }
  actionOpen.value = true; actionType.value = type; actionItems.value = []
  actionConfirm.value = false; actionComment.value = ''; actionError.value = ''; actionResult.value = null
  actionLoading.value = true
  try {
    actionItems.value = (await ListJobsByAction(type, selected.value)) as unknown as ActionableJobView[]
  } catch (e) { actionError.value = errText(e) } finally { actionLoading.value = false }
}
function closeAction() { if (actionRunning.value) return; actionOpen.value = false; actionResult.value = null }
async function submitAction() {
  if (!actionItems.value.length) return
  actionRunning.value = true; actionError.value = ''
  try {
    const items = actionItems.value.map(x => ({
      pipelineId: x.pipelineId, runId: x.runId, jobId: x.jobId,
      pipelineName: x.pipelineName, stageName: x.stageName,
      jobName: x.jobName, status: x.status, action: x.action,
    }))
    const res = await BatchJobAction({ action: actionType.value, items, comment: actionComment.value } as any)
    actionResult.value = res.items
    toast(ACTION_NAMES[actionType.value] + ' ' + items.length + ' 项 · 成功 ' + res.items.filter(x => x.status === 'success').length)
  } catch (e) { actionError.value = errText(e) } finally { actionRunning.value = false }
}
async function retryFailedSelected() {
  const ids = selected.value.filter(id => latest[id]?.status === 'FAIL')
  if (!ids.length) { toast('无可重试任务'); return }
  actionOpen.value = true; actionType.value = 'retry'; actionItems.value = []
  actionConfirm.value = false; actionComment.value = ''; actionError.value = ''; actionResult.value = null
  actionLoading.value = true
  try {
    const res = await RetryLatestFailed(ids)
    actionResult.value = res.items
    toast('重试 ' + res.items.length + ' 项 · 成功 ' + res.items.filter(x => x.status === 'success').length)
  } catch (e) { actionError.value = errText(e) } finally { actionLoading.value = false }
}
function checkProjectName(): string {
  return checkCfg.value?.config?.projects?.find(p => p.repoPath === checkRepo.value)?.name || ''
}
async function openCheck() {
  checkOpen.value = true; checkReport.value = null; checkError.value = ''
  try {
    const view = await GetCheckConfig() as unknown as CheckConfigView
    checkCfg.value = view
    checkKeyBase.value = view.config?.ai?.baseUrl || ''
    const first = view.config?.projects?.[0]
    if (first) { checkRepo.value = first.repoPath; checkOutput.value = first.outputDir; checkExcludeMerges.value = first.excludeMerges }
    checkBranch.value = '--all'
    checkReports.value = (await ListCheckReports(first?.name || '', first?.outputDir || '')) as any || []
  } catch (e) { checkError.value = errText(e) }
}
async function generateCheck() {
  checkRunning.value = true; checkError.value = ''; checkReport.value = null
  try {
    checkReport.value = (await GenerateCheckReport({
      projectName: checkProjectName(), repoPath: checkRepo.value, since: checkSince.value, until: checkUntil.value,
      branches: checkBranch.value, excludeMerges: checkExcludeMerges.value, outputDir: checkOutput.value,
    } as any)) as unknown as CheckReportView
    toast(checkReport.value.message || '已生成提交总结')
    checkReports.value = (await ListCheckReports(checkProjectName(), checkOutput.value)) as any || []
  } catch (e) { checkError.value = errText(e) } finally { checkRunning.value = false }
}
async function saveCheckKey() {
  if (!checkKey.value.trim()) return
  checkError.value = ''
  try {
    await SaveCheckAPIKey(checkKeyBase.value, checkKey.value)
    checkKey.value = ''
    checkCfg.value = await GetCheckConfig() as unknown as CheckConfigView
    toast('已保存 AI Key')
  } catch (e) { checkError.value = errText(e) }
}
async function saveCheckCfg() {
  if (!checkCfg.value) return
  checkError.value = ''
  try { await SaveCheckConfig(checkCfg.value.config as any); toast('已保存配置') }
  catch (e) { checkError.value = errText(e) }
}
async function importCheckConfig() {
  const path = window.prompt('配置文件路径')
  if (!path) return
  checkError.value = ''
  try {
    checkCfg.value = await ImportCheckConfig(path) as unknown as CheckConfigView
    checkKeyBase.value = checkCfg.value.config.ai.baseUrl
    toast('已导入配置')
  } catch (e) { checkError.value = errText(e) }
}
async function clearCheckKeyAndRefresh() {
  checkError.value = ''
  try {
    await ClearCheckAPIKey()
    checkCfg.value = await GetCheckConfig() as unknown as CheckConfigView
    toast('已清除 AI Key')
  } catch (e) { checkError.value = errText(e) }
}
async function openCheckDir() { await OpenCheckReportDir(checkProjectName()) }
function toast(msg: string) {
  const el = document.getElementById('cv-toast')
  if (el) { el.textContent = msg; el.classList.add('show'); window.setTimeout(() => el.classList.remove('show'), 2200) }
}
onMounted(async () => {
  void loadOrgs(); void loadAllowSkip(); void loadRelations(); void loadTemplates()
  void GetVersion().then(v => { version.value = v }).catch(() => {})
  unsubUpdateAvailable = EventsOn('updater:available', (info: main.UpdateInfo) => {
    updateInfo.value = info; updateOpen.value = true
  })
  unsubUpdateProgress = EventsOn('updater:progress', (p: { percent: number }) => {
    updatePercent.value = p?.percent || 0
  })
  window.addEventListener('keydown', onGlobalKey)
  window.addEventListener('click', onDocClick)
  for (const evt of ['mousemove', 'mousedown', 'keydown', 'wheel', 'touchstart']) {
    window.addEventListener(evt, onUserActivity, { passive: true })
  }
  void loadSecurity()
  if (!props.state.orgId) return
  await loadCached()
  if (!pipelines.value.length) await doSync(true)
  else void refreshLatestForPage()
})
onUnmounted(() => {
  window.removeEventListener('keydown', onGlobalKey)
  window.removeEventListener('click', onDocClick)
  for (const evt of ['mousemove', 'mousedown', 'keydown', 'wheel', 'touchstart']) {
    window.removeEventListener(evt, onUserActivity)
  }
  if (idleTimer) window.clearTimeout(idleTimer)
  unsubUpdateAvailable?.(); unsubUpdateProgress?.()
  if (searchTimer) clearTimeout(searchTimer)
})
</script>

<template>
  <div class="console">
    <header class="topbar">
      <div class="brand">
        <svg class="logo" viewBox="0 0 48 48" aria-hidden="true"><rect x="2" y="2" width="44" height="44" rx="6" fill="#1668dc"/><path d="M14 17 L29 24 M14 31 L29 24" stroke="#dbeafe" stroke-width="2" stroke-linecap="round"/><circle cx="13" cy="17" r="3" fill="#fff"/><circle cx="13" cy="31" r="3" fill="#fff"/><circle cx="32" cy="24" r="3.5" fill="#fff"/></svg>
        <div class="brand-text"><strong>云舵</strong><span>FLOWDECK</span></div>
      </div>
      <div class="seg domain-seg">
        <button :class="{ on: domain === 'pipelines' }" @click="domain = 'pipelines'">流水线</button>
        <button :class="{ on: domain === 'repos' }" @click="domain = 'repos'">代码仓</button>
      </div>
      <div class="topbar-right">
        <label class="org-picker"><span class="org-label">组织</span>
          <select class="select" :value="props.state.orgId" :disabled="!orgs.length" @change="onOrgChange">
            <option v-if="!props.state.orgId" value="" disabled>选择组织</option>
            <option v-for="o in orgs" :key="o.id" :value="o.id">{{ o.name }}</option>
          </select>
        </label>
        <button class="btn btn-ghost btn-sm" :disabled="syncing || !props.state.orgId" @click="doSync(false)">{{ syncing ? '同步中…' : '同步' }}</button>
        <button class="btn btn-ghost btn-sm" :disabled="loading || loadingLatest" @click="reload">刷新</button>
        <button class="btn btn-ghost btn-sm" @click="openCheck">总结</button>
        <button class="btn btn-ghost btn-sm" @click="exportOpen = true">导出</button>
        <button class="btn btn-ghost btn-sm" title="命令面板 (Ctrl+Shift+A)" @click="paletteOpen = true">⌕ 命令</button>
        <button class="btn btn-ghost btn-sm version-btn" title="检查更新" @click="checkUpdateManual">{{ version || 'v0' }}<span v-if="updateInfo?.hasUpdate" class="upd-dot"> · 有更新</span></button>
        <button class="btn btn-ghost btn-sm" :disabled="loggingOut" @click="doLogout">退出</button>
      </div>
    </header>
    <nav class="menubar">
      <div v-for="m in menus" :key="m.name" class="menu-root">
        <button class="menu-title" :class="{ open: menuOpen === m.name }" @click="menuOpen = menuOpen === m.name ? '' : m.name">{{ m.name }}</button>
        <div v-if="menuOpen === m.name" class="menu-drop">
          <button v-for="id in m.ids" :key="id" class="menu-item" @click="runCommand(id)">
            <span class="mi-label">{{ commandDefs.find(c => c.id === id)?.label }}</span>
            <span v-if="commandDefs.find(c => c.id === id)?.hint" class="mi-hint">{{ commandDefs.find(c => c.id === id)?.hint }}</span>
          </button>
        </div>
      </div>
    </nav>

    <ReposView v-if="domain === 'repos'" @open-pipeline="onRepoOpenPipeline" @toast="toast" />
    <div v-else class="workspace" :class="{ 'hide-sidebar': !sidebarOpen }">
    <ConsoleSidebar v-if="sidebarOpen" :nav="nav" :tag="navValue" :counts="sidebarCounts" :tags="tagSummaries" @nav="onNav" />
    <main class="content">
      <div v-if="error" class="alert-error">{{ error }}<button class="btn btn-xs" @click="reload">重试</button></div>
      <section class="panel">
        <div class="panel-head">
          <div><h2 class="panel-title">流水线 <span class="cnt">{{ filtered.length }}</span></h2></div>
          <form class="search" @submit.prevent="submitSearch">
            <button type="button" class="btn btn-sm btn-ghost" title="显示/隐藏侧栏" @click="sidebarOpen = !sidebarOpen">☰</button>
            <button type="button" class="btn btn-sm" :class="{ 'btn-primary': searchMode === 'regex' }" title="切换正则模式" @click="searchMode = searchMode === 'regex' ? 'fuzzy' : 'regex'">.*</button>
            <input id="pipe-search" v-model="keyword" class="input" :placeholder="searchMode === 'regex' ? '/pattern/' : '搜索 如 order prod'" />
            <button class="btn btn-sm" type="submit">搜索</button>
            <button v-if="keyword || appliedKeyword" class="btn btn-sm btn-ghost" type="button" @click="clearSearch">清除</button>
          </form>
        </div>
        <div class="toolbar">
          <div class="chips">
            <button v-for="q in QUICK_FILTERS" :key="q.id" class="chip" :class="{ on: quick === q.id }" @click="quick = quick === q.id ? '' : q.id; page = 1">{{ q.label }}</button>
          </div>
          <div class="seg">
            <button :class="{ on: viewMode === 'list' }" @click="viewMode = 'list'">列表</button>
            <button :class="{ on: viewMode === 'group' }" @click="viewMode = 'group'">分组</button>
            <button :class="{ on: viewMode === 'service' }" @click="viewMode = 'service'">服务</button>
          </div>
        </div>
        <div v-if="searchError || appliedKeyword" class="search-info">
          <span v-if="searchError" class="err">{{ searchError }}</span>
          <template v-else>
            <span class="muted">匹配 {{ filtered.length }} 条</span>
            <label v-if="searchMode === 'regex'" class="chk"><input v-model="regexFullText" type="checkbox" /> 匹配全文</label>
          </template>
        </div>
        <div class="tag-bar">
          <button class="chip" :class="{ on: !activeTag }" @click="activeTag = ''; page = 1">全部</button>
          <button v-for="t in tagSummaries" :key="t.tag" class="chip" :class="{ on: activeTag === t.tag, prodchip: t.tag === 'prod' }" @click="tagClick(t.tag)">{{ t.tag }} <span class="n">{{ t.count }}</span></button>
        </div>
        <div class="table-wrap">
          <template v-if="viewMode === 'list'">
          <table class="table">
            <thead><tr>
              <th class="ck"><input type="checkbox" :checked="allChecked" :disabled="!pageItems.length" aria-label="全选" @change="toggleAll" /></th>
              <th style="width:96px">状态</th><th>流水线</th><th style="width:110px">运行参数</th><th style="width:190px">最近运行</th><th style="width:172px">操作</th>
            </tr></thead>
            <tbody>
              <tr v-if="loading"><td colspan="6" class="state">加载中…</td></tr>
              <tr v-else-if="!pageItems.length"><td colspan="6" class="state">{{ pipelines.length ? '无匹配流水线' : '点击「同步」拉取流水线' }}</td></tr>
              <tr v-for="p in pageItems" v-else :key="p.pipelineId" :class="{ selected: selected.includes(p.pipelineId) }" @click="onRowClick(p)">
                <td class="ck" @click.stop><input type="checkbox" :checked="selected.includes(p.pipelineId)" aria-label="选择" @change="toggleOne(p.pipelineId)" /></td>
                <td><span class="st" :class="statusOf(p.pipelineId).cls"><i></i>{{ statusOf(p.pipelineId).text }}</span></td>
                <td>
                  <div class="p-name-line">
                      <button class="link" @click.stop="openParams(p)"><template v-for="(seg, i) in hlParts(p.name, p.pipelineId)" :key="i"><mark v-if="seg.hl" class="hl">{{ seg.text }}</mark><template v-else>{{ seg.text }}</template></template></button>
                      <span v-for="t in (tagsMap[p.pipelineId] || []).filter(x => x.state === 'active')" :key="t.tag" class="tag" :class="{ tagprod: t.tag === 'prod' }" :title="t.reason || ''">{{ t.tag }}</span>
                      <span v-if="p.envName" class="tag">{{ p.envName }}</span><span v-if="p.denied" class="tag danger">无权限</span>
                    </div>
                  <div class="p-sub"><span class="mono">{{ p.pipelineId }}</span></div>
                </td>
                <td><button class="btn btn-xs" @click.stop="openParams(p)">查看</button></td>
                <td>
                  <template v-if="latest[p.pipelineId]"><div><span class="branch">{{ latest[p.pipelineId].branch || '—' }}</span></div><div class="p-sub">{{ runTime(latest[p.pipelineId]) }}</div></template>
                  <span v-else class="muted">—</span>
                </td>
                <td class="ops">
                  <button class="btn btn-xs btn-primary" :disabled="p.denied" @click.stop="openRun(p)">运行</button>
                  <button class="btn btn-xs" @click.stop="openReleases(p)">发版</button>
                  <button class="btn btn-xs" @click.stop="openTag(p)">标签</button>
                  <button class="btn btn-xs" @click.stop="openRelation(p)">关系<span v-if="relSummary(p.pipelineId)" class="rel-n">{{ relSummary(p.pipelineId) }}</span></button>
                  <button class="star-btn" :class="{ on: favIds.includes(p.pipelineId) }" :title="favIds.includes(p.pipelineId) ? '取消收藏' : '收藏'" @click.stop="toggleFav(p.pipelineId)">{{ favIds.includes(p.pipelineId) ? '★' : '☆' }}</button>
                </td>
              </tr>
            </tbody>
          </table>
          </template>
          <div v-else-if="viewMode === 'group'" class="groups-grid">
            <div v-for="g in groupBlocks" :key="g.name" class="gcard">
              <div class="gc-head">
                <h3>{{ g.name }}</h3><span class="cnt">{{ g.items.length }} 条</span>
                <span class="spacer"></span>
                <button class="btn btn-xs" @click="onNav('group:' + g.name)">筛选</button>
              </div>
              <div v-for="p in g.items" :key="p.pipelineId" class="gc-row" :class="{ selected: selected.includes(p.pipelineId) }" @click="onRowClick(p)">
                <input type="checkbox" :checked="selected.includes(p.pipelineId)" @click.stop @change="toggleOne(p.pipelineId)" />
                <span class="st" :class="statusOf(p.pipelineId).cls"><i></i>{{ statusOf(p.pipelineId).text }}</span>
                <button class="link" @click.stop="openParams(p)">{{ p.name }}</button>
                <span v-if="p.envName" class="tag">{{ p.envName }}</span>
                <span v-for="t in (tagsMap[p.pipelineId] || []).filter(x => x.state === 'active')" :key="t.tag" class="tag" :class="{ tagprod: t.tag === 'prod' }">{{ t.tag }}</span>
                <span class="spacer"></span>
                <span class="p-sub">{{ latest[p.pipelineId]?.branch || '—' }} · {{ latest[p.pipelineId] ? runTime(latest[p.pipelineId]) : '—' }}</span>
                <span class="ops">
                  <button class="btn btn-xs btn-primary" :disabled="p.denied" @click.stop="openRun(p)">运行</button>
                  <button class="btn btn-xs" @click.stop="openTag(p)">标签</button>
                  <button class="btn btn-xs" @click.stop="openRelation(p)">关系</button>
                </span>
              </div>
            </div>
            <div v-if="!groupBlocks.length" class="state">无匹配流水线</div>
          </div>
          <div v-else class="smart-list">
            <div v-for="s in serviceBlocks" :key="s.name" class="smart-row">
              <div class="smart-main"><span class="service-name">{{ s.name }}</span></div>
              <div class="env-cells">
                <button v-for="p in s.items" :key="p.pipelineId" class="env-cell" :class="statusOf(p.pipelineId).cls" @click="openParams(p)">
                  <span class="ec-top"><span class="tag">{{ p.envName || '默认' }}</span> {{ p.name.replace(s.name, '').replace(/^-/, '') }}</span>
                  <span class="ec-st"><i></i>{{ statusOf(p.pipelineId).text }}</span>
                  <span class="ec-br">{{ latest[p.pipelineId]?.branch || '—' }}</span>
                </button>
              </div>
            </div>
            <div v-if="!serviceBlocks.length" class="state">无匹配流水线</div>
          </div>
        </div>
        <footer class="panel-foot">
          <span class="muted">{{ loadingLatest ? '刷新状态…' : '共 ' + filtered.length + ' 条' }}</span>
          <span class="pager"><button class="btn btn-xs" :disabled="page <= 1" @click="goPage(page - 1)">上一页</button><span class="muted">{{ page }} / {{ totalPages }}</span><button class="btn btn-xs" :disabled="page >= totalPages" @click="goPage(page + 1)">下一页</button></span>
        </footer>
      </section>
    </main>
    </div>

    <CommandPalette :open="paletteOpen" :help-open="helpOpen" :commands="paletteCommands" :shortcuts="shortcutGroups" @close="paletteOpen = false" @run="runCommand" @close-help="helpOpen = false" />
    <RelationDrawer :open="relationOpen" :graph="relGraph" :pipeline-id="relationPipe?.pipelineId || 0" :pipeline-name="relationPipe?.name || ''" :loading="relationLoading" @close="relationOpen = false" @select="onRelationSelect" @sync="syncAllRelations" />
    <ExportDialog :open="exportOpen" @close="exportOpen = false" @toast="toast" />
    <ToolWindow
      ref="tool" :open="toolOpen" :tab="toolTab" :height="toolHeight" :maximized="toolMax"
      :cwd="toolCwd" :variables="toolVariables"
      @close="toolOpen = false" @update:tab="toolTab = $event" @update:height="toolHeight = $event"
      @update:maximized="toolMax = $event" @toast="toast" @templates-changed="loadTemplates"
    />
    <UpdateDialog
      :open="updateOpen" :info="updateInfo" :checking="updateChecking" :downloading="updateDownloading"
      :percent="updatePercent" :error="updateError"
      @close="updateOpen = false" @check="checkUpdateManual" @download="downloadUpdate" @open-page="openUpdatePage"
    />

    <div v-if="selected.length" class="sel-bar">
      <span>已选 <b>{{ selected.length }}</b></span>
      <button class="btn btn-sm" :disabled="!selectedActive.length" @click="openAction('stop')">终止</button>
      <button class="btn btn-sm" :disabled="!selected.some(id => latest[id]?.status === 'FAIL')" @click="retryFailedSelected">重试</button>
      <button class="btn btn-sm" :disabled="!allowSkip" :title="allowSkip ? '跳过可执行任务' : '先开启允许跳过'" @click="openAction('skip')">跳过</button>
      <button class="btn btn-sm" @click="openAction('pass')">通过</button>
      <button class="btn btn-sm" @click="openAction('refuse')">拒绝</button>
      <button class="btn btn-sm" :class="{ 'btn-primary': allowSkip }" title="允许跳过任务" @click="toggleAllowSkip">允许跳过</button>
      <button class="btn btn-sm" @click="tagSelected">打标签</button>
      <button class="btn btn-sm btn-ghost" @click="clearSelection">清除</button>
    </div>

    <div v-if="tagOpen" class="overlay" @click.self="closeTag">
      <div class="modal" style="width:min(540px,96vw)">
        <div class="modal-head"><h2>{{ tagPipe?.name }} <span class="muted">标签</span></h2><button class="x-btn" @click="closeTag">✕</button></div>
        <div class="modal-body">
          <div class="tag-list">
            <div v-for="t in tagList" :key="t.tag" class="tag-row">
              <span class="tag" :class="{ tagprod: t.tag === 'prod', suppressed: t.state !== 'active' }">{{ t.tag }}</span>
              <span class="muted">{{ t.source === 'both' ? '自动+手动' : (t.source === 'auto' ? '自动' : '手动') }}<template v-if="t.reason"> · {{ t.reason }}</template></span>
              <span v-if="t.state !== 'active'" class="muted">已取消</span>
              <span class="spacer"></span>
              <button v-if="t.state === 'active'" class="link-btn" @click="removeTag(t.tag)">取消</button>
              <button v-else class="link-btn" @click="restoreTag(t.tag)">恢复</button>
            </div>
            <p v-if="!tagList.length" class="muted">无标签</p>
          </div>
          <div class="field" style="margin-top:12px"><label class="fl">添加标签</label>
            <div class="search"><input v-model="newTag" class="input" placeholder="标签名" @keyup.enter="addTag" /><button class="btn btn-sm" @click="addTag">添加</button></div>
          </div>
          <p v-if="tagError" class="err">{{ tagError }}</p>
        </div>
        <div class="modal-foot"><span class="mf-left">自动：名称生产命名 / env* 参数 = prod</span><button class="btn btn-sm btn-primary" @click="closeTag">关闭</button></div>
      </div>
    </div>

    <div v-if="relOpen" class="overlay" @click.self="closeReleases">
      <div class="modal">
        <div class="modal-head"><h2>{{ relPipe?.name }} <span class="muted">发版记录</span></h2><button class="x-btn" @click="closeReleases">✕</button></div>
        <div class="modal-body">
          <p v-if="relLoading && !releases.length" class="muted">加载中…</p>
          <p v-else-if="relError" class="err">{{ relError }}</p>
          <p v-else-if="!releases.length" class="muted">暂无成功发版</p>
          <table v-else class="rel-tbl">
            <thead><tr><th>日期</th><th>版本</th><th>提交</th><th>运行</th><th>触发</th><th></th></tr></thead>
            <tbody>
              <tr v-for="r in releases" :key="r.runId">
                <td>{{ formatTime(r.startedAt) }}</td>
                <td><span class="branch">{{ r.version || '—' }}</span> <span class="tag">{{ r.refType === 'tag' ? 'Tag' : (r.refType === 'branch' ? '分支' : '—') }}</span></td>
                <td><button class="link-btn mono" title="复制" @click="copyText(r.commitId)">{{ shortSha(r.commitId) }}</button></td>
                <td class="muted">#{{ r.runId }}</td>
                <td class="muted">{{ r.creator || '—' }}</td>
                <td><button class="btn btn-xs" disabled title="P2 · 发版对比">对比</button></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div class="modal-foot">
          <span class="mf-left">仅成功运行 · {{ releases.length }} 条 <span class="p2-note" title="P2：比较当前与上次成功发版的代码变更">· 对比 · P2</span></span>
          <button v-if="relHasMore" class="btn btn-sm" :disabled="relLoading" @click="loadMoreReleases">{{ relLoading ? '加载中…' : '加载更多' }}</button>
          <button class="btn btn-sm btn-primary" @click="closeReleases">关闭</button>
        </div>
      </div>
    </div>

    <div v-if="paramsOpen" class="overlay" @click.self="closeParams">
      <div class="modal">
        <div class="modal-head"><h2>{{ paramsPipe?.name }} <span class="muted">运行参数</span></h2><button class="x-btn" @click="closeParams">✕</button></div>
        <div class="modal-body">
          <p v-if="paramsLoading" class="muted">加载中…</p>
          <p v-else-if="paramsError" class="err">{{ paramsError }}</p>
          <p v-else-if="!paramsData?.hasRun" class="muted">未运行</p>
          <template v-else>
            <p class="run-line"><span class="branch">{{ paramsData.branch || '—' }}</span> {{ runTime(paramsData.run) }}</p>
            <h3 class="sec">用户参数</h3>
            <table class="p-tbl"><tbody>
              <tr v-for="x in userParams" :key="x.key"><td class="k">{{ x.key }}</td><td class="d">{{ x.description || '—' }}</td><td class="v">{{ x.encrypted ? '••••' : x.value }}</td></tr>
              <tr v-if="!userParams.length"><td class="muted" colspan="3">无</td></tr>
            </tbody></table>
            <h3 class="sec">系统变量</h3>
            <table class="p-tbl"><tbody><tr v-for="x in sysParams" :key="x.key"><td class="k">{{ x.key }}</td><td class="d">{{ x.description || '—' }}</td><td class="v">{{ x.encrypted ? '••••' : x.value }}</td></tr></tbody></table>
          </template>
        </div>
        <div class="modal-foot"><button class="btn btn-sm" :disabled="!paramsData?.hasRun" @click="copyParams">复制变量</button><button class="btn btn-sm btn-primary" @click="closeParams">关闭</button></div>
      </div>
    </div>

    <div v-if="runOpen" class="overlay" @click.self="closeRun">
      <div class="modal">
        <div class="modal-head"><h2>{{ runPipe?.name }} <span class="muted">批量运行</span></h2><button class="x-btn" :disabled="runRunning" @click="closeRun">✕</button></div>
        <div class="modal-body">
          <p v-if="runLoading" class="muted">加载中…</p>
          <p v-else-if="runError" class="err">{{ runError }}</p>
          <template v-else-if="detail && !runResults">
            <div class="field"><label class="fl">运行分支 <span class="fk">{{ detail.sources?.[0]?.sign || 'repo' }}</span></label><input v-model="runBranch" class="input" placeholder="master" /></div>
            <div v-for="pm in detail.params" :key="pm.key" class="field">
              <label class="fl">{{ pm.description || pm.key }} <span class="fk">{{ pm.key }}</span></label>
              <div v-if="pm.options?.length" class="chips">
                <button v-for="o in pm.options" :key="o" type="button" class="chip" :class="{ on: (runValues[pm.key] || []).includes(o) }" @click="toggleOpt(pm.key, o)">{{ o }}</button>
                <button type="button" class="link-btn" @click="setAllOpts(pm.key, pm.options)">全选</button>
                <button type="button" class="link-btn" @click="setAllOpts(pm.key, [])">清空</button>
              </div>
              <input v-else-if="pm.encrypted" v-model="runTexts[pm.key]" class="input" type="password" placeholder="密钥" />
              <input v-else v-model="runTexts[pm.key]" class="input" placeholder="值，多个用逗号分隔" />
            </div>
            <p v-if="!detail.params.length" class="muted">无可配置参数</p>
            <div class="field"><label class="fl">备注</label><input v-model="runComment" class="input" placeholder="可选" /></div>
            <label class="chk"><input v-model="runStopOnError" type="checkbox" /> 失败即停</label>
            <p v-if="comboInfo.empty.length" class="warn">请先选择 {{ comboInfo.empty.join('、') }}</p>
            <p v-else class="muted">组合 {{ comboInfo.values.length }} 个{{ comboInfo.values.length > 20 ? '（数量较多）' : '' }}</p>
          </template>
          <template v-else-if="runResults">
            <p class="muted">成功 {{ runResults.filter(x => x.status === 'success').length }} · 失败 {{ runResults.filter(x => x.status === 'failed').length }}</p>
            <div class="tasks"><div v-for="it in runResults" :key="it.idx" class="task" :class="it.status">{{ it.label }}<span>{{ it.message || it.status }}</span></div></div>
          </template>
        </div>
        <div class="modal-foot">
          <template v-if="runResults"><button class="btn btn-sm btn-primary" @click="closeRun">关闭</button></template>
          <template v-else>
            <div class="mf-left">{{ runRunning ? '执行中…' : (comboInfo.values.length ? comboInfo.values.length + ' 个组合' : '') }}</div>
            <button class="btn btn-sm" :disabled="runRunning" @click="closeRun">取消</button>
            <button class="btn btn-sm btn-primary" :disabled="runRunning || runLoading || !comboInfo.values.length || comboInfo.values.length > 500" @click="startBatch">运行 {{ comboInfo.values.length || '' }}</button>
          </template>
        </div>
      </div>
    </div>
    <div v-if="actionOpen" class="overlay" @click.self="closeAction">
      <div class="modal">
        <div class="modal-head"><h2>{{ ACTION_NAMES[actionType] }} {{ actionItems.length }} 项 <span class="muted">影响预览</span></h2><button class="x-btn" :disabled="actionRunning" @click="closeAction">✕</button></div>
        <div class="modal-body">
          <p v-if="actionLoading" class="muted">加载中…</p>
          <p v-else-if="actionError" class="err">{{ actionError }}</p>
          <template v-else-if="actionResult">
            <p class="muted">成功 {{ actionResult.filter(x => x.status === 'success').length }} · 失败 {{ actionResult.filter(x => x.status === 'failed').length }}</p>
            <div class="tasks"><div v-for="it in actionResult" :key="it.idx" class="task" :class="it.status">{{ it.label }}<span>{{ it.message || it.status }}</span></div></div>
          </template>
          <template v-else>
            <p v-if="!actionItems.length" class="muted">无可{{ ACTION_NAMES[actionType] }}任务</p>
            <table v-else class="rel-tbl"><thead><tr><th>流水线</th><th>阶段</th><th>任务</th><th>状态</th><th>等待</th></tr></thead><tbody>
              <tr v-for="(j, i) in actionItems" :key="i"><td>{{ j.pipelineName }}</td><td class="muted">{{ j.stageName }}</td><td>{{ j.jobName }}</td><td class="muted">{{ j.status }}</td><td class="muted">{{ j.waitMs ? Math.round(j.waitMs / 60000) + ' 分钟' : '—' }}</td></tr>
            </tbody></table>
            <label v-if="ACTION_DANGER.includes(actionType)" class="chk danger-chk"><input v-model="actionConfirm" type="checkbox" /> 确认{{ ACTION_NAMES[actionType] }}</label>
            <div class="field" style="margin-top:10px"><label class="fl">备注</label><input v-model="actionComment" class="input" placeholder="可选" /></div>
          </template>
        </div>
        <div class="modal-foot">
          <span class="mf-left">{{ ACTION_DANGER.includes(actionType) ? '危险操作 · 二次确认' : '仅操作可执行任务' }}</span>
          <template v-if="actionResult"><button class="btn btn-sm btn-primary" @click="closeAction">关闭</button></template>
          <template v-else><button class="btn btn-sm" :disabled="actionRunning" @click="closeAction">取消</button><button class="btn btn-sm btn-primary" :disabled="actionRunning || !actionItems.length || (ACTION_DANGER.includes(actionType) && !actionConfirm)" @click="submitAction">{{ ACTION_NAMES[actionType] }}</button></template>
        </div>
      </div>
    </div>

    <div v-if="checkOpen" class="overlay" @click.self="checkOpen = false">
      <div class="modal">
        <div class="modal-head"><h2>提交总结 <span class="muted">Git → 功能报告</span></h2><button class="x-btn" @click="checkOpen = false">✕</button></div>
        <div class="modal-body">
          <p v-if="checkError" class="err">{{ checkError }}</p>
          <div class="field"><label class="fl">项目 <span class="fk">本地仓库</span></label>
            <select v-if="checkCfg?.config?.projects?.length" class="select" :value="checkRepo" @change="checkRepo = ($event.target as HTMLSelectElement).value">
              <option v-for="p in checkCfg.config.projects" :key="p.repoPath" :value="p.repoPath">{{ p.name }}</option>
            </select>
            <input v-model="checkRepo" class="input" placeholder="仓库路径" style="margin-top:6px;" />
          </div>
          <div class="field"><label class="fl">周期</label><div class="chk-row"><input v-model="checkSince" class="input" type="date" /><span class="muted">~</span><input v-model="checkUntil" class="input" type="date" /></div></div>
          <div class="field"><label class="fl">分支 / 目录</label><div class="chk-row"><input v-model="checkBranch" class="input" placeholder="--all" /><input v-model="checkOutput" class="input" placeholder="默认 reports/" /></div></div>
          <label class="chk"><input v-model="checkExcludeMerges" type="checkbox" /> 排除合并提交</label>
          <pre v-if="checkReport?.markdown" class="md-pre">{{ checkReport.markdown }}</pre>
          <p v-else-if="checkReport?.message" class="muted">{{ checkReport.message }}</p>
          <template v-if="checkCfg">
            <h3 class="sec">AI 配置 <span class="muted">{{ checkCfg.hasKey ? 'Key 已保存' : 'Key 未保存' }}</span></h3>
            <div class="chk-row"><input v-model="checkKeyBase" class="input" placeholder="AI BaseURL" /><input v-model="checkCfg.config.ai.apiKeyEnv" class="input" placeholder="Key 环境变量" /></div>
            <div class="chk-row" style="margin-top:8px;"><input v-model="checkCfg.config.ai.model" class="input" placeholder="模型" /><input v-model="checkKey" class="input" type="password" placeholder="AI Key（存凭据管理器）" /></div>
            <div class="chk-row" style="margin-top:8px;">
              <button class="btn btn-sm" @click="saveCheckKey">保存 Key</button>
              <button class="btn btn-sm" :disabled="!checkCfg.hasKey" @click="clearCheckKeyAndRefresh">清除 Key</button>
              <button class="btn btn-sm" @click="saveCheckCfg">保存配置</button>
              <button class="btn btn-sm" @click="importCheckConfig">导入配置</button>
            </div>
          </template>
          <div v-if="checkReports.length" class="sec"><span class="muted">最近报告 · {{ checkReports.length }}</span><div class="chips"><button v-for="r in checkReports.slice(0, 5)" :key="r.path" class="chip" @click="openCheckDir">{{ r.name }}</button></div></div>
        </div>
        <div class="modal-foot">
          <span class="mf-left">{{ checkReport ? '已保存 ' + checkReport.path : '仅用本地仓库与 AI 端点' }}</span>
          <button class="btn btn-sm" @click="openCheckDir">打开目录</button>
          <button class="btn btn-sm btn-primary" :disabled="checkRunning || !checkRepo.trim()" @click="generateCheck">{{ checkRunning ? '生成中…' : '生成' }}</button>
        </div>
      </div>
    </div>
    <div id="cv-toast" class="toast"></div>
  </div>
</template>

<style scoped>
.console{height:100%;display:flex;flex-direction:column;background:var(--bg);}
.topbar{flex-shrink:0;display:flex;align-items:center;justify-content:space-between;gap:16px;padding:9px 20px;border-bottom:1px solid var(--border);background:#fff;}
.brand{display:flex;align-items:center;gap:9px;}
.logo{width:28px;height:28px;display:block;}
.brand-text{display:flex;align-items:baseline;gap:7px;}
.brand-text strong{font-size:15.5px;letter-spacing:.02em;color:#111827;}
.brand-text span{font-size:10px;letter-spacing:.1em;color:var(--muted);font-weight:600;}
.topbar-right{display:flex;align-items:center;gap:8px;}
.version-btn{font-size:11.5px;color:var(--muted);}
.upd-dot{color:var(--accent);font-weight:600;}
.org-picker{display:flex;align-items:center;gap:6px;}
.org-label{font-size:12px;color:var(--muted);}
.content{flex:1;min-height:0;display:flex;flex-direction:column;gap:10px;padding:16px 20px 78px;overflow:hidden;}
.panel{flex:1;min-height:0;display:flex;flex-direction:column;background:var(--panel);border:1px solid var(--border);border-radius:6px;overflow:hidden;box-shadow:0 1px 2px rgba(15,23,42,.03);}
.panel-head{flex-shrink:0;display:flex;align-items:center;justify-content:space-between;gap:12px;padding:12px 16px;border-bottom:1px solid var(--border);}
.panel-title{margin:0;font-size:15px;color:#111827;display:flex;align-items:center;gap:8px;}
.cnt{font-size:11.5px;font-weight:400;color:var(--muted);background:#eef1f6;padding:1px 8px;border-radius:3px;}
.search{display:flex;gap:6px;}
.table-wrap{flex:1;min-height:0;overflow:auto;}
.table{width:100%;border-collapse:collapse;}
.table th{position:sticky;top:0;z-index:1;background:#f7f9fc;text-align:left;font-size:11.5px;color:var(--muted);font-weight:600;padding:8px 12px;border-bottom:1px solid var(--border);}
.table td{padding:8px 12px;border-bottom:1px solid #eef1f6;font-size:12.5px;vertical-align:middle;}
.table tbody tr{cursor:pointer;}
.table tbody tr:hover{background:#f6f9fe;}
.table tbody tr.selected{background:#eaf2ff;}
.ck{width:40px;text-align:center;}
.state{text-align:center;color:var(--muted);padding:42px 12px !important;}
.p-name-line{display:flex;align-items:center;gap:6px;flex-wrap:wrap;}
.link{background:none;border:none;padding:0;color:#111827;font-size:13px;font-weight:600;cursor:pointer;}
.link:hover{color:var(--accent);text-decoration:none;}
.tag{font-size:11px;padding:0 6px;line-height:17px;border-radius:3px;border:1px solid var(--border-2);color:var(--text-dim);background:#f7f9fc;}
.tag.danger{color:#b42318;border-color:#f3c4c0;background:#fef2f2;}
.p-sub{margin-top:3px;font-size:11.5px;color:var(--muted);}
.mono{font-family:"Cascadia Code",Consolas,monospace;}
.st{display:inline-flex;align-items:center;gap:6px;font-size:12px;font-weight:500;white-space:nowrap;}
.st i{width:7px;height:7px;border-radius:50%;display:inline-block;background:#9aa5b6;}
.st.ok{color:var(--green);} .st.ok i{background:var(--green);}
.st.fail{color:var(--red);} .st.fail i{background:var(--red);}
.st.run{color:var(--accent);} .st.run i{background:var(--accent);}
.st.wait{color:var(--amber);} .st.wait i{background:var(--amber);}
.st.none,.st.off{color:var(--muted);}
.branch{font-family:"Cascadia Code",Consolas,monospace;font-size:11.5px;color:#1558b0;background:#eef5ff;border:1px solid #dbe9fd;padding:0 5px;border-radius:3px;}
.muted{color:var(--muted);}
.panel-foot{flex-shrink:0;display:flex;align-items:center;justify-content:space-between;padding:8px 16px;border-top:1px solid var(--border);background:#fafbfc;font-size:12.5px;color:var(--text-dim);}
.pager{display:flex;align-items:center;gap:8px;}
.alert-error{display:flex;align-items:center;justify-content:space-between;gap:10px;background:#fff5f4;border:1px solid #f3c4c0;color:#b42318;border-radius:4px;padding:8px 11px;font-size:12.5px;}
.sel-bar{position:fixed;left:50%;bottom:18px;transform:translateX(-50%);z-index:20;display:flex;align-items:center;gap:8px;background:#fff;border:1px solid #a9cbf7;box-shadow:0 6px 22px rgba(15,23,42,.12);border-radius:6px;padding:7px 12px;font-size:12.5px;color:var(--text-dim);}
.sel-bar b{color:var(--accent);}
.sec{margin:12px 0 6px;font-size:12px;color:var(--muted);font-weight:600;}
.sec:first-of-type{margin-top:8px;}
.run-line{margin:0 0 8px;font-size:12.5px;color:var(--text-dim);display:flex;align-items:center;gap:6px;}
.p-tbl{width:100%;border-collapse:collapse;background:#fff;border:1px solid var(--border);border-radius:4px;overflow:hidden;}
.p-tbl td{padding:6px 10px;border-bottom:1px solid #eef1f6;font-size:12.5px;}
.p-tbl tr:last-child td{border-bottom:none;}
.p-tbl .k{font-family:"Cascadia Code",Consolas,monospace;color:#1558b0;width:36%;}
.p-tbl .d{color:var(--muted);width:28%;}
.p-tbl .v{font-family:"Cascadia Code",Consolas,monospace;word-break:break-all;}
.field{margin-bottom:12px;}
.fl{display:flex;align-items:center;gap:7px;font-size:12.5px;color:var(--text-dim);font-weight:600;margin-bottom:5px;}
.fk{font-family:"Cascadia Code",Consolas,monospace;font-weight:400;font-size:11px;color:var(--muted);background:#f1f4f8;padding:1px 5px;border-radius:3px;}
.chips{display:flex;gap:6px;flex-wrap:wrap;align-items:center;}
.chip{border:1px solid var(--border-2);background:#fff;color:var(--text-dim);border-radius:4px;padding:3px 10px;font-size:12px;cursor:pointer;}
.chip:hover{border-color:var(--accent);color:var(--accent);}
.chip.on{background:#eaf2ff;border-color:#a9cbf7;color:var(--accent);}
.link-btn{background:none;border:none;color:var(--accent);font-size:12px;cursor:pointer;padding:0 2px;}
.chk{display:inline-flex;align-items:center;gap:7px;font-size:12.5px;color:var(--text-dim);cursor:pointer;}
.warn{color:var(--amber);font-size:12.5px;}
.err{color:var(--red);font-size:12.5px;}
.tasks{display:flex;flex-direction:column;gap:5px;margin-top:8px;}
.task{display:flex;justify-content:space-between;gap:10px;padding:6px 9px;border:1px solid var(--border);border-radius:4px;background:#fafbfd;font-size:12.5px;color:var(--text-dim);}
.task.success{border-color:#b7e4c7;background:#f4fcf6;color:var(--green);}
.task.failed{border-color:#f3c4c0;background:#fff8f7;color:var(--red);}
.task.skipped{opacity:.6;}
.tag-bar{display:flex;gap:6px;flex-wrap:wrap;align-items:center;padding:8px 16px;border-bottom:1px solid var(--border);}
.chip .n{opacity:.7;margin-left:2px;}
.chip.prodchip.on{background:#fef2f2;border-color:#f3c4c0;color:#b42318;}
.tagprod{background:#fef2f2;border-color:#f3c4c0;color:#b42318;font-weight:600;}
.tag.suppressed{opacity:.5;text-decoration:line-through;}
.tag-list{display:flex;flex-direction:column;gap:5px;}
.tag-row{display:flex;align-items:center;gap:8px;padding:6px 9px;border:1px solid var(--border);border-radius:4px;font-size:12.5px;}
.tag-row .spacer{flex:1;}
.ops{white-space:nowrap;}
.ops .btn{margin-right:4px;}
.ops .btn:last-child{margin-right:0;}
.ops .btn-primary{background:#eaf2ff;border-color:#b9d5fb;color:var(--accent);}
.ops .btn-primary:hover:not(:disabled){background:#d9eaff;border-color:var(--accent);color:var(--accent);}
.rel-tbl{width:100%;border-collapse:collapse;}
.rel-tbl th{text-align:left;font-size:11.5px;color:var(--muted);font-weight:600;padding:6px 8px;border-bottom:1px solid var(--border);}
.rel-tbl td{padding:7px 8px;border-bottom:1px solid #eef1f6;font-size:12.5px;}
.p2-note{color:var(--muted);margin-left:4px;}
.toast{position:fixed;right:20px;bottom:20px;z-index:90;background:#fff;border:1px solid var(--border-2);color:var(--text);border-radius:4px;padding:8px 13px;font-size:12.5px;box-shadow:0 6px 20px rgba(15,23,42,.12);opacity:0;pointer-events:none;transition:opacity .15s;}
.toast.show{opacity:1;}
.search-info{display:flex;align-items:center;gap:12px;padding:6px 16px;font-size:12px;border-bottom:1px solid var(--border);}
.search-info .err{color:var(--red);}
.search-info .chk{margin-left:auto;}
mark.hl{background:#fff0c2;color:#8a5600;border-radius:2px;padding:0 1px;}
.chk-row{display:flex;align-items:center;gap:8px;}
.chk-row .input{flex:1;min-width:0;}
.md-pre{white-space:pre-wrap;font:12px/1.65 "Cascadia Code",Consolas,monospace;background:#fafbfd;border:1px solid var(--border);border-radius:4px;padding:10px;margin:12px 0 0;max-height:300px;overflow:auto;color:var(--text-dim);}
.danger-chk{color:var(--red);margin-top:12px;}

/* ---------- 侧栏 / 菜单 / 工具栏 / 多视图 ---------- */
.workspace{flex:1;min-height:0;display:flex;}
.menubar{flex-shrink:0;height:30px;display:flex;align-items:center;gap:1px;padding:0 12px;border-bottom:1px solid var(--border);background:#fff;position:relative;z-index:40;}
.menu-root{position:relative;}
.menu-title{border:none;background:none;color:var(--text-dim);padding:4px 9px;border-radius:3px;cursor:pointer;font-size:12px;font-family:inherit;}
.menu-title:hover,.menu-title.open{background:#eaf2ff;color:var(--accent);}
.menu-drop{position:absolute;top:calc(100% + 2px);left:0;min-width:210px;background:#fff;border:1px solid var(--border-2);border-radius:4px;box-shadow:0 8px 24px rgba(15,23,42,.14);padding:4px;z-index:80;}
.menu-item{display:flex;align-items:center;gap:6px;width:100%;padding:5px 9px;border:none;background:none;color:var(--text-dim);font-size:12.5px;border-radius:3px;cursor:pointer;text-align:left;white-space:nowrap;font-family:inherit;}
.menu-item:hover{background:#eaf2ff;color:var(--accent);}
.mi-label{flex:1;}
.mi-hint{color:var(--muted);font-size:11px;margin-left:16px;}
.toolbar{display:flex;align-items:center;gap:8px;flex-wrap:wrap;padding:7px 12px;background:#fff;border-bottom:1px solid var(--border);}
.seg{display:inline-flex;margin-left:auto;background:#f3f5f9;border:1px solid var(--border);border-radius:4px;padding:2px;gap:2px;}
.seg button{border:none;background:none;color:var(--muted);font-size:12px;padding:3px 10px;border-radius:3px;cursor:pointer;font-family:inherit;}
.seg button.on{background:#fff;color:var(--accent);font-weight:600;box-shadow:0 1px 2px rgba(15,23,42,.08);}
.star-btn{border:none;background:none;color:#cbd5e1;font-size:14px;cursor:pointer;padding:0 3px;margin-left:4px;}
.star-btn.on{color:#d97706;}
.spacer{flex:1;}
.groups-grid{display:grid;gap:8px;padding:10px 12px;}
.gcard{background:#fff;border:1px solid var(--border);border-radius:6px;overflow:hidden;}
.gc-head{display:flex;align-items:center;gap:8px;padding:8px 12px;background:#f8fafc;border-bottom:1px solid var(--border);}
.gc-head h3{margin:0;font-size:13px;font-weight:650;color:#111827;}
.gc-row{display:flex;align-items:center;gap:8px;padding:7px 12px;border-bottom:1px solid #eef1f6;cursor:pointer;flex-wrap:wrap;}
.gc-row:last-child{border-bottom:none;}
.gc-row:hover{background:#f6f9fe;}
.gc-row.selected{background:#eaf2ff;box-shadow:inset 2px 0 0 var(--accent);}
.gc-row .link{font-size:12.5px;min-width:180px;}
.smart-list{display:flex;flex-direction:column;gap:8px;padding:10px 12px;}
.smart-row{display:flex;align-items:center;gap:14px;background:#fff;border:1px solid var(--border);border-radius:6px;padding:10px 12px;flex-wrap:wrap;}
.smart-main{min-width:150px;}
.service-name{font-size:13.5px;font-weight:650;color:#111827;}
.env-cells{display:flex;gap:8px;flex-wrap:wrap;flex:1;}
.env-cell{display:flex;flex-direction:column;gap:3px;min-width:130px;background:#fff;border:1px solid var(--border);border-radius:5px;padding:6px 9px;cursor:pointer;text-align:left;font-family:inherit;}
.env-cell:hover{border-color:var(--accent);}
.env-cell .ec-top{display:flex;align-items:center;gap:6px;font-size:11px;color:var(--muted);}
.env-cell .ec-st{font-size:12.5px;font-weight:600;display:flex;align-items:center;gap:6px;}
.env-cell .ec-st i{width:7px;height:7px;border-radius:50%;background:#9aa5b6;display:inline-block;}
.env-cell .ec-br{font-size:11px;color:var(--muted);font-family:"Cascadia Code",Consolas,monospace;}
.env-cell.ok{border-left:3px solid var(--green);} .env-cell.ok .ec-st{color:var(--green);} .env-cell.ok .ec-st i{background:var(--green);}
.env-cell.fail{border-left:3px solid var(--red);background:#fffafa;} .env-cell.fail .ec-st{color:var(--red);} .env-cell.fail .ec-st i{background:var(--red);}
.env-cell.run{border-left:3px solid var(--accent);} .env-cell.run .ec-st{color:var(--accent);} .env-cell.run .ec-st i{background:var(--accent);}
.env-cell.wait{border-left:3px solid var(--amber);} .env-cell.wait .ec-st{color:var(--amber);} .env-cell.wait .ec-st i{background:var(--amber);}
.domain-seg{margin-left:0;}
.rel-n{font-size:10px;color:var(--accent);margin-left:4px;}
</style>
