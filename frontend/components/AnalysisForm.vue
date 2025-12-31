<template>
  <form @submit.prevent="submitAnalysis" class="space-y-6">
    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      <div>
        <label for="resume" class="block text-sm font-semibold text-slate-700 mb-2">Your Resume</label>
        <textarea
          id="resume"
          v-model="resume"
          rows="12"
          class="w-full rounded-lg border-slate-200 focus:border-indigo-500 focus:ring-indigo-500 shadow-sm p-3 text-sm bg-slate-50 text-slate-900"
          placeholder="Paste your resume text here..."
        ></textarea>
      </div>
      <div>
        <label for="job_desc" class="block text-sm font-semibold text-slate-700 mb-2">Job Description</label>
        <textarea
          id="job_desc"
          v-model="jobDesc"
          rows="12"
          class="w-full rounded-lg border-slate-200 focus:border-indigo-500 focus:ring-indigo-500 shadow-sm p-3 text-sm bg-slate-50 text-slate-900"
          placeholder="Paste the job description here..."
        ></textarea>
      </div>
    </div>

    <div v-if="captchaError" class="text-red-600 text-sm text-center">{{ captchaError }}</div>

    <Turnstile ref="turnstileRef" :site-key="config.public.turnstileSiteKey" @verify="onCaptchaVerify" class="flex justify-center" />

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
import { useRuntimeConfig } from '#imports'
import Turnstile from './Turnstile.vue'

const config = useRuntimeConfig()

const props = defineProps<{
  initialResume?: string
  initialJobDesc?: string
  loading: boolean
}>()

const emit = defineEmits<{
  (e: 'analyze', payload: { resume: string; jobDesc: string; captchaToken: string }): void
}>()

const resume = ref('')
const jobDesc = ref('')
const captchaToken = ref('')
const captchaError = ref('')
const turnstileRef = ref<InstanceType<typeof Turnstile> | null>(null)

// Initialize from props or localStorage
onMounted(() => {
    resume.value = localStorage.getItem('resume_text') || ''
    jobDesc.value = localStorage.getItem('job_desc_text') || ''
})

// Watchers for persistence
watch(resume, (newVal) => localStorage.setItem('resume_text', newVal))
watch(jobDesc, (newVal) => localStorage.setItem('job_desc_text', newVal))

const onCaptchaVerify = (token: string) => {
    captchaToken.value = token
    captchaError.value = ''
}

const submitAnalysis = () => {
    if (!captchaToken.value) {
        captchaError.value = 'Please complete the CAPTCHA check'
        return
    }
    emit('analyze', { resume: resume.value, jobDesc: jobDesc.value, captchaToken: captchaToken.value })

    // Reset captcha after submission (token can only be used once)
    captchaToken.value = ''
    turnstileRef.value?.reset()
}
</script>
