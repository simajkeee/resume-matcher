<script setup lang="ts">
import { onMounted, ref } from 'vue'

const props = defineProps<{
    siteKey: string
}>()

const emit = defineEmits<{
    (e: 'verify', token: string): void
}>()

const widgetId = ref<string | null>(null)

onMounted(() => {
    if (window.turnstile) {
        renderWidget()
    } else {
        // If script not loaded yet, wait or it might be loaded by nuxt.config if we added it there.
        // But better to add it dynamically or assume it's there.
        // Let's add the script dynamically if not present is a good robustness check, 
        // but for now let's assume the user adds it to index.html or we do it.
        // Actually, let's just create a script tag here to be safe and self-contained.
        const script = document.createElement('script')
        script.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit'
        script.async = true
        script.defer = true
        script.onload = renderWidget
        document.head.appendChild(script)
    }
})

const renderWidget = () => {
    if (!window.turnstile) return
    
    widgetId.value = window.turnstile.render('#turnstile-widget', {
        sitekey: props.siteKey,
        callback: (token: string) => {
            emit('verify', token)
        },
    })
}
</script>

<template>
    <div id="turnstile-widget" class="my-4"></div>
</template>
