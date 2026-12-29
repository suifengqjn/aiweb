import { shallowRef } from 'vue'

export const paymentMethods = shallowRef(null)
export const methodError = shallowRef('')
let inFlight
let loadedAt = 0

// Warm up with the catalog. A checkout opened during loading shares the request.
export function loadPaymentMethods() {
  if (inFlight) return inFlight
  if (paymentMethods.value && Date.now() - loadedAt < 60000) return
  methodError.value = ''
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), 8000)
  inFlight = fetch('/api/pay/methods', { cache: 'no-store', signal: controller.signal })
    .then(async response => {
      if (!response.ok) throw new Error()
      const methods = await response.json()
      if (typeof methods?.wx !== 'boolean' || typeof methods?.zfb !== 'boolean') throw new Error()
      paymentMethods.value = methods
      loadedAt = Date.now()
    })
    .catch(() => {
      paymentMethods.value = null
      methodError.value = '支付方式加载失败，请检查网络后重试。'
    })
    .finally(() => {
      clearTimeout(timer)
      inFlight = null
    })
  return inFlight
}
