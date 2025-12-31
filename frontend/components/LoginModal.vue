<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-50 backdrop-blur-sm p-4" @click.self="close">
    <div class="bg-white rounded-xl shadow-2xl p-6 w-full max-w-md max-h-[90vh] overflow-y-auto transform transition-all scale-100 opacity-100">
      <div class="flex justify-between items-center mb-6">
        <h2 class="text-2xl font-bold text-gray-800">{{ title }}</h2>
        <button @click="close" class="text-gray-400 hover:text-gray-600 transition-colors">
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path>
          </svg>
        </button>
      </div>

      <div v-if="successMessage" class="mb-4 p-3 bg-green-50 text-green-700 rounded-lg text-sm text-center">
        {{ successMessage }}
      </div>

      <div v-if="mode === 'signup'">
        <SignupForm @success="handleSignupSuccess" />
      </div>
      <div v-else-if="mode === 'forgot-password'">
        <ForgotPasswordForm @success="handleForgotSuccess" />
      </div>
      <div v-else>
        <LoginForm @success="close" @forgot-password="mode = 'forgot-password'" />
      </div>

      <div class="mt-4 text-center text-sm text-gray-600">
        <template v-if="mode === 'login'">
            Don't have an account?
            <a href="#" @click.prevent="mode = 'signup'" class="text-blue-600 hover:underline">
                Sign up
            </a>
        </template>
        <template v-else-if="mode === 'signup'">
            Already have an account?
            <a href="#" @click.prevent="mode = 'login'" class="text-blue-600 hover:underline">
                Login
            </a>
        </template>
        <template v-else>
            Remember your password?
            <a href="#" @click.prevent="mode = 'login'" class="text-blue-600 hover:underline">
                Login
            </a>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed } from 'vue'

const props = defineProps<{
  isOpen: boolean,
  initialMode?: 'login' | 'signup'
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const mode = ref<'login' | 'signup' | 'forgot-password'>('login')
const successMessage = ref('')

const title = computed(() => {
    switch (mode.value) {
        case 'signup': return 'Create Account'
        case 'forgot-password': return 'Reset Password'
        default: return 'Welcome Back'
    }
})

// Update internal mode if prop changes (when opening)
watch(() => props.initialMode, (newMode) => {
    if (newMode) {
        mode.value = newMode
        successMessage.value = ''
    }
}, { immediate: true })

const close = () => {
  emit('close')
  successMessage.value = ''
  // Reset mode to login on close after a short delay so animation looks okay? 
  // Or just leave it. 
  // Better to reset if it was forgot password back to login for next time?
  // Let's leave it for now.
}

const handleSignupSuccess = () => {
    successMessage.value = "Account created successfully! Please login."
    mode.value = 'login'
}

const handleForgotSuccess = () => {
    successMessage.value = "If an account exists, a reset link has been sent."
    // Don't switch mode immediately, let user see message
}
</script>
