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

const reset = () => {
    if (window.turnstile && widgetId.value) {
        window.turnstile.reset(widgetId.value)
    }
}

defineExpose({ reset })
</script>

<template>
    <div id="turnstile-widget" class="my-4"></div>
</template>
