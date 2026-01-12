<template>
  <div class="flex items-center justify-center w-full">
    <div class="w-full max-w-md text-center space-y-6">
      
      <div v-if="loading" class="flex flex-col items-center gap-4">
        <i class="pi pi-spinner animate-spin text-4xl text-primary-500"></i>
        <h2 class="text-xl font-semibold text-gray-900">Verifying your email...</h2>
        <p class="text-gray-600">Please wait while we confirm your email address.</p>
      </div>

      <div v-else-if="error" class="flex flex-col items-center gap-4">
        <i class="pi pi-times-circle text-4xl text-red-500"></i>
        <h2 class="text-xl font-semibold text-gray-900">Verification Failed</h2>
        <p class="text-gray-600">{{ error }}</p>
        <Button label="Back to Login" @click="router.push('/?login=true')" severity="secondary" class="mt-4" />
      </div>

      <div v-else class="flex flex-col items-center gap-4">
        <i class="pi pi-check-circle text-4xl text-green-500"></i>
        <h2 class="text-xl font-semibold text-gray-900">Email Verified!</h2>
        <p class="text-gray-600">Verification successful. Redirecting to the login form.</p>
        <Button label="Go to Login" @click="router.push('/?login=true')" class="mt-4" />
      </div>

    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useRuntimeConfig, definePageMeta } from '#imports'
import { toast } from 'vue-sonner'

const route = useRoute()
const router = useRouter()
const config = useRuntimeConfig()

definePageMeta({
  layout: 'auth'
})

const loading = ref(true)
const error = ref('')

onMounted(async () => {
  const token = route.query.token as string

  if (!token) {
    error.value = 'Missing verification token.'
    toast.error('Missing verification token.')
    loading.value = false
    return
  }

  try {
    const response = await fetch(`${config.public.apiBase}/auth/verify?token=${token}`, {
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
    toast.success('Email verified successfully!')

    setTimeout(() => {
      router.push('/?login=true')
    }, 3000)

  } catch (err: any) {
    console.error(err)
    error.value = err.message || 'An error occurred during verification.'
    toast.error(error.value)
    loading.value = false
  }
})
</script>
