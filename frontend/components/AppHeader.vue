<template>
  <header class="bg-white border-b border-gray-200 sticky top-0 z-50">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="flex justify-between items-center h-16">
        <div class="flex-shrink-0 flex items-center">
          <h1 class="text-xl font-bold text-gray-900">Resume Matcher</h1>
        </div>
        <div v-if="!isLoggedIn">
          <button @click="openLogin" class="text-gray-600 hover:text-gray-900 px-4 py-2 text-sm font-medium transition-colors mr-2">
            Login
          </button>
          <button @click="openSignup" class="bg-green-600 hover:bg-green-700 text-white px-4 py-2 rounded-md text-sm font-medium transition-colors">
            Sign Up
          </button>
        </div>
        <div v-else class="flex items-center gap-4">
            <!-- Credits Pill -->
            <div class="hidden md:flex items-center bg-gray-50 rounded-full px-3 py-1.5 gap-3 border border-gray-200 shadow-sm transition-shadow hover:shadow-md">
                <div class="flex items-center gap-1.5 cursor-pointer" v-tooltip.bottom="{ value: 'Daily tokens can be used for resume analysis only (1 token per analysis)', class: 'text-xs' }">
                     <div class="w-1.5 h-1.5 rounded-full bg-green-500 shadow-[0_0_4px_rgba(34,197,94,0.4)]"></div>
                     <span class="text-xs font-semibold text-gray-700">{{ user?.daily_credits ?? 0 }} <span class="text-gray-400 font-normal">Daily tokens</span></span>
                </div>
                <div class="w-px h-3 bg-gray-200"></div>
                <div class="flex items-center gap-1.5 cursor-pointer" v-tooltip.bottom="{ value: 'Tokens can be used for analysis (1 token) and optimization (5 tokens)', class: 'text-xs' }">
                     <span class="text-amber-500 text-xs">⚡</span>
                     <span class="text-xs font-semibold text-gray-700">{{ user?.credits ?? 0 }} <span class="text-gray-400 font-normal">Tokens</span></span>
                </div>
            </div>

            <div class="h-6 w-px bg-gray-200 mx-1 hidden md:block"></div>

            <!-- User Profile -->
            <div class="flex items-center gap-3 group cursor-pointer relative">
               <div class="flex flex-col items-end">
                  <span class="text-sm font-semibold text-gray-800 leading-none group-hover:text-green-600 transition-colors">{{ user?.username || user?.email?.split('@')[0] }}</span>
               </div>
               <div class="h-8 w-8 rounded-full bg-gradient-to-br from-green-500 to-emerald-600 flex items-center justify-center text-white text-xs font-bold ring-2 ring-white shadow-sm group-hover:ring-green-100 transition-all">
                  {{ (user?.username?.[0] || user?.email?.[0] || 'U').toUpperCase() }}
               </div>
               
               <!-- Mobile Credits (only visible on small screens) -->
               <div class="md:hidden absolute -bottom-1 -right-1 flex h-3 w-3">
                  <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-green-400 opacity-75"></span>
                  <span class="relative inline-flex rounded-full h-3 w-3 bg-green-500"></span>
               </div>
            </div>

            <!-- Logout Button -->
            <button @click="handleLogout" class="p-2 text-gray-400 hover:text-red-500 hover:bg-red-50 rounded-full transition-all" title="Logout">
                <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path>
                    <polyline points="16 17 21 12 16 7"></polyline>
                    <line x1="21" y1="12" x2="9" y2="12"></line>
                </svg>
            </button>
        </div>
      </div>
    </div>

    <!-- Login Modal -->
    <LoginModal :is-open="isAuthOpen" :initial-mode="authMode" @close="isAuthOpen = false" />
  </header>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue' // Added onMounted
import { storeToRefs } from 'pinia'
import { useRoute, useRouter } from 'vue-router' // Added hooks

const route = useRoute()
const router = useRouter()

const isAuthOpen = ref(false)
const authMode = ref<'login' | 'signup'>('login')

const userStore = useUserStore()
const { isLoggedIn, user } = storeToRefs(userStore)
const { logout } = userStore

const openLogin = () => {
    authMode.value = 'login'
    isAuthOpen.value = true
}

const openSignup = () => {
    authMode.value = 'signup'
    isAuthOpen.value = true
}

const handleLogout = () => {
    logout()
}

import { watch } from 'vue'

const checkLoginQuery = () => {
    if (route.query.login === 'true') {
        openLogin()
        router.replace({ query: { ...route.query, login: undefined } })
    }
}

onMounted(() => {
    checkLoginQuery()
})

watch(() => route.query.login, () => {
    checkLoginQuery()
})
</script>
