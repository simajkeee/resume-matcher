import { defineStore } from 'pinia'

export const useUserStore = defineStore('user', () => {
    const isLoggedIn = ref(false)
    const user = ref<any>(null)
    const config = useRuntimeConfig()

    const fetchUser = async () => {
        try {
            const data = await $fetch(`${config.public.apiBase}/api/me`, {
                credentials: 'include'
            })
            if (data) {
                user.value = data
                isLoggedIn.value = true
            }
        } catch (e) {
            console.error("Failed to fetch user", e)
            logout()
        }
    }

    const login = async (loginData: any) => {
        const { token: access_token } = await $fetch(`${config.public.apiBase}/auth/login`, {
            method: 'POST',
            body: loginData,
            credentials: 'include'
        })

        localStorage.setItem('access_token', access_token)
    }

    const logout = async () => {
        console.log('logged out')
        // try {
        //     await $fetch(`${config.public.apiBase}/auth/logout`, {
        //         method: 'POST',
        //         credentials: 'include'
        //     })

        //     isLoggedIn.value = false
        //     user.value = null
        // } catch (e) {
        //     console.error("Logout failed on server", e)
        // }
    }

    const initAuth = async () => {
        if (process.client) {
            await fetchUser()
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
            return { success: false, error: e.data || e.message }
        }
    }

    return {
        isLoggedIn,
        user,
        fetchUser,
        login,
        logout,
        initAuth,
        signup
    }
})
