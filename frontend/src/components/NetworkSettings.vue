<script setup>
import { ref, watch } from 'vue'
import {
  GetNetworkSettings,
  SaveNetworkSettings,
  TestProxyConnection,
} from '../../wailsjs/go/main/App'
import { clampTimeoutSec, validateProxyUrl } from '../utils/networkValidate.js'

const props = defineProps({
  open: { type: Boolean, default: false },
})

const emit = defineEmits(['close', 'toast'])

const netBusy = ref(false)
const netHint = ref('')
const netError = ref('')
const net = ref({
  enabled: true,
  mode: 'system',
  proxyUrl: '',
  timeoutSec: 20,
})

function errorText(e) {
  return e?.message || String(e)
}

async function loadNetwork() {
  netError.value = ''
  netHint.value = ''
  try {
    const s = await GetNetworkSettings()
    net.value = {
      enabled: s.enabled !== false,
      mode: s.mode || 'system',
      proxyUrl: s.proxyUrl || '',
      timeoutSec: clampTimeoutSec(s.timeoutSec),
    }
  } catch (e) {
    emit('toast', errorText(e))
  }
}

async function saveNetwork(opts = {}) {
  const quiet = !!opts.quiet
  netError.value = ''
  const url = String(net.value.proxyUrl || '').trim()
  if (net.value.enabled && net.value.mode === 'custom' && url) {
    const err = validateProxyUrl(url)
    if (err) {
      netError.value = err
      if (!quiet) emit('toast', err)
      return false
    }
  }
  const timeout = clampTimeoutSec(net.value.timeoutSec)
  net.value.timeoutSec = timeout
  netBusy.value = true
  try {
    const saved = await SaveNetworkSettings({
      enabled: !!net.value.enabled,
      mode: net.value.mode,
      proxyUrl: url,
      timeoutSec: timeout,
    })
    net.value = {
      enabled: saved.enabled !== false,
      mode: saved.mode || 'system',
      proxyUrl: saved.proxyUrl || '',
      timeoutSec: saved.timeoutSec || 20,
    }
    netHint.value = '代理设置已保存，后续新请求立即生效'
    if (!quiet) emit('toast', '代理设置已保存')
    return true
  } catch (e) {
    const msg = errorText(e)
    netError.value = msg
    if (!quiet) emit('toast', msg)
    return false
  } finally {
    netBusy.value = false
  }
}

async function testProxy() {
  netError.value = ''
  if (net.value.enabled && net.value.mode === 'custom') {
    const err = validateProxyUrl(net.value.proxyUrl)
    if (err) {
      netError.value = err
      emit('toast', err)
      return
    }
  }
  const ok = await saveNetwork({ quiet: true })
  if (!ok) return
  netBusy.value = true
  try {
    const r = await TestProxyConnection()
    netHint.value = r.message || ''
    if (r.ok) {
      emit('toast', r.message || '代理测试成功')
    } else {
      emit('toast', r.message || '代理测试失败，请检查代理地址是否正确')
    }
  } catch (e) {
    emit('toast', errorText(e))
  } finally {
    netBusy.value = false
  }
}

function closePanel() {
  emit('close')
}

