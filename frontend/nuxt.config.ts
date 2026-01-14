import Aura from '@primevue/themes/aura';

export default defineNuxtConfig({
    devtools: { enabled: true },
    modules: ['@nuxtjs/tailwindcss', '@pinia/nuxt', '@primevue/nuxt-module'],
    sourcemap: {
        server: true, client: true
    },
    pinia: {
      autoImports: ['defineStore', 'storeToRefs', 'useStore', 'useFetch'],
    },
    primevue: {
        options: {
            theme: {
                preset: Aura
            }
        }
    },
    css: ['~/assets/css/main.css', 'vue-sonner/style.css'],
    app: {
        head: {
            title: 'Resume Matcher',
            meta: [
                { charset: 'utf-8' },
                { name: 'viewport', content: 'width=device-width, initial-scale=1' }
            ]
        }
    },
    runtimeConfig: {
        public: {
            apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080/api',
            turnstileSiteKey: process.env.TURNSTILE_SITE_KEY || '',
        }
    },
    imports: {
        dirs: ["stores"],
    },
})
