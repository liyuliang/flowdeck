<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue'
import {
  GetRepositoryDetail, ListNamespaceTree, ListRepositories, ListRepositoryRefs,
  RepoWebViewURL, SyncRepositories, ToggleRepositoryFavorite,
} from '../../wailsjs/go/main/App'
import type { main, store, yunxiao } from '../../wailsjs/go/models'
import { errText, formatTime } from '../utils'

const emit = defineEmits<{ (e: 'open-pipeline', id: number): void; (e: 'toast', msg: string): void }>()

const keyword = ref('')
const nav = ref('active')
const groupId = ref(0)
const sort = ref('activity')
const repos = ref<store.RepositoryRecord[]>([])
const counts = ref<Record<string, number>>({})
const relCounts = ref<Record<string, number>>({})
const tree = ref<main.NamespaceNode[]>([])
const loading = ref(false)
const syncing = ref(false)
const error = ref('')
const detail = ref<main.RepoDetailView | null>(null)
const detailLoading = ref(false)
const refs = ref<yunxiao.Ref[]>([])
const refKind = ref('branches')

const ACCESS: Record<number, string> = { 40: '管理员', 30: '开发者', 20: '浏览者' }
const QUICK = [
  { id: 'active', label: '全部' },
  { id: 'mine', label: '我参与的' },
  { id: 'fav', label: '收藏' },
  { id: 'archived', label: '归档' },
]
const flatTree = computed(() => {
  const out: { node: main.NamespaceNode; depth: number }[] = []
  const walk = (list: main.NamespaceNode[], depth: number) => {
    list.forEach(n => { out.push({ node: n, depth }); walk(n.children || [], depth + 1) })
  }
  walk(tree.value, 0)
  return out
})

async function loadAll() {
  loading.value = true; error.value = ''
  try {
    const res = await ListRepositories({
      keyword: keyword.value.trim(), nav: nav.value, groupId: groupId.value, sort: sort.value,
    } as main.RepoFilter)
    repos.value = res.items || []
    counts.value = res.counts || {}
    const rc: Record<string, number> = {}
    Object.keys(res.relCounts || {}).forEach(k => { rc[k] = (res.relCounts as Record<string, number>)[k] })
    relCounts.value = rc
    tree.value = (await ListNamespaceTree()) || []
  } catch (e) { error.value = errText(e) } finally { loading.value = false }
}
async function doSync() {
  if (syncing.value) return
  syncing.value = true; error.value = ''
  try {
    const res = await SyncRepositories()
    emit('toast', '已同步 ' + res.repositories + ' 个代码仓')
    await loadAll()
  } catch (e) { error.value = errText(e) } finally { syncing.value = false }
}
function selectNav(id: string) { nav.value = id; groupId.value = 0; detail.value = null; void loadAll() }
function selectGroup(id: number) { groupId.value = groupId.value === id ? 0 : id; nav.value = 'active'; detail.value = null; void loadAll() }
async function toggleFav(r: store.RepositoryRecord) {
  try { await ToggleRepositoryFavorite(r.repoId, !r.fav); await loadAll() }
  catch (e) { error.value = errText(e) }
}
async function openDetail(r: store.RepositoryRecord) {
  detailLoading.value = true; error.value = ''
  try {
    detail.value = await GetRepositoryDetail(r.repoId)
    refs.value = []
    await loadRefs()
  } catch (e) { error.value = errText(e) } finally { detailLoading.value = false }
}
async function loadRefs() {
  if (!detail.value) return
  try { refs.value = (await ListRepositoryRefs(detail.value.repo.repoId, refKind.value, '')) || [] }
  catch { refs.value = [] }
}
async function openWeb(r: store.RepositoryRecord) {
  try {
    const u = await RepoWebViewURL(r.repoId)
    if (u) window.open(u, '_blank')
  } catch (e) { error.value = errText(e) }
}
onMounted(loadAll)
</script>

