<template>
  <div v-if="visible" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm">
    <div class="bg-white rounded-xl shadow-2xl w-full max-w-lg overflow-hidden relative animate-in fade-in zoom-in duration-300">

      <!-- Close Button -->
      <button @click="$emit('close')" class="absolute top-4 right-4 text-slate-400 hover:text-slate-600 transition-colors z-10">
        <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="w-6 h-6"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
      </button>

      <!-- Header -->
      <div class="bg-indigo-600 text-white p-5 text-center">
        <h2 class="text-xl font-bold mb-1">Elevate Your Career with AI Precision</h2>
        <p class="text-indigo-100 text-sm">Unlock the full potential of your resume</p>
      </div>

      <!-- Body -->
      <div class="p-5 space-y-4">
        <!-- Benefits List -->
        <ul class="space-y-2 text-sm">
          <li class="flex items-start gap-2.5">
            <div class="bg-indigo-100 p-0.5 rounded-full text-indigo-600 mt-0.5">
              <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>
            </div>
            <span class="text-slate-700 font-medium">Deep ATS keyword matching</span>
          </li>
          <li class="flex items-start gap-2.5">
             <div class="bg-indigo-100 p-0.5 rounded-full text-indigo-600 mt-0.5">
              <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>
            </div>
            <span class="text-slate-700 font-medium">Tailored bullet points for the specific job</span>
          </li>
          <li class="flex items-start gap-2.5">
             <div class="bg-indigo-100 p-0.5 rounded-full text-indigo-600 mt-0.5">
              <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>
            </div>
            <span class="text-slate-700 font-medium">3x higher interview chance</span>
          </li>
        </ul>

        <!-- Pricing Tiers -->
        <div class="space-y-2">
          <p class="text-slate-500 text-xs text-center">Choose your package (2 tokens = 1 optimization)</p>

          <!-- Tier 1: $10 (Popular) -->
          <div
            @click="selectedTier = 'standard'"
            :class="[
              'p-3 rounded-lg border-2 cursor-pointer transition-all relative',
              selectedTier === 'standard'
                ? 'border-indigo-500 bg-indigo-50'
                : 'border-slate-200 hover:border-slate-300'
            ]"
          >
            <span class="absolute -top-2 left-4 px-1.5 py-0.5 bg-indigo-600 text-white text-[10px] font-semibold rounded-full">Most Popular</span>
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <div :class="[
                  'w-4 h-4 rounded-full border-2 flex items-center justify-center',
                  selectedTier === 'standard' ? 'border-indigo-500' : 'border-slate-300'
                ]">
                  <div v-if="selectedTier === 'standard'" class="w-2 h-2 rounded-full bg-indigo-500"></div>
                </div>
                <div>
                  <p class="font-semibold text-slate-800 text-sm">Standard</p>
                  <p class="text-xs text-slate-500">26 tokens (13 optimizations)</p>
                  <p class="text-[10px] text-green-600 font-medium">+6 bonus tokens!</p>
                </div>
              </div>
              <span class="text-lg font-bold text-slate-900">$10</span>
            </div>
          </div>

          <!-- Tier 2: $20 (Best Value) -->
          <div
            @click="selectedTier = 'premium'"
            :class="[
              'p-3 rounded-lg border-2 cursor-pointer transition-all relative',
              selectedTier === 'premium'
                ? 'border-indigo-500 bg-indigo-50'
                : 'border-slate-200 hover:border-slate-300'
            ]"
          >
            <span class="absolute -top-2 left-4 px-1.5 py-0.5 bg-green-600 text-white text-[10px] font-semibold rounded-full">Best Value</span>
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <div :class="[
                  'w-4 h-4 rounded-full border-2 flex items-center justify-center',
                  selectedTier === 'premium' ? 'border-indigo-500' : 'border-slate-300'
                ]">
                  <div v-if="selectedTier === 'premium'" class="w-2 h-2 rounded-full bg-indigo-500"></div>
                </div>
                <div>
                  <p class="font-semibold text-slate-800 text-sm">Premium</p>
                  <p class="text-xs text-slate-500">56 tokens (28 optimizations)</p>
                  <p class="text-[10px] text-green-600 font-medium">+16 bonus tokens!</p>
                </div>
              </div>
              <span class="text-lg font-bold text-slate-900">$20</span>
            </div>
          </div>
        </div>

        <!-- Payment Methods Icons -->
        <div class="flex justify-center gap-3 opacity-70">
           <!-- Crypto -->
            <div class="flex items-center gap-1 text-[10px] font-semibold text-slate-500 border px-1.5 py-0.5 rounded">
              <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"></circle><path d="M16 8h-6a2 2 0 1 0 0 4h4a2 2 0 1 1 0 4H8"></path><line x1="12" y1="18" x2="12" y2="22"></line><line x1="12" y1="2" x2="12" y2="6"></line></svg>
              <span>USDT TRC-20</span>
           </div>
        </div>

        <!-- CTA Button -->
        <button
          @click="startPayment"
          :disabled="loading"
          class="w-full py-2.5 px-4 bg-gradient-to-r from-indigo-600 to-violet-600 hover:from-indigo-700 hover:to-violet-700 text-white font-bold rounded-lg shadow-lg hover:shadow-xl transform transition-all active:scale-[0.98] flex justify-center items-center text-sm"
        >
          <span v-if="loading" class="mr-2 animate-spin">
             <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-6.219-8.56"></path></svg>
          </span>
          Purchase {{ tierInfo[selectedTier].tokens }} Tokens for ${{ tierInfo[selectedTier].price }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const props = defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const { apiFetch } = useApi()
const loading = ref(false)

type TierKey = 'standard' | 'premium'

const selectedTier = ref<TierKey>('standard')

const tierInfo: Record<TierKey, { price: number; tokens: number }> = {
  standard: { price: 10, tokens: 26 },
  premium: { price: 20, tokens: 56 }
}

const startPayment = async () => {
    loading.value = true
    const tier = tierInfo[selectedTier.value]

    try {
        const data: any = await apiFetch('/payment/create', {
            method: 'POST',
            body: {
                amount: tier.price,
                currency: 'usdttrc20'
            }
        })

        if (data.pay_address) {
             window.open(`https://nowpayments.io/payment/?paymentId=${data.payment_id}`, '_blank')
             alert(`Please send $${tier.price} in USDT TRC-20 to:\n${data.pay_address}\n\nOrder ID: ${data.order_id}\n\nYou will receive ${tier.tokens} tokens after payment confirmation.`)
             emit('close')
        }

    } catch (e) {
        console.error(e)
        alert('Payment creation failed. Please try again.')
    } finally {
        loading.value = false
    }
}
</script>
