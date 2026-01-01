<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>

<script setup lang="ts">
import { useHead, onMounted } from '#imports'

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
