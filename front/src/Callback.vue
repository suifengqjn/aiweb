<script setup>
import { ref } from 'vue'

defineProps({ apps: Array })
const phone = ref('')
const topic = ref('软件选购')
const status = ref('')
async function submit() {
  if (status.value === 'sending') return
  status.value = 'sending'
  try {
    const response = await fetch('/api/callback', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ phone: phone.value, topic: topic.value })
    })
    status.value = response.ok ? 'done' : 'failed'
  } catch {
    status.value = 'failed'
  }
}
</script>

<template>
  <h3>预约电话咨询</h3>
  <p v-if="status==='done'" role="status">已收到你的回电申请，请留意来电。</p>
  <form v-else @submit.prevent="submit">
    <label>手机号码
      <input v-model.trim="phone" type="tel" autocomplete="tel" inputmode="numeric" required
        pattern="1[3-9][0-9]{9}" maxlength="11" placeholder="请输入 11 位手机号">
    </label>
    <label>想咨询的内容
      <select v-model="topic">
        <option>软件选购</option>
        <option v-for="app in apps" :key="app.name">{{ app.name }}</option>
        <option>社群会员</option><option>代理合作</option><option>贴牌合作</option><option>源码合作</option>
      </select>
    </label>
    <p>提交后，九届科技客服将使用该号码联系你。</p>
    <p v-if="status==='failed'" role="alert">提交失败，请稍后重试或添加客服微信。</p>
    <button class="btn" :disabled="status==='sending'">{{ status==='sending' ? '正在提交…' : '提交回电申请' }}</button>
  </form>
</template>

<style scoped>
label { display:block; margin-top:16px; font-weight:600 }
input,select { width:100%; padding:12px; font:inherit; border:1px solid #b6d6cb; border-radius:10px; margin-top:6px; color:inherit; background:white }
</style>
