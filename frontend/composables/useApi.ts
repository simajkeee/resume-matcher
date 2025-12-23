export const useApi = () => {
    const config = useRuntimeConfig()
    const { logout } = useUserStore()

    const apiFetch = async (endpoint: string, options: any = {}) => {
        const url = `${config.public.apiBase}${endpoint}`
        try {
            return await $fetch(url, {
                ...options,
                credentials: 'include',
                onResponseError({ response }) {
                    if (response.status === 401) {
                        // Auto-logout on 401
                        logout()
                    }
                }
            })
        } catch (error: any) {
            // Re-throw the error so the component can handle other status codes or show a message
            // The 401 case is already handled via the side-effect above, 
            // but the promise will still reject, so the component's try/catch will catch it.
            // We might want to suppress the 401 error throw if we don't want the component to show "Session expired"
            // AND "Analysis failed" at the same time. 
            // However, usually we want to stop execution.
            throw error
        }
    }

    return { apiFetch }
}
