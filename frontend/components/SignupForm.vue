<template>
  <form @submit.prevent="handleSubmit" class="space-y-4">
    <div>
      <label class="block text-sm font-medium text-gray-700 mb-1">Full Name</label>
      <input type="text" v-model="name" class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-all" :class="{'border-red-500': errors.name}" placeholder="John Doe" required />
      <p v-if="errors.name" class="text-xs text-red-500 mt-1">{{ errors.name }}</p>
    </div>
    <div>
      <label class="block text-sm font-medium text-gray-700 mb-1">Email</label>
      <input type="email" v-model="email" class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-all" :class="{'border-red-500': errors.email}" placeholder="you@example.com" required />
      <p v-if="errors.email" class="text-xs text-red-500 mt-1">{{ errors.email }}</p>
    </div>
    <div>
      <label class="block text-sm font-medium text-gray-700 mb-1">Password</label>
      <input type="password" v-model="password" class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-all" :class="{'border-red-500': errors.password}" placeholder="••••••••" required />
       <p v-if="errors.password" class="text-xs text-red-500 mt-1">{{ errors.password }}</p>
       <p class="text-xs text-gray-500 mt-1">
         Must contain <span :class="{'text-green-600': passwordCriteria.length}">8+ chars</span>,
         <span :class="{'text-green-600': passwordCriteria.upper}">1 uppercase</span>, and
         <span :class="{'text-green-600': passwordCriteria.symbol}">1 symbol</span>.
       </p>
    </div>
    <div>
      <label class="block text-sm font-medium text-gray-700 mb-1">Confirm Password</label>
      <input type="password" v-model="confirmPassword" class="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-all" :class="{'border-red-500': errors.confirmPassword}" placeholder="••••••••" required />
      <p v-if="errors.confirmPassword" class="text-xs text-red-500 mt-1">{{ errors.confirmPassword }}</p>
    </div>
    
    <div v-if="errorMsg" class="p-2 bg-red-50 text-red-600 text-sm rounded">
        {{ errorMsg }}
    </div>
    
    <div class="relative my-4">
        <div class="absolute inset-0 flex items-center">
            <div class="w-full border-t border-gray-200"></div>
        </div>
        <div class="relative flex justify-center text-sm">
            <span class="px-2 bg-white text-gray-500">Or continue with</span>
        </div>
    </div>

    <a :href="`${config.public.apiBase}/auth/google`" class="w-full flex items-center justify-center gap-2 bg-white border border-gray-300 hover:bg-gray-50 text-gray-700 font-medium py-2 px-4 rounded-lg transition-colors duration-200">
        <svg class="w-5 h-5" viewBox="0 0 24 24">
            <path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" fill="#4285F4"/>
            <path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/>
            <path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.84z" fill="#FBBC05"/>
            <path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" fill="#EA4335"/>
        </svg>
        Google
    </a>
    
    <button type="submit" class="w-full bg-blue-600 hover:bg-blue-700 text-white font-semibold py-2 px-4 rounded-lg transition-colors duration-200">
      Sign Up
    </button>
  </form>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { useRuntimeConfig } from '#imports'
import { z } from 'zod'

const config = useRuntimeConfig()
const userStore = useUserStore()
const { signup: userSignup } = userStore

const emit = defineEmits<{
  (e: 'success'): void
}>()

const name = ref('')
const email = ref('')
const password = ref('')
const confirmPassword = ref('')
const errorMsg = ref('')

const errors = reactive({
  name: '',
  email: '',
  password: '',
  confirmPassword: '',
})

const passwordCriteria = computed(() => ({
  length: password.value.length >= 8,
  upper: /[A-Z]/.test(password.value),
  symbol: /[!@#$%^&*(),.?":{}|<>]/.test(password.value)
}))

// Zod Schemas
const signupSchema = z.object({
  name: z.string().min(3, "Name must be at least 3 characters"),
  email: z.email("Please enter a valid email address"),
  password: z.string()
    .min(8, "Password must be at least 8 characters")
    .regex(/[A-Z]/, "One uppercase letter required")
    .regex(/[!@#$%^&*(),.?":{}|<>]/, "One symbol required"),
  confirmPassword: z.string()
}).refine((data) => data.password === data.confirmPassword, {
  message: "Passwords do not match",
  path: ["confirmPassword"],
});

const handleSubmit = async () => {
  errorMsg.value = ''
  errors.name = ''
  errors.email = ''
  errors.password = ''
  errors.confirmPassword = ''

  const result = signupSchema.safeParse({
      name: name.value,
      email: email.value,
      password: password.value,
      confirmPassword: confirmPassword.value
  })

  if (!result.success) {
      result.error.issues.forEach(issue => {
          const path = issue.path[0] as keyof typeof errors
          if (path && path in errors) {
              errors[path] = issue.message
          }
      })
      return
  }

  // Call API
  const apiResult = await userSignup({
      username: name.value,
      email: email.value,
      password: password.value,
      confirm_password: confirmPassword.value
  })
  
  if (apiResult.success) {
      emit('success')
  } else {
      errorMsg.value = typeof apiResult.error === 'string' ? apiResult.error : 'Signup failed'
  }
}
</script>