<template>
  <div class="repos-layout">
    <aside class="repo-sidebar">
      <div class="nav-sec-title">代码组</div>
      <button class="tree-item" :class="{ on: !groupId }" @click="selectGroup(0)">全部代码组</button>
      <button v-for="n in flatTree" :key="n.node.groupId" class="tree-item" :class="{ on: groupId === n.node.groupId }"
        :style="{ paddingLeft: (10 + n.depth * 14) + 'px' }" @click="selectGroup(n.node.groupId)">
        <span class="tree-label">{{ n.node.name }}</span><span class="tree-count">{{ n.node.count }}</span>
      </button>
    </aside>
    <section v-if="detail" class="repo-detail">
      <header class="repo-hero">
        <div class="hd-row">
          <button class="btn btn-sm" @click="detail = null">← 返回</button>
          <h2>{{ detail.repo.name }}</h2>
          <span class="tag">{{ ACCESS[detail.repo.accessLevel] || '仓库' }}</span>
          <span v-if="detail.repo.archived" class="tag">已归档</span>
          <span class="spacer"></span>
          <button class="btn btn-sm" @click="openWeb(detail.repo)">网页</button>
        </div>
        <div class="hd-path">{{ detail.repo.path }}</div>
        <div class="hd-meta"><span>最近活跃 {{ detail.repo.lastActivityAt ? formatTime(detail.repo.lastActivityAt) : '—' }}</span><span>关联流水线 {{ detail.pipelines.length }}</span></div>
      </header>
      <h3 class="sec-title">关联流水线</h3>
      <div class="panel">
        <table class="table">
          <thead><tr><th>流水线</th><th>关联方式</th><th>代码源</th><th>分支</th><th style="width:90px">操作</th></tr></thead>
          <tbody>
            <tr v-if="!detail.pipelines.length"><td colspan="5" class="state">无关联流水线</td></tr>
            <tr v-for="p in detail.pipelines" :key="p.pipelineId + p.relationType">
              <td><button class="link" @click="emit('open-pipeline', p.pipelineId)">{{ p.name || p.pipelineId }}</button></td>
              <td><span class="tag">{{ p.relationType }}</span></td>
              <td class="muted">{{ p.sign || '—' }}</td>
              <td class="muted">{{ p.branch || '—' }}</td>
              <td><button class="btn btn-xs btn-primary" @click="emit('open-pipeline', p.pipelineId)">运行</button></td>
            </tr>
          </tbody>
        </table>
      </div>
      <h3 class="sec-title">分支 / Tag</h3>
      <div class="chips">
        <button class="chip" :class="{ on: refKind === 'branches' }" @click="refKind = 'branches'; loadRefs()">分支</button>
        <button class="chip" :class="{ on: refKind === 'tags' }" @click="refKind = 'tags'; loadRefs()">Tag</button>
      </div>
      <div class="chips ref-list"><span v-if="!refs.length" class="muted">无</span><span v-for="r in refs" :key="r.name" class="tag">{{ r.name }}</span></div>
    </section>
    <main v-else class="repo-main">
      <div class="repo-head">
        <div><h2 class="panel-title">代码仓 <span class="cnt">{{ repos.length }}</span></h2></div>
        <div class="head-ops">
          <input v-model="keyword" class="input" placeholder="搜索代码仓" @keyup.enter="loadAll" />
          <select v-model="sort" class="select" @change="loadAll"><option value="activity">按活跃</option><option value="name">按名称</option></select>
          <button class="btn btn-sm" :disabled="syncing" @click="doSync">{{ syncing ? '同步中…' : '同步' }}</button>
          <button class="btn btn-sm btn-ghost" @click="loadAll">刷新</button>
        </div>
      </div>
      <p v-if="error" class="err">{{ error }}</p>
      <div class="chips filter-bar">
        <button v-for="q in QUICK" :key="q.id" class="chip" :class="{ on: nav === q.id && !groupId }"
          @click="selectNav(q.id)">{{ q.label }} <span class="n">{{ counts[q.id] ?? 0 }}</span></button>
        <span v-if="groupId" class="muted">已选代码组</span>
      </div>
      <div class="repo-list">
        <div v-if="loading && !repos.length" class="state">加载中…</div>
        <div v-else-if="!repos.length" class="state">{{ counts.all ? '无匹配代码仓' : '点击「同步」拉取代码仓' }}</div>
        <div v-for="r in repos" :key="r.repoId" class="repo-card">
          <div class="rc-main">
            <div class="rc-title">
              <button class="link" @click="openDetail(r)">{{ r.name }}</button>
              <span class="tag" :class="{ prodchip: r.accessLevel >= 40 }">{{ ACCESS[r.accessLevel] || '仓库' }}</span>
              <span v-if="r.archived" class="tag">已归档</span>
            </div>
            <div class="rc-path">{{ r.path }}</div>
          </div>
          <div class="rc-side">
            <div class="rc-stat"><small>关联</small><b>{{ relCounts[r.repoId] || 0 }}</b></div>
            <div class="rc-stat"><small>活跃</small><b>{{ r.lastActivityAt ? formatTime(r.lastActivityAt) : '—' }}</b></div>
            <button class="btn btn-xs" @click="openDetail(r)">关联流水线</button>
            <button class="star-btn" :class="{ on: r.fav }" @click="toggleFav(r)">{{ r.fav ? '★' : '☆' }}</button>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<style scoped>
