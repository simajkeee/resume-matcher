import { defineStore } from 'pinia'
import {computed, ref} from 'vue'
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

    const optimizeResume = ref('')
    const optimizeJobDesc = ref('')

    const loading = ref(false)
    const optimizing = ref(false)
    const optimizedResume = ref<string | null>(null)
    const showPaymentModal = ref(false)

    const formResumeTrimmed = computed(() => formResume.value.trim())
    const formJobDescTrimmed = computed(() => formJobDesc.value.trim())

    const analyzeReady = computed(() =>
        formResumeTrimmed.value && formJobDescTrimmed.value
            && (formResumeTrimmed.value !== analyzedResume.value || formJobDescTrimmed.value !== analyzedJobDesc.value)
    )

    const optimizeReady = computed(() =>
        formResumeTrimmed.value && formJobDescTrimmed.value
            && (formResumeTrimmed.value !== optimizeResume.value || formJobDescTrimmed.value !== optimizeJobDesc.value)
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
            triggerPaymentModal()

            return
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

    const triggerPaymentModal = (msg = "You've run out of credits. Purchase tokens to continue analyzing and optimizing your resume.") => {
        showPaymentModal.value = true

        toast.error(msg)
    }

    const analyze = async (resume: string, jobDesc : string) => {
        loading.value = true

        try {
            const data: any = await apiFetch('/analyze', {
                method: 'POST',
                body: { resume, job_desc: jobDesc }
            })

            analyzedResume.value = resume.trim()
            analyzedJobDesc.value = jobDesc.trim()

            score.value = data.score
            missingKeywords.value = data.missing_keywords
            aiSuggestion.value = data.suggestion
        } catch (err: any) {
            handleApiError(err, 'Analysis failed')
        } finally {
            loading.value = false
        }
    }

    const optimize = async (resume: string, jobDesc : string) => {
        optimizing.value = true
        try {
            const data: any = await apiFetch('/optimize', {
                method: 'POST',
                body: {
                    resume: formResume.value,
                    job_desc: formJobDesc.value,
                    missing_keywords: missingKeywords.value,
                }
            })

            optimizeResume.value = resume.trim()
            optimizeJobDesc.value = jobDesc.trim()

            optimizedResume.value = data.optimized_resume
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
            optimizedResume.value = ''
            return
        }

        formResume.value = lastAnalysisResult.form_resume
        formJobDesc.value = lastAnalysisResult.form_job_description
        score.value = lastAnalysisResult.score
        missingKeywords.value = lastAnalysisResult.missing_keywords
        aiSuggestion.value = lastAnalysisResult.ai_suggestions
        optimizedResume.value = lastAnalysisResult.optimized_resume
    }

    return {
        formResume,
        formJobDesc,

        analyzedResume,
        analyzedJobDesc,
        optimizeResume,
        optimizeJobDesc,

        score,
        missingKeywords,
        aiSuggestion,
        optimizedResume,
        loading,
        optimizing,
        analyzeReady,
        optimizeReady,
        showPaymentModal,

        analyze,
        optimize,
        restoreState,
        triggerPaymentModal,
    }
}, {
    persist: {
        pick: [
            'formResume',
            'formJobDesc',
            'analyzedResume',
            'analyzedJobDesc',
            'optimizeResume',
            'optimizeJobDesc',
        ]
    }
})
