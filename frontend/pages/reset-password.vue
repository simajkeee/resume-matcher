<template>
  <div class="flex items-center justify-center px-4 sm:px-6 lg:px-8 py-12">
    <div class="max-w-md w-full space-y-4">
      <div>
        <h2 class="mt-4 text-center text-3xl font-extrabold text-gray-900">
          Reset your password
        </h2>
        <p class="mt-2 text-center text-sm text-gray-600">
          Enter your new password below.
        </p>
      </div>

      <div v-if="success" class="flex flex-col items-center gap-4 text-center">
         <div class="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mb-2">
            <svg class="w-8 h-8 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path>
            </svg>
        </div>
        <h3 class="text-xl font-medium text-gray-900">Password Reset Successful</h3>
        <p class="text-gray-500">Successfully changed password. You are being redirected.</p>
        <Button label="Go to Login" @click="router.push('/?login=true')" class="mt-4" />
      </div>

      <Form v-else v-slot="$form" :resolver="resolver" @submit="onFormSubmit" class="mt-6 space-y-4">
        <div class="flex flex-col gap-1">
          <label class="text-sm font-medium text-gray-700">New Password</label>
          <Password name="password" :feedback="false" toggleMask class="w-full" :inputClass="'w-full'" placeholder="••••••••" />
          <Message v-if="$form.password?.invalid" severity="error" size="small" variant="simple">{{ $form.password.error.message }}</Message>
          
          <p class="text-xs text-gray-500 mt-1">
             Must contain <span :class="{'text-green-600': getPasswordCriteria($form.password?.value).length}">8+ chars</span>,
             <span :class="{'text-green-600': getPasswordCriteria($form.password?.value).upper}">1 uppercase</span>, and
             <span :class="{'text-green-600': getPasswordCriteria($form.password?.value).symbol}">1 symbol</span>.
           </p>
        </div>

        <div class="flex flex-col gap-1">
          <label class="text-sm font-medium text-gray-700">Confirm New Password</label>
          <Password name="confirmPassword" :feedback="false" toggleMask class="w-full" :inputClass="'w-full'" placeholder="••••••••" />
          <Message v-if="$form.confirmPassword?.invalid" severity="error" size="small" variant="simple">{{ $form.confirmPassword.error.message }}</Message>
        </div>

        <Message v-if="globalError" severity="error" size="small" variant="simple">{{ globalError }}</Message>

        <Button type="submit" label="Reset Password" :loading="loading" class="w-full" />
      </Form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Form } from '@primevue/forms';
import { zodResolver } from '@primevue/forms/resolvers/zod';
import { z } from 'zod';
import { useRuntimeConfig, useFetch, definePageMeta } from '#imports'

const router = useRouter()
const route = useRoute()
const config = useRuntimeConfig()

definePageMeta({
  layout: 'auth'
})

const token = route.query.token as string
const globalError = ref('')
const loading = ref(false)
const success = ref(false)

if (!token) {
    globalError.value = "Missing reset token. Please check your email link."
}

const resolver = zodResolver(
    z.object({
        password: passwordSchema,
        confirmPassword: z.string()
    }).refine((data) => data.password === data.confirmPassword, {
        message: "Passwords do not match",
        path: ["confirmPassword"],
    })
);

import { passwordSchema, getPasswordCriteria } from '@/utils/validation'


const onFormSubmit = async ({ valid, values }: any) => {
    if (!token) {
        globalError.value = "Invalid token"
        return
    }

    if (valid) {
        loading.value = true
        globalError.value = ''
        
        try {
            const { error } = await useFetch('/auth/change-password', {
                baseURL: config.public.apiBase,
                method: 'POST',
                body: {
                    token: token,
                    password: values.password
                }
            })

            if (error.value) {
                globalError.value = error.value.data?.message || 'Failed to reset password'
            } else {
                success.value = true
                setTimeout(() => {
                    router.push('/?login=true')
                }, 3000)
            }
        } catch (e) {
            globalError.value = "An unexpected error occurred"
        } finally {
            loading.value = false
        }
    }
}
</script>
