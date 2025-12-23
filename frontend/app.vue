<template>
  <div class="bg-slate-50 min-h-screen font-sans text-slate-900">
     <div class="max-w-7xl mx-auto py-12 px-4 sm:px-6 lg:px-8">
        <AppHeader />
        <div class="bg-white shadow-xl rounded-2xl overflow-hidden border border-slate-100 p-8">
           <NuxtPage />
        </div>
     </div>
  </div>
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

onMounted(() => {
  initAuth()
  fetchUser()
})
</script>
