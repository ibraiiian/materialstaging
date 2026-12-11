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
    <Head title="Dashboard — Sistem Staging Toko Bangunan" />

    <AppLayout active-nav="dashboard" :pending-count="summary.pending_stage_count">
        <!-- Page Header -->
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
            <div>
                <h2 class="text-2xl font-bold tracking-tight text-zinc-950">Dashboard Overview</h2>
                <p class="text-sm text-zinc-500 mt-0.5">
                    Ringkasan omzet real-time (WIB) dan status sinkronisasi data staging.
                </p>
            </div>

            <div class="flex flex-wrap items-center gap-2.5">
                <Link
                    href="/kasir"
                    class="inline-flex items-center gap-2 rounded-lg bg-zinc-950 px-4 py-2 text-xs sm:text-sm font-medium text-white hover:bg-zinc-800 shadow-xs transition-colors"
                >
                    <i class="ph-fill ph-lightning text-amber-400"></i>
                    <span>Buka Kasir Cepat</span>
                </Link>

                <form method="POST" action="/staging/export" @submit="onExportSubmit">
                    <input type="hidden" name="_token" :value="csrfToken" />
                    <input type="hidden" name="mode" value="pending" />
                    <button
                        type="submit"
                        :disabled="summary.pending_stage_count === 0"
                        class="inline-flex items-center gap-2 rounded-lg border border-zinc-200 bg-white px-4 py-2 text-xs sm:text-sm font-medium text-zinc-700 hover:bg-zinc-50 disabled:opacity-40 shadow-2xs cursor-pointer transition-colors"
                    >
                        <i class="ph ph-download-simple text-base"></i>
                        <span>Export CSV ({{ summary.pending_stage_count }})</span>
                    </button>
                </form>
            </div>
        </div>

        <!-- 4 KPI Cards (Shadcn Card Grid) -->
        <section class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
            <div class="rounded-xl border border-zinc-200 bg-zinc-950 text-white p-5 shadow-sm">
                <div class="flex items-center justify-between">
                    <span class="text-xs font-medium text-zinc-400">Pendapatan Hari Ini</span>
                    <span class="w-8 h-8 rounded-lg bg-white/10 flex items-center justify-center text-emerald-400">
                        <i class="ph-fill ph-wallet text-base"></i>
                    </span>
                </div>
                <p class="mt-3 text-2xl font-bold tracking-tight tabular-nums">
                    {{ formatRupiah(summary.today_total) }}
                </p>
                <p class="mt-1 text-xs text-zinc-400">{{ summary.today_count }} transaksi hari ini (WIB)</p>
            </div>

            <div class="rounded-xl border border-zinc-200 bg-white p-5 shadow-2xs">
                <div class="flex items-center justify-between">
                    <span class="text-xs font-medium text-zinc-500">Omzet Minggu Ini</span>
                    <span class="w-8 h-8 rounded-lg bg-zinc-100 flex items-center justify-center text-zinc-700">
                        <i class="ph ph-calendar-blank text-base"></i>
                    </span>
                </div>
                <p class="mt-3 text-2xl font-bold tracking-tight text-zinc-950 tabular-nums">
                    {{ formatRupiah(summary.week_total) }}
                </p>
                <p class="mt-1 text-xs text-zinc-500">Senin 00:00 WIB s.d. sekarang</p>
            </div>

            <div class="rounded-xl border border-zinc-200 bg-white p-5 shadow-2xs">
                <div class="flex items-center justify-between">
                    <span class="text-xs font-medium text-zinc-500">Omzet Bulan Ini</span>
                    <span class="w-8 h-8 rounded-lg bg-zinc-100 flex items-center justify-center text-zinc-700">
                        <i class="ph ph-chart-line-up text-base"></i>
                    </span>
                </div>
                <p class="mt-3 text-2xl font-bold tracking-tight text-zinc-950 tabular-nums">
                    {{ formatRupiah(summary.month_total) }}
                </p>
                <p class="mt-1 text-xs text-zinc-500">Akumulasi sejak tanggal 1</p>
            </div>

            <Link
                href="/staging"
                class="rounded-xl border border-zinc-200 bg-white p-5 shadow-2xs hover:border-zinc-300 transition-colors block"
            >
                <div class="flex items-center justify-between">
                    <span class="text-xs font-medium text-zinc-500">Master Staging</span>
                    <span class="w-8 h-8 rounded-lg bg-amber-50 border border-amber-200 flex items-center justify-center text-amber-600">
                        <i class="ph-fill ph-database text-base"></i>
                    </span>
                </div>
                <p class="mt-3 text-2xl font-bold tracking-tight text-zinc-950 tabular-nums">
                    {{ stagingOverview.pending_count }} pending
                </p>
                <p class="mt-1 text-xs text-zinc-500">
                    {{ stagingOverview.synced_count }} synced &middot; {{ stagingOverview.total_count }} total item
                </p>
            </Link>
        </section>

        <!-- Analytics Grid: 7-Day Trend + Category Composition -->
        <section class="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <!-- 7-Day Bar Chart -->
            <div class="lg:col-span-2 rounded-xl border border-zinc-200 bg-white p-5 shadow-2xs flex flex-col">
                <div class="flex items-start justify-between gap-4 mb-6">
                    <div>
                        <h3 class="text-sm font-semibold text-zinc-950">Tren Omzet 7 Hari Terakhir</h3>
                        <p class="text-xs text-zinc-500 mt-0.5">Rekap harian zona waktu Asia/Jakarta</p>
                    </div>
                    <div v-if="hoveredDay" class="text-right">
                        <p class="text-xs font-semibold text-zinc-950 tabular-nums">{{ formatRupiah(hoveredDay.total) }}</p>
                        <p class="text-[11px] text-zinc-500">{{ hoveredDay.label }} &middot; {{ hoveredDay.count }} tx</p>
                    </div>
                </div>

                <div class="flex-1 flex items-end gap-2 sm:gap-3 h-48 pt-4 border-b border-zinc-100 pb-2">
                    <div
                        v-for="day in dailyTrend"
                        :key="day.date"
                        class="flex-1 flex flex-col items-center h-full justify-end group cursor-pointer"
                        @mouseenter="hoveredDay = day"
                        @mouseleave="hoveredDay = null"
                    >
                        <span
                            class="text-[10px] font-medium text-zinc-500 mb-1.5 opacity-0 group-hover:opacity-100 transition-opacity tabular-nums hidden sm:block"
                        >
                            {{ day.total > 0 ? formatCompactRupiah(day.total) : '0' }}
                        </span>
                        <div class="w-full max-w-[44px] flex-1 flex items-end">
                            <div
                                class="w-full rounded-t-md transition-all duration-300"
                                :class="
                                    day.total > 0
                                        ? 'bg-zinc-900 group-hover:bg-emerald-500'
                                        : 'bg-zinc-100'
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
                        <span class="text-[10px] font-medium text-zinc-500">{{ day.label }}</span>
                    </div>
                </div>
            </div>

            <!-- Category Breakdown -->
            <div class="rounded-xl border border-zinc-200 bg-white p-5 shadow-2xs flex flex-col">
                <div class="mb-4">
                    <h3 class="text-sm font-semibold text-zinc-950">Komposisi Kategori Bulan Ini</h3>
                    <p class="text-xs text-zinc-500 mt-0.5">Kontribusi omzet per kategori barang</p>
                </div>

                <div v-if="categoryBreakdown.length === 0" class="flex-1 flex flex-col items-center justify-center py-8 text-center">
                    <i class="ph ph-chart-pie-slice text-3xl text-zinc-300 mb-2"></i>
                    <p class="text-xs text-zinc-500">Belum ada transaksi bulan ini.</p>
                </div>

                <div v-else class="space-y-3.5 flex-1">
                    <div v-for="cat in categoryBreakdown.slice(0, 5)" :key="cat.category" class="space-y-1.5">
                        <div class="flex items-center justify-between text-xs">
                            <span class="font-medium text-zinc-800 truncate pr-2">{{ cat.category }}</span>
                            <span class="font-semibold text-zinc-950 tabular-nums shrink-0">
                                {{ formatCompactRupiah(cat.total) }}
                            </span>
                        </div>
                        <div class="h-2 w-full rounded-full bg-zinc-100 overflow-hidden">
                            <div
                                class="h-full rounded-full bg-zinc-900"
                                :style="{ width: `${Math.max((cat.total / categoryTotalSum) * 100, 4)}%` }"
                            ></div>
                        </div>
                    </div>
                </div>
            </div>
        </section>

        <!-- Recent Transactions Preview -->
        <section class="rounded-xl border border-zinc-200 bg-white shadow-2xs overflow-hidden">
            <div class="px-5 py-4 border-b border-zinc-200 flex items-center justify-between">
                <div>
                    <h3 class="text-sm font-semibold text-zinc-950">Aktivitas Transaksi Terbaru</h3>
                    <p class="text-xs text-zinc-500">6 transaksi terakhir yang masuk ke staging</p>
                </div>
                <Link href="/riwayat" class="text-xs font-semibold text-zinc-900 hover:underline">
                    Lihat Semua &rarr;
                </Link>
            </div>

            <div v-if="recentTransactions.length === 0" class="p-10 text-center text-sm text-zinc-500">
                Belum ada transaksi tercatat. Mulai catat melalui menu <strong>Kasir Cepat</strong>.
            </div>

            <div v-else class="divide-y divide-zinc-100">
                <div
                    v-for="tx in recentTransactions"
                    :key="tx.id"
                    class="px-5 py-3.5 flex items-center justify-between gap-4 hover:bg-zinc-50/70 transition-colors"
                >
                    <div class="flex items-center gap-3 min-w-0">
                        <span
                            class="w-9 h-9 rounded-lg flex items-center justify-center shrink-0"
                            :class="getCategoryVisual(tx.category).colorClass"
                        >
                            <i class="text-lg" :class="getCategoryVisual(tx.category).icon"></i>
                        </span>
                        <div class="min-w-0">
                            <p class="text-sm font-medium text-zinc-950 truncate">{{ tx.name }}</p>
                            <p class="text-xs text-zinc-500 truncate">
                                {{ tx.size || 'Tanpa ukuran' }} &middot; Qty: {{ formatQty(tx.qty) }}
                                <span v-if="tx.unit">{{ tx.unit }}</span>
                                &middot; {{ formatTimeWIB(tx.created_at) }}
                            </p>
                        </div>
                    </div>

                    <div class="text-right shrink-0">
                        <p class="text-sm font-semibold text-zinc-950 tabular-nums">{{ formatRupiah(tx.subtotal) }}</p>
                        <p class="text-[11px] text-zinc-500">{{ tx.category }}</p>
                    </div>
                </div>
            </div>
        </section>
    </AppLayout>
</template>
