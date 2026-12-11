<script setup lang="ts">
import { Head } from '@inertiajs/vue3';

defineProps<{
    name?: string;
}>();
</script>

<template>
    <Head title="Sistem Staging Toko Bangunan" />
    <main class="min-h-screen bg-stone-50 text-stone-900 flex items-center justify-center p-6">
        <div class="max-w-lg w-full rounded-2xl bg-white border border-stone-200 p-8 shadow-sm">
            <p class="text-xs font-semibold uppercase tracking-wider text-amber-600">Fase 1 Selesai</p>
            <h1 class="mt-2 text-2xl font-semibold">
                {{ name || 'Sistem Staging Toko Bangunan' }}
            </h1>
            <p class="mt-3 text-sm text-stone-600 leading-relaxed">
                Fondasi Laravel Go + Vue 3 (Inertia) + PostgreSQL sudah aktif. Halaman Kasir Cepat dan Master Staging
                akan dibangun pada Fase 2 dan Fase 3.
            </p>
        </div>
    </main>
</template>
