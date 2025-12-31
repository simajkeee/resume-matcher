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

    <FormDivider />
    <GoogleAuthButton />
    
    <Button type="submit" label="Sign In" :loading="loading" class="w-full" />
  </Form>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Form } from '@primevue/forms';
import { zodResolver } from '@primevue/forms/resolvers/zod';
import { z } from 'zod';
import { useUserStore } from '#imports'
import { emailSchema } from '@/utils/validation'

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
