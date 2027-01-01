<script setup>
import { computed, ref, onMounted, onUnmounted, watch } from 'vue'
import { useInfiniteScroll } from '../composables/useInfiniteScroll.js'
import { GetDlsiteList, GetDlsiteProduct } from '../../wailsjs/go/main/App'
import { BrowserOpenURL, ClipboardSetText, EventsOn } from '../../wailsjs/runtime/runtime'
import ToolShell from './ToolShell.vue'
import PriceText from './PriceText.vue'
import Icon from './Icon.vue'
import AppSelect from './AppSelect.vue'
import { fxPriceProps } from '../utils/dlsitePrice.js'
import { useEscapeTick } from '../composables/useAppConfirm.js'
import { formatUpdatedAgo } from '../utils/formatUpdatedAgo.js'
import { mapDlsiteError } from '../utils/errorMapper.js'

const emit = defineEmits(['toast'])

const SITES = [
  { id: 'maniax', label: '成人同人' },
  { id: 'home', label: '全年龄同人' },
  { id: 'pro', label: '商业' },
  { id: 'books', label: '电子书' },
  { id: 'girls', label: '女性向' },
  { id: 'soft', label: '全年龄游戏' },
]
const KINDS = [
  { id: 'new', label: '新作' },
  { id: 'calendar', label: '日历' },
  { id: 'announce', label: '预告' },
  { id: 'ranking', label: '排行' },
  { id: 'search', label: '搜索' },
  { id: 'lookup', label: '查号' },
]
const CATEGORIES = [
  { id: 'game', label: '游戏・動画' },
  { id: 'comic', label: '漫画' },
  { id: 'illust', label: 'CG・插画' },
  { id: 'voice', label: '音声・音乐' },
  { id: 'etc', label: '其他' },
  { id: 'all', label: '全部' },
]
const WEEKDAYS = ['日', '一', '二', '三', '四', '五', '六']
const RANKS = [
  { id: 'day', label: '日榜' },
  { id: 'week', label: '周榜' },
  { id: 'month', label: '月榜' },
  { id: 'total', label: '总榜' },
]
const ORDERS = [
  { id: 'release', label: '发售' },
  { id: 'dl_d', label: '热销' },
  { id: 'rate', label: '评分' },
  { id: 'price', label: '价格' },
]

const site = ref('maniax')
const kind = ref('new')
const rankTerm = ref('week')
const order = ref('release')
const keyword = ref('')
const lookup = ref('')
const circleId = ref('')
const category = ref('game')
const calDate = ref(todayISO())
const announceDate = ref('')
const announceMode = ref('release')
const announceMonth = ref('')
const announceSeason = ref('01')
const ANNOUNCE_MODES = [
  { id: 'day', label: '按预告开始日期' },
  { id: 'release', label: '按预定发售日期' },
  { id: 'rank7', label: '七日预告排行' },
  { id: 'rank30', label: '1个月预告排行' },
  { id: 'rankall', label: '累计预告排行' },
]
const ANNOUNCE_RANKS = ['rank7', 'rank30', 'rankall']
const ANNOUNCE_MONTHS = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12]
const result = ref(null)
const loading = ref(false)
const moreBusy = ref(false)
const loadStatus = ref('')
const loadText = computed(() => loadStatus.value || '正在加载数据…')
const error = ref('')
const ready = ref(false)
const detail = ref(null)
const detailBusy = ref(false)
const listSeq = ref(0)
const detailSeq = ref(0)
const previewImg = ref('')
const previewIdx = ref(-1)
const BLUR_KEY = 'dlsite-tools-blur'
const blurCover = ref(false)
const calSidebarOpen = ref(true)

function toggleBlurCover() {
  blurCover.value = !blurCover.value
  try { localStorage.setItem(BLUR_KEY, String(blurCover.value)) } catch { /* ignore */ }
}

function rankTierClass(rank) {
  const n = Number(rank)
  if (n === 1) return 'gold'
  if (n === 2) return 'silver'
  if (n === 3) return 'bronze'
  return ''
}

function displayRank(it, idx) {
  const r = Number(it?.rank)
  if (r > 0) return r
  if (kind.value === 'announce' && announceRankMode.value) return idx + 1
  return 0
}

function dlsitePriceProps(price) {
  const raw = String(price || '').trim()
  const currency = /RMB|CNY/i.test(raw) ? 'CNY' : 'JPY'
  return fxPriceProps(raw, currency)
}
function isUnpricedAnnounce(it) {
  if (kind.value !== 'announce') return false
  const raw = String(it?.price || '').trim()
  if (!raw || /未定|tbd|待定/i.test(raw)) return true
  const parsed = dlsitePriceProps(raw)
  return !(parsed.priceCents > 0)
}

function shortDateLabel(iso) {
  const s = String(iso || '')
  return /^\d{4}-\d{2}-\d{2}$/.test(s) ? s.slice(5) : s
}

const announceRankSummary = computed(() => {
  if (announceMode.value === 'rank7') return '近 7 天收藏热度排行'
  if (announceMode.value === 'rank30') return '近 1 个月收藏热度排行'
  if (announceMode.value === 'rankall') return '累计收藏热度排行'
  return ''
})

const items = computed(() => result.value?.items || [])
const kindTabs = computed(() => circleId.value
  ? [...KINDS, { id: 'circle', label: '社团' }]
  : KINDS)
const announceRankMode = computed(() => ANNOUNCE_RANKS.includes(announceMode.value))
const hasMore = computed(() => {
  if (!result.value) return false
  if (kind.value === 'lookup' || kind.value === 'calendar') return false
  if (kind.value === 'announce' && announceMode.value !== 'release') return false
  return (result.value.page || 1) < (result.value.pages || 1)
})
const calMonthLabel = computed(() => {
  const month = result.value?.month || calDate.value.slice(0, 7)
  const [y, m] = month.split('-')
  return y && m ? `${y}年${Number(m)}月` : month
})
const calDays = computed(() => result.value?.days || [])
const calPad = computed(() => {
  const first = calDays.value[0]?.date || `${calDate.value.slice(0, 7)}-01`
  const d = new Date(`${first}T00:00:00`)
  return Number.isNaN(d.getTime()) ? 0 : d.getDay()
})
const calTotal = computed(() => result.value?.total ?? items.value.length)
const hasSubBar = computed(() =>
  kind.value === 'calendar' ||
  kind.value === 'announce' ||
  kind.value === 'ranking' ||
  kind.value === 'search' ||
  kind.value === 'lookup' ||
  kind.value === 'circle'
)
const announceDays = computed(() => result.value?.days || [])
const announceSeasons = computed(() => result.value?.seasons || [])
const announceYear = computed(() => (announceMonth.value || result.value?.month || '').slice(0, 4) || String(new Date().getFullYear()))
const announceRangeLabel = computed(() => {
  if (announceMode.value !== 'release') return announceDate.value
  const month = announceMonth.value || result.value?.month || ''
  const [y, m] = month.split('-')
  const season = (announceSeasons.value.find(s => s.id === announceSeason.value) || {}).label || ''
  if (!y || !m) return ''
  return `${y}年${Number(m)}月${season}`
})

