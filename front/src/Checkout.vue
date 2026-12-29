<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import { CheckCircle2, Copy, MessageCircle, ArrowRight } from 'lucide-vue-next'
import { paymentMethods as methods, methodError, loadPaymentMethods } from './paymentMethods'

const props = defineProps({ app: Object, plan: Object })
defineEmits(['back', 'help'])
const channels = { wx: '微信支付', zfb: '支付宝' }
const pending = ref('')
let storage
const temporary = ref(false)
const error = ref('')
const copied = ref(false)
const current = ref()
const expired = ref(false)
const history = ref([])
const storageKey = 'software-orders-v1'
const controller = new AbortController()
let timer

async function request(path, data) {
  let res
  try {
    res = await fetch('/api/pay/' + path, {
      method: data ? 'POST' : 'GET',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
      signal: controller.signal
    })
  } catch {
    throw new Error('连接支付服务失败，请检查网络后重试。')
  }
  if (res.status === 404) throw new Error(path === 'status' ? '找不到该订单，请联系客服。' : '支付接口不存在，请联系客服。')
  const result = await res.json().catch(() => null)
  if (!result || typeof result !== 'object') throw new Error('支付服务响应异常，请稍后重试或联系客服。')
  if (!res.ok) throw new Error(result.error || '支付请求失败，请稍后重试。')
  return result
}

function loadHistory() {
  for (const name of ['localStorage', 'sessionStorage']) {
    try {
      const candidate = window[name]
      const raw = candidate.getItem(storageKey)
      // Check write access before requesting a payment link.
      candidate.setItem(storageKey + '-check', '1')
      candidate.removeItem(storageKey + '-check')
      storage = candidate
      temporary.value = name === 'sessionStorage'
      try {
        const entries = JSON.parse(raw || '[]')
        if (Array.isArray(entries)) history.value = entries.filter(item => item?.token)
      } catch {
        history.value = []
      }
      return
    } catch {
      // A private browsing session may allow only session storage.
    }
  }
}

onMounted(() => {
  loadHistory()
  if (!storage) {
    error.value = '浏览器禁止保存订单，请允许网站存储后再支付。'
    return
  }
  if (!props.app && history.value.length) open(history.value[0])
  if (props.app) loadPaymentMethods()
})
onUnmounted(() => {
  controller.abort()
  clearTimeout(timer)
})

function store() {
  storage.setItem(storageKey, JSON.stringify(history.value))
}

async function create(platform) {
  if (pending.value || !storage || !methods.value?.[platform]) return
  pending.value = platform
  error.value = ''
  try {
    const result = await request('create', {
      name: props.app.name, db_name: props.app.db, acc_type: props.plan.acc_type, platform,
      mobile: /Android|iPhone|iPad|iPod|Mobile/i.test(navigator.userAgent),
      price: props.plan.price
    })
    if (!result.token || (platform === 'wx' ? !result.qr : !result.url)) {
      throw new Error('支付信息不完整，请刷新或联系客服。')
    }
    const entry = { ...result, label: props.plan.label, time: Date.now() }
    history.value = [entry, ...history.value].slice(0, 20)
    try {
      store()
    } catch {
      history.value.shift()
      error.value = '无法保存订单，请允许浏览器存储后重新下单。'
      return
    }
    open(entry)
    if (platform === 'zfb') window.location.assign(result.url)
  } catch (e) {
    error.value = e.message
  } finally {
    pending.value = ''
  }
}

function open(entry) {
  clearTimeout(timer)
  current.value = entry
  expired.value = false
  copied.value = false
  error.value = ''
  refresh()
}

async function refresh() {
  clearTimeout(timer)
  const entry = current.value
  if (!entry) return
  try {
    const result = await request('status', { token: entry.token })
    if (entry !== current.value) return
    Object.assign(entry, result)
    error.value = ''
    if (result.status === 'issued') {
      // The browser retains only the lookup credential, not the activation code.
      const saved = history.value.find(item => item.token === entry.token)
      delete saved.url
      delete saved.qr
      delete saved.code
      current.value = result
      store()
      return
    }
    if (Date.now() - entry.time < 30 * 60 * 1000) {
      timer = setTimeout(refresh, result.status === 'paid' ? 5000 : 3000)
    } else if (result.status === 'pending') {
      expired.value = true
      error.value = '支付链接已过期。若已扣款，请刷新结果或联系客服，避免重复付款。'
    }
  } catch {
    if (entry === current.value) error.value = '查询暂时失败，请稍后刷新支付结果。'
  }
}

function showList() {
  clearTimeout(timer)
  current.value = null
  error.value = ''
}

