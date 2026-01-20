import { defineStore } from 'pinia'
import { LastAnalysisResult, User } from "../types/auth";
import { ProfileResponse } from "../types/apiResponse";

export const useUserStore = defineStore('user', () => {
    const isAuthFinished = ref(false)
    const config = useRuntimeConfig()

    const userLastAnalysis = computed(() => user.value && user.value.last_analysis_result ? {
        form_resume: user.value.last_analysis_result.form_resume ?? '',
        form_job_description: user.value.last_analysis_result.form_job_description ?? '',
        score: user.value.last_analysis_result.score ?? 0,
        missing_keywords: user.value.last_analysis_result.missing_keywords ?? null,
        ai_suggestions: user.value.last_analysis_result.ai_suggestions ?? '',
        optimized_resume: user.value.last_analysis_result.optimized_resume ?? '',
    } as LastAnalysisResult : null)

    const isLoggedIn = computed(() => user.value && user.value.id !== null)
    const hasTokens = computed(() => (user.value?.daily_credits ?? 0) > 0 || (user.value?.credits ?? 0) > 0)

    const login = async (loginData: any) => {
        try {
            const data: any = await $fetch(`${config.public.apiBase}/auth/login`, {
                method: 'POST',
                body: loginData,
                credentials: 'include'
            })

            localStorage.setItem('access_token', data.token)
            await fetchUser()

            return { success: true }
        } catch (e: any) {
            console.error("Login failed", e)
            return { success: false, error: e.data?.message || e.message }
        }
    }

    const fetchAccessToken = async () => {
        const { token } = await $fetch(`${config.public.apiBase}/auth/refresh`, {
            credentials: 'include',
            method: 'POST',
        })

        if (!token) {
            throw new Error('Failed to fetch access token')
        }

        localStorage.setItem('access_token', token)
    }

    const logout = async () => {
        try {
            await $fetch(`${config.public.apiBase}/auth/logout`, {
                method: 'POST',
                credentials: 'include'
            })

            user.value = null
            localStorage.removeItem('access_token')
        } catch (e) {
            console.error("Logout failed on server", e)
        }
    }

    const initAuth = async () => {
        if (process.client) {
            try {
                await fetchAccessToken()
                await fetchUser()
            } catch (e) {
                logout()
            } finally {
                isAuthFinished.value = true
            }
        }
    }

    const signup = async (userDetails: any) => {
        try {
            await $fetch(`${config.public.apiBase}/auth/register`, {
                method: 'POST',
                body: userDetails,
                credentials: 'include'
            })

            return { success: true }
        } catch (e: any) {
            console.error("Failed to signup", e)
            return { success: false, error: e.data?.message || e.message }
        }
    }

    const resendVerification = async (email: string) => {
        try {
            await $fetch(`${config.public.apiBase}/auth/resend-verification`, {
                method: 'POST',
                body: { email },
            })
            return { success: true }
        } catch (e: any) {
            console.error("Failed to resend verification", e)
            return { success: false, error: e.data?.message || e.message }
        }
    }

    const user = ref<User|null>(null)
    const fetchUser = async () => {
        try {
            const token = localStorage.getItem('access_token')
            if (!token) {
                user.value = null

                return;
            }

            const data = await $fetch(`${config.public.apiBase}/profile`, {
                headers: {
                    'Authorization': `Bearer ${token}`
                },
                credentials: 'include'
            }) as ProfileResponse

            let lastAnalysis: LastAnalysisResult | null = null
            if (data.last_analysis_result) {
                const dataLastAnalysisResult = data.last_analysis_result
                lastAnalysis = {
                    form_resume: dataLastAnalysisResult.form_resume ?? '',
                    form_job_description: dataLastAnalysisResult.form_job_description ?? '',
                    score: dataLastAnalysisResult.score ?? 0,
                    missing_keywords: dataLastAnalysisResult.missing_keywords ?? null,
                    ai_suggestions: dataLastAnalysisResult.ai_suggestions ?? '',
                    optimized_resume: dataLastAnalysisResult.optimized_resume ?? '',
                }
            }

            user.value = {
                id: data.id,
                email: data.email,
                username: data.username,
                credits: data.credits,
                daily_credits: data.daily_credits,
                last_analysis_result: lastAnalysis,
            } as User
        } catch (e) {
            user.value = null

            throw e
        }
    }

    // const areResumeOrJobDescriptionsSameAsUsers = (resume: string, jobDescription: string) => {
    //     if (!userLastAnalysis.value) {
    //         return false;
    //     }
    //
    //
    // }

    return {
        user,
        userLastAnalysis,
        isLoggedIn,
        hasTokens,
        login,
        logout,
        fetchAccessToken,
        isAuthFinished,
        initAuth,
        signup,
        resendVerification,
        fetchUser,
    }
})
