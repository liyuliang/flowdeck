<script lang="ts" setup>
interface TagSummary { tag: string; count: number }
const props = defineProps<{
  nav: string
  tag: string
  counts: { all: number; fav: number; recent: number; waiting: number; groups: Record<string, number> }
  tags: TagSummary[]
}>()
const emit = defineEmits<{ (e: 'nav', value: string): void; (e: 'tag', value: string): void }>()
const groupNames = () => Object.keys(props.counts.groups).sort()
</script>

<template>
  <aside class="sidebar">
    <div class="nav-sec">
      <div class="nav-sec-title">流水线</div>
      <button class="nav-item" :class="{ active: props.nav === 'all' }" @click="emit('nav', 'all')">
        <span class="ni-ico">☰</span><span class="ni-label">全部</span><span class="ni-count">{{ props.counts.all }}</span>
      </button>
      <button class="nav-item" :class="{ active: props.nav === 'fav' }" @click="emit('nav', 'fav')">
        <span class="ni-ico">★</span><span class="ni-label">收藏</span><span class="ni-count">{{ props.counts.fav }}</span>
      </button>
      <button class="nav-item" :class="{ active: props.nav === 'recent' }" @click="emit('nav', 'recent')">
        <span class="ni-ico">◷</span><span class="ni-label">最近</span><span class="ni-count">{{ props.counts.recent }}</span>
      </button>
      <button class="nav-item" :class="{ active: props.nav === 'waiting' }" @click="emit('nav', 'waiting')">
        <span class="ni-ico">◔</span><span class="ni-label">待审批</span><span v-if="props.counts.waiting" class="ni-badge">{{ props.counts.waiting }}</span>
      </button>
    </div>

    <div v-if="groupNames().length" class="nav-sec">
      <div class="nav-sec-title">分组</div>
      <button v-for="g in groupNames()" :key="g" class="nav-item" :class="{ active: props.nav === 'group' && props.tag === g }" @click="emit('nav', 'group:' + g)">
        <span class="sub-dot"></span><span class="ni-label" :title="g">{{ g }}</span><span class="ni-count">{{ props.counts.groups[g] }}</span>
      </button>
    </div>

    <div v-if="props.tags.length" class="nav-sec">
      <div class="nav-sec-title">标签</div>
      <button v-for="t in props.tags" :key="t.tag" class="nav-item" :class="{ active: props.nav === 'tag' && props.tag === t.tag }" @click="emit('nav', 'tag:' + t.tag)">
        <span class="sub-dot"></span><span class="ni-label">{{ t.tag }}</span><span class="ni-count">{{ t.count }}</span>
      </button>
    </div>
  </aside>
</template>

<style scoped>
.sidebar{width:208px;flex-shrink:0;border-right:1px solid var(--border);background:#fff;overflow:auto;padding:10px 8px 24px;}
.nav-sec{margin-bottom:12px;}
.nav-sec-title{font-size:11px;font-weight:600;color:var(--muted);padding:7px 10px 5px;}
.nav-item{display:flex;align-items:center;gap:8px;width:100%;padding:6px 10px;border:none;background:none;color:var(--text-dim);font-size:12.5px;border-radius:4px;cursor:pointer;text-align:left;position:relative;}
.nav-item:hover{background:#f3f6fa;color:var(--text);}
.nav-item.active{background:#eaf2ff;color:var(--accent);font-weight:600;}
.nav-item.active::before{content:"";position:absolute;left:0;top:5px;bottom:5px;width:2px;border-radius:0 2px 2px 0;background:var(--accent);}
.ni-ico{width:16px;text-align:center;font-size:12px;opacity:.85;flex-shrink:0;}
.ni-label{flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;}
.ni-count{font-size:11px;color:var(--muted);background:#f1f4f8;padding:0 6px;border-radius:3px;line-height:18px;min-width:20px;text-align:center;}
.nav-item.active .ni-count{color:var(--accent);background:#dceaff;}
.ni-badge{font-size:10.5px;background:#fff4e5;color:var(--amber);border-radius:3px;padding:0 5px;line-height:16px;}
.sub-dot{width:6px;height:6px;border-radius:50%;flex-shrink:0;background:#cbd5e1;margin:0 5px;}
</style>
