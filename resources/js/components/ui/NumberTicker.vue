<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';

const props = withDefaults(
    defineProps<{
        value: number;
        format?: 'rupiah' | 'number' | 'percent';
        duration?: number;
    }>(),
    {
        format: 'number',
        duration: 550,
    },
);

const displayValue = ref(props.value);
let rafId: number | null = null;

function animateTo(target: number) {
    if (rafId !== null) {
        cancelAnimationFrame(rafId);
    }

    const startVal = displayValue.value;
    const diff = target - startVal;
    if (Math.abs(diff) < 0.01) {
        displayValue.value = target;
        return;
    }

    const startTime = performance.now();
    const step = (now: number) => {
        const elapsed = now - startTime;
        const progress = Math.min(elapsed / props.duration, 1);
        const eased = 1 - Math.pow(1 - progress, 3);
        displayValue.value = startVal + diff * eased;

        if (progress < 1) {
            rafId = requestAnimationFrame(step);
        } else {
            displayValue.value = target;
            rafId = null;
        }
    };

    rafId = requestAnimationFrame(step);
}

onMounted(() => {
    displayValue.value = 0;
    animateTo(props.value);
});

watch(
    () => props.value,
    (next) => {
        animateTo(next);
    },
);

onBeforeUnmount(() => {
    if (rafId !== null) {
        cancelAnimationFrame(rafId);
    }
});

const formatted = computed(() => {
    const rounded = Math.round(displayValue.value);
    if (props.format === 'rupiah') {
        return 'Rp ' + new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 }).format(rounded);
    }
    if (props.format === 'percent') {
        return `${rounded}%`;
    }
    return new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 }).format(rounded);
});
</script>

<template>
    <span class="tabular-nums">{{ formatted }}</span>
</template>

