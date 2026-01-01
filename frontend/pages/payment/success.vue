<template>
  <div class="flex items-center justify-center w-full">
    <div class="w-full max-w-md text-center space-y-6">
      <div class="flex flex-col items-center gap-4">
        <div class="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center">
          <svg xmlns="http://www.w3.org/2000/svg" class="w-8 h-8 text-green-600" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <polyline points="20 6 9 17 4 12"></polyline>
          </svg>
        </div>
        <h2 class="text-xl font-semibold text-gray-900">Payment Successful!</h2>
        <p class="text-gray-600">Your tokens have been added to your account. You can now optimize your resumes.</p>
        <NuxtLink to="/" class="mt-4 inline-flex items-center px-6 py-3 bg-green-600 hover:bg-green-700 text-white font-semibold rounded-lg transition-colors">
          Go to Dashboard
        </NuxtLink>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { definePageMeta } from '#imports'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'

const router = useRouter()

definePageMeta({
  layout: 'auth'
})

onMounted(() => {
  toast.success('Payment completed successfully! Your tokens are now available.', {
    duration: 5000
  })

  setTimeout(() => {
    router.push('/')
  }, 3000)
})
</script>
