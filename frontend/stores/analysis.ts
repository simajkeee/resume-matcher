import { defineStore } from 'pinia'
import { ref } from 'vue'
import { toast } from 'vue-sonner'

export const useAnalysisStore = defineStore('analysis', () => {
    const { apiFetch } = useApi()

    const loading = ref(false)
    const optimizing = ref(false)
    const results = ref<any>(null)
    const optimizedResume = ref<string | null>(null)
    const currentResume = ref('')
    const currentJobDesc = ref('')
    const showPaymentModal = ref(false)

    const handleApiError = (err: any, defaultMsg: string) => {
        const statusCode = err.statusCode || err.response?.status
        const backendMessage = typeof err.data === 'string' ? err.data.trim() : null

        let errorMessage: string

        if (statusCode === 400) {
            errorMessage = backendMessage || err.message || defaultMsg
        } else if (statusCode === 401) {
            errorMessage = "To continue analyzing your resume, please login."
        } else if (statusCode === 402) {
            errorMessage = "You've run out of credits. Purchase tokens to continue analyzing and optimizing your resume."
            showPaymentModal.value = true
        } else if (statusCode === 403) {
            errorMessage = "You have reached your daily limit of 5 analyses."
        } else if (statusCode === 429) {
            errorMessage = backendMessage || "Too many requests. Please wait a moment before trying again."
        } else if (statusCode === 500) {
            errorMessage = "Service temporarily unavailable. Please try again later."
        } else {
            errorMessage = backendMessage || defaultMsg
        }

        toast.error(errorMessage)
    }

    const analyze = async ({ resume, jobDesc }: { resume: string; jobDesc: string }) => {
        loading.value = true
        currentResume.value = resume
        currentJobDesc.value = jobDesc

        localStorage.setItem('resume_text', resume)
        localStorage.setItem('job_desc_text', jobDesc)

        try {
            const data: any = await apiFetch('/analyze', {
                method: 'POST',
                body: { resume, job_desc: jobDesc }
            })
            results.value = data
            localStorage.setItem('analysis_results_data', JSON.stringify(data))
        } catch (err: any) {
            handleApiError(err, 'Analysis failed')
        } finally {
            loading.value = false
        }
    }

    const optimize = async () => {
        optimizing.value = true
        try {
            const missingKeywords = results.value?.missing_keywords || []
            const data: any = await apiFetch('/optimize', {
                method: 'POST',
                body: {
                    resume: currentResume.value,
                    job_desc: currentJobDesc.value,
                    missing_keywords: missingKeywords,
                }
            })
            optimizedResume.value = data.optimized_resume
            localStorage.setItem('optimized_resume_text', data.optimized_resume)
        } catch (err: any) {
            handleApiError(err, 'Optimization failed')
        } finally {
            optimizing.value = false
        }
    }

    const restoreState = () => {
        const savedResults = localStorage.getItem('analysis_results_data')
        if (savedResults) {
            results.value = JSON.parse(savedResults)
        }

        const savedOptimized = localStorage.getItem('optimized_resume_text')
        if (savedOptimized) {
            optimizedResume.value = savedOptimized
        }

        console.log(localStorage.getItem('resume_text'))
        currentResume.value = localStorage.getItem('resume_text') || ''
        currentJobDesc.value = localStorage.getItem('job_desc_text') || ''
    }

    return {
        loading,
        optimizing,
        results,
        optimizedResume,
        currentResume,
        currentJobDesc,
        showPaymentModal,
        analyze,
        optimize,
        restoreState
    }
})
