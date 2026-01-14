import { defineStore } from 'pinia'
import {computed, ComputedRef, ref} from 'vue'
import { toast } from 'vue-sonner'

export const useAnalysisStore = defineStore('analysis', () => {
    const { apiFetch } = useApi()

    const formResume = ref('')
    const formJobDesc = ref('')
    const score = ref(0)
    const missingKeywords = ref<string[]|null>([])
    const aiSuggestion = ref('')

    const analyzedResume = ref('')
    const analyzedJobDesc = ref('')

    const loading = ref(false)
    const optimizing = ref(false)
    const results = ref<any>(null)
    const optimizedResume = ref<string | null>(null)
    const showPaymentModal = ref(false)

    const formResumeTrimmed = computed(() => formResume.value.trim())
    const formJobDescTrimmed = computed(() => formJobDesc.value.trim())
    const inputsChanged = computed(() =>
        formResumeTrimmed.value && formJobDescTrimmed.value
            && (formResumeTrimmed.value !== analyzedResume.value || formJobDescTrimmed.value !== analyzedJobDesc.value)
    )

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
        analyzedResume.value = resume
        analyzedJobDesc.value = jobDesc

        try {
            const data: any = await apiFetch('/analyze', {
                method: 'POST',
                body: { resume, job_desc: jobDesc }
            })

            results.value = data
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
                    resume: analyzedResume.value,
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

    const restoreState = (lastAnalysisResult: LastAnalysisResult | null) => {
        if (!lastAnalysisResult) {
            score.value = 0
            missingKeywords.value = null
            aiSuggestion.value = ''
            return
        }

        formResume.value = lastAnalysisResult.form_resume
        formJobDesc.value = lastAnalysisResult.form_job_description
        score.value = lastAnalysisResult.score
        missingKeywords.value = lastAnalysisResult.missing_keywords
        aiSuggestion.value = lastAnalysisResult.ai_suggestions
    }

    return {
        formResume,
        formJobDesc,
        score,
        missingKeywords,
        aiSuggestion,
        optimizedResume,
        loading,
        optimizing,
        results,
        inputsChanged,
        showPaymentModal,
        analyze,
        optimize,
        restoreState
    }
})