function todayISO() {
  const d = new Date()
  const z = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${z(d.getMonth() + 1)}-${z(d.getDate())}`
}
function shiftISO(iso, days) {
  const d = new Date(`${iso}T00:00:00`)
  if (Number.isNaN(d.getTime())) return todayISO()
  d.setDate(d.getDate() + days)
  const z = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${z(d.getMonth() + 1)}-${z(d.getDate())}`
}
function shiftMonth(iso, months) {
  const d = new Date(`${iso}T00:00:00`)
  if (Number.isNaN(d.getTime())) return todayISO()
  const day = d.getDate()
  d.setDate(1)
  d.setMonth(d.getMonth() + months)
  const last = new Date(d.getFullYear(), d.getMonth() + 1, 0).getDate()
  d.setDate(Math.min(day, last))
  const z = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${z(d.getMonth() + 1)}-${z(d.getDate())}`
}
function cacheHint() {
  return formatUpdatedAgo(result.value?.cachedAt)
}
function applyLoadProgress(data) {
  const stage = String(data?.stage || '')
  const message = String(data?.message || '')
  if (stage === 'cache') return
  if (!loading.value && !moreBusy.value) return
  if (message) loadStatus.value = message
}
function openUrl(url) {
  if (url) BrowserOpenURL(url)
}
function closePreview() {
  previewImg.value = ''
  previewIdx.value = -1
}
function openPreview(idx) {
  const list = detail.value?.samples || []
  if (idx < 0 || idx >= list.length) return
  previewIdx.value = idx
  previewImg.value = list[idx] || ''
}
function prevPreview() {
  const list = detail.value?.samples || []
  if (!list.length) return
  const next = (previewIdx.value - 1 + list.length) % list.length
  openPreview(next)
}
function nextPreview() {
  const list = detail.value?.samples || []
  if (!list.length) return
  const next = (previewIdx.value + 1) % list.length
  openPreview(next)
}
function closeDetail() {
  detailSeq.value += 1
  detail.value = null
  detailBusy.value = false
  closePreview()
}
function switchKind(id) {
  listSeq.value += 1
  loading.value = false
  moreBusy.value = false
  loadStatus.value = ''
  kind.value = id
  result.value = null
  error.value = ''
  closeDetail()
}
function queryOf(page) {
  const q = { kind: kind.value, site: site.value, term: '', order: '', page: page || 1, date: '', category: '', mode: '', season: '' }
  if (kind.value === 'ranking') q.term = rankTerm.value
  if (kind.value === 'search') {
    q.term = keyword.value.trim()
    q.order = order.value
  }
  if (kind.value === 'circle') q.term = circleId.value
  if (kind.value === 'lookup') q.term = lookup.value.trim()
  if (kind.value === 'calendar') {
    q.date = calDate.value
    q.category = category.value === 'all' ? '' : category.value
    q.page = 1
  }
  if (kind.value === 'announce') {
    q.mode = announceMode.value
    if (announceMode.value === 'release') {
      q.date = announceMonth.value
      q.season = announceSeason.value
      q.page = page || 1
    } else if (ANNOUNCE_RANKS.includes(announceMode.value)) {
      q.page = 1
    } else {
      q.date = announceDate.value
      q.page = 1
    }
  }
  return q
}
function mergeItems(prev, next) {
  const seen = new Set((prev || []).map(i => i.workNo))
  const extra = (next || []).filter(i => i.workNo && !seen.has(i.workNo))
  return [...(prev || []), ...extra]
}
function mergeList(prev, data) {
  return {
    ...data,
    items: mergeItems(prev?.items, data.items),
    cachedAt: prev?.cachedAt || data.cachedAt,
  }
}

async function enterList(nextKind, page, append) {
  if (nextKind) kind.value = nextKind
  const q = queryOf(page)
  // 翻页属于已提交的搜索，输入框和排序仍可能处于编辑中。
  if (append && q.kind === 'search' && result.value) {
    q.term = result.value.term
    q.order = result.value.order
  }
  if (q.kind === 'search' && !q.term) {
    emit('toast', '请输入搜索关键词')
    return
  }
  if (q.kind === 'lookup' && !q.term) {
    emit('toast', '请输入 RJ / VJ / BJ 番号')
    return
  }
  if (q.kind === 'circle' && !q.term) {
    emit('toast', '缺少社团 ID')
    return
  }
  const seq = ++listSeq.value
  loadStatus.value = q.kind === 'lookup' ? '正在补全资料…' : '正在拉取页面…'
  if (!append) {
    closeDetail()
    loading.value = true
    error.value = ''
  } else {
    moreBusy.value = true
  }
  try {
    const data = await GetDlsiteList(q)
    if (seq !== listSeq.value) return
    if (append && result.value) result.value = mergeList(result.value, data)
    else result.value = data
    if (kind.value === 'calendar' && data?.date) calDate.value = data.date
    if (kind.value === 'announce' && data?.date) announceDate.value = data.date
    if (kind.value === 'announce' && data?.month) announceMonth.value = data.month
    if (kind.value === 'announce' && data?.season) announceSeason.value = data.season
    if (kind.value === 'announce' && data?.mode) announceMode.value = data.mode
    if (data?.warning) emit('toast', data.warning)
  } catch (e) {
    if (seq !== listSeq.value) return
    error.value = mapDlsiteError(e)
    emit('toast', error.value)
  } finally {
    if (seq === listSeq.value) {
      loading.value = false
      moreBusy.value = false
      loadStatus.value = ''
    }
  }
}

function loadNextPage() {
  if (!hasMore.value || loading.value || moreBusy.value) return
  return enterList(kind.value, (result.value?.page || 1) + 1, true)
}
const { sentinel } = useInfiniteScroll(loadNextPage, { hasMore, busy: moreBusy, disabled: loading })

async function changeSite(id) {
  site.value = id
  if ((kind.value === 'search' && !keyword.value.trim()) ||
      (kind.value === 'lookup' && !lookup.value.trim())) {
    switchKind(kind.value)
    return
  }
  await enterList(kind.value, 1, false)
}

async function changeCategory(id) {
  category.value = id
  await enterList('calendar', 1, false)
}

async function changeCalDate(next) {
  if (!next || next === calDate.value) return
  calDate.value = next
  await enterList('calendar', 1, false)
}

async function pickCalDay(day) {
  if (!day?.date) return
  if (!day.hasItems && day.date !== calDate.value) return
  await changeCalDate(day.date)
}

async function changeAnnounceDate(next) {
  announceDate.value = next || ''
  await enterList('announce', 1, false)
}

async function changeAnnounceMode(mode) {
  announceMode.value = mode
  await enterList('announce', 1, false)
}

async function changeAnnounceMonth(month) {
  const m = String(month).padStart(2, '0')
  announceMonth.value = `${announceYear.value}-${m}`
  announceSeason.value = '01'
  await enterList('announce', 1, false)
}

async function changeAnnounceSeason(season) {
  announceSeason.value = season
  await enterList('announce', 1, false)
}

async function copyWorkNo(no) {
  if (!no) return
  try {
    await ClipboardSetText(String(no))
    emit('toast', `已复制番号 ${no}`)
  } catch {
    emit('toast', '复制失败')
  }
}

async function copyProductUrl(url) {
  if (!url) return
  try {
    await ClipboardSetText(url)
    emit('toast', '已复制 DLsite 链接')
  } catch {
    emit('toast', '复制失败')
  }
}

const escapeTick = useEscapeTick()

function onKey(e) {
  if (e.key === 'Escape') {
    if (previewImg.value) {
      closePreview()
      return
    }
    if (detail.value || detailBusy.value) {
      closeDetail()
    }
  } else if (previewImg.value) {
    if (e.key === 'ArrowLeft') {
      prevPreview()
    } else if (e.key === 'ArrowRight') {
      nextPreview()
    }
  }
}

watch(escapeTick, () => {
  if (previewImg.value) { closePreview(); return }
  if (detail.value || detailBusy.value) closeDetail()
})

async function openDetail(item) {
  const workNo = item?.workNo
  if (!workNo) return
  const seq = ++detailSeq.value
  detailBusy.value = true
  detail.value = { ...item }
  try {
    const data = await GetDlsiteProduct(workNo)
    if (seq !== detailSeq.value) return
    detail.value = data
  } catch (e) {
    if (seq !== detailSeq.value) return
    emit('toast', mapDlsiteError(e))
    if (!detail.value?.name) detail.value = null
  } finally {
    if (seq === detailSeq.value) detailBusy.value = false
  }
}

async function openCircle(makerId) {
  const id = String(makerId || '').trim()
  if (!id) return
  closeDetail()
  kind.value = 'circle'
  circleId.value = id
  await enterList('circle', 1, false)
}

function joinNames(arr) {
  return (arr || []).filter(Boolean).join('、')
}

let offListProgress = null

onMounted(async () => {
  offListProgress = EventsOn('dlsite-list-progress', applyLoadProgress)
  try {
    blurCover.value = localStorage.getItem(BLUR_KEY) === 'true'
  } catch { /* ignore */ }
  ready.value = true
  try {
    await enterList('new', 1, false)
  } catch (e) {
    error.value = mapDlsiteError(e)
  }
  window.addEventListener('keydown', onKey)
})
onUnmounted(() => {
  window.removeEventListener('keydown', onKey)
  if (offListProgress) offListProgress()
})
</script>

<template>
  <ToolShell
    v-if="ready"
    :loading="loading"
    :error="error"
    :has-result="!!result"
    :loading-text="loadText"
    :refresh-text="loadText"
    empty-icon="inbox"
    empty-title="DLsite"
    empty-description="无需账号。浏览新作、发售日历、发售预告、排行、搜索与番号查询。不含登录与已购。"
    hint="数据来自 DLsite 公开页面与内部 JSON，无官方接口，可能变更或限流。"
  >
    <template #toolbar>
      <div class="tools">
        <div class="tools-primary">
          <div class="tools-left">
            <AppSelect
              :model-value="site"
              :options="SITES"
              :disabled="loading"
              class="dlsite-sel"
              @update:model-value="changeSite"
            />
            <div class="seg-tabs" role="tablist" aria-label="浏览分类">
              <button
                v-for="k in kindTabs"
                :key="k.id"
                type="button"
                role="tab"
                class="seg-tab"
                :aria-selected="kind === k.id"
                :class="{ on: kind === k.id }"
                :disabled="loading"
                @click="k.id === 'search' || k.id === 'lookup' ? switchKind(k.id) : enterList(k.id, 1, false)"
              >{{ k.label }}</button>
            </div>
          </div>

          <div class="tools-right">
            <span v-if="items.length" class="count-pill">{{ items.length }} 部</span>
            <span v-if="cacheHint()" class="muted">{{ cacheHint() }}</span>
            <button
              type="button"
              class="btn sm ghost blur-btn"
              :class="{ active: blurCover }"
              :title="blurCover ? '防社死已开启：封面模糊，悬停查看原图' : '开启封面防社死模糊'"
              @click="toggleBlurCover"
            >
              <Icon :name="blurCover ? 'eye-off' : 'eye'" :size="13" />
              <span>{{ blurCover ? '防社死' : '原图' }}</span>
            </button>
            <button
              v-if="kind === 'new' || kind === 'calendar' || kind === 'announce' || kind === 'ranking' || kind === 'circle'"
              type="button"
              class="btn sm primary"
              :disabled="loading"
              @click="enterList(kind, 1, false)"
            >
              <Icon name="refresh" :size="13" :class="{ spin: loading }" />
              <span>{{ loading ? '刷新中…' : '刷新' }}</span>
            </button>
          </div>
        </div>

        <div v-if="hasSubBar" class="tools-sub">
          <template v-if="kind === 'announce'">
            <div class="announce-panel">
              <div class="announce-row-top">
                <div class="seg-tabs compact">
                  <button
                    v-for="m in ANNOUNCE_MODES"
                    :key="m.id"
                    type="button"
                    class="seg-tab"
                    :class="{ on: announceMode === m.id }"
                    :disabled="loading"
                    @click="changeAnnounceMode(m.id)"
                  >{{ m.label }}</button>
                </div>
                <div class="announce-status">
                  <template v-if="announceRankMode">
                    <span class="status-tag">
                      <Icon name="award" :size="13" />
                      <span>{{ announceRankSummary }} · 前 {{ items.length || 100 }} 名</span>
                    </span>
                  </template>
                  <template v-else-if="announceRangeLabel">
                    <span class="status-tag">{{ announceRangeLabel }} · {{ calTotal }} 部</span>
                  </template>
                </div>
              </div>

              <div v-if="announceMode === 'day'" class="announce-row-sub">
                <div v-if="announceDays.length" class="seg-tabs compact">
                  <button
                    v-for="day in announceDays"
                    :key="day.date"
                    type="button"
                    class="seg-tab"
                    :class="{ on: announceDate === day.date }"
                    :title="day.date"
                    :disabled="loading"
                    @click="changeAnnounceDate(day.date)"
                  >{{ shortDateLabel(day.date) }}</button>
                </div>
                <div class="cal-bar">
                  <input class="inp date-inp" type="date" :value="announceDate" :disabled="loading" @change="changeAnnounceDate($event.target.value)" />
                </div>
              </div>

              <div v-else-if="announceMode === 'release'" class="announce-row-sub release-sub">
                <div class="announce-months-block">
                  <div class="announce-year">{{ announceYear }}年</div>
                  <div class="seg-tabs compact">
                    <button
                      v-for="m in ANNOUNCE_MONTHS"
                      :key="m"
                      type="button"
                      class="seg-tab"
                      :class="{ on: Number((announceMonth || '').slice(5)) === m }"
                      :disabled="loading"
                      @click="changeAnnounceMonth(m)"
                    >{{ m }}月</button>
                  </div>
                </div>
                <div v-if="announceSeasons.length" class="announce-seasons-block">
                  <span class="sub-label">发售旬期</span>
                  <div class="seg-tabs compact">
                    <button
                      v-for="s in announceSeasons"
                      :key="s.id"
                      type="button"
                      class="seg-tab"
                      :class="{ on: announceSeason === s.id }"
                      :disabled="loading"
                      @click="changeAnnounceSeason(s.id)"
                    >{{ s.label }}{{ s.count ? ` (${s.count})` : '' }}</button>
                  </div>
                </div>
              </div>
            </div>
          </template>
          <template v-if="kind === 'calendar'">
            <div class="cal-controls">
              <div class="seg-tabs compact">
                <button
                  v-for="c in CATEGORIES"
                  :key="c.id"
                  type="button"
                  class="seg-tab"
                  :class="{ on: category === c.id }"
                  :disabled="loading"
                  @click="changeCategory(c.id)"
                >{{ c.label }}</button>
              </div>
              <div class="cal-bar">
                <button type="button" class="btn sm" :disabled="loading" @click="changeCalDate(shiftISO(calDate, -1))">前一天</button>
                <input class="inp date-inp" type="date" :value="calDate" :disabled="loading" @change="changeCalDate($event.target.value)" />
                <button type="button" class="btn sm" :disabled="loading" @click="changeCalDate(shiftISO(calDate, 1))">后一天</button>
                <button type="button" class="btn sm ghost" :disabled="loading" @click="changeCalDate(todayISO())">今天</button>
                <button
                  type="button"
                  class="btn sm ghost"
                  :class="{ active: calSidebarOpen }"
                  @click="calSidebarOpen = !calSidebarOpen"
                >
                  <Icon name="layout" :size="13" />
                  <span>{{ calSidebarOpen ? '收起月历' : '展开月历' }}</span>
                </button>
              </div>
            </div>
          </template>
          <div v-if="kind === 'ranking'" class="seg-tabs compact">
            <button
              v-for="r in RANKS"
              :key="r.id"
              type="button"
              class="seg-tab"
              :class="{ on: rankTerm === r.id }"
              :disabled="loading"
              @click="rankTerm = r.id; enterList('ranking', 1, false)"
            >{{ r.label }}</button>
          </div>
          <form v-if="kind === 'search'" class="row" @submit.prevent="enterList('search', 1, false)">
            <div class="search-box">
              <input v-model="keyword" class="inp" type="search" placeholder="输入关键词搜索作品…" />
              <button
                v-if="keyword"
                type="button"
                class="search-clear-btn"
                aria-label="清空搜索"
                @click="keyword = ''; switchKind('search')"
              >
                <Icon name="x" :size="12" />
              </button>
            </div>
            <AppSelect
              v-model="order"
              :options="ORDERS"
              class="dlsite-sel"
            />
            <button type="submit" class="btn primary" :disabled="loading">搜索</button>
          </form>
          <form v-if="kind === 'lookup'" class="row" @submit.prevent="enterList('lookup', 1, false)">
            <div class="search-box">
              <input v-model="lookup" class="inp lookup-inp" placeholder="输入 RJ / VJ / BJ 番号，支持逗号分隔" />
              <button
                v-if="lookup"
                type="button"
                class="search-clear-btn"
                aria-label="清空"
                @click="lookup = ''; switchKind('lookup')"
              >
                <Icon name="x" :size="12" />
              </button>
            </div>
            <button type="submit" class="btn primary" :disabled="loading">查询</button>
          </form>
          <span v-if="kind === 'circle' && circleId" class="count-pill">社团 {{ circleId }}</span>
        </div>
      </div>
    </template>
    <template v-if="result">
      <div class="content-layout" :class="{ 'has-cal': kind === 'calendar' && calSidebarOpen }">
        <!-- 左侧独立月历栏（仅日历模式显示） -->
        <aside v-if="kind === 'calendar' && calSidebarOpen" class="cal-sidebar">
          <div class="cal-card">
            <div class="cal-card-head">
              <button type="button" class="cal-nav-btn" :disabled="loading" aria-label="上个月" @click="changeCalDate(shiftMonth(calDate, -1))">
                <Icon name="chevron-left" :size="15" />
              </button>
              <div class="cal-month-title">
                <strong>{{ calMonthLabel }}</strong>
                <span class="cal-sub-stat">{{ calDate }} · {{ calTotal }} 部</span>
              </div>
              <button type="button" class="cal-nav-btn" :disabled="loading" aria-label="下个月" @click="changeCalDate(shiftMonth(calDate, 1))">
                <Icon name="chevron-right" :size="15" />
              </button>
            </div>

            <div class="cal-grid">
              <span v-for="w in WEEKDAYS" :key="w" class="cal-wd">{{ w }}</span>
              <span v-for="n in calPad" :key="'pad-' + n" class="cal-pad" />
              <button
                v-for="day in calDays"
                :key="day.date"
                type="button"
                class="cal-day"
                :class="{
                  on: day.date === calDate,
                  has: day.hasItems,
                  today: day.date === todayISO(),
                }"
                :disabled="loading || (!day.hasItems && day.date !== calDate)"
                @click="pickCalDay(day)"
              >
                <span>{{ day.day }}</span>
                <i v-if="day.hasItems" class="cal-dot" />
              </button>
            </div>

            <div class="cal-card-foot">
              <span class="cal-legend"><i class="cal-dot legend" />有发售作品</span>
              <button type="button" class="cal-today-link" :disabled="loading" @click="changeCalDate(todayISO())">回到今天</button>
            </div>
          </div>
        </aside>

        <!-- 右侧作品流 -->
        <div class="content-main">
          <p v-if="result.warning" class="hint">{{ result.warning }}</p>
          <div v-if="!items.length" class="empty">
            <p>{{ kind === 'calendar' ? '这一天暂无发售作品' : kind === 'announce' ? (announceRankMode ? '暂无预告排行' : '这一天暂无预告作品') : '暂无条目' }}</p>
            <button
              v-if="keyword || lookup"
              type="button"
              class="btn sm ghost"
              style="margin-top: 8px;"
              @click="keyword = ''; lookup = ''; enterList('new', 1, false)"
            >
              清空搜索条件
            </button>
          </div>
          <div v-else class="grid">
            <article
              v-for="(it, idx) in items"
              :key="it.workNo"
              class="card"
              :class="[
                { blurred: blurCover },
                displayRank(it, idx) >= 1 && displayRank(it, idx) <= 3 ? `rank-top-${displayRank(it, idx)}` : '',
              ]"
              @click="openDetail(it)"
            >
              <div class="cover-wrap">
                <img
                  v-if="it.image"
                  :src="it.image"
                  :alt="it.name || it.workNo"
                  class="cover-img"
                  loading="lazy"
                  @error="(e) => e.target.style.display = 'none'"
                />
                <div v-else class="cover-ph"><Icon name="image" :size="24" /></div>

                <!-- 左上角：排名与折扣徽标 -->
                <div v-if="displayRank(it, idx) || it.discount" class="cover-badges-tl">
                  <span v-if="displayRank(it, idx)" class="rank-pill" :class="rankTierClass(displayRank(it, idx))">#{{ displayRank(it, idx) }}</span>
                  <span v-if="it.discount" class="sale-pill">{{ it.discount }}</span>
                </div>

                <!-- 右上角：悬停快捷操作 -->
                <div class="cover-actions" @click.stop>
                  <button
                    v-if="it.workNo"
                    type="button"
                    class="cover-act-btn"
                    :title="`复制番号 ${it.workNo}`"
                    @click="copyWorkNo(it.workNo)"
                  >
                    <Icon name="copy" :size="12" />
                  </button>
                  <button
                    v-if="it.url"
                    type="button"
                    class="cover-act-btn"
                    title="在浏览器打开 DLsite 页面"
                    @click="openUrl(it.url)"
                  >
                    <Icon name="external-link" :size="12" />
                  </button>
                </div>

                <!-- 左下角：评分胶囊 -->
                <span v-if="it.rating" class="rating-pill">★ {{ it.rating }}</span>

                <!-- 防社死遮罩提示 -->
                <div v-if="blurCover" class="blur-hint">
                  <Icon name="eye-off" :size="13" />
                  <span>悬停查看</span>
                </div>
              </div>

              <div class="body">
                <div v-if="kind === 'announce' && it.release" class="release-pill">
                  <span class="release-dot" aria-hidden="true" />
                  <span>{{ it.release }}</span>
                </div>
                <div class="name" :title="it.name || it.workNo">{{ it.name || it.workNo }}</div>
                <div class="sub-row">
                  <span v-if="it.maker" class="maker-text" :title="it.maker">{{ it.maker }}</span>
                  <button
                    v-if="it.workNo"
                    type="button"
                    class="workno-chip"
                    title="点击复制番号"
                    @click.stop="copyWorkNo(it.workNo)"
                  >{{ it.workNo }}</button>
                </div>
                <div v-if="kind === 'announce' || it.price" class="price-row">
                  <template v-if="isUnpricedAnnounce(it)">
                    <span class="price-tbd">价格未定</span>
                  </template>
                  <template v-else-if="it.price">
                    <span class="price-now"><PriceText v-bind="dlsitePriceProps(it.price)" /></span>
                    <span v-if="it.original && it.discount" class="price-orig">
                      <PriceText v-bind="dlsitePriceProps(it.original)" />
                    </span>
                  </template>
                </div>
              </div>
            </article>
          </div>
          <div v-if="hasMore" ref="sentinel" class="more">
            <span class="muted">{{ moreBusy ? (loadStatus || '正在加载更多作品…') : '继续滚动加载更多' }}</span>
          </div>
        </div>
      </div>
    </template>
    <Teleport to="body">
      <div v-if="detail || detailBusy" class="modal-backdrop" @click.self="closeDetail">
        <div class="detail-sheet" role="dialog" aria-modal="true" :aria-label="detail?.name || '作品详情'">
          <button type="button" class="modal-close" aria-label="关闭" @click="closeDetail">
            <Icon name="x" :size="18" />
          </button>

          <!-- 顶部媒体封面区 -->
          <div class="sheet-hero dlsite-hero">
            <img v-if="detail?.image" :src="detail.image" class="hero-img dlsite-cover" alt="" />
            <div class="hero-overlay" />
            <div class="hero-badges">
              <span v-if="detail?.age" class="hero-badge age" :class="{ r18: detail.age.includes('18') }">{{ detail.age }}</span>
              <span v-if="detail?.workType" class="hero-badge type">{{ detail.workType }}</span>
              <span v-if="detail?.rating" class="hero-badge rating">★ {{ detail.rating }}</span>
            </div>
            <div class="hero-title-area">
              <div class="title-line">
                <h2 class="game-title">{{ detail?.name || detail?.workNo || '正在加载…' }}</h2>
              </div>
              <div class="game-meta-row">
                <button
                  v-if="detail?.workNo"
                  type="button"
                  class="id-chip"
                  title="点击复制番号"
                  @click="copyWorkNo(detail.workNo)"
                >
                  <Icon name="copy" :size="12" />
                  <span>{{ detail.workNo }}</span>
                </button>
                <div v-if="detail?.price" class="price-chip-wrap">
                  <span class="now-price">
                    <PriceText v-bind="dlsitePriceProps(detail.price)" />
                  </span>
                  <span v-if="detail.original && detail.discount" class="orig-price">
                    原价 <PriceText v-bind="dlsitePriceProps(detail.original)" />
                  </span>
                  <span v-if="detail.discount" class="discount-badge">{{ detail.discount }}</span>
                </div>
              </div>
            </div>
          </div>

          <!-- 中间滚动内容区 -->
          <div class="sheet-scroll">
            <div v-if="detailBusy && !detail?.intro && !detail?.price" class="loading-state">
              <div class="skeleton-block skeleton" />
              <div class="skeleton-line skeleton" />
              <div class="skeleton-line skeleton" style="width: 70%" />
            </div>

            <template v-else-if="detail">
              <!-- 制作信息与社团 -->
              <section class="spec-grid">
                <div v-if="detail.maker" class="spec-tile">
                  <span class="spec-label">社团 / 制作</span>
                  <div class="maker-row">
                    <span class="spec-value">{{ detail.maker }}</span>
                    <button v-if="detail.makerId" type="button" class="btn sm ghost maker-btn" @click="openCircle(detail.makerId)">看社团作品</button>
                  </div>
                </div>
                <div v-if="detail.release" class="spec-tile">
                  <span class="spec-label">贩卖日</span>
                  <span class="spec-value">{{ detail.release }}</span>
                </div>
                <div v-if="detail.dlCount" class="spec-tile">
                  <span class="spec-label">总下载量</span>
                  <span class="spec-value">{{ detail.dlCount }}</span>
                </div>
                <div v-if="detail.rateCount" class="spec-tile">
                  <span class="spec-label">评价次数</span>
                  <span class="spec-value">{{ detail.rateCount }} 次评价</span>
                </div>
              </section>

              <!-- 主创阵容（声优、画师、剧本） -->
              <section v-if="joinNames(detail.voiceBy) || joinNames(detail.illustBy) || joinNames(detail.scenarioBy)" class="content-block cast-block">
                <div v-if="joinNames(detail.voiceBy)" class="cast-row">
                  <span class="cast-label">声优 (CV)</span>
                  <span class="cast-value">{{ joinNames(detail.voiceBy) }}</span>
                </div>
                <div v-if="joinNames(detail.illustBy)" class="cast-row">
                  <span class="cast-label">原画 / 插画</span>
                  <span class="cast-value">{{ joinNames(detail.illustBy) }}</span>
                </div>
                <div v-if="joinNames(detail.scenarioBy)" class="cast-row">
                  <span class="cast-label">剧本 / 编剧</span>
                  <span class="cast-value">{{ joinNames(detail.scenarioBy) }}</span>
                </div>
              </section>

              <!-- 分类标签 -->
              <section v-if="detail.genres?.length" class="content-block">
                <div class="chips wrap">
                  <span v-for="g in detail.genres" :key="g" class="chip sm">{{ g }}</span>
                </div>
              </section>

              <!-- 作品介绍 -->
              <section v-if="detail.intro" class="content-block">
                <h4 class="block-title">作品简介与剧情提要</h4>
                <div class="vn-quote-box">
                  <p class="summary-text">{{ detail.intro }}</p>
                </div>
              </section>

              <!-- 样张画廊 -->
              <section v-if="detail.samples?.length" class="content-block">
                <div class="block-title-row">
                  <h4 class="block-title">样张试阅</h4>
                  <span class="block-sub">点击可放大查看</span>
                </div>
                <div class="gallery-grid">
                  <div
                    v-for="(s, idx) in detail.samples"
                    :key="s + idx"
                    class="gallery-item"
                    @click="openPreview(idx)"
                  >
                    <img :src="s" alt="样张" loading="lazy" />
                    <div class="gallery-hover">
                      <Icon name="search" :size="18" />
                      <span>查看大图</span>
                    </div>
                  </div>
                </div>
              </section>
            </template>
          </div>

          <!-- 底部固定操作栏 -->
          <footer class="sheet-footer">
            <div class="footer-left">
              <button
                v-if="detail?.url"
                type="button"
                class="btn ghost sm"
                @click="copyProductUrl(detail.url)"
              >
                <Icon name="copy" :size="14" />
                <span>复制链接</span>
              </button>
            </div>
            <div class="footer-right">
              <button type="button" class="btn" @click="closeDetail">关闭</button>
              <button
                v-if="detail?.url"
                type="button"
                class="btn primary"
                @click="openUrl(detail.url)"
              >
                <span>前往 DLsite 页面</span>
                <Icon name="arrow-right" :size="14" />
              </button>
            </div>
          </footer>
        </div>
      </div>

      <!-- 全屏大图灯箱 -->
      <div v-if="previewImg" class="lightbox-backdrop" @click="closePreview">
        <button
          v-if="(detail?.samples || []).length > 1"
          type="button"
          class="lightbox-nav prev"
          aria-label="上一张"
          @click.stop="prevPreview"
        >
          <Icon name="chevron-left" :size="24" />
        </button>
        <div class="lightbox-content" @click.stop>
          <img :src="previewImg" class="lightbox-img" alt="截图大图" />
          <div v-if="(detail?.samples || []).length > 1" class="lightbox-counter">
            {{ previewIdx + 1 }} / {{ detail.samples.length }}
          </div>
        </div>
        <button
          v-if="(detail?.samples || []).length > 1"
          type="button"
          class="lightbox-nav next"
          aria-label="下一张"
          @click.stop="nextPreview"
        >
          <Icon name="chevron-right" :size="24" />
        </button>
        <button type="button" class="lightbox-close" aria-label="关闭预览" @click="closePreview">
          <Icon name="x" :size="20" />
        </button>
      </div>
    </Teleport>
  </ToolShell>
</template>

<style scoped>
.tools { display: flex; flex-direction: column; align-items: stretch; gap: 10px; }
.tools-primary {
  display: flex; align-items: center; justify-content: space-between;
  gap: 12px; flex-wrap: wrap; width: 100%;
}
.tools-left, .tools-right {
  display: flex; align-items: center; gap: 10px; flex-wrap: wrap;
}
.tools-sub {
  display: flex; align-items: center; gap: 10px; flex-wrap: wrap; width: 100%;
  padding-top: 10px; border-top: 1px solid color-mix(in srgb, var(--border) 65%, transparent);
}
.seg-tabs {
  display: inline-flex; align-items: center; gap: 3px; flex-wrap: wrap;
  padding: 3px; border-radius: 9px;
  background: var(--surface-2); border: 1px solid var(--border);
}
.seg-tab {
  height: 26px; padding: 0 12px; border-radius: 6px;
  font-size: 12px; font-weight: 600; color: var(--muted);
  border: 1px solid transparent; transition: all 0.14s ease;
}
.seg-tab:hover:not(:disabled) { color: var(--text); }
.seg-tab.on {
  background: var(--surface); color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 40%, var(--border));
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}
.seg-tab:disabled { opacity: 0.55; }
.count-pill {
  padding: 2px 9px; border-radius: var(--radius-pill);
  background: var(--surface-2); border: 1px solid var(--border);
  font-size: 12px; font-weight: 600; color: var(--text);
}
.blur-btn.active {
  border-color: color-mix(in srgb, var(--accent) 50%, var(--border));
  color: var(--accent);
  background: color-mix(in srgb, var(--accent) 12%, transparent);
}
.spin { animation: spin 0.9s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }

.row { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.sel, .inp { padding: 7px 10px; border-radius: 8px; border: 1px solid var(--border); background: var(--surface); font-size: 12px; color: var(--text); }
.dlsite-sel { flex-shrink: 0; min-width: 112px; }
.inp { min-width: 200px; }
.lookup-inp { min-width: 260px; font-family: var(--mono); }
.date-inp { min-width: 148px; }

.announce-panel {
  display: flex; flex-direction: column; gap: 10px; width: 100%;
}
.announce-row-top,
.announce-row-sub,
.cal-controls {
  display: flex; align-items: center; justify-content: space-between;
  gap: 10px; flex-wrap: wrap; width: 100%;
}
.announce-row-sub.release-sub {
  align-items: flex-end; justify-content: flex-start; gap: 14px;
}
.announce-status {
  display: inline-flex; align-items: center; gap: 8px;
}
.status-tag {
  display: inline-flex; align-items: center; gap: 5px;
  padding: 3px 10px; border-radius: var(--radius-pill);
  background: var(--surface-2); border: 1px solid var(--border);
  font-size: 12px; font-weight: 600; color: var(--muted);
}
.status-tag :deep(svg) { color: var(--accent); }
.announce-months-block,
.announce-seasons-block {
  display: flex; flex-direction: column; align-items: flex-start; gap: 6px;
}
.sub-label {
  font-size: 11px; font-weight: 600; color: var(--muted); padding-left: 2px;
}
.announce-year {
  display: inline-flex; align-items: center;
  padding: 2px 10px; border-radius: var(--radius-pill);
  background: var(--accent-soft);
  border: 1px solid color-mix(in srgb, var(--accent) 32%, var(--border));
  color: var(--accent);
  font-size: 13px; font-weight: 700; line-height: 1.4;
  letter-spacing: 0.02em;
}
.cal-bar { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }

/* 日历模式双栏分屏：左侧固定月历，右侧独立滚动作品流 */
.content-layout {
  flex: 1; min-height: 0; display: flex; flex-direction: column; width: 100%;
}
.content-layout.has-cal {
  flex-direction: row; height: 100%; overflow: hidden;
}
.cal-sidebar {
  flex: 0 0 284px; width: 284px; height: 100%; min-height: 0;
  padding: 16px 0 16px 16px; box-sizing: border-box;
  overflow-y: auto; overscroll-behavior: contain;
}
.cal-card {
  background: var(--surface); border: 1px solid var(--border);
  border-radius: 12px; padding: 14px;
  display: flex; flex-direction: column; gap: 12px;
}
.cal-card-head {
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
}
.cal-month-title {
  display: flex; flex-direction: column; align-items: center; gap: 2px;
}
.cal-month-title strong { font-size: 14px; font-weight: 700; color: var(--text); }
.cal-sub-stat { font-size: 11px; color: var(--muted); font-family: var(--mono); }
.cal-nav-btn {
  width: 28px; height: 28px; border-radius: 7px;
  border: 1px solid var(--border); background: var(--surface-2); color: var(--text);
  display: inline-flex; align-items: center; justify-content: center;
  transition: all 0.14s ease;
}
.cal-nav-btn:hover:not(:disabled) { border-color: var(--accent); color: var(--accent); }
.cal-nav-btn:disabled { opacity: 0.45; }

.cal-grid {
  display: grid; grid-template-columns: repeat(7, 1fr); gap: 4px;
}
.cal-wd, .cal-pad {
  height: 24px; display: flex; align-items: center; justify-content: center;
  font-size: 11px; font-weight: 600; color: var(--muted);
}
.cal-day {
  position: relative; height: 34px;
  display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 2px;
  border: 1px solid transparent; border-radius: 8px;
  background: transparent; color: var(--muted); font-size: 12px;
  transition: all 0.14s ease;
}
.cal-day.has {
  color: var(--text); font-weight: 600;
  background: var(--surface-2); border-color: color-mix(in srgb, var(--border) 75%, transparent);
}
.cal-day.has:hover:not(:disabled) {
  border-color: var(--accent); color: var(--accent);
  background: color-mix(in srgb, var(--accent) 10%, var(--surface));
}
.cal-day.today:not(.on) {
  border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
}
.cal-day.on {
  background: var(--accent); border-color: var(--accent); color: #fff; font-weight: 700;
  box-shadow: 0 2px 8px color-mix(in srgb, var(--accent) 35%, transparent);
}
.cal-day:disabled { opacity: 0.36; cursor: default; }
.cal-dot {
  width: 4px; height: 4px; border-radius: 50%; background: var(--accent);
}
.cal-day.on .cal-dot { background: #fff; }
.cal-dot.legend { display: inline-block; margin-right: 5px; vertical-align: middle; }

.cal-card-foot {
  display: flex; align-items: center; justify-content: space-between;
  padding-top: 10px; border-top: 1px solid color-mix(in srgb, var(--border) 65%, transparent);
  font-size: 11px; color: var(--muted);
}
.cal-today-link {
  font-size: 11px; font-weight: 600; color: var(--accent);
  padding: 2px 6px; border-radius: 4px;
}
.cal-today-link:hover:not(:disabled) { background: var(--accent-soft); }

.content-main {
  flex: 1; min-width: 0; min-height: 0;
  display: flex; flex-direction: column;
}
.content-layout.has-cal .content-main {
  height: 100%; overflow-y: auto; overscroll-behavior: contain;
}

@media (max-width: 920px) {
  .content-layout.has-cal { flex-direction: column; height: auto; overflow: visible; }
  .cal-sidebar { width: 100%; flex: none; height: auto; padding: 12px 16px 0; overflow: visible; }
  .content-layout.has-cal .content-main { height: auto; overflow: visible; }
}

.muted { font-size: 12px; color: var(--muted); }
.hint { margin: 10px 16px 0; font-size: 12px; color: var(--muted); }
.empty { padding: 48px 16px; text-align: center; color: var(--muted); }

/* 4:3 画廊卡片网格 */
.grid {
  display: grid; gap: 16px; padding: 16px;
  grid-template-columns: repeat(auto-fill, minmax(252px, 1fr));
}
.card {
  display: flex; flex-direction: column;
  border: 1px solid var(--border); border-radius: 12px;
  background: var(--surface); overflow: hidden; cursor: pointer;
  transition: transform 0.18s ease, box-shadow 0.18s ease, border-color 0.18s ease;
}
.card:hover {
  transform: translateY(-3px);
  box-shadow: 0 10px 26px rgba(0, 0, 0, 0.14);
  border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
}
.card.rank-top-1 { border-color: color-mix(in srgb, #f59e0b 55%, var(--border)); }
.card.rank-top-2 { border-color: color-mix(in srgb, #94a3b8 55%, var(--border)); }
.card.rank-top-3 { border-color: color-mix(in srgb, #d97706 50%, var(--border)); }

.cover-wrap {
  position: relative; width: 100%; aspect-ratio: 4 / 3;
  background: var(--surface-2); overflow: hidden;
}
.cover-img {
  width: 100%; height: 100%; object-fit: cover; display: block;
  transition: transform 0.28s ease, filter 0.26s ease;
}
.card:hover .cover-img { transform: scale(1.03); }
.cover-ph {
  width: 100%; height: 100%; display: flex; align-items: center; justify-content: center;
  color: var(--muted); opacity: 0.6;
}

.cover-badges-tl {
  position: absolute; top: 8px; left: 8px; z-index: 3;
  display: flex; align-items: center; gap: 5px;
}
.rank-pill {
  padding: 2px 7px; border-radius: 6px;
  font-size: 11px; font-weight: 800; font-family: var(--mono);
  color: #fff; background: rgba(15, 23, 42, 0.78); backdrop-filter: blur(6px);
  border: 1px solid rgba(255, 255, 255, 0.18);
}
.rank-pill.gold { background: linear-gradient(135deg, #f59e0b, #d97706); border-color: rgba(255, 255, 255, 0.35); }
.rank-pill.silver { background: linear-gradient(135deg, #94a3b8, #64748b); border-color: rgba(255, 255, 255, 0.35); }
.rank-pill.bronze { background: linear-gradient(135deg, #d97706, #9a3412); border-color: rgba(255, 255, 255, 0.3); }
.sale-pill {
  padding: 2px 7px; border-radius: 6px;
  font-size: 11px; font-weight: 800; color: #fff;
  background: #e11d48; box-shadow: 0 2px 6px rgba(225, 29, 72, 0.4);
}

.cover-actions {
  position: absolute; top: 8px; right: 8px; z-index: 4;
  display: flex; align-items: center; gap: 4px;
  opacity: 0; transform: translateY(-4px);
  transition: opacity 0.16s ease, transform 0.16s ease;
}
.card:hover .cover-actions { opacity: 1; transform: translateY(0); }
.cover-act-btn {
  width: 26px; height: 26px; border-radius: 6px;
  background: rgba(15, 23, 42, 0.82); backdrop-filter: blur(6px);
  border: 1px solid rgba(255, 255, 255, 0.22); color: #f8fafc;
  display: inline-flex; align-items: center; justify-content: center;
  transition: all 0.14s ease;
}
.cover-act-btn:hover { background: var(--accent); border-color: var(--accent); color: #fff; }

.rating-pill {
  position: absolute; left: 8px; bottom: 8px; z-index: 3;
  padding: 2px 8px; border-radius: var(--radius-pill);
  font-size: 11px; font-weight: 700; color: #fde68a;
  background: rgba(10, 14, 22, 0.78); backdrop-filter: blur(6px);
  border: 1px solid rgba(255, 255, 255, 0.16);
}

/* 防社死模糊效果 */
.card.blurred .cover-img { filter: blur(14px) brightness(0.82); transform: scale(1.08); }
.card.blurred:hover .cover-img { filter: blur(0) brightness(1); transform: scale(1.03); }
.blur-hint {
  position: absolute; inset: 0; z-index: 2;
  display: flex; align-items: center; justify-content: center; gap: 5px;
  font-size: 11px; font-weight: 600; color: rgba(255, 255, 255, 0.92);
  background: rgba(10, 14, 22, 0.28); pointer-events: none; transition: opacity 0.2s ease;
}
.card:hover .blur-hint { opacity: 0; }

.body {
  padding: 11px 13px 12px; display: flex; flex-direction: column; gap: 7px; flex: 1;
}
.release-date {
  font-size: 12px; font-weight: 700; color: #d97706; line-height: 1.3;
}
.name {
  font-size: 13.5px; font-weight: 700; line-height: 1.4; color: var(--text);
  display: -webkit-box; -webkit-line-clamp: 2; line-clamp: 2; -webkit-box-orient: vertical;
  overflow: hidden; min-height: 2.8em; transition: color 0.14s ease;
}
.card:hover .name { color: var(--accent); }

.sub-row {
  display: flex; align-items: center; justify-content: space-between; gap: 8px;
  min-height: 18px;
}
.maker-text {
  font-size: 11.5px; color: var(--muted);
  overflow: hidden; text-overflow: ellipsis; white-space: nowrap; min-width: 0;
}
.workno-chip {
  flex-shrink: 0; padding: 1px 6px; border-radius: 4px;
  font-size: 10.5px; font-family: var(--mono); color: var(--muted);
  background: var(--surface-2); border: 1px solid var(--border);
  transition: all 0.14s ease;
}
.workno-chip:hover { color: var(--accent); border-color: var(--accent); }

.price-row {
  margin-top: auto; padding-top: 8px;
  border-top: 1px solid color-mix(in srgb, var(--border) 60%, transparent);
  display: flex; align-items: baseline; gap: 8px; flex-wrap: wrap;
}
.release-pill {
  display: inline-flex; align-items: center; gap: 6px; align-self: flex-start;
  padding: 2px 8px; border-radius: 6px;
  background: color-mix(in srgb, var(--warn) 12%, var(--surface-2));
  border: 1px solid color-mix(in srgb, var(--warn) 28%, var(--border));
  color: var(--warn);
  font-size: 11px; font-weight: 600; line-height: 1.4;
}
.release-dot {
  width: 5px; height: 5px; border-radius: 50%; background: var(--warn); flex-shrink: 0;
}
.price-tbd {
  display: inline-flex; align-items: center;
  padding: 2px 8px; border-radius: 6px;
  background: var(--surface-2); border: 1px solid var(--border);
  font-size: 11.5px; font-weight: 600; color: var(--muted);
}
.price-now {
  font-size: 14px; font-weight: 800; color: var(--accent);
}
.price-orig {
  font-size: 11.5px; color: var(--muted); text-decoration: line-through;
}
.price-orig :deep(.now) { font-weight: 400; color: inherit; }
.price-row :deep(.price-text) { display: inline-flex; align-items: baseline; gap: 4px; }

.more { padding: 10px 16px 20px; text-align: center; }

/* 现代化弹窗 */
.modal-backdrop {
  position: fixed; inset: 0; z-index: 1000;
  background: rgba(10, 14, 22, 0.72); backdrop-filter: blur(8px); -webkit-backdrop-filter: blur(8px);
  display: flex; align-items: center; justify-content: center; padding: 20px;
}
.detail-sheet {
  position: relative; width: min(760px, 94vw); max-height: 88vh;
  background: var(--surface); border-radius: 16px; border: 1px solid var(--border);
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.35);
  display: flex; flex-direction: column; overflow: hidden;
}
.modal-close {
  position: absolute; top: 14px; right: 14px; z-index: 20;
  width: 34px; height: 34px; border-radius: 50%; border: 1px solid rgba(255, 255, 255, 0.25);
  background: rgba(0, 0, 0, 0.55); backdrop-filter: blur(8px); -webkit-backdrop-filter: blur(8px);
  color: #fff; display: flex; align-items: center; justify-content: center; cursor: pointer; transition: all 0.15s ease;
}
.modal-close:hover { background: rgba(0, 0, 0, 0.85); transform: scale(1.08); }
.sheet-hero.dlsite-hero { position: relative; height: 210px; background: var(--surface-2); flex-shrink: 0; overflow: hidden; }
.hero-img.dlsite-cover { width: 100%; height: 100%; object-fit: cover; display: block; filter: blur(0px); }
.hero-overlay {
  position: absolute; inset: 0;
  background: linear-gradient(to bottom, rgba(10, 14, 22, 0.35) 0%, rgba(10, 14, 22, 0.2) 40%, var(--surface) 100%);
}
.hero-badges { position: absolute; top: 14px; left: 18px; z-index: 5; display: flex; gap: 8px; }
.hero-badge { padding: 3px 10px; border-radius: var(--radius-pill); font-size: 11px; font-weight: 700; color: #fff; }
.hero-badge.age { background: #3b82f6; }
.hero-badge.age.r18 { background: #e11d48; }
.hero-badge.type { background: rgba(0, 0, 0, 0.65); backdrop-filter: blur(4px); }
.hero-badge.rating { background: #f59e0b; }
.hero-title-area { position: absolute; left: 24px; right: 24px; bottom: 12px; z-index: 5; display: flex; flex-direction: column; gap: 6px; }
.title-line { display: flex; align-items: flex-end; justify-content: space-between; gap: 12px; }
.game-title { margin: 0; font-size: 22px; font-weight: 800; color: var(--text); line-height: 1.25; flex: 1; min-width: 0; }
.tr-progress {
  flex: none;
  margin-bottom: 2px;
  padding: 2px 8px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: color-mix(in srgb, var(--surface) 88%, transparent);
  color: var(--accent);
  font-size: 12px;
  font-weight: 700;
  white-space: nowrap;
}
.game-meta-row { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.id-chip {
  display: inline-flex; align-items: center; gap: 5px; padding: 3px 10px; border-radius: var(--radius-sm);
  background: color-mix(in srgb, var(--surface-2) 90%, transparent); border: 1px solid var(--border);
  color: var(--muted); font-size: 12px; font-family: var(--mono); cursor: pointer;
}
.id-chip:hover { color: var(--accent); border-color: var(--accent); }
.price-chip-wrap { display: inline-flex; align-items: baseline; gap: 8px; }
.orig-price { font-size: 12px; color: var(--muted); text-decoration: line-through; }
.now-price { font-size: 16px; font-weight: 800; color: var(--accent); }
.discount-badge {
  font-size: 11px; font-weight: 700; color: #fff; background: #e11d48;
  padding: 1px 6px; border-radius: 4px;
}
.sheet-scroll { flex: 1; min-height: 0; overflow-y: auto; padding: 18px 24px 24px; display: flex; flex-direction: column; gap: 18px; }
.content-block { display: flex; flex-direction: column; gap: 10px; }
.block-title-row { display: flex; align-items: baseline; gap: 10px; }
.block-title {
  margin: 0; font-size: 14px; font-weight: 700; color: var(--text); display: flex; align-items: center; gap: 8px;
}
.block-title::before { content: ''; width: 3px; height: 14px; border-radius: 2px; background: var(--accent); display: inline-block; }
.block-sub { font-size: 11px; color: var(--muted); }
.summary-text { margin: 0; font-size: 13px; line-height: 1.65; color: var(--text); opacity: 0.92; white-space: pre-line; }

.spec-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 10px; }
.spec-tile { padding: 10px 14px; border-radius: var(--radius-md); background: var(--surface-2); border: 1px solid var(--border); display: flex; flex-direction: column; gap: 4px; }
.spec-label { font-size: 11px; color: var(--muted); }
.spec-value { font-size: 13px; font-weight: 700; color: var(--text); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.maker-row { display: flex; align-items: center; justify-content: space-between; gap: 6px; }
.maker-btn { padding: 1px 6px; font-size: 11px; }

.cast-block {
  padding: 12px 14px; border-radius: var(--radius-md); background: var(--surface-2);
  border: 1px solid var(--border); gap: 6px;
}
.cast-row { display: flex; gap: 10px; font-size: 12px; }
.cast-label { color: var(--muted); width: 72px; flex-shrink: 0; font-weight: 600; }
.cast-value { color: var(--text); font-weight: 500; }

.gallery-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 10px; }
.gallery-item {
  position: relative; aspect-ratio: 16 / 10; border-radius: 8px; overflow: hidden; cursor: zoom-in;
  background: var(--surface-2); border: 1px solid var(--border); transition: all 0.18s ease;
}
.gallery-item:hover { transform: translateY(-2px); border-color: var(--accent); }
.gallery-item img { width: 100%; height: 100%; object-fit: cover; display: block; }
.gallery-hover {
  position: absolute; inset: 0; background: rgba(0, 0, 0, 0.45);
  display: flex; flex-direction: column; align-items: center; justify-content: center;
  gap: 4px; color: #fff; font-size: 11px; opacity: 0; transition: opacity 0.15s ease;
}
.gallery-item:hover .gallery-hover { opacity: 1; }

.sheet-footer { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 12px 24px; border-top: 1px solid var(--border); background: var(--surface-2); flex-shrink: 0; }
.footer-left { display: flex; align-items: center; gap: 8px; }
.footer-right { display: flex; align-items: center; gap: 10px; margin-left: auto; }

.vn-quote-box {
  border-left: 3px solid var(--accent);
  background: color-mix(in srgb, var(--accent) 5%, var(--surface-2));
  padding: 12px 16px;
  border-radius: 0 8px 8px 0;
}

.lightbox-backdrop {
  position: fixed; inset: 0; z-index: 2500; background: rgba(5, 8, 12, 0.92);
  backdrop-filter: blur(10px); -webkit-backdrop-filter: blur(10px);
  display: flex; align-items: center; justify-content: center; padding: 30px; cursor: zoom-out;
}
.lightbox-content { display: flex; flex-direction: column; align-items: center; gap: 10px; }
.lightbox-counter { font-size: 12px; font-weight: 700; color: #fff; background: rgba(0, 0, 0, 0.65); padding: 3px 12px; border-radius: var(--radius-pill); backdrop-filter: blur(4px); }
.lightbox-nav {
  position: absolute; top: 50%; transform: translateY(-50%); width: 44px; height: 44px; border-radius: 50%;
  background: rgba(255, 255, 255, 0.15); border: 1px solid rgba(255, 255, 255, 0.3);
  color: #fff; display: flex; align-items: center; justify-content: center; cursor: pointer; transition: all 0.15s ease;
}
.lightbox-nav.prev { left: 24px; }
.lightbox-nav.next { right: 24px; }
.lightbox-nav:hover { background: rgba(255, 255, 255, 0.35); transform: translateY(-50%) scale(1.1); }
.lightbox-img { max-width: 92vw; max-height: 86vh; object-fit: contain; border-radius: 8px; box-shadow: 0 20px 60px rgba(0, 0, 0, 0.6); }
.lightbox-close {
  position: absolute; top: 20px; right: 24px; width: 40px; height: 40px; border-radius: 50%;
  background: rgba(255, 255, 255, 0.15); border: 1px solid rgba(255, 255, 255, 0.3);
  color: #fff; display: flex; align-items: center; justify-content: center; cursor: pointer;
  transition: all 0.15s ease;
}
.lightbox-close:hover { background: rgba(255, 255, 255, 0.35); transform: scale(1.1); }

:global(html.has-wallpaper) .detail-sheet {
  background: color-mix(in srgb, var(--surface) calc(var(--wp-panel) * 100%), transparent);
  backdrop-filter: blur(16px) saturate(140%); -webkit-backdrop-filter: blur(16px) saturate(140%);
  border: 1px solid color-mix(in srgb, var(--border) 60%, rgba(255, 255, 255, 0.45));
}
:global(html.has-wallpaper) .sheet-footer {
  background: color-mix(in srgb, var(--surface-2) calc((var(--wp-panel) * 0.7 + 0.25) * 100%), transparent);
  border-top-color: color-mix(in srgb, var(--border) 55%, transparent);
}
:global(html.has-wallpaper) .spec-tile,
:global(html.has-wallpaper) .cast-block {
  background: color-mix(in srgb, var(--surface) calc((var(--wp-panel) * 0.7 + 0.2) * 100%), transparent);
  border-color: color-mix(in srgb, var(--border) 55%, transparent);
}

:global(html.has-wallpaper) .seg-tabs {
  background: color-mix(in srgb, var(--surface) calc(var(--wp-panel) * 20% + 76%), transparent);
  border-color: color-mix(in srgb, var(--border) 68%, transparent);
}
:global(html.has-wallpaper) .cal-card {
  background: color-mix(in srgb, var(--surface) calc(var(--wp-panel) * 18% + 78%), transparent);
  border-color: color-mix(in srgb, var(--border) 62%, rgba(255, 255, 255, 0.35));
}
:global(html.has-wallpaper) .card {
  background: color-mix(in srgb, var(--surface) calc((var(--wp-panel) * 0.7 + 0.25) * 100%), transparent);
  border-color: color-mix(in srgb, var(--border) 60%, transparent);
}
:global(html.has-wallpaper) .card:hover {
  background: color-mix(in srgb, var(--surface) 92%, transparent);
  border-color: var(--accent);
}
:global(html.has-wallpaper) .maker-text,
:global(html.has-wallpaper) .price-orig {
  color: var(--text);
  opacity: 0.78;
}
</style>
