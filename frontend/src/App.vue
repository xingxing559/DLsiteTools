<script setup>
import { defineAsyncComponent, onMounted, onUnmounted, ref } from 'vue'
import { createConfirmState, provideAppServices } from './composables/useAppConfirm.js'
import { mapDlsiteError } from './utils/errorMapper.js'
import { ApplyUpdate, CheckUpdate, CurrentVersion } from '../wailsjs/go/main/App'
import ConfirmDialog from './components/ConfirmDialog.vue'
import AboutDialog from './components/AboutDialog.vue'
import DlsiteView from './components/DlsiteView.vue'

const ACK_KEY = 'dlsite-tools-adult-ack'
const AGE_TITLE = '成人内容确认'
const AGE_MESSAGE = '该分区读取 DLsite 公开商品页（默认成人同人 maniax），仅限年满 18 岁。\n不会登录你的账号，不含已购列表。确认后才会加载。'

const adultAck = ref(false)
const adultDeclined = ref(false)
const settingsOpen = ref(false)
const aboutOpen = ref(false)
const appVersion = ref('')
const updateBusy = ref(false)
const toasts = ref([])
const escapeTick = ref(0)
const queryTick = ref(0)

const { state: confirmState, confirm: appConfirm, settle: settleConfirm } = createConfirmState()
provideAppServices({ confirm: appConfirm, escapeTick, queryTick })

const networkModules = import.meta.glob('./components/NetworkSettings.vue')
const networkLoader = networkModules['./components/NetworkSettings.vue']
const NetworkSettings = networkLoader ? defineAsyncComponent(networkLoader) : null

function readAck() {
  try { return localStorage.getItem(ACK_KEY) === '1' } catch { return false }
}

function persistAck() {
  try { localStorage.setItem(ACK_KEY, '1') } catch { /* ignore */ }
}

async function askAdultAck() {
  const ok = await appConfirm({ title: AGE_TITLE, message: AGE_MESSAGE })
  if (ok) {
    persistAck()
    adultAck.value = true
    adultDeclined.value = false
    checkForUpdate({ quiet: true })
    return
  }
  adultAck.value = false
  adultDeclined.value = true
}

async function loadVersion() {
  try {
    appVersion.value = await CurrentVersion()
  } catch {
    appVersion.value = ''
  }
}

async function checkForUpdate(opts = {}) {
  const quiet = !!opts.quiet
  if (updateBusy.value) return
  updateBusy.value = true
  try {
    const info = await CheckUpdate()
    if (info?.current) appVersion.value = info.current
    if (!info?.available) {
      if (!quiet) showToast(info?.latest ? `当前已是最新版本 ${info.current || info.latest}` : '当前已是最新版本')
      return
    }
    const notes = String(info.notes || '').trim()
    const message = notes
      ? `发现新版本 ${info.latest}，当前版本 ${info.current}。\n\n${notes}\n\n是否立即更新并重新启动？`
      : `发现新版本 ${info.latest}，当前版本 ${info.current}。是否立即更新并重新启动？`
    const ok = await appConfirm({ title: '发现新版本', message })
    if (!ok) return
    showToast('正在下载更新…')
    try {
      await ApplyUpdate()
    } catch (e) {
      showToast(e?.message || String(e) || '更新失败')
    }
  } catch (e) {
    if (!quiet) showToast(e?.message || String(e) || '检查更新失败')
  } finally {
    updateBusy.value = false
  }
}

let toastSeq = 0
let lastToastMsg = ''
let lastToastAt = 0
function showToast(msg, duration) {
  const text = mapDlsiteError(msg)
  const now = Date.now()
  if (text && text === lastToastMsg && now - lastToastAt < 2800) return
  lastToastMsg = text
  lastToastAt = now
  const id = ++toastSeq
  toasts.value.push({ id, msg: text })
  if (toasts.value.length > 3) toasts.value.shift()
  const ms = Number(duration) > 0 ? Number(duration) : 3200
  setTimeout(() => { toasts.value = toasts.value.filter(t => t.id !== id) }, ms)
}

function focusSearch() {
  const existing = document.querySelector('.dlsite-app .search-box input, .dlsite-app input[type=search]')
  if (existing) {
    existing.focus()
    existing.select?.()
    return
  }
  const tab = [...document.querySelectorAll('.dlsite-app .seg-tab')].find(el => el.textContent.trim() === '搜索')
  tab?.click()
  requestAnimationFrame(() => {
    const input = document.querySelector('.dlsite-app .search-box input, .dlsite-app input[type=search]')
    input?.focus()
    input?.select?.()
  })
}

