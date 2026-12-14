<script setup lang="ts">
import { computed, ref } from 'vue';

const props = withDefaults(
    defineProps<{
        spotlightColor?: string;
    }>(),
    {
        spotlightColor: 'rgba(16, 185, 129, 0.09)',
    },
);

const cardRef = ref<HTMLDivElement | null>(null);
const mouseX = ref(0);
const mouseY = ref(0);
const opacity = ref(0);

function onMouseMove(e: MouseEvent) {
    const el = cardRef.value;
    if (!el) {
        return;
    }
    const rect = el.getBoundingClientRect();
    mouseX.value = e.clientX - rect.left;
    mouseY.value = e.clientY - rect.top;
    opacity.value = 1;
}

function onMouseLeave() {
    opacity.value = 0;
}

const spotlightStyle = computed(() => ({
    opacity: opacity.value,
    background: `radial-gradient(280px circle at ${mouseX.value}px ${mouseY.value}px, ${props.spotlightColor}, transparent 70%)`,
}));
</script>

<template>
    <div
        ref="cardRef"
        class="relative overflow-hidden rounded-2xl bg-white border border-slate-200/80 card-elevated transition-all duration-200 hover:border-slate-300"
        @mousemove="onMouseMove"
        @mouseleave="onMouseLeave"
    >
        <div
            class="pointer-events-none absolute inset-0 transition-opacity duration-300"
            :style="spotlightStyle"
        ></div>
        <div class="relative z-10">
            <slot />
        </div>
    </div>
</template>

