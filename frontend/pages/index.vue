<template>
  <div>
    <AnalysisForm
        :loading="loading"
        @analyze="handleAnalyze"
    />

    <div v-if="error" class="mt-8 p-4 rounded-lg bg-red-50 text-red-700 border border-red-200 text-center">
        {{ error }}
    </div>

    <AnalysisResults
        v-if="userStore.isLoggedIn && results"
        :score="results.score"
        :missing-keywords="results.missing_keywords"
        :suggestion="results.suggestion"
        :optimizing="optimizing"
        :optimized-resume="optimizedResume"
        @optimize="handleOptimize"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRuntimeConfig } from '#imports'
import { useRoute, useRouter } from 'vue-router'

const config = useRuntimeConfig()
const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const loading = ref(false)
const optimizing = ref(false)
const error = ref<string | null>(null)
const results = ref<any>(null)
const optimizedResume = ref<string | null>(null)

// Store inputs for optimization call
const currentResume = ref('')
const currentJobDesc = ref('')


const { apiFetch } = useApi()

const handleApiError = (err: any, defaultMsg: string) => {
    if (err.statusCode === 401 || err.response?.status === 401) {
         error.value = "To continue analyzing your resume, please login."
    } else {
         error.value = defaultMsg + (err.message ? ': ' + err.message : '')
    }
}

const handleAnalyze = async ({ resume, jobDesc }: { resume: string; jobDesc: string }) => {
    loading.value = true
    error.value = null
    results.value = null
    optimizedResume.value = null
    currentResume.value = resume
    currentJobDesc.value = jobDesc

    try {
        const data = await apiFetch('/analyze', {
            method: 'POST',
            body: { resume, job_desc: jobDesc }
        })
        results.value = data
        // Save results to localStorage
        localStorage.setItem('analysis_results_data', JSON.stringify(data))
    } catch (err: any) {
        handleApiError(err, 'Analysis failed')
    } finally {
        loading.value = false
    }
}

const handleOptimize = async () => {
    optimizing.value = true
    try {
        const data: any = await apiFetch('/optimize', {
            method: 'POST',
            body: { resume: currentResume.value, job_desc: currentJobDesc.value }
        })
        optimizedResume.value = data.optimized_resume
        // Save optimized state
        localStorage.setItem('optimized_resume_text', data.optimized_resume)
    } catch (err: any) {
        handleApiError(err, 'Optimization failed')
    } finally {
        optimizing.value = false
    }
}

// Restore state on mount
onMounted(() => {
    // Check for Google OAuth token
    const token = route.query.token as string
    if (token) {
        localStorage.setItem('access_token', token)
        userStore.isLoggedIn = true
        
        // Remove token from URL without refresh
        const query = { ...route.query }
        delete query.token
        router.replace({ query })
    }

    // No warmup needed for Cloud API


    const savedResults = localStorage.getItem('analysis_results_data')
    if (savedResults) {
        results.value = JSON.parse(savedResults)
    }
    const savedOptimized = localStorage.getItem('optimized_resume_text')
    if (savedOptimized) {
        optimizedResume.value = savedOptimized
    }
    
    // Also need to set current inputs from localStorage to ensure optimize button works if reloaded
    currentResume.value = localStorage.getItem('resume_text') || ''
    currentJobDesc.value = localStorage.getItem('job_desc_text') || ''
})
</script>
