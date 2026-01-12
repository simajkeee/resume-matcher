<template>
  <form @submit.prevent="submitAnalysis" class="space-y-6">
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <div>
        <div class="flex justify-between items-center mb-2">
          <label for="resume" class="block text-sm font-semibold text-slate-700">Your Resume</label>
          <span class="text-xs" :class="resume.length > MAX_RESUME_LENGTH * 0.9 ? 'text-red-500' : 'text-slate-400'">
            {{ resume.length.toLocaleString() }} / {{ MAX_RESUME_LENGTH.toLocaleString() }}
          </span>
        </div>
        <textarea
          id="resume"
          v-model="resume"
          rows="12"
          :maxlength="MAX_RESUME_LENGTH"
          class="w-full rounded-lg border-slate-200 focus:border-indigo-500 focus:ring-indigo-500 shadow-sm p-3 text-sm bg-slate-50 text-slate-900"
          placeholder="Paste your resume text here..."
        ></textarea>
      </div>
      <div>
        <div class="flex justify-between items-center mb-2">
          <label for="job_desc" class="block text-sm font-semibold text-slate-700">Job Description</label>
          <span class="text-xs" :class="jobDesc.length > MAX_JOB_DESC_LENGTH * 0.9 ? 'text-red-500' : 'text-slate-400'">
            {{ jobDesc.length.toLocaleString() }} / {{ MAX_JOB_DESC_LENGTH.toLocaleString() }}
          </span>
        </div>
        <textarea
          id="job_desc"
          v-model="jobDesc"
          rows="12"
          :maxlength="MAX_JOB_DESC_LENGTH"
          class="w-full rounded-lg border-slate-200 focus:border-indigo-500 focus:ring-indigo-500 shadow-sm p-3 text-sm bg-slate-50 text-slate-900"
          placeholder="Paste the job description here..."
        ></textarea>
      </div>
    </div>

    <div class="flex justify-center pt-4">
      <button
        type="submit"
        :disabled="loading"
        class="inline-flex items-center px-8 py-3 border border-transparent text-base font-medium rounded-full shadow-sm text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 transition-all duration-200 hover:shadow-lg disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <span v-if="loading" class="mr-2">
            <svg class="animate-spin h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
        </span>
        {{ loading ? 'Analyzing...' : 'Analyze Match' }}
      </button>
    </div>
  </form>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'

const MAX_RESUME_LENGTH = 50000
const MAX_JOB_DESC_LENGTH = 30000

import { useAnalysisStore } from '@/stores/analysis'

const analysisStore = useAnalysisStore()

const props = defineProps<{
  // loading removed as we use store state directly or handled internally if needed, 
  // but kept compatible if parent passes it, though we will ignore it for store loading
  loading?: boolean 
}>()

const emit = defineEmits<{
  (e: 'analyze', payload: { resume: string; jobDesc: string }): void
}>()

const resume = ref('')
const jobDesc = ref('')

onMounted(() => {
    resume.value = localStorage.getItem('resume_text') || ''
    jobDesc.value = localStorage.getItem('job_desc_text') || ''
})

watch(resume, (newVal) => localStorage.setItem('resume_text', newVal))
watch(jobDesc, (newVal) => localStorage.setItem('job_desc_text', newVal))

const submitAnalysis = async () => {
    await analysisStore.analyze({ resume: resume.value, jobDesc: jobDesc.value })
    emit('analyze', { resume: resume.value, jobDesc: jobDesc.value })
}
</script>
