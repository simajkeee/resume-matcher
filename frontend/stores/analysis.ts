import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAnalysisStore = defineStore('analysis', () => {
    const { apiFetch } = useApi()

    const loading = ref(false)
    const optimizing = ref(false)
    const error = ref<string | null>(null)
    const results = ref<any>(null)
    const optimizedResume = ref<string | null>(null)
    const currentResume = ref('')
    const currentJobDesc = ref('')
    const currentCaptchaToken = ref('')

    const handleApiError = (err: any, defaultMsg: string) => {
        if (err.statusCode === 401 || err.response?.status === 401) {
            error.value = "To continue analyzing your resume, please login."
        } else if (err.statusCode === 403 || err.response?.status === 403) {
            error.value = "You have reached your daily limit of 5 analyses."
        } else {
            error.value = defaultMsg + (err.message ? ': ' + err.message : '')
        }
    }

    const analyze = async ({ resume, jobDesc, captchaToken }: { resume: string; jobDesc: string; captchaToken: string }) => {
        loading.value = true
        error.value = null
        // Do not clear results here so they persist if 403 happens
        // results.value = null 
        // optimizedResume.value = null
        currentResume.value = resume
        currentJobDesc.value = jobDesc
        currentCaptchaToken.value = captchaToken

        // Persist inputs
        localStorage.setItem('resume_text', resume)
        localStorage.setItem('job_desc_text', jobDesc)

        try {
            const data: any = await apiFetch('/analyze', {
                method: 'POST',
                body: { resume, job_desc: jobDesc, captcha_token: captchaToken }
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

    const optimize = async () => {
        optimizing.value = true
        try {
            const data: any = await apiFetch('/optimize', {
                method: 'POST',
                body: { resume: currentResume.value, job_desc: currentJobDesc.value, captcha_token: currentCaptchaToken.value }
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

    const restoreState = () => {
        // Restore results
        const savedResults = localStorage.getItem('analysis_results_data')
        if (savedResults) {
            results.value = JSON.parse(savedResults)
        }

        // Restore optimized resume
        const savedOptimized = localStorage.getItem('optimized_resume_text')
        if (savedOptimized) {
            optimizedResume.value = savedOptimized
        }

        console.log(localStorage.getItem('resume_text'))
        // Restore inputs
        currentResume.value = localStorage.getItem('resume_text') || ''
        currentJobDesc.value = localStorage.getItem('job_desc_text') || ''
    }

    return {
        // State
        loading,
        optimizing,
        error,
        results,
        optimizedResume,
        currentResume,
        currentJobDesc,

        // Actions
        analyze,
        optimize,
        restoreState
    }
})
