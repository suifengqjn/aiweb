<script setup>
import { Check, ArrowRight } from 'lucide-vue-next'

defineEmits(['contact'])
const plans = [
  { name: '社群会员', title: '个人使用', audience: '短视频创作者、个人用户', description: '按创作流程挑选工具，了解多款软件的组合授权方式。', topics: ['会员覆盖的软件', '授权时长与设备数量', '社群交流与使用指导'] },
  { name: '工具代理', title: '渠道分销', audience: '渠道伙伴、创作者社群', description: '向自己的客户推荐软件，了解代理开通和客户服务流程。', topics: ['可代理的软件范围', '代理权限与招募规则', '客户授权与结算方式'] },
  { name: 'OEM 贴牌', title: '品牌定制', audience: '品牌方、运营团队', description: '使用自己的品牌推广软件，可咨询单款工具或全套工具的贴牌方案。', topics: ['品牌名称与图标替换', '单款或全套贴牌费用', '版本更新与技术支持'] },
  { name: '源码合伙人', title: '独立运营', audience: '开发团队、企业客户', description: '围绕自有业务进行二次开发，沟通源码交付与部署需求。', topics: ['源码交付范围', '二次开发与部署指导', '后续维护安排'] }
]
const comparison = [
  ['合作方向', ...plans.map(plan => plan.title)],
  ['适合人群', ...plans.map(plan => plan.audience)],
  ['授权需求', '个人使用', '渠道销售', '自有品牌', '源码开发'],
  ['重点咨询', '开通与续期', '渠道权限与结算', '贴牌范围与交付', '代码授权与维护']
]
</script>

<template>
  <section id="plans">
    <div class="wrap">
      <small>合作方案</small>
      <h2>选择适合你的合作方式</h2>
      <p>从个人使用到渠道分销，联系微信客服确认价格、权限和交付范围。</p>
      <div class="chain">OEM 贴牌总代 <ArrowRight/> 一级代理 <ArrowRight/> 下级代理</div>
      <div class="grid">
        <article v-for="(plan,i) in plans.slice(0,3)" :key="plan.name" :class="{hot:i===1}">
          <small>TIER 0{{ i+1 }}</small>
          <h3>{{ plan.name }}</h3>
          <strong>{{ plan.title }}</strong>
          <p>{{ plan.description }}</p>
          <ul>
            <li v-for="topic in plan.topics" :key="topic"><Check/>{{ topic }}</li>
          </ul>
          <button class="btn" @click="$emit('contact',plan.name)">咨询{{ plan.name }}</button>
        </article>
      </div>
      <div class="source">
        <div><small>TIER 04 · 源码合伙人</small><h3>源码交付，独立运营</h3><p>{{ plans[3].description }}</p></div>
        <ul><li v-for="topic in plans[3].topics" :key="topic"><Check/>{{ topic }}</li></ul>
        <button class="btn" @click="$emit('contact','源码合作')">咨询源码合作 <ArrowRight/></button>
      </div>
      <h2>合作权益对照</h2>
      <div class="scroll">
        <table>
          <thead><tr><th>对照项目</th><th v-for="plan in plans" :key="plan.name">{{ plan.name }}</th></tr></thead>
          <tbody><tr v-for="row in comparison" :key="row[0]"><td v-for="cell in row" :key="cell">{{ cell }}</td></tr></tbody>
        </table>
      </div>
    </div>
  </section>
</template>
