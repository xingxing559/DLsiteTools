<script setup>
import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'

defineProps({
  open: { type: Boolean, default: false },
  version: { type: String, default: '' },
  checking: { type: Boolean, default: false },
})

const emit = defineEmits(['close', 'check'])

const APP_NAME = 'DLsiteTools'
const APP_AUTHOR = '兴兴'
const APP_REPO = 'https://github.com/xingxing559/DLsiteTools'

function openRepo() {
  try {
    BrowserOpenURL(APP_REPO)
  } catch {
    window.open(APP_REPO, '_blank', 'noopener')
  }
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="overlay"
      @click.self="emit('close')"
      @keydown.esc="emit('close')"
    >
      <div
        class="panel"
        role="dialog"
        aria-modal="true"
        aria-labelledby="about-dialog-title"
      >
        <header class="panel-head">
          <h2 id="about-dialog-title">关于</h2>
          <button type="button" class="btn ghost sm" aria-label="关闭" @click="emit('close')">×</button>
        </header>
        <div class="about-rows">
          <div class="about-row">
            <span class="about-label">应用名称</span>
            <span class="about-value">{{ APP_NAME }}</span>
          </div>
          <div class="about-row">
            <span class="about-label">作者</span>
            <span class="about-value">{{ APP_AUTHOR }}</span>
          </div>
          <div class="about-row">
            <span class="about-label">版本</span>
            <span class="about-value mono">{{ version || '—' }}</span>
          </div>
          <div class="about-row">
            <span class="about-label">仓库地址</span>
            <button type="button" class="about-value about-link" title="在浏览器中打开仓库" @click="openRepo">{{ APP_REPO }}</button>
          </div>
        </div>
        <div class="about-actions">
          <button type="button" class="btn sm" :disabled="checking" @click="emit('check')">
            {{ checking ? '正在检查…' : '检查更新' }}
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  z-index: 1800;
  background: rgba(10, 14, 22, 0.45);
  display: grid;
  place-items: center;
  padding: 20px;
}

.panel {
  width: min(460px, 92vw);
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: var(--shadow);
  padding: 16px 18px 18px;
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.panel-head h2 {
  margin: 0;
  font-size: 16px;
}

.about-rows {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.about-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 14px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface-2) 65%, var(--surface));
}

.about-label {
  font-size: 13px;
  color: var(--muted);
  flex-shrink: 0;
}

.about-value {
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
  text-align: right;
  word-break: break-all;
}

.about-value.mono {
  font-family: var(--mono);
}

.about-link {
  padding: 0;
  cursor: pointer;
  color: var(--accent);
}

.about-link:hover {
  text-decoration: underline;
}

.about-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
</style>
