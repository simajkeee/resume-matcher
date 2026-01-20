<template>
  <div v-if="visible" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm">
    <div class="bg-white rounded-xl shadow-2xl w-full max-w-lg overflow-hidden relative animate-in fade-in zoom-in duration-300">

      <!-- Close Button -->
      <button @click="$emit('close')" class="absolute top-4 right-4 text-white/80 hover:text-white bg-white/10 hover:bg-white/20 rounded-full p-1.5 transition-all z-10 backdrop-blur-sm">
        <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="w-5 h-5"><line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line></svg>
      </button>

      <!-- Header -->
      <div class="bg-green-600 text-white p-5 text-center">
        <h2 class="text-xl font-bold mb-1">Elevate Your Career with AI Precision</h2>
        <p class="text-green-100 text-sm">Unlock the full potential of your resume</p>
      </div>

      <!-- Body -->
      <div class="p-5 space-y-4">
        <!-- Benefits List -->
        <ul class="space-y-2 text-sm">
          <li class="flex items-start gap-2.5">
            <div class="bg-green-100 p-0.5 rounded-full text-green-600 mt-0.5">
              <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>
            </div>
            <span class="text-slate-700 font-medium">Deep ATS keyword matching</span>
          </li>
          <li class="flex items-start gap-2.5">
             <div class="bg-green-100 p-0.5 rounded-full text-green-600 mt-0.5">
              <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>
            </div>
            <span class="text-slate-700 font-medium">Tailored bullet points for the specific job</span>
          </li>
          <li class="flex items-start gap-2.5">
             <div class="bg-green-100 p-0.5 rounded-full text-green-600 mt-0.5">
              <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"><polyline points="20 6 9 17 4 12"></polyline></svg>
            </div>
            <span class="text-slate-700 font-medium">3x higher interview chance</span>
          </li>
        </ul>

        <!-- Pricing Tier -->
        <div class="space-y-2">
          <p class="text-slate-500 text-xs text-center">Special New Year Offer (5 tokens = 1 optimization)</p>

          <!-- Single Tier: $20.26 (New Year Starter Pack) -->
          <div class="p-4 rounded-lg border-2 border-green-500 bg-gradient-to-br from-green-50 to-emerald-50 relative shadow-md">
            <span class="absolute -top-2 left-4 px-2 py-0.5 bg-gradient-to-r from-green-600 to-emerald-600 text-white text-[10px] font-semibold rounded-full">New Year Starter Pack</span>
            <div class="flex items-center justify-between mt-1">
              <div>
                <p class="font-bold text-slate-900 text-base">60 Tokens</p>
                <p class="text-sm text-slate-600">12 full optimizations</p>
                <p class="text-xs text-green-600 font-semibold mt-0.5">Best value for serious job seekers</p>
              </div>
              <div class="text-right">
                <span class="text-2xl font-bold text-slate-900">$20.26</span>
                <p class="text-[10px] text-slate-500">One-time payment</p>
              </div>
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
          class="w-full py-2.5 px-4 bg-gradient-to-r from-green-600 to-emerald-600 hover:from-green-700 hover:to-emerald-700 text-white font-bold rounded-lg shadow-lg hover:shadow-xl transform transition-all active:scale-[0.98] flex justify-center items-center text-sm disabled:opacity-50 disabled:cursor-not-allowed"
        >
          <span v-if="loading" class="mr-2 animate-spin">
             <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-6.219-8.56"></path></svg>
          </span>
          Purchase 60 Tokens for $20.26
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { toast } from 'vue-sonner'

const props = defineProps<{
  visible: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const { apiFetch } = useApi()
const loading = ref(false)

const packagePrice = 20.26

const startPayment = async () => {
    loading.value = true

    try {
        const data: any = await apiFetch('/payment/create', {
            method: 'POST',
            body: {
                amount: packagePrice,
                currency: 'usdttrc20'
            }
        })

        if (data.invoice_url) {
            window.location.href = data.invoice_url
        } else {
            toast.error('Payment creation failed. Please try again.')
        }

    } catch (e) {
        console.error(e)
        toast.error('Payment creation failed. Please try again.')
    } finally {
        loading.value = false
    }
}
</script>
