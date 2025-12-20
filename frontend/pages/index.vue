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
        v-if="results"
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
import { useUser, useRuntimeConfig } from '#imports'

const config = useRuntimeConfig()

const loading = ref(false)
const optimizing = ref(false)
const error = ref<string | null>(null)
const results = ref<any>(null)
const optimizedResume = ref<string | null>(null)

// Store inputs for optimization call
const currentResume = ref('')
const currentJobDesc = ref('')

const { logout } = useUser()
const { apiFetch } = useApi()

const handleAnalyze = async ({ resume, jobDesc }: { resume: string; jobDesc: string }) => {
    loading.value = true
    error.value = null
    results.value = null
    optimizedResume.value = null
    currentResume.value = resume
    currentJobDesc.value = jobDesc

    try {
        const data = await apiFetch('/api/analyze', {
            method: 'POST',
            body: { resume, job_desc: jobDesc }
        })
        results.value = data
        // Save results to localStorage
        localStorage.setItem('analysis_results_data', JSON.stringify(data))
    } catch (err: any) {
        if (err.statusCode === 401 || err.response?.status === 401) {
             error.value = "Session expired. Please log in again."
        } else {
             error.value = err.message || 'Analysis failed. Please try again.'
        }
    } finally {
        loading.value = false
    }
}

const handleOptimize = async () => {
    optimizing.value = true
    try {
        const data: any = await apiFetch('/api/optimize', {
            method: 'POST',
            body: { resume: currentResume.value, job_desc: currentJobDesc.value }
        })
        optimizedResume.value = data.optimized_resume
        // Save optimized state
        localStorage.setItem('optimized_resume_text', data.optimized_resume)
    } catch (err: any) {
        if (err.statusCode === 401 || err.response?.status === 401) {
             error.value = "Session expired. Please log in again."
        } else {
            error.value = 'Optimization failed. ' + (err.message || '')
        }
    } finally {
        optimizing.value = false
    }
}

// Restore state on mount
onMounted(() => {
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
