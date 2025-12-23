<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 flex items-center justify-center bg-black bg-opacity-50 backdrop-blur-sm" @click.self="close">
    <div class="bg-white rounded-xl shadow-2xl p-8 w-full max-w-md transform transition-all scale-100 opacity-100">
      <div class="flex justify-between items-center mb-6">
        <h2 class="text-2xl font-bold text-gray-800">{{ isSignup ? 'Create Account' : 'Welcome Back' }}</h2>
        <button @click="close" class="text-gray-400 hover:text-gray-600 transition-colors">
          <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path>
          </svg>
        </button>
      </div>

      <div v-if="successMessage" class="mb-4 p-3 bg-green-50 text-green-700 rounded-lg text-sm text-center">
        {{ successMessage }}
      </div>

      <div v-if="isSignup">
        <SignupForm @success="handleSignupSuccess" />
      </div>
      <div v-else>
        <LoginForm @success="close" />
      </div>

      <p class="mt-4 text-center text-sm text-gray-600">
        {{ isSignup ? 'Already have an account?' : "Don't have an account?" }}
        <a href="#" @click.prevent="toggleMode" class="text-blue-600 hover:underline">
            {{ isSignup ? 'Login' : 'Sign up' }}
        </a>
      </p>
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

const mode = ref<'login' | 'signup'>('login')
const isSignup = computed(() => mode.value === 'signup')
const successMessage = ref('')

// Update internal mode if prop changes (when opening)
watch(() => props.initialMode, (newMode) => {
    if (newMode) {
        mode.value = newMode
        successMessage.value = '' // Clear message when reopening
    }
}, { immediate: true })

const close = () => {
  emit('close')
  successMessage.value = ''
}

const toggleMode = () => {
    mode.value = mode.value === 'login' ? 'signup' : 'login'
    successMessage.value = '' // Clear message when toggling manually
}

const handleSignupSuccess = () => {
    successMessage.value = "Account created successfully! Please login."
    mode.value = 'login'
}
</script>