.repos-layout{flex:1;min-height:0;display:flex;}
.repo-sidebar{width:196px;flex-shrink:0;border-right:1px solid var(--border);background:#fff;padding:10px 8px;overflow:auto;}
.nav-sec-title{font-size:11px;font-weight:600;color:var(--muted);padding:6px 10px;}
.tree-item{display:flex;align-items:center;gap:6px;width:100%;border:none;background:none;color:var(--text-dim);font-size:12px;padding:6px 10px;border-radius:4px;cursor:pointer;text-align:left;font-family:inherit;}
.tree-item:hover{background:#f3f6fa;color:var(--text);}
.tree-item.on{background:#eaf2ff;color:var(--accent);font-weight:600;}
.tree-label{flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}
.tree-count{font-size:11px;color:var(--muted);}
.repo-main,.repo-detail{flex:1;min-width:0;overflow:auto;padding:14px 18px 24px;background:var(--bg);}
.repo-head{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;margin-bottom:10px;}
.panel-title{margin:0;font-size:16px;color:#111827;display:flex;align-items:center;gap:8px;}
.cnt{font-size:11.5px;font-weight:400;color:var(--muted);background:#eef1f6;padding:1px 8px;border-radius:3px;}
.head-ops{display:flex;align-items:center;gap:6px;flex-wrap:wrap;}
.select{min-width:100px;}
.filter-bar{margin-bottom:10px;}
.repo-list{display:flex;flex-direction:column;gap:8px;}
.repo-card{display:flex;align-items:center;gap:14px;background:#fff;border:1px solid var(--border);border-radius:6px;padding:10px 13px;flex-wrap:wrap;}
.rc-main{flex:1;min-width:220px;}
.rc-title{display:flex;align-items:center;gap:6px;flex-wrap:wrap;}
.link{background:none;border:none;padding:0;color:#111827;font-size:13px;font-weight:600;cursor:pointer;font-family:inherit;}
.link:hover{color:var(--accent);}
.rc-path{font-size:11.5px;color:var(--muted);font-family:"Cascadia Code",Consolas,monospace;margin-top:3px;}
.rc-side{display:flex;align-items:center;gap:12px;}
.rc-stat{display:flex;flex-direction:column;gap:2px;font-size:11px;color:var(--muted);min-width:54px;}
.rc-stat b{font-size:12px;color:var(--text-dim);font-weight:600;}
.star-btn{border:none;background:none;color:#cbd5e1;font-size:15px;cursor:pointer;}
.star-btn.on{color:#d97706;}
.state{text-align:center;color:var(--muted);padding:38px 12px;font-size:13px;}
.err{color:var(--red);font-size:12.5px;margin:0 0 8px;}
.tag{font-size:11px;padding:0 6px;line-height:17px;border-radius:3px;border:1px solid var(--border-2);color:var(--text-dim);background:#f7f9fc;}
.tag.prodchip{color:#a16207;border-color:#f2dca8;background:#fffbeb;}
.repo-hero{background:#fff;border:1px solid var(--border);border-radius:6px;padding:13px 15px;margin-bottom:14px;}
.hd-row{display:flex;align-items:center;gap:8px;flex-wrap:wrap;}
.hd-row h2{margin:0;font-size:17px;color:#111827;}
.spacer{flex:1;}
.hd-path{font-size:11.5px;color:var(--muted);font-family:"Cascadia Code",Consolas,monospace;margin-top:7px;}
.hd-meta{display:flex;gap:16px;font-size:12px;color:var(--text-dim);margin-top:7px;}
.sec-title{margin:14px 0 8px;font-size:13px;color:#111827;font-weight:650;}
.panel{background:#fff;border:1px solid var(--border);border-radius:6px;overflow:hidden;}
.table{width:100%;border-collapse:collapse;}
.table th{text-align:left;font-size:11.5px;color:var(--muted);font-weight:600;padding:8px 12px;background:#f7f9fc;border-bottom:1px solid var(--border);}
.table td{padding:8px 12px;border-bottom:1px solid #eef1f6;font-size:12.5px;}
.ref-list{margin-top:8px;}
</style>
