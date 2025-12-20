export const useUser = () => {
    const isLoggedIn = useState<boolean>('isLoggedIn', () => false)
    const user = useState<any>('user', () => null)
    const token = useState<string | null>('token', () => null)

    const config = useRuntimeConfig()

    const fetchUser = async () => {
        try {
            const data = await $fetch(`${config.public.apiBase}/api/me`, {
                credentials: 'include'
            })
            if (data) {
                user.value = data
                isLoggedIn.value = true
                if (process.client) {
                    localStorage.setItem('isLoggedIn', 'true')
                }
            }
        } catch (e) {
            console.error("Failed to fetch user", e)
            logout()
        }
    }

    const login = (userData?: any, authToken?: string) => {
        isLoggedIn.value = true
        user.value = userData || { name: 'User' }
        if (process.client) {
            localStorage.setItem('isLoggedIn', 'true')
        }
    }

    const logout = () => {
        isLoggedIn.value = false
        user.value = null
        token.value = null
        if (process.client) {
            localStorage.removeItem('isLoggedIn')
        }
    }

    const initAuth = () => {
        if (process.client) {
            if (localStorage.getItem('isLoggedIn') === 'true') {
                isLoggedIn.value = true
            }
        }
    }

    return {
        isLoggedIn,
        user,
        token,
        fetchUser, // Export this!
        login,
        logout,
        initAuth
    }
}