async function copyCode() {
  try {
    await navigator.clipboard.writeText(current.value.code)
    copied.value = true
  } catch {
    window.getSelection().selectAllChildren(document.querySelector('.license-code'))
  }
}
</script>

<template>
  <div class="payment">
    <h3>{{ current?.status==='issued' ? '购买成功' : current ? '订单详情' : app ? '确认订单' : '我的订单' }}</h3>
    <p v-if="temporary" role="status">仅当前标签页可查单，请在关闭前保存卡密。</p>
    <template v-if="current">
      <p>{{ current.name }} · {{ current.label }} · {{ channels[current.platform] }}</p>
      <strong class="total">¥{{ current.amount }}</strong>
      <div v-if="current.status==='issued'" role="status">
        <p><CheckCircle2/>已发放，请妥善保存卡密</p>
        <code class="license-code">{{ current.code }}</code>
        <button class="btn" @click="copyCode"><Copy/>{{ copied ? '已复制卡密' : '复制卡密' }}</button>
      </div>
      <p v-else-if="current.status==='paid'" role="status">已收到付款，正在发卡。请勿重复付款。</p>
      <template v-else-if="!expired">
        <template v-if="current.qr">
          <img :src="current.qr" alt="微信支付二维码">
          <p>请用微信扫码支付，付款后本页会自动显示卡密。</p>
        </template>
        <a v-else-if="current.url" class="btn" :href="current.url">前往支付宝 <ArrowRight/></a>
      </template>
      <button v-if="!current.code" class="back" @click="refresh">刷新支付结果</button>
      <button class="back" @click="showList">查看本机订单</button>
    </template>
    <template v-else-if="app">
      <p>{{ app.name }} · {{ plan.label }}</p>
      <p>{{ plan.desc }}</p>
      <strong class="total">¥{{ plan.price }}</strong>
      <p>支付后在本页领取卡密，也可在当前浏览器的「我的订单」中查询。</p>
      <p v-if="error" role="alert">{{ error }}</p>
      <template v-if="storage">
        <div v-if="methodError" role="alert">
          {{ methodError }}
          <button type="button" class="back" @click="loadPaymentMethods">重新加载</button>
        </div>
        <p v-else-if="!methods" role="status">正在加载支付方式…</p>
        <template v-else>
          <p v-if="pending" role="status">正在{{ pending==='wx' ? '获取微信支付二维码' : '打开支付宝' }}…</p>
          <button v-for="(title,key) in channels" :key="key" class="method" type="button"
            :disabled="!!pending || !methods[key]" @click="create(key)">
            {{ title }}<span>{{ methods[key] ? (key==='wx' ? '扫码支付' : '跳转支付') : '暂不可用' }}</span>
          </button>
        </template>
      </template>
      <button class="back" :disabled="pending" @click="$emit('back')">返回选套餐</button>
      <button v-if="history.length" :disabled="!!pending" class="back" @click="open(history[0])">最近订单</button>
    </template>
    <template v-if="!current && !app">
      <p>仅显示当前浏览器最近 20 笔订单。点击订单查询支付结果和卡密。</p>
      <p v-if="!history.length">暂无订单</p>
      <button v-for="entry in history" :key="entry.token" class="method" @click="open(entry)">
        <span>{{ entry.name }} · {{ entry.label }}<br>{{ new Date(entry.time).toLocaleString('zh-CN') }}</span>¥{{ entry.amount }}
      </button>
    </template>
    <p v-if="error && (current || !app)" role="alert">{{ error }}</p>
    <button :disabled="!!pending" class="help" @click="$emit('help',(current?.name || app?.name || '')+' 订单咨询')"><MessageCircle/>联系客服</button>
  </div>
</template>

<style scoped>
.payment { text-align:center }
.payment h3 { padding:0 32px 12px }
.payment p { margin-block:10px }
.payment img { display:block; width:min(230px,100%); margin:auto }
.total { display:block; font-size:30px; color:var(--green); margin-block:16px }
.method { display:flex; align-items:center; justify-content:space-between; width:100%; padding:14px; border:1px solid var(--line); margin-top:12px; border-radius:10px; font-weight:bold; text-align:left }
.method span { font-size:14px; font-weight:500 }
.method:disabled { color:var(--muted); background:var(--wash); cursor:not-allowed }
.method:enabled:hover { border-color:var(--green); background:#ebfbf5 }
.license-code { display:block; padding:14px; word-break:break-all; user-select:all; background:var(--wash); font-size:17px; border-radius:10px }
.payment .btn { width:100%; margin:15px auto 0 }
.back { margin:8px 8px 0; padding:0 4px }
.help { display:block; margin:auto; min-height:44px; font-size:14px }
.help svg,.payment p svg { margin-right:6px }
[role=alert] { color:#ad3817 }
</style>
