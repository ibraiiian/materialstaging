<script setup lang="ts">
import AppLayout from '@/layouts/AppLayout.vue';
import type { RevenueSummary, TransactionRecord } from '@/utils/cashier';
import { formatCompactRupiah, formatQty, formatRupiah, formatTimeWIB, getCategoryVisual } from '@/utils/cashier';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, onMounted, ref } from 'vue';

interface DailyPoint {
    date: string;
    label: string;
    total: number;
    count: number;
}

interface CategoryStat {
    category: string;
    total: number;
    count: number;
}

interface StagingOverview {
    total_count: number;
    pending_count: number;
    synced_count: number;
}

const props = defineProps<{
    summary: RevenueSummary;
    dailyTrend: DailyPoint[];
    categoryBreakdown: CategoryStat[];
    recentTransactions: TransactionRecord[];
    stagingOverview: StagingOverview;
}>();

const csrfToken = ref('');
const hoveredDay = ref<DailyPoint | null>(null);

onMounted(() => {
    csrfToken.value =
        document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content || '';
});

const maxDailyTotal = computed(() => {
    const max = Math.max(...props.dailyTrend.map((d) => d.total), 0);
    return max > 0 ? max : 1;
});

const categoryTotalSum = computed(() => {
    const sum = props.categoryBreakdown.reduce((acc, c) => acc + c.total, 0);
    return sum > 0 ? sum : 1;
});

function onExportSubmit() {
    csrfToken.value =
        document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content || csrfToken.value;
    setTimeout(() => {
        router.reload({ only: ['summary', 'stagingOverview'] });
    }, 800);
}
</script>

