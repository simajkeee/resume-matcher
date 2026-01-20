<template>
  <div class="mt-8 border-t border-slate-100 pt-8 animate-fade-in-up">
    <!-- Score Row -->
    <div v-if="score && score > 0" class="mb-8 text-center">
        <div class="inline-flex items-center justify-center p-4 bg-white rounded-full shadow-lg border-4" :class="scoreColorBorder">
            <span class="text-4xl font-bold" :class="scoreColorText">{{ score }}%</span>
            <span class="ml-2 text-slate-500 font-medium">Match</span>
        </div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-8">
        <!-- Missing Keywords -->
        <div class="bg-red-50 rounded-xl p-6 border border-red-100">
            <h3 class="text-lg font-semibold text-red-800 mb-4 flex items-center">
                <svg class="w-5 h-5 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"></path></svg>
                Missing Keywords
            </h3>
            <div v-if="missingKeywords" class="flex flex-wrap gap-2">
                <span v-for="keyword in missingKeywords" :key="keyword" class="px-3 py-1 bg-white text-red-600 rounded-full text-sm font-medium shadow-sm border border-red-100">
                    {{ keyword }}
                </span>
                <span v-if="missingKeywords.length === 0" class="text-slate-500 text-sm">No critical keywords missing!</span>
            </div>
        </div>

        <!-- Suggestion -->
        <div class="bg-blue-50 rounded-xl p-6 border border-blue-100">
            <h3 class="text-lg font-semibold text-blue-800 mb-4 flex items-center">
                <svg class="w-5 h-5 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
                AI Suggestion
            </h3>
            <p class="text-slate-700 leading-relaxed">{{ aiSuggestion }}</p>
        </div>
    </div>

    <!-- Optimization Section -->
    {{ optimizedResume ? optimizedResume.length : 0 }}
    <div id="optimization-container" class="mt-8">
        <div v-if="!optimizedResume" class="text-center">
             <button
                @click="handleOptimize"
                :disabled="optimizing"
                class="inline-flex items-center px-6 py-3 border border-transparent text-base font-medium rounded-md shadow-sm text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 transition-colors duration-200 disabled:opacity-50"
            >
                <svg v-if="!optimizing" class="w-5 h-5 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"></path></svg>
                <svg v-else class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
                {{ optimizing ? 'Generating optimized version...' : 'Get Optimized Version' }}
            </button>
        </div>

        <div v-else class="bg-slate-50 rounded-xl p-6 border border-slate-200 animate-fade-in-up">
            <div class="flex items-center justify-between mb-4">
                <h3 class="text-lg font-semibold text-slate-800 flex items-center">
                    <svg class="w-5 h-5 mr-2 text-indigo-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"></path></svg>
                    Optimized Resume Version
                </h3>
                <button
                    @click="handleOptimize"
                    :disabled="optimizing"
                    class="inline-flex items-center px-4 py-2 text-sm font-medium rounded-md text-indigo-600 bg-indigo-100 hover:bg-indigo-200 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 transition-colors duration-200 disabled:opacity-50"
                >
                    <svg v-if="!optimizing" class="w-4 h-4 mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path></svg>
                    <svg v-else class="animate-spin w-4 h-4 mr-1" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
                    {{ optimizing ? 'Regenerating...' : 'Regenerate' }}
                </button>
            </div>
            <div class="bg-white p-4 rounded-lg border border-slate-200 text-slate-700 whitespace-pre-wrap font-mono text-sm leading-relaxed">{{ optimizedResume }}</div>
        </div>
    </div>

    <PaymentModal 
        :visible="isPaymentModalVisible" 
        @close="isPaymentModalVisible = false"
    />
  </div>
</template>

<script setup lang="ts">
import {computed, ref} from 'vue'
import { storeToRefs } from 'pinia'
import { toast } from "vue-sonner";

import PaymentModal from './PaymentModal.vue'

const emit = defineEmits(['optimize'])

const analysisStore = useAnalysisStore()
const {
  formResume,
  formJobDesc,
  score,
  missingKeywords,
  aiSuggestion,
  optimizedResume,
  optimizing,
  analyzeReady,
  optimizeReady
} = storeToRefs(analysisStore)
const { user } = storeToRefs(useUserStore())

const isPaymentModalVisible = ref(false)
const scoreColorBorder = computed(() => {
  if (score.value <= 50) {
    return 'border-red-500'
  }

  return score.value >= 80 ? 'border-green-500' : 'border-yellow-500'
})

const scoreColorText = computed(() => {
  if (score.value <= 50) {
    return 'border-red-600'
  }

  return score.value >= 80 ? 'border-green-600' : 'border-yellow-600'
})

const handleOptimize = async () => {
    if (user.value.credits === 0) {
      isPaymentModalVisible.value = true
      return
    }

    if (analyzeReady.value) {
      return toast.info('New version of resume or job description is provided. To continue, please re-analyze the resume and job description.')
    }

    // if (optimizeReady.value === false) {
    //   return toast.info('Please update resume or job descriptions to analyze')
    // }

    await analysisStore.optimize(formResume.value, formJobDesc.value)
    emit('optimize')
}
</script>
