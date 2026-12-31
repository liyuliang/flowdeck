<script lang="ts" setup>
import { computed } from 'vue'
import type { main } from '../../wailsjs/go/models'

const props = defineProps<{
  open: boolean
  graph: main.RelationGraph | null
  pipelineId: number
  pipelineName: string
  loading: boolean
}>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'select', id: number): void; (e: 'sync'): void }>()

const nameOf = (id: number) => (props.graph?.nodes || []).find(n => n.pipelineId === id)?.name || String(id)
const upstream = computed(() => (props.graph?.edges || []).filter(e => e.to === props.pipelineId))
const downstream = computed(() => (props.graph?.edges || []).filter(e => e.from === props.pipelineId))
const inCycle = computed(() => (props.graph?.nodes || []).some(n => n.pipelineId === props.pipelineId && n.cycle))
</script>

<template>
  <div v-if="props.open" class="drawer-wrap">
    <div class="drawer-scrim" @click="emit('close')"></div>
    <aside class="drawer">
      <div class="modal-head">
        <h2>调用关系 <span class="muted">{{ props.pipelineName }}</span></h2>
        <button class="x-btn" @click="emit('close')">✕</button>
      </div>
      <div class="modal-body">
        <div class="drawer-tools">
          <button class="btn btn-sm" :disabled="props.loading" @click="emit('sync')">{{ props.loading ? '同步中…' : '同步关系' }}</button>
          <span v-if="inCycle" class="tag cycle">存在环</span>
        </div>
        <p v-if="props.loading && !props.graph" class="muted">加载中…</p>
        <template v-else>
          <h3 class="sec">上游 {{ upstream.length }}</h3>
          <div v-if="!upstream.length" class="muted">无</div>
          <button v-for="(e, i) in upstream" :key="'u' + i" class="rel-item" @click="emit('select', e.from)">
            <span class="rel-main">{{ nameOf(e.from) }}</span><span class="rel-type">{{ e.type }}</span>
          </button>
          <h3 class="sec">下游 {{ downstream.length }}</h3>
          <div v-if="!downstream.length" class="muted">无</div>
          <button v-for="(e, i) in downstream" :key="'d' + i" class="rel-item" @click="emit('select', e.to)">
            <span class="rel-main">{{ nameOf(e.to) }}</span><span class="rel-type">{{ e.type }}</span>
          </button>
          <h3 v-if="props.graph?.cycles?.length" class="sec">环检测 {{ props.graph.cycles.length }}</h3>
          <div v-for="(cyc, i) in (props.graph?.cycles || []).slice(0, 5)" :key="'c' + i" class="cycle-path">
            {{ cyc.map(nameOf).join(' → ') }}
          </div>
        </template>
      </div>
      <div class="modal-foot"><span class="mf-left">来自流水线配置与运行来源</span><button class="btn btn-sm btn-primary" @click="emit('close')">关闭</button></div>
    </aside>
  </div>
</template>

<style scoped>
.drawer-wrap{position:fixed;inset:0;z-index:55;display:flex;justify-content:flex-end;}
.drawer-scrim{position:absolute;inset:0;background:rgba(15,23,42,.28);}
.drawer{position:relative;width:min(440px,94vw);height:100%;background:#fff;border-left:1px solid var(--border-2);box-shadow:-8px 0 28px rgba(15,23,42,.12);display:flex;flex-direction:column;}
.drawer-tools{display:flex;align-items:center;gap:8px;margin-bottom:6px;}
.sec{margin:12px 0 6px;font-size:12px;color:var(--muted);font-weight:600;}
.rel-item{display:flex;align-items:center;gap:8px;width:100%;padding:7px 9px;border:1px solid var(--border);border-radius:4px;background:#fafbfd;margin-bottom:5px;cursor:pointer;text-align:left;font-family:inherit;font-size:12.5px;color:var(--text);}
.rel-item:hover{border-color:#9dc0f0;background:#f5f9ff;}
.rel-main{flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}
.rel-type{font-size:10.5px;border:1px solid var(--border-2);border-radius:3px;padding:0 5px;line-height:17px;color:var(--muted);background:#fff;}
.tag.cycle{color:#b42318;border-color:#f3c4c0;background:#fef2f2;}
.cycle-path{font-size:11.5px;color:var(--red);background:#fff8f7;border:1px solid #f3c4c0;border-radius:4px;padding:6px 8px;margin-bottom:5px;word-break:break-all;}
</style>
