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

    const handleApiError = (err: any, defaultMsg: string) => {
        if (err.statusCode === 400 || err.response?.status === 400) {
            error.value = err.data || err.message || defaultMsg
        } else if (err.statusCode === 401 || err.response?.status === 401) {
            error.value = "To continue analyzing your resume, please login."
        } else if (err.statusCode === 403 || err.response?.status === 403) {
            error.value = "You have reached your daily limit of 5 analyses."
        } else {
            error.value = defaultMsg + (err.message ? ': ' + err.message : '')
        }
    }

    const analyze = async ({ resume, jobDesc }: { resume: string; jobDesc: string }) => {
        loading.value = true
        error.value = null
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
        error,
        results,
        optimizedResume,
        currentResume,
        currentJobDesc,
        analyze,
        optimize,
        restoreState
    }
})
