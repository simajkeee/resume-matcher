<template>
  <div class="bg-slate-50 min-h-screen font-sans text-slate-900">
     <div class="max-w-7xl mx-auto py-12 px-4 sm:px-6 lg:px-8">
        <AppHeader />
        <div class="bg-white shadow-xl rounded-2xl overflow-hidden border border-slate-100 p-8">
           <slot />
        </div>
     </div>
  </div>
</template>
