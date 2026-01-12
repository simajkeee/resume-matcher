import { defineStore } from 'pinia'

export const useUserStore = defineStore('user', () => {
    const isLoggedIn = ref(false)
    const config = useRuntimeConfig()

    const login = async (loginData: any) => {
        try {
            const data: any = await $fetch(`${config.public.apiBase}/auth/login`, {
                method: 'POST',
                body: loginData,
                credentials: 'include'
            })

            isLoggedIn.value = true
            localStorage.setItem('access_token', data.token)
            await fetchUser()
            return { success: true }
        } catch (e: any) {
            console.error("Login failed", e)
            return { success: false, error: e.data?.message || e.message }
        }
    }

    const fetchAccessToken = async () => {
        const data = await $fetch(`${config.public.apiBase}/auth/refresh`, {
            credentials: 'include',
            method: 'POST',
        })
        if (data) {
            isLoggedIn.value = true
            localStorage.setItem('access_token', data.token)
        }
    }

    const logout = async () => {
        try {
            await $fetch(`${config.public.apiBase}/auth/logout`, {
                method: 'POST',
                credentials: 'include'
            })

            isLoggedIn.value = false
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

    const user = ref<any>(null)

    const fetchUser = async () => {
        try {
            const token = localStorage.getItem('access_token')
            if (!token) {
                user.value = null
                return
            }
            const data = await $fetch(`${config.public.apiBase}/profile`, {
                headers: {
                    'Authorization': `Bearer ${token}`
                },
                credentials: 'include'
            })
            user.value = data
        } catch (e) {
            user.value = null

            throw e
        }
    }

    return {
        isLoggedIn,
        user,
        login,
        logout,
        fetchAccessToken,
        initAuth,
        signup,
        resendVerification,
        fetchUser
    }
})
