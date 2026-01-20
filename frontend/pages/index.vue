<template>
  <div v-if="userStore.isAuthFinished">
    <AnalysisForm
        :loading="analysisStore.loading"
        @analyzed="updateUsersDetails"
    />

    <AnalysisResults
        v-if="userStore.isLoggedIn"
        @optimize="updateUsersDetails"
    />

    <PaymentModal
        :visible="analysisStore.showPaymentModal"
        @close="analysisStore.showPaymentModal = false"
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

const updateUsersDetails = async () => {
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
})
</script>
