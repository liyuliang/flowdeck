<script lang="ts" setup>
import type { main } from '../../wailsjs/go/models'

const props = defineProps<{
  open: boolean
  info: main.UpdateInfo | null
  checking: boolean
  downloading: boolean
  percent: number
  error: string
}>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'check'): void; (e: 'download'): void; (e: 'open-page'): void }>()
</script>

<template>
  <div v-if="open" class="overlay update-overlay">
    <div class="modal update-modal">
      <div class="modal-head">
        <strong>检查更新</strong>
        <button class="x-btn" :disabled="downloading" @click="emit('close')">×</button>
      </div>
      <div class="modal-body">
        <div class="ver-row">
          <div><span class="muted">当前版本</span><b>{{ info?.currentVersion || 'dev' }}</b></div>
          <div v-if="info"><span class="muted">最新版本</span><b>{{ info.latestVersion }}</b></div>
        </div>
        <p v-if="checking" class="muted">正在检查…</p>
        <p v-else-if="error" class="err">{{ error }}</p>
        <template v-else-if="info">
          <p v-if="!info.hasUpdate" class="muted">已是最新版本</p>
          <template v-else>
            <div class="notes">
              <div class="muted">更新说明</div>
              <pre>{{ info.releaseNotes || '暂无说明' }}</pre>
            </div>
            <div v-if="downloading || percent > 0" class="progress-wrap">
              <div class="progress-head"><span>下载更新</span><span>{{ percent }}%</span></div>
              <div class="progress"><div class="progress-fill" :style="{ width: percent + '%' }" /></div>
            </div>
            <p v-if="info.isDev" class="muted tip">开发构建不会自动提示更新</p>
          </template>
        </template>
      </div>
      <div class="modal-foot">
        <button class="btn btn-sm" :disabled="downloading" @click="emit('check')">重新检查</button>
        <span class="spacer" />
        <button class="btn btn-sm" :disabled="downloading" @click="emit('open-page')">前往 GitHub 下载</button>
        <button v-if="info?.hasUpdate && info?.canSelfUpdate" class="btn btn-sm btn-primary" :disabled="downloading" @click="emit('download')">
          {{ downloading ? '更新中…' : '立即更新并重启' }}
        </button>
        <button class="btn btn-sm" :disabled="downloading" @click="emit('close')">暂不更新</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.update-modal{width:540px;max-width:92vw;}
.ver-row{display:flex;gap:28px;padding:4px 0 14px;border-bottom:1px solid var(--border);}
.ver-row div{display:flex;flex-direction:column;gap:2px;}
.ver-row b{font-size:15px;color:#111827;}
.notes{margin-top:12px;}
.notes pre{margin:6px 0 0;padding:10px;background:var(--bg-elev);border:1px solid var(--border);border-radius:4px;max-height:220px;overflow:auto;white-space:pre-wrap;word-break:break-word;font-size:12.5px;line-height:1.55;font-family:inherit;}
.progress-wrap{margin-top:14px;}
.progress-head{display:flex;justify-content:space-between;font-size:12px;color:var(--muted);margin-bottom:5px;}
.progress{height:7px;background:#e9eef5;border-radius:4px;overflow:hidden;}
.progress-fill{height:100%;background:var(--accent);transition:width .12s linear;}
.err{color:var(--danger);margin:12px 0;}
.tip{margin:12px 0 0;font-size:11.5px;}
.spacer{flex:1;}
</style>
