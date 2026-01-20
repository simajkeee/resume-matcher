export const useApi = () => {
    const config = useRuntimeConfig()
    const { logout, fetchAccessToken } = useUserStore()

    const apiFetch = async (endpoint: string, options: any = {}) => {
        const url = `${config.public.apiBase}${endpoint}`

        const getHeaders = () => {
            const headers: any = { ...options.headers }
            if (process.client) {
                const token = localStorage.getItem('access_token')
                if (token) {
                    headers['Authorization'] = `Bearer ${token}`
                }
            }

            return headers
        }

        try {
            return await $fetch(url, {
                ...options,
                headers: getHeaders(),
                credentials: 'include'
            })
        } catch (error: any) {
            if (error.response?.status === 401) {
                try {
                    await fetchAccessToken()
                    // Retry request with new token returned by fetchAccessToken or from localStorage
                    return await $fetch(url, {
                        ...options,
                        headers: getHeaders(),
                        credentials: 'include'
                    })
                } catch (e) {
                    // If refresh failed or retry failed, logout
                    logout()
                    throw error
                }
            }

            throw error
        }
    }

    return { apiFetch }
}