<template>
    <Head title="Dashboard — Toko Makmur Material POS" />

    <AppLayout active-nav="dashboard" :pending-count="summary.pending_stage_count">
        <!-- Header -->
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
            <div>
                <h1 class="text-xl sm:text-2xl font-bold text-slate-900 tracking-tight">
                    Ringkasan Toko Bangunan
                </h1>
                <p class="text-sm text-slate-500 mt-0.5">
                    Pantau omzet penjualan harian, kategori material terlaris, dan antrean ekspor staging.
                </p>
            </div>

            <div class="flex flex-wrap items-center gap-2.5">
                <Link
                    href="/kasir"
                    class="inline-flex items-center gap-2 rounded-xl bg-blue-600 px-4 py-2.5 text-xs sm:text-sm font-semibold text-white hover:bg-blue-700 shadow-xs transition-colors"
                >
                    <i class="ph ph-cash-register text-base"></i>
                    <span>Buka Kasir Cepat</span>
                </Link>

                <form method="POST" action="/staging/export" @submit="onExportSubmit">
                    <input type="hidden" name="_token" :value="csrfToken" />
                    <input type="hidden" name="mode" value="pending" />
                    <button
                        type="submit"
                        :disabled="summary.pending_stage_count === 0"
                        class="inline-flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-4 py-2.5 text-xs sm:text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-40 cursor-pointer transition-colors"
                    >
                        <i class="ph ph-download-simple text-base"></i>
                        <span>Export CSV ({{ summary.pending_stage_count }})</span>
                    </button>
                </form>
            </div>
        </div>

        <!-- 4 Clean Shadcn KPI Cards -->
        <section class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <div class="rounded-xl border border-slate-200 bg-white p-5">
                <div class="flex items-center justify-between">
                    <span class="text-xs font-medium text-slate-500">Omzet Hari Ini (WIB)</span>
                    <span class="w-8 h-8 rounded-lg bg-blue-50 text-blue-600 flex items-center justify-center">
                        <i class="ph-fill ph-wallet text-base"></i>
                    </span>
                </div>
                <p class="mt-3 text-2xl font-bold text-slate-900 tabular-nums">
                    {{ formatRupiah(summary.today_total) }}
                </p>
                <p class="mt-1 text-xs text-slate-500">{{ summary.today_count }} transaksi hari ini</p>
            </div>

            <div class="rounded-xl border border-slate-200 bg-white p-5">
                <div class="flex items-center justify-between">
                    <span class="text-xs font-medium text-slate-500">Omzet Minggu Ini</span>
                    <span class="w-8 h-8 rounded-lg bg-slate-100 text-slate-600 flex items-center justify-center">
                        <i class="ph ph-calendar-blank text-base"></i>
                    </span>
                </div>
                <p class="mt-3 text-2xl font-bold text-slate-900 tabular-nums">
                    {{ formatRupiah(summary.week_total) }}
                </p>
                <p class="mt-1 text-xs text-slate-500">Mulai Senin 00:00 WIB</p>
            </div>

            <div class="rounded-xl border border-slate-200 bg-white p-5">
                <div class="flex items-center justify-between">
                    <span class="text-xs font-medium text-slate-500">Omzet Bulan Ini</span>
                    <span class="w-8 h-8 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
                        <i class="ph ph-chart-line-up text-base"></i>
                    </span>
                </div>
                <p class="mt-3 text-2xl font-bold text-slate-900 tabular-nums">
                    {{ formatRupiah(summary.month_total) }}
                </p>
                <p class="mt-1 text-xs text-slate-500">Akumulasi sejak tanggal 1</p>
            </div>

            <Link
                href="/staging"
                class="rounded-xl border border-slate-200 bg-white p-5 hover:border-blue-300 transition-colors block"
            >
                <div class="flex items-center justify-between">
                    <span class="text-xs font-medium text-slate-500">Data Staging</span>
                    <span class="w-8 h-8 rounded-lg bg-amber-50 text-amber-600 flex items-center justify-center">
                        <i class="ph-fill ph-database text-base"></i>
                    </span>
                </div>
                <p class="mt-3 text-2xl font-bold text-slate-900 tabular-nums">
                    {{ stagingOverview.pending_count }} Pending
                </p>
                <p class="mt-1 text-xs text-slate-500">
                    {{ stagingOverview.synced_count }} synced &middot; {{ stagingOverview.total_count }} total katalog
                </p>
            </Link>
        </section>

        <!-- Analytics Row -->
        <section class="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <!-- 7-Day Revenue Bar Chart -->
            <div class="lg:col-span-2 rounded-xl border border-slate-200 bg-white p-5 flex flex-col">
                <div class="flex items-start justify-between gap-4 mb-5">
                    <div>
                        <h2 class="text-sm font-semibold text-slate-900">Tren Omzet 7 Hari Terakhir</h2>
                        <p class="text-xs text-slate-500 mt-0.5">Rekap penjualan harian zona waktu WIB</p>
                    </div>
                    <div v-if="hoveredDay" class="text-right">
                        <p class="text-xs font-bold text-blue-600 tabular-nums">{{ formatRupiah(hoveredDay.total) }}</p>
                        <p class="text-[11px] text-slate-500">{{ hoveredDay.label }} &middot; {{ hoveredDay.count }} transaksi</p>
                    </div>
                </div>

                <div class="flex-1 flex items-end gap-2 sm:gap-3 h-48 pt-4 border-b border-slate-100 pb-2">
                    <div
                        v-for="day in dailyTrend"
                        :key="day.date"
                        class="flex-1 flex flex-col items-center h-full justify-end group cursor-pointer"
                        @mouseenter="hoveredDay = day"
                        @mouseleave="hoveredDay = null"
                    >
                        <span
                            class="text-[10px] font-semibold text-slate-500 mb-1.5 opacity-0 group-hover:opacity-100 transition-opacity tabular-nums hidden sm:block"
                        >
                            {{ day.total > 0 ? formatCompactRupiah(day.total) : '0' }}
                        </span>
                        <div class="w-full max-w-[42px] flex-1 flex items-end">
                            <div
                                class="w-full rounded-t-md transition-all duration-200"
                                :class="
                                    day.total > 0
                                        ? 'bg-blue-600 group-hover:bg-blue-500'
                                        : 'bg-slate-100'
                                "
                                :style="{
                                    height: day.total > 0 ? `${Math.max((day.total / maxDailyTotal) * 100, 8)}%` : '6%',
                                }"
                            ></div>
                        </div>
                    </div>
                </div>

                <div class="flex items-center gap-2 sm:gap-3 pt-2">
                    <div v-for="day in dailyTrend" :key="day.date + '-lbl'" class="flex-1 text-center">
                        <span class="text-[10px] font-medium text-slate-500">{{ day.label }}</span>
                    </div>
                </div>
            </div>

            <!-- Material Category Breakdown -->
            <div class="rounded-xl border border-slate-200 bg-white p-5 flex flex-col">
                <div class="mb-4">
                    <h2 class="text-sm font-semibold text-slate-900">Penjualan per Kategori Material</h2>
                    <p class="text-xs text-slate-500 mt-0.5">Kontribusi omzet bulan berjalan</p>
                </div>

                <div
                    v-if="categoryBreakdown.length === 0"
                    class="flex-1 flex flex-col items-center justify-center py-8 text-center"
                >
                    <i class="ph ph-chart-pie-slice text-3xl text-slate-300 mb-2"></i>
                    <p class="text-xs text-slate-500">Belum ada transaksi bulan ini.</p>
                </div>

                <div v-else class="space-y-3.5 flex-1">
                    <div v-for="cat in categoryBreakdown.slice(0, 5)" :key="cat.category" class="space-y-1.5">
                        <div class="flex items-center justify-between text-xs">
                            <span class="font-medium text-slate-700 truncate pr-2 flex items-center gap-1.5">
                                <i class="text-sm" :class="getCategoryVisual(cat.category).icon"></i>
                                <span>{{ cat.category }}</span>
                            </span>
                            <span class="font-semibold text-slate-900 tabular-nums shrink-0">
                                {{ formatCompactRupiah(cat.total) }}
                            </span>
                        </div>
                        <div class="h-2 w-full rounded-full bg-slate-100 overflow-hidden">
                            <div
                                class="h-full rounded-full bg-blue-600"
                                :style="{ width: `${Math.max((cat.total / categoryTotalSum) * 100, 4)}%` }"
                            ></div>
                        </div>
                    </div>
                </div>
            </div>
        </section>

        <!-- Recent Material Transactions -->
        <section class="rounded-xl border border-slate-200 bg-white overflow-hidden">
            <div class="px-5 py-4 border-b border-slate-200 flex items-center justify-between">
                <div>
                    <h2 class="text-sm font-semibold text-slate-900">Transaksi Material Terbaru</h2>
                    <p class="text-xs text-slate-500">6 penjualan terakhir yang tercatat</p>
                </div>
                <Link
                    href="/riwayat"
                    class="inline-flex items-center gap-1 rounded-lg bg-blue-50 px-3 py-1.5 text-xs font-semibold text-blue-600 hover:bg-blue-100 transition-colors"
                >
                    <span>Lihat Semua</span>
                    <i class="ph ph-arrow-right text-xs"></i>
                </Link>
            </div>

            <div v-if="recentTransactions.length === 0" class="p-10 text-center text-sm text-slate-500">
                Belum ada transaksi tercatat. Buka menu <strong>Kasir Cepat</strong> untuk mulai mencatat penjualan.
            </div>

            <div v-else class="divide-y divide-slate-100">
                <div
                    v-for="tx in recentTransactions"
                    :key="tx.id"
                    class="px-5 py-3.5 flex items-center justify-between gap-4 hover:bg-slate-50/80 transition-colors"
                >
                    <div class="flex items-center gap-3 min-w-0">
                        <span
                            class="w-9 h-9 rounded-lg flex items-center justify-center shrink-0"
                            :class="getCategoryVisual(tx.category).colorClass"
                        >
                            <i class="text-lg" :class="getCategoryVisual(tx.category).icon"></i>
                        </span>
                        <div class="min-w-0">
                            <p class="text-sm font-semibold text-slate-900 truncate">{{ tx.name }}</p>
                            <p class="text-xs text-slate-500 truncate">
                                {{ tx.size || 'Tanpa ukuran' }} &middot; Qty: {{ formatQty(tx.qty) }}
                                <span v-if="tx.unit">{{ tx.unit }}</span>
                                &middot; {{ formatTimeWIB(tx.created_at) }}
                            </p>
                        </div>
                    </div>

                    <div class="text-right shrink-0">
                        <p class="text-sm font-bold text-slate-900 tabular-nums">{{ formatRupiah(tx.subtotal) }}</p>
                        <span class="inline-flex items-center gap-1 text-[10px] font-semibold text-emerald-600">
                            <i class="ph-fill ph-check-circle"></i> Tersimpan
                        </span>
                    </div>
                </div>
            </div>
        </section>
    </AppLayout>
</template>
