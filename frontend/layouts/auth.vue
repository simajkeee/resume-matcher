<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8 font-sans text-slate-900">
    <div class="max-w-md w-full space-y-8">
       <div class="text-center">
          <h2 class="mt-6 text-3xl font-extrabold text-gray-900">
            Resume Matcher
          </h2>
        </div>
      <div class="bg-white py-8 px-4 shadow sm:rounded-lg sm:px-10 border border-gray-100">
         <slot />
      </div>
    </div>
  </div>
</template>
