<script setup>
import { ClipboardSetText } from '../../wailsjs/runtime/runtime'

defineProps({
  open: { type: Boolean, default: false },
  version: { type: String, default: '' },
  checking: { type: Boolean, default: false },
})

const emit = defineEmits(['close', 'check', 'toast'])

const APP_NAME = 'DLsiteTools'
const APP_AUTHOR = '兴兴'
const APP_QQ = '1501083690'

async function copyQQ() {
  try {
    await ClipboardSetText(APP_QQ)
    emit('toast', 'QQ 已复制')
  } catch {
    try {
      await navigator.clipboard.writeText(APP_QQ)
      emit('toast', 'QQ 已复制')
    } catch {
      emit('toast', '复制失败，请手动记下 QQ')
    }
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
            <span class="about-label">联系 QQ</span>
            <button type="button" class="about-value about-copy" title="点击复制 QQ" @click="copyQQ">{{ APP_QQ }}</button>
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
  width: min(400px, 92vw);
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
}

.about-value {
  font-size: 13px;
  font-weight: 600;
  color: var(--text);
}

.about-value.mono {
  font-family: var(--mono);
}

.about-copy {
  padding: 0;
  cursor: pointer;
}

.about-copy:hover {
  color: var(--accent);
}

.about-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}
</style>
