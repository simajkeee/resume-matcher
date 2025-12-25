<template>
  <div class="flex items-center justify-center min-h-screen bg-surface-50 dark:bg-surface-950">
    <div class="w-full max-w-md p-8 bg-surface-0 dark:bg-surface-900 rounded-xl shadow-lg border border-surface-200 dark:border-surface-700 text-center">
      
      <div v-if="loading" class="flex flex-col items-center gap-4">
        <i class="pi pi-spinner animate-spin text-4xl text-primary-500"></i>
        <h2 class="text-xl font-semibold text-surface-900 dark:text-surface-0">Verifying your email...</h2>
        <p class="text-surface-600 dark:text-surface-400">Please wait while we confirm your email address.</p>
      </div>

      <div v-else-if="error" class="flex flex-col items-center gap-4">
        <i class="pi pi-times-circle text-4xl text-red-500"></i>
        <h2 class="text-xl font-semibold text-surface-900 dark:text-surface-0">Verification Failed</h2>
        <p class="text-surface-600 dark:text-surface-400">{{ error }}</p>
        <Button label="Back to Login" @click="router.push('/')" severity="secondary" class="mt-4" />
      </div>

      <div v-else class="flex flex-col items-center gap-4">
        <i class="pi pi-check-circle text-4xl text-green-500"></i>
        <h2 class="text-xl font-semibold text-surface-900 dark:text-surface-0">Email Verified!</h2>
        <p class="text-surface-600 dark:text-surface-400">Your email has been successfully verified. Redirecting to login...</p>
      </div>

    </div>
  </div>
</template>

<script setup>
const route = useRoute()
const router = useRouter()

const loading = ref(true)
const error = ref('')

onMounted(async () => {
  const token = route.query.token

  if (!token) {
    error.value = 'Missing verification token.'
    loading.value = false
    return
  }

  try {
    const config = useRuntimeConfig()
    // Assuming backend URL is handled via proxy or direct URL. 
    // Since we are creating a "simple" page and might not have proxy set up in nuxt.config yet, 
    // we'll try to reach the backend directly using localhost:8080 or public runtime config if available.
    // However, looking at nuxt.config.ts earlier, I didn't see proxy setup.
    // Ideally user store has the login action with the URL. 
    
    // Let's use a standard fetch to the backend.
    const backendUrl = 'http://localhost:8080' // Default if not in config
    // In a real app, use config.public.backendUrl
    
    const response = await fetch(`${backendUrl}/api/auth/verify?token=${token}`, {
      method: 'GET',
      headers: {
        'Content-Type': 'application/json'
      }
    })

    if (!response.ok) {
       const data = await response.json().catch(() => ({}))
       throw new Error(data.message || 'Verification failed')
    }

    loading.value = false
    
    // Redirect after a short delay
    setTimeout(() => {
      router.push('/')
    }, 3000)

  } catch (err) {
    console.error(err)
    error.value = err.message || 'An error occurred during verification.'
    loading.value = false
  }
})
</script>
