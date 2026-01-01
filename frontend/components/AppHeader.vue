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
          <button @click="openSignup" class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-md text-sm font-medium transition-colors">
            Sign Up
          </button>
        </div>
        <div v-else class="flex items-center gap-6">
            <div class="flex flex-col items-end text-sm">
                <div class="flex items-center gap-2">
                    <span class="font-semibold text-gray-900">{{ user?.name }}</span>
                    <span class="text-xs px-2 py-0.5 rounded-full bg-indigo-100 text-indigo-700 font-medium">
                        {{ user?.credits }} credits
                    </span>
                </div>
                <span class="text-xs text-gray-500">{{ user?.email }}</span>
            </div>
            <button @click="handleLogout" class="text-red-600 hover:text-red-700 text-sm font-medium transition-colors hover:bg-red-50 px-3 py-1.5 rounded-md">
                Logout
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
