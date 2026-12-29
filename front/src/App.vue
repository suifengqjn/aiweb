<script setup>
import { shallowRef, ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { ArrowRight, ChevronRight, Info, Play, Tag, X, MessageCircle, ChevronDown, Phone, Copy } from 'lucide-vue-next'
import { categories, product } from './catalog'
import { loadPaymentMethods } from './paymentMethods'
import Checkout from './Checkout.vue'
import Callback from './Callback.vue'
import Cooperation from './Cooperation.vue'

const apps = shallowRef([])
const descriptions = {
  core: '软件核心功能由 AI 完成',
  assistance: 'AI 仅用于辅助部分功能',
  free: '软件完全免费，没有任何限制'
}
const demo = computed(() => apps.value.find(app => app.category === 'core')?.video)
const sections = computed(() => Object.entries(categories).map(([key, title]) => ({
  key, title, description: descriptions[key],
  products: apps.value.filter(app => app.category === key)
})))
const loading = ref(true)
const failed = ref(false)
const modal = ref()
const selected = shallowRef()
const plan = shallowRef()
const subject = ref('')
const copied = ref(false)
const section = ref('#top')
const audiences = [
  ['刚开始做短视频', '先了解免费工具，准备创作素材。', 'free'],
  ['需要策划视频内容', '用智能编导整理选题和脚本。', 'core'],
  ['日常剪辑和发布', '按平台选择剪辑、裂变或发布工具。', 'assistance']
]
const minPrice = computed(() => Math.min(...apps.value.flatMap(app => app.plans.filter(p => !p.once).map(p => Number(p.price))).filter(Number.isFinite)))
const steps = ['选择软件', '查看教程或演示', '获取安装包', '联系微信开通授权']
const questions = [
  ['如何选择授权时长？','短期体验可选择日卡，日常使用可选月卡或年卡。点击软件查看可选卡种、有效期和设备数。'],
  ['可以先看使用效果吗？','在软件列表中点击「视频演示」观看操作流程。没有视频的工具可以查看软件介绍或咨询客服。'],
  ['更换电脑后如何使用？','在 AI 辅助软件中选择换机码。一次使用会清除全部绑定设备，请先联系客服确认适用的软件。'],
  ['免费软件如何下载？','进入免费软件栏目，点击软件下载。如果软件尚未提供下载链接，可通过微信向客服获取。'],
  ['怎样申请代理或贴牌合作？','在合作方案中选择合作类型，添加客服微信，说明想合作的软件、销售渠道和品牌需求。']
]
async function load() {
  loading.value = true
  failed.value = false
  try {
    const response = await fetch('/api/apps')
    if (!response.ok) throw new Error(response.status)
    const groups = await response.json()
    apps.value = Object.keys(categories).flatMap(key => groups[key].map(app => product(app, key)))
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}
function returnToDetails() {
  subject.value = ''
  nextTick(() => {
    const activePlan = modal.value.querySelector('input:checked')
    const target = activePlan || modal.value.querySelector('.checkout .btn')
    target?.focus()
  })
}
function updateSection() {
  const threshold = document.querySelector('header').offsetHeight + 20
  const inView = ['plans', 'tools'].find(id => document.getElementById(id).getBoundingClientRect().top <= threshold)
  section.value = '#' + (inView || 'top')
}
onUnmounted(() => window.removeEventListener('scroll', updateSection))
onMounted(async () => {
  loadPaymentMethods()
  window.addEventListener('scroll', updateSection, { passive: true })
  if (location.hash === '#order') openPayment()
  await load()
  await nextTick()
  document.getElementById(location.hash.slice(1))?.scrollIntoView({ behavior: 'instant' })
})
function openPayment() {
  subject.value = 'payment'
  if (!modal.value.open) nextTick(() => modal.value.showModal())
}
function details(app) {
  selected.value = app
  plan.value = app.plans[0]
  subject.value = ''
  nextTick(() => modal.value.showModal())
}
function contact(topic = '在线咨询') {
  subject.value = topic
  copied.value = false
  if (!modal.value.open) nextTick(() => modal.value.showModal())
  else nextTick(() => modal.value.querySelector('.close').focus())
}
async function copyTopic() {
  try {
    await navigator.clipboard.writeText('您好，我想咨询' + subject.value)
    copied.value = true
  } catch {
    window.getSelection().selectAllChildren(document.querySelector('#topic'))
  }
}
</script>

<template>
  <header>
    <div class="wrap bar">
      <a class="brand" href="#top"><img src="./mark.svg" alt="">九届科技</a>
      <nav aria-label="主导航">
        <a href="#top" :class="{active:!section || section==='#top'}">首页</a>
        <a href="#tools" :class="{active:section==='#tools'}">软件中心</a>
        <a href="#plans" :class="{active:section==='#plans'}">合作方案</a>
        <button @click="openPayment()">我的订单</button>
      </nav>
      <button class="join" @click="contact('加入九届科技社群')"><MessageCircle/>加入社群</button>
    </div>
  </header>
  <main id="top">
    <div class="hero">
      <div class="wrap scene">
        <h1>AI 短视频创作<br><em>从编导到发布</em></h1>
        <p class="intro">用 AI 策划脚本、剪辑视频、发布到多个平台。<br>按需选购单款软件，或加入九届科技创作社群。</p>
        <div class="actions">
          <a class="btn" href="#tools">浏览全部软件 <ArrowRight/></a>
          <a class="btn outline" href="#plans">了解合作方案</a>
        </div>
        <div class="benefits">
          <span v-if="Number.isFinite(minPrice)"><Tag/>授权 ¥{{ minPrice }} 起</span>
          <span><CirclePlay/>视频教程</span>
          <button @click="contact()"><MessageCircle/>微信客服</button>
        </div>
        <a v-if="demo" class="preview" :href="demo" target="_blank" rel="noopener noreferrer">
          <Play fill="currentColor"/>观看编导演示
        </a>
      </div>
    </div>

    <section id="tools" class="wrap">
      <h2>软件中心</h2>
      <p v-if="loading" role="status">正在加载软件…</p>
      <p v-else-if="failed" role="alert">软件列表加载失败。<button class="retry" @click="load">重新加载</button></p>
      <template v-else>
        <section v-for="group in sections" :id="'tools-'+group.key" :key="group.key" class="software-group">
          <h3>{{ group.title }}<span>（{{ group.description }}）</span></h3>
          <p v-if="!group.products.length">该栏目暂无软件</p>
          <div v-else class="catalog">
            <article v-for="app in group.products" :key="app.category+app.name" class="software">
              <div class="product-head">
                <span class="icon" :class="app.tone"><component :is="app.icon"/></span>
                <h4><button @click="details(app)">{{ app.name }}</button></h4>
                <div v-if="app.plans.length" class="cost"><strong>¥{{ app.plans[0].price }}</strong><small v-if="app.plans.length>1">起</small></div>
                <strong v-else-if="app.category==='free'" class="free">免费</strong>
              </div>
              <p>{{ app.summary }}</p>
              <div class="product-actions">
                <div class="links">
                  <a v-for="[label,url,icon] in app.links" :key="label" :href="url" rel="noopener noreferrer" target="_blank" :aria-label="app.name+' '+label">
                    <component :is="icon"/>{{ label.slice(2) }}
                  </a>
                </div>
                <button class="choose" @click="details(app)">
                  {{ app.plans.length > 1 ? '选择套餐' : '查看详情' }} <ChevronRight/>
                </button>
              </div>
            </article>
          </div>
        </section>
      </template>
    </section>

    <Cooperation @contact="contact"/>
    <section class="wrap">
      <small>使用流程</small><h2>四步开始使用</h2>
      <div class="steps"><b v-for="(step,i) in steps" :key="step"><span>{{ i+1 }}</span>{{ step }}</b></div>
      <small>适合人群</small><h2>从你的创作需求出发</h2>
      <div class="grid audience">
        <a v-for="[title,desc,key] in audiences" :key="key" :href="'#tools-'+key">
          <h3>{{ title }}</h3><p>{{ desc }}</p>
          <strong>{{ categories[key] }} <ArrowRight/></strong>
        </a>
      </div>
      <small>常见问题</small><h2>你可能想问的</h2>
      <details v-for="[q,a] in questions" :key="q"><summary>{{ q }} <ChevronDown/></summary><p>{{ a }}</p></details>
    </section>
    <section id="contact">
      <div><h2>加入九届科技 AI 工具社群</h2><p>微信扫码咨询软件授权、代理与品牌合作</p>
        <button class="btn" @click="contact('加入九届科技社群')">立即咨询加入 <ArrowRight/></button>
      </div>
      <img src="/images/weixin.png" alt="九届科技客服微信二维码">
    </section>
  </main>
  <footer><button @click="openPayment()">我的订单</button>© 九届科技 · AI 工具社群 <a href="#top">返回顶部 ↑</a></footer>
  <aside aria-label="客服咨询">
    <button @click="contact()"><MessageCircle/>在线咨询</button>
    <button @click="contact('callback')"><Phone/>留电话咨询</button>
  </aside>
  <dialog ref="modal" :aria-label="subject==='payment' ? '订单与支付' : subject==='callback' ? '预约电话咨询' : subject ? '微信联系客服' : selected?.name" @click.self="modal.close()" @close="selected=null;subject=''">
    <div class="dialog-body">
      <button class="close" aria-label="关闭" @click="modal.close()"><X/></button>
      <Callback v-if="subject==='callback'" :apps="apps"/>
      <Checkout v-else-if="subject==='payment'" :app="selected" :plan="plan"
        @back="returnToDetails" @help="contact" />
      <div v-else-if="subject" class="wechat">
        <h3>微信联系客服</h3>
        <p id="topic">{{ subject }}</p>
        <img src="/images/weixin.png" alt="客服微信二维码">
        <p>扫码添加客服，或保存二维码后在微信中识别。</p>
        <button class="btn" @click="copyTopic"><Copy/>{{ copied ? '已复制咨询内容' : '复制咨询内容' }}</button>
        <button v-if="selected" class="back" @click="returnToDetails">返回软件详情</button>
      </div>
      <template v-else-if="selected">
        <div class="product-head">
          <span class="icon" :class="selected.tone"><component :is="selected.icon"/></span>
          <h3>{{ selected.name }}</h3>
        </div>
        <div class="sheet-content" tabindex="0" aria-label="软件说明和套餐">
          <p>{{ selected.summary }}</p>
          <div class="links">
            <a v-for="[label,url,icon] in selected.links" :key="label" :href="url" target="_blank" rel="noopener noreferrer"><component :is="icon"/>{{ label }}</a>
          </div>
          <fieldset v-if="selected.plans.length" class="options">
            <legend>{{ selected.plans.length>1 ? '选择授权套餐' : '授权详情' }}</legend>
            <label v-for="item in selected.plans" :key="item.acc_type">
              <input v-model="plan" type="radio" name="license" :value="item">
              <b>{{ item.label }}</b>
              <span>{{ item.desc }}</span>
              <strong>¥{{ item.price }}</strong>
            </label>
          </fieldset>
          <div v-if="selected.tips.length" class="tips">
            <p v-for="tip in selected.tips" :key="tip"><Info/>{{ tip }}</p>
          </div>
        </div>
        <div class="checkout">
          <span aria-live="polite" v-if="plan">{{ plan.label }}<strong>¥{{ plan.price }}</strong></span>
          <button v-if="plan" class="btn" @click="openPayment">立即购买 <ArrowRight/></button>
          <button v-else class="btn" @click="contact(selected.name)"><MessageCircle/>咨询客服</button>
        </div>
      </template>
    </div>
  </dialog>
</template>
