<template>
  <header class="bg-white border-b border-gray-200">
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
        <div v-else class="flex items-center gap-4">
            <span class="text-sm font-medium text-gray-700">Welcome!</span>
            <button @click="handleLogout" class="text-red-500 hover:text-red-700 text-sm font-medium transition-colors">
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
const { isLoggedIn } = storeToRefs(userStore)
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
