<script setup lang="ts">
import { Head } from '@inertiajs/vue3';

defineProps<{
    status: number;
    message?: string;
}>();
</script>

<template>
    <Head :title="`Error ${status}`" />
    <main class="min-h-screen bg-stone-50 text-stone-900 flex items-center justify-center p-6">
        <div class="max-w-md w-full rounded-2xl bg-white border border-stone-200 p-8 shadow-sm text-center">
            <p class="text-4xl font-bold text-stone-800">{{ status }}</p>
            <p class="mt-2 text-sm text-stone-600">{{ message || 'Terjadi kesalahan pada server.' }}</p>
        </div>
    </main>
</template>

