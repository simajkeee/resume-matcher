<template>
  <Form v-slot="$form" :resolver="resolver" @submit="onFormSubmit" class="flex flex-col gap-4">
    <div class="flex flex-col gap-1">
      <label class="text-sm font-medium text-gray-700">Email</label>
      <InputText name="email" type="text" placeholder="you@example.com" class="w-full" />
      <Message v-if="$form.email?.invalid" severity="error" size="small" variant="simple">{{ $form.email.error.message }}</Message>
    </div>
    <div class="flex flex-col gap-1">
      <label class="text-sm font-medium text-gray-700">Password</label>
      <Password name="password" :feedback="false" toggleMask class="w-full" :inputClass="'w-full'" placeholder="••••••••" />
      <Message v-if="$form.password?.invalid" severity="error" size="small" variant="simple">{{ $form.password.error.message }}</Message>
      <div class="flex justify-end mt-1">
        <a href="#" @click.prevent="$emit('forgot-password')" class="text-xs text-blue-600 hover:text-blue-800 font-medium">Forgot your password? Reset</a>
      </div>
    </div>
    
    <Message v-if="globalError" severity="error" size="small" variant="simple">{{ globalError }}</Message>

    <div class="relative my-2">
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
    
    <Button type="submit" label="Sign In" :loading="loading" class="w-full" />
  </Form>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Form } from '@primevue/forms';
import { zodResolver } from '@primevue/forms/resolvers/zod';
import { z } from 'zod';
import { useRuntimeConfig, useUserStore } from '#imports'
import { emailSchema } from '@/utils/validation'

const config = useRuntimeConfig()
const { login } = useUserStore()

const emit = defineEmits<{
  (e: 'success'): void
  (e: 'forgot-password'): void
}>()

const globalError = ref('')
const loading = ref(false)

const resolver = zodResolver(
    z.object({
        email: emailSchema,
        password: z.string().min(1, "Password is required")
    })
);

const onFormSubmit = async ({ valid, values }: any) => {
    if (valid) {
        loading.value = true
        globalError.value = ''
        const result = await login({ email: values.email, password: values.password });
        loading.value = false
        
        if (result && result.success) {
             emit('success')
        } else {
             globalError.value = result?.error || 'Login failed'
        }
    }
}
</script>
