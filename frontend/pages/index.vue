<template>
  <div>
    <AnalysisForm
        :loading="analysisStore.loading"
        @analyze="analysisStore.analyze"
    />

    <div v-if="analysisStore.error" class="mt-8 p-4 rounded-lg bg-red-50 text-red-700 border border-red-200 text-center">
        {{ analysisStore.error }}
    </div>

    <AnalysisResults
        v-if="userStore.isLoggedIn && analysisStore.results"
        :score="analysisStore.results.score"
        :missing-keywords="analysisStore.results.missing_keywords"
        :suggestion="analysisStore.results.suggestion"
        :optimizing="analysisStore.optimizing"
        :optimized-resume="analysisStore.optimizedResume"
        @optimize="handleOptimize"
    />
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const analysisStore = useAnalysisStore()

const handleOptimize = async () => {
    // Optimization is triggered within AnalysisResults component
    // We just need to refresh user data (credits) here
    await userStore.fetchUser()
}

// Helper to get cookie value
function getCookie(name: string): string | null {
    const match = document.cookie.match(new RegExp('(^| )' + name + '=([^;]+)'))
    return match ? match[2] : null
}

// Restore state on mount
onMounted(async () => {
    // Check for Google OAuth success (token now comes via cookie)
    const oauthSuccess = route.query.oauth_success as string
    if (oauthSuccess === 'true') {
        const accessToken = getCookie('access_token')
        if (accessToken) {
            localStorage.setItem('access_token', accessToken)
            userStore.isLoggedIn = true
        }

        // Remove oauth_success from URL without refresh
        const query = { ...route.query }
        delete query.oauth_success
        router.replace({ query })
    }

    // Restore analysis state
    console.log('Restoring analysis state...')
    analysisStore.restoreState()
})
</script>
