export const useUser = () => {
    const isLoggedIn = useState<boolean>('isLoggedIn', () => false)
    const user = useState<any>('user', () => null)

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

    const login = (userData?: any) => {
        isLoggedIn.value = true
        user.value = userData || { name: 'User' }
    }

    const logout = async () => {
        try {
            await $fetch(`${config.public.apiBase}/auth/logout`, {
                method: 'POST',
                credentials: 'include'
            })

            isLoggedIn.value = false
            user.value = null
        } catch (e) {
            console.error("Logout failed on server", e)
        }
    }

    const initAuth = async () => {
        if (process.client) {
            await fetchUser()
        }
    }

    const signup = async (userDetails: any) => {
        try {
            const data = await $fetch(`${config.public.apiBase}/auth/signup`, {
                method: 'POST',
                body: userDetails,
                credentials: 'include'
            })
            if (data) {
                // @ts-ignore
                user.value = data.user
                isLoggedIn.value = true
                return { success: true }
            }
        } catch (e: any) {
            console.error("Failed to signup", e)
            return { success: false, error: e.data || e.message }
        }
    }

    return {
        isLoggedIn,
        user,
        fetchUser,
        logout,
        initAuth,
        signup
    }
}