function onKeydown(e) {
  if (e.key === 'Escape') {
    if (confirmState.value.open) { settleConfirm(false); return }
    if (aboutOpen.value) { aboutOpen.value = false; return }
    if (settingsOpen.value) { settingsOpen.value = false; return }
    escapeTick.value += 1
    return
  }
  if (!(e.ctrlKey || e.metaKey)) return
  if (e.key === 'f' || e.key === 'F') {
    if (!adultAck.value) return
    e.preventDefault()
    focusSearch()
  }
}

onMounted(() => {
  adultAck.value = readAck()
  loadVersion()
  if (!adultAck.value) askAdultAck()
  else checkForUpdate({ quiet: true })
  window.addEventListener('keydown', onKeydown)
})
onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
})
</script>

<template>
  <div class="dlsite-app">
    <header class="app-header">
      <div class="brand">
        <h1>DLsiteTools</h1>
        <p class="status">无需登录 · 数据仅本地查询 · 作者 兴兴</p>
      </div>
      <div class="header-actions">
        <button type="button" class="btn sm" @click="aboutOpen = true">关于</button>
        <button type="button" class="btn sm" @click="settingsOpen = true">代理</button>
      </div>
    </header>

    <main class="app-main">
      <DlsiteView v-if="adultAck" @toast="showToast" />
      <section v-else class="age-gate">
        <h2>成人内容确认</h2>
        <p>该分区读取 DLsite 公开商品页（默认成人同人 maniax），仅限年满 18 岁。</p>
        <p>不会登录你的账号，不含已购列表。确认后才会加载。</p>
        <p v-if="adultDeclined" class="declined">未确认前不会加载 DLsite 数据。</p>
        <button type="button" class="btn primary" @click="askAdultAck">确认已满 18 岁</button>
      </section>
    </main>

    <AboutDialog
      :open="aboutOpen"
      :version="appVersion"
      :checking="updateBusy"
      @close="aboutOpen = false"
      @check="checkForUpdate()"
      @toast="showToast"
    />
    <component
      :is="NetworkSettings"
      v-if="NetworkSettings"
      :open="settingsOpen"
      @close="settingsOpen = false"
      @toast="showToast"
    />
    <div v-else-if="settingsOpen" class="settings-overlay" @click.self="settingsOpen = false">
      <div class="settings-card" role="dialog" aria-modal="true" aria-label="代理设置">
        <header class="settings-head">
          <h2>代理设置</h2>
          <button type="button" class="btn sm ghost" @click="settingsOpen = false">关闭</button>
        </header>
        <p>代理设置</p>
      </div>
    </div>

    <div v-if="toasts.length" class="toast-stack">
      <div v-for="t in toasts" :key="t.id" class="toast">{{ t.msg }}</div>
    </div>

    <ConfirmDialog
      :open="confirmState.open"
      :title="confirmState.title"
      :message="confirmState.message"
      :danger="confirmState.danger"
      @confirm="settleConfirm(true)"
      @cancel="settleConfirm(false)"
    />
  </div>
</template>

<style scoped>
.dlsite-app {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
  background: var(--bg);
}

.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  background: var(--surface);
  flex-shrink: 0;
}

.brand {
  display: flex;
  align-items: baseline;
  gap: 12px;
  min-width: 0;
}

.brand h1 {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
}

.status {
  margin: 0;
  font-size: 12px;
  color: var(--muted);
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.app-main {
  flex: 1;
  min-height: 0;
  padding: 12px;
}

.age-gate {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 10px;
  text-align: center;
  padding: 24px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius);
}

.age-gate h2 { margin: 0; }
.age-gate p { margin: 0; max-width: 520px; color: var(--muted); line-height: 1.6; }
.age-gate .declined { color: var(--warn); }
.age-gate .btn { margin-top: 8px; }

.settings-overlay {
  position: fixed;
  inset: 0;
  z-index: 1800;
  background: rgba(10, 14, 22, 0.45);
  display: grid;
  place-items: center;
  padding: 20px;
}

.settings-card {
  width: min(440px, 92vw);
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 12px;
  box-shadow: var(--shadow);
  padding: 16px 18px 20px;
}

.settings-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.settings-head h2 { margin: 0; font-size: 16px; }
.settings-card p { margin: 0; color: var(--muted); }

.toast-stack {
  position: fixed;
  right: 24px;
  bottom: 24px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  z-index: 70;
  align-items: flex-end;
}

.toast {
  background: #1a2332;
  color: #fff;
  padding: 12px 16px;
  border-radius: 10px;
  font-size: 13px;
  box-shadow: var(--shadow);
  max-width: 360px;
}
</style>
