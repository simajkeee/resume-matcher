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
        @optimize="analysisStore.optimize"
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

// Restore state on mount
onMounted(() => {
    // Check for Google OAuth token
    const token = route.query.token as string
    if (token) {
        localStorage.setItem('access_token', token)
        userStore.isLoggedIn = true
        
        // Remove token from URL without refresh
        const query = { ...route.query }
        delete query.token
        router.replace({ query })
    }

    // Restore analysis state
    console.log('Restoring analysis state...')
    analysisStore.restoreState()
})
</script>
