<template>
  <form @submit.prevent="handleSubmit" class="space-y-4">
    <div v-if="error" class="bg-red-50 text-red-500 p-3 rounded text-sm text-center">
      {{ error }}
    </div>

    <div>
      <label class="block text-sm font-medium text-gray-700 mb-1">Email Address</label>
      <input 
        v-model="email"
        type="email" 
        required
        class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-all"
        placeholder="your@email.com"
        :disabled="isLoading"
      />
      <p v-if="emailError" class="mt-1 text-xs text-red-500">{{ emailError }}</p>
    </div>

    <Turnstile :site-key="config.public.turnstileSiteKey" @verify="onVerify" class="flex justify-center" />

    <button 
      type="submit" 
      :disabled="isLoading"
      class="w-full bg-blue-600 hover:bg-blue-700 text-white font-medium py-2 px-4 rounded-lg transition-colors flex items-center justify-center"
    >
      <svg v-if="isLoading" class="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg>
      {{ isLoading ? 'Sending...' : 'Send Reset Link' }}
    </button>
  </form>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { z } from 'zod'
import { useRuntimeConfig } from '#imports'
import Turnstile from './Turnstile.vue'

const emit = defineEmits<{
  (e: 'success'): void
}>()

const config = useRuntimeConfig()
const email = ref('')
const error = ref('')
const emailError = ref('')
const isLoading = ref(false)
const captchaToken = ref('')

import { emailSchema } from '@/utils/validation'

const onVerify = (token: string) => {
    captchaToken.value = token
}

const handleSubmit = async () => {
  error.value = ''
  emailError.value = ''
  
  // Validation
  const result = emailSchema.safeParse(email.value)
  if (!result.success) {
    emailError.value = result.error.errors[0].message
    return
  }

  if (!captchaToken.value) {
      error.value = 'Please complete the CAPTCHA check'
      return
  }

  isLoading.value = true

  try {
    const response = await fetch(`${config.public.apiBase}/auth/forgot-password`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ 
          email: email.value,
          captcha_token: captchaToken.value
      }),
    })

    const data = await response.json()

    if (!response.ok) {
       // Check for rate limit
       if (response.status === 429) {
         throw new Error(data.message || 'Too many requests. Please try again later.')
       }
       throw new Error(data.message || 'Failed to send reset link')
    }

    emit('success')
  } catch (e: any) {
    error.value = e.message || 'An error occurred'
  } finally {
    isLoading.value = false
  }
}
</script>