watch(
  () => props.open,
  (on) => {
    if (on) loadNetwork()
  },
  { immediate: true },
)
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="overlay"
      @click.self="closePanel"
      @keydown.esc="closePanel"
    >
      <div
        class="panel"
        role="dialog"
        aria-modal="true"
        aria-labelledby="network-settings-title"
        tabindex="-1"
      >
        <header class="panel-head">
          <h2 id="network-settings-title">网络设置</h2>
          <button type="button" class="btn ghost sm" aria-label="关闭" @click="closePanel">×</button>
        </header>

        <div class="panel-body">
          <p class="hint">公开接口默认读取 Windows 系统代理，设置仅保存在本机。</p>

          <label class="check-row">
            <input
              v-model="net.enabled"
              type="checkbox"
              @change="saveNetwork({ quiet: true })"
            />
            启用代理
          </label>

          <div class="proxy-modes">
            <label>
              <input
                v-model="net.mode"
                type="radio"
                value="system"
                @change="saveNetwork({ quiet: true })"
              />
              使用系统代理
            </label>
            <label>
              <input
                v-model="net.mode"
                type="radio"
                value="custom"
                @change="saveNetwork({ quiet: true })"
              />
              手动自定义代理
            </label>
            <label>
              <input
                v-model="net.mode"
                type="radio"
                value="direct"
                @change="saveNetwork({ quiet: true })"
              />
              不使用代理（直连）
            </label>
          </div>

          <label v-if="net.mode === 'custom'" class="proxy-url-row">
            代理地址
            <input
              v-model="net.proxyUrl"
              type="text"
              class="proxy-url"
              placeholder="http://127.0.0.1:7890 或 socks5://127.0.0.1:7890"
              @blur="saveNetwork({ quiet: true })"
            />
          </label>

          <span v-if="netError" class="error">{{ netError }}</span>

          <label class="timeout-row">
            请求超时
            <input
              v-model.number="net.timeoutSec"
              type="number"
              min="10"
              max="60"
              step="1"
              @change="saveNetwork({ quiet: true })"
            />
            秒（10–60）
          </label>

          <p v-if="netHint" class="cache-time">{{ netHint }}</p>
        </div>

        <footer class="panel-foot">
          <button type="button" class="btn sm" :disabled="netBusy" @click="saveNetwork()">
            保存代理设置
          </button>
          <button type="button" class="btn sm primary" :disabled="netBusy" @click="testProxy">
            {{ netBusy ? '测试中…' : '测试代理连接' }}
          </button>
        </footer>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  z-index: 2000;
  display: grid;
  place-items: center;
  padding: 16px;
  background: rgba(15, 23, 32, 0.42);
}

.panel {
  width: min(380px, 100%);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--surface);
  color: var(--text);
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: var(--shadow);
}

.panel-head,
.panel-foot {
  display: flex;
  align-items: center;
  gap: 8px;
}

.panel-head {
  justify-content: space-between;
  padding: 12px 14px 8px;
}

.panel-head h2 {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
}

.panel-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 0 14px 12px;
}

.panel-foot {
  justify-content: flex-end;
  padding: 10px 14px 12px;
  border-top: 1px solid var(--border);
}

.hint,
.cache-time {
  margin: 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--muted);
}

.check-row,
.timeout-row,
.proxy-url-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--muted);
}

.proxy-modes {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 12px;
}

.proxy-modes label {
  display: flex;
  align-items: center;
  gap: 6px;
}

.proxy-url {
  flex: 1;
  min-width: 0;
  padding: 6px 8px;
  border: 1px solid var(--border);
  border-radius: 6px;
  font-size: 12px;
  font-family: var(--mono);
}

.timeout-row input {
  width: 64px;
  padding: 4px 6px;
  border: 1px solid var(--border);
  border-radius: 6px;
}

.error {
  font-size: 12px;
  color: var(--danger);
}

.btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 32px;
  padding: 0 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--surface);
  color: var(--text);
  font-family: inherit;
  font-size: 13px;
  font-weight: 500;
  line-height: 1;
  white-space: nowrap;
  cursor: pointer;
}

.btn:hover:not(:disabled) {
  background: var(--surface-2);
  border-color: var(--border-strong);
}

.btn:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.btn.sm {
  height: 26px;
  padding: 0 8px;
  font-size: 12px;
}

.btn.primary {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
}

.btn.primary:hover:not(:disabled) {
  background: var(--accent-hover);
  border-color: var(--accent-hover);
}

.btn.ghost {
  background: transparent;
  border-color: transparent;
  color: var(--muted);
  font-size: 18px;
  padding: 0 6px;
}

.btn.ghost:hover:not(:disabled) {
  background: var(--surface-2);
  color: var(--text);
}
</style>
