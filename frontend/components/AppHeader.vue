<template>
  <header class="bg-white border-b border-gray-200">
    <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
      <div class="flex justify-between items-center h-16">
        <div class="flex-shrink-0 flex items-center">
          <h1 class="text-xl font-bold text-gray-900">Resume Matcher</h1>
        </div>
        <div>
          <button @click="isLoginOpen = true" class="bg-blue-600 hover:bg-blue-700 text-white px-4 py-2 rounded-md text-sm font-medium transition-colors">
            Login
          </button>
        </div>
      </div>
    </div>

    <!-- Login Modal -->
    <LoginModal :is-open="isLoginOpen" @close="isLoginOpen = false" />
  </header>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const isLoginOpen = ref(false)
</script>
