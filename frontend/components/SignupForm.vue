<template>
    <div v-if="success" class="flex flex-col items-center gap-4 py-8 text-center">
        <div class="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mb-2">
            <svg class="w-8 h-8 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z"></path>
            </svg>
        </div>
        <h3 class="text-xl font-semibold text-gray-900">Verification Link Sent</h3>
        <p class="text-gray-600">
            We've sent a verification link to <span class="font-medium text-gray-900">{{ submittedEmail }}</span>. 
            Please check your inbox and click the link to activate your account.
        </p>
        <p class="text-sm text-gray-500 mt-4">
            Did not receive the email? <a href="#" @click.prevent="resendEmail" class="text-primary-600 hover:underline">Resend</a>
        </p>
    </div>

    <Form v-else v-slot="$form" :resolver="resolver" @submit="onFormSubmit" class="flex flex-col gap-4">
    <div class="flex flex-col gap-1">
      <label class="text-sm font-medium text-gray-700">Full Name</label>
      <InputText name="name" type="text" placeholder="John Doe" class="w-full" />
      <Message v-if="$form.name?.invalid" severity="error" size="small" variant="simple">{{ $form.name.error.message }}</Message>
    </div>
    
    <div class="flex flex-col gap-1">
      <label class="text-sm font-medium text-gray-700">Email</label>
      <InputText name="email" type="text" placeholder="you@example.com" class="w-full" />
      <Message v-if="$form.email?.invalid" severity="error" size="small" variant="simple">{{ $form.email.error.message }}</Message>
    </div>

    <div class="flex flex-col gap-1">
      <label class="text-sm font-medium text-gray-700">Password</label>
      <Password name="password" :feedback="false" toggleMask class="w-full" :inputClass="'w-full'" placeholder="••••••••" />
      <Message v-if="$form.password?.invalid" severity="error" size="small" variant="simple">{{ $form.password.error.message }}</Message>
      
      <p class="text-xs text-gray-500 mt-1">
         Must contain <span :class="{'text-green-600': getPasswordCriteria($form.password?.value).length}">8+ chars</span>,
         <span :class="{'text-green-600': getPasswordCriteria($form.password?.value).upper}">1 uppercase</span>, and
         <span :class="{'text-green-600': getPasswordCriteria($form.password?.value).symbol}">1 symbol</span>.
       </p>
    </div>

    <div class="flex flex-col gap-1">
      <label class="text-sm font-medium text-gray-700">Confirm Password</label>
      <Password name="confirmPassword" :feedback="false" toggleMask class="w-full" :inputClass="'w-full'" placeholder="••••••••" />
      <Message v-if="$form.confirmPassword?.invalid" severity="error" size="small" variant="simple">{{ $form.confirmPassword.error.message }}</Message>
    </div>
    
    <Message v-if="globalError" severity="error" size="small" variant="simple">{{ globalError }}</Message>

    <FormDivider />
    <GoogleAuthButton />
    
    <Turnstile :site-key="config.public.turnstileSiteKey" @verify="onVerify" class="flex justify-center" />

    <Button type="submit" label="Sign Up" :loading="loading" class="w-full" />
  </Form>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Form } from '@primevue/forms';
import { zodResolver } from '@primevue/forms/resolvers/zod';
import { z } from 'zod';
import { useRuntimeConfig, useUserStore } from '#imports'
import Turnstile from './Turnstile.vue' // Explicit import just in case

const config = useRuntimeConfig()
const { signup, resendVerification } = useUserStore()

const emit = defineEmits<{
  (e: 'success'): void
}>()

const globalError = ref('')
const loading = ref(false)
const success = ref(false)
const submittedEmail = ref('')
const captchaToken = ref('')

import { emailSchema, passwordSchema, getPasswordCriteria } from '@/utils/validation'

const resolver = zodResolver(
    z.object({
        name: z.string().min(3, "Name must be at least 3 characters"),
        email: emailSchema,
        password: passwordSchema,
        confirmPassword: z.string()
    }).refine((data) => data.password === data.confirmPassword, {
        message: "Passwords do not match",
        path: ["confirmPassword"],
    })
);

const onVerify = (token: string) => {
    captchaToken.value = token
}

const onFormSubmit = async ({ valid, values }: any) => {
    globalError.value = ''
    
    if (valid) {
        if (!captchaToken.value) {
            globalError.value = 'Please complete the CAPTCHA check'
            return
        }

        loading.value = true
        const result = await signup({
            username: values.name,
            email: values.email,
            password: values.password,
            confirm_password: values.confirmPassword,
            captcha_token: captchaToken.value
        });
        loading.value = false
        
        if (result && result.success) {
            submittedEmail.value = values.email
            success.value = true
        } else {
             // Reset captcha on failure? Probably good idea but simplified here
             globalError.value = result?.error || 'Signup failed'
        }
    }
}

const resendEmail = async () => {
    if (!submittedEmail.value) return;
    
    // Optimistic UI or loading state could be added here
    const result = await resendVerification(submittedEmail.value);
    if (result.success) {
        alert("Verification email resent!"); // Using alert for simplicity, could be a toast
    } else {
        alert(result.error || "Failed to resend email");
    }
}
</script>
