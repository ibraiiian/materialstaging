<script setup lang="ts">
import type { RevenueSummary } from '@/utils/cashier';
import { formatRupiah } from '@/utils/cashier';
import { Link } from '@inertiajs/vue3';

defineProps<{
    summary: RevenueSummary;
}>();
</script>

<template>
    <section class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div class="rounded-xl bg-white border border-stone-200 p-4 shadow-xs">
            <p class="text-xs font-medium uppercase tracking-wide text-stone-500">Omzet Hari Ini (WIB)</p>
            <p class="mt-2 text-2xl font-bold text-stone-900 tabular-nums">
                {{ formatRupiah(summary.today_total) }}
            </p>
            <p class="mt-1 text-xs text-stone-500">{{ summary.today_count }} transaksi tercatat</p>
        </div>

        <div class="rounded-xl bg-white border border-stone-200 p-4 shadow-xs">
            <p class="text-xs font-medium uppercase tracking-wide text-stone-500">Omzet Minggu Ini</p>
            <p class="mt-2 text-2xl font-bold text-stone-900 tabular-nums">
                {{ formatRupiah(summary.week_total) }}
            </p>
            <p class="mt-1 text-xs text-stone-500">Mulai Senin 00:00 WIB</p>
        </div>

        <div class="rounded-xl bg-white border border-stone-200 p-4 shadow-xs">
            <p class="text-xs font-medium uppercase tracking-wide text-stone-500">Omzet Bulan Ini</p>
            <p class="mt-2 text-2xl font-bold text-stone-900 tabular-nums">
                {{ formatRupiah(summary.month_total) }}
            </p>
            <p class="mt-1 text-xs text-stone-500">Berjalan sejak tanggal 1</p>
        </div>

        <Link
            href="/staging"
            class="rounded-xl bg-amber-50 border border-amber-200 p-4 shadow-xs hover:bg-amber-100/70 transition-colors block"
        >
            <p class="text-xs font-medium uppercase tracking-wide text-amber-800">Data Staging Pending</p>
            <p class="mt-2 text-2xl font-bold text-amber-900 tabular-nums">
                {{ summary.pending_stage_count }} item
            </p>
            <p class="mt-1 text-xs text-amber-700">Siap diekspor ke CSV &rarr;</p>
        </Link>
    </section>
</template>

