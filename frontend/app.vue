<template>
  <NuxtLayout>
    <NuxtPage />
    <Toaster position="top-right"
             :richColors="true"
             :duration="5000"
             :closeButton="true"
             closeButtonPosition="top-right" />
  </NuxtLayout>
</template>

<script setup lang="ts">
import { useHead, onMounted } from '#imports'
import { Toaster } from 'vue-sonner'

useHead({
  link: [
     { rel: 'stylesheet', href: 'https://fonts.googleapis.com/css2?family=Inter:wght@400;600;700&display=swap' }
  ],
  style: [
    { children: 'body { font-family: "Inter", sans-serif; }' }
  ]
})

const { initAuth, fetchUser } = useUserStore()
const { restoreState } = useAnalysisStore()

onMounted(() => {
  initAuth()
  restoreState()
})
</script>
