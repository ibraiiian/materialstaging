<script setup lang="ts">
import NumberTicker from '@/components/ui/NumberTicker.vue';
import SpotlightCard from '@/components/ui/SpotlightCard.vue';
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

const peakDayDate = computed(() => {
    let best: DailyPoint | null = null;
    for (const d of props.dailyTrend) {
        if (!best || d.total > best.total) {
            best = d;
        }
    }
    return best?.date ?? '';
});

const activeDay = computed(() => {
    if (hoveredDay.value) {
        return hoveredDay.value;
    }
    return props.dailyTrend.find((d) => d.date === peakDayDate.value) ?? props.dailyTrend[props.dailyTrend.length - 1] ?? null;
});

const sevenDayTotal = computed(() => props.dailyTrend.reduce((acc, d) => acc + d.total, 0));

const categoryTotalSum = computed(() => {
    const sum = props.categoryBreakdown.reduce((acc, c) => acc + c.total, 0);
    return sum > 0 ? sum : 1;
});

const syncRatePercent = computed(() => {
    if (props.stagingOverview.total_count <= 0) {
        return 100;
    }
    return Math.round((props.stagingOverview.synced_count / props.stagingOverview.total_count) * 100);
});

interface GaugeSegment {
    d: string;
    filled: boolean;
}

const gaugeSegments = computed<GaugeSegment[]>(() => {
    const totalSegs = 14;
    const filledCount = Math.round((syncRatePercent.value / 100) * totalSegs);
    const cx = 120;
    const cy = 110;
    const r = 84;
    const spanDeg = 180 / totalSegs;
    const gapDeg = 3.2;

    const segs: GaugeSegment[] = [];
    for (let i = 0; i < totalSegs; i++) {
        const startDeg = -180 + i * spanDeg + gapDeg / 2;
        const endDeg = -180 + (i + 1) * spanDeg - gapDeg / 2;
        const startRad = (startDeg * Math.PI) / 180;
        const endRad = (endDeg * Math.PI) / 180;
        const x1 = cx + r * Math.cos(startRad);
        const y1 = cy + r * Math.sin(startRad);
        const x2 = cx + r * Math.cos(endRad);
        const y2 = cy + r * Math.sin(endRad);

        segs.push({
            d: `M ${x1.toFixed(2)} ${y1.toFixed(2)} A ${r} ${r} 0 0 1 ${x2.toFixed(2)} ${y2.toFixed(2)}`,
            filled: i < filledCount,
        });
    }
    return segs;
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
        <!-- Top Header Row -->
        <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-4">
            <div>
                <div class="flex items-center gap-2 text-xs text-slate-400 font-medium mb-1">
                    <span>Toko Makmur</span>
                    <i class="ph ph-caret-right text-[10px]"></i>
                    <span class="text-slate-600">Dashboard Operasional</span>
                </div>
                <h1 class="text-2xl font-bold text-slate-950 tracking-tight">Ringkasan Penjualan &amp; Staging</h1>
            </div>

            <div class="flex flex-wrap items-center gap-2.5">
                <Link
                    href="/kasir"
                    class="inline-flex items-center gap-2 rounded-full border border-slate-200 bg-white px-4 py-2 text-xs sm:text-sm font-semibold text-slate-700 hover:bg-slate-50 shadow-2xs transition-colors"
                >
                    <i class="ph ph-cash-register text-base"></i>
                    <span>Kasir Cepat</span>
                </Link>

                <form method="POST" action="/staging/export" @submit="onExportSubmit">
                    <input type="hidden" name="_token" :value="csrfToken" />
                    <input type="hidden" name="mode" value="pending" />
                    <button
                        type="submit"
                        :disabled="summary.pending_stage_count === 0"
                        class="inline-flex items-center gap-2 rounded-full pill-dark-gloss px-5 py-2 text-xs sm:text-sm font-semibold text-white disabled:opacity-40 cursor-pointer transition-all"
                    >
                        <i class="ph ph-download-simple text-base"></i>
                        <span>Export CSV ({{ summary.pending_stage_count }})</span>
                    </button>
                </form>
            </div>
        </div>

        <!-- 4 Spotlight KPI Cards -->
        <section class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
            <SpotlightCard spotlight-color="rgba(16, 185, 129, 0.10)">
                <div class="p-5">
                    <div class="flex items-center justify-between">
                        <span class="text-xs font-medium text-slate-500">Omzet Hari Ini</span>
                        <span
                            class="w-8 h-8 rounded-xl bg-emerald-50 border border-emerald-100 text-emerald-600 flex items-center justify-center"
                        >
                            <i class="ph-fill ph-wallet text-base"></i>
                        </span>
                    </div>
                    <p class="mt-3 text-2xl font-bold text-slate-950 tracking-tight">
                        <NumberTicker :value="summary.today_total" format="rupiah" />
                    </p>
                    <div class="mt-2 flex items-center gap-2 text-xs">
                        <span
                            class="inline-flex items-center gap-1 rounded-full bg-emerald-50 border border-emerald-200/70 px-2 py-0.5 text-[11px] font-semibold text-emerald-700"
                        >
                            <i class="ph-bold ph-trend-up text-[10px]"></i>
                            {{ summary.today_count }} transaksi
                        </span>
                        <span class="text-slate-400">WIB hari ini</span>
                    </div>
                </div>
            </SpotlightCard>

            <SpotlightCard spotlight-color="rgba(59, 130, 246, 0.10)">
                <div class="p-5">
                    <div class="flex items-center justify-between">
                        <span class="text-xs font-medium text-slate-500">Omzet Minggu Ini</span>
                        <span
                            class="w-8 h-8 rounded-xl bg-blue-50 border border-blue-100 text-blue-600 flex items-center justify-center"
                        >
                            <i class="ph ph-calendar-blank text-base"></i>
                        </span>
                    </div>
                    <p class="mt-3 text-2xl font-bold text-slate-950 tracking-tight">
                        <NumberTicker :value="summary.week_total" format="rupiah" />
                    </p>
                    <p class="mt-2 text-xs text-slate-400">Akumulasi sejak Senin 00:00 WIB</p>
                </div>
            </SpotlightCard>

            <SpotlightCard spotlight-color="rgba(99, 102, 241, 0.10)">
                <div class="p-5">
                    <div class="flex items-center justify-between">
                        <span class="text-xs font-medium text-slate-500">Omzet Bulan Ini</span>
                        <span
                            class="w-8 h-8 rounded-xl bg-slate-100 border border-slate-200/80 text-slate-700 flex items-center justify-center"
                        >
                            <i class="ph ph-chart-line-up text-base"></i>
                        </span>
                    </div>
                    <p class="mt-3 text-2xl font-bold text-slate-950 tracking-tight">
                        <NumberTicker :value="summary.month_total" format="rupiah" />
                    </p>
                    <p class="mt-2 text-xs text-slate-400">Periode berjalan bulan ini</p>
                </div>
            </SpotlightCard>

            <SpotlightCard spotlight-color="rgba(249, 115, 22, 0.10)">
                <Link href="/staging" class="block p-5">
                    <div class="flex items-center justify-between">
                        <span class="text-xs font-medium text-slate-500">Master Staging</span>
                        <span
                            class="w-8 h-8 rounded-xl bg-amber-50 border border-amber-100 text-amber-600 flex items-center justify-center"
                        >
                            <i class="ph-fill ph-database text-base"></i>
                        </span>
                    </div>
                    <p class="mt-3 text-2xl font-bold text-slate-950 tracking-tight">
                        <NumberTicker :value="stagingOverview.total_count" format="number" />
                        <span class="text-sm font-medium text-slate-400 ml-1">item</span>
                    </p>
                    <div class="mt-2 flex items-center gap-2 text-xs">
                        <span
                            class="rounded-full bg-amber-50 border border-amber-200/70 px-2 py-0.5 text-[11px] font-semibold text-amber-700"
                        >
                            {{ stagingOverview.pending_count }} pending
                        </span>
                        <span class="text-slate-400">{{ stagingOverview.synced_count }} synced</span>
                    </div>
                </Link>
            </SpotlightCard>
        </section>

        <!-- Main Analytics Row: Capsule Hatched Chart + Segmented Staging Gauge -->
        <section class="grid grid-cols-1 lg:grid-cols-12 gap-6">
            <!-- Left 8 Cols: 7-Day Revenue Capsule Chart -->
            <div class="lg:col-span-8 rounded-2xl border border-slate-200/80 hero-mist p-6 card-elevated flex flex-col">
                <div class="flex flex-col sm:flex-row sm:items-start sm:justify-between gap-4 mb-6">
                    <div>
                        <div class="flex items-center gap-2">
                            <span
                                class="w-7 h-7 rounded-lg bg-white border border-slate-200 flex items-center justify-center text-slate-700 shadow-2xs"
                            >
                                <i class="ph ph-chart-bar text-sm"></i>
                            </span>
                            <h2 class="text-sm font-semibold text-slate-900">Tren Omzet 7 Hari Terakhir</h2>
                        </div>
                        <p class="mt-3 text-3xl font-bold text-slate-950 tracking-tight">
                            <NumberTicker :value="sevenDayTotal" format="rupiah" />
                        </p>
                        <p class="mt-1 text-xs text-slate-500">
                            Total akumulasi penjualan 7 hari terakhir (Asia/Jakarta)
                        </p>
                    </div>

                    <!-- Floating Active Day Readout Pill -->
                    <div
                        v-if="activeDay"
                        class="rounded-2xl bg-slate-950 text-white px-4 py-3 shadow-xl border border-slate-800 shrink-0 min-w-[180px]"
                    >
                        <div class="flex items-center justify-between text-[11px] text-slate-400">
                            <span>{{ activeDay.label }}</span>
                            <span class="text-emerald-400 font-semibold">{{ activeDay.count }} tx</span>
                        </div>
                        <p class="mt-1 text-base font-bold tabular-nums">{{ formatRupiah(activeDay.total) }}</p>
                    </div>
                </div>

                <!-- Capsule Hatched Tracks -->
                <div class="flex-1 flex items-end gap-2.5 sm:gap-4 h-52 pt-2">
                    <div
                        v-for="day in dailyTrend"
                        :key="day.date"
                        class="flex-1 h-full flex flex-col items-center gap-2.5 group cursor-pointer"
                        @mouseenter="hoveredDay = day"
                        @mouseleave="hoveredDay = null"
                    >
                        <div class="w-full max-w-[56px] flex-1 rounded-2xl bg-hatch border border-slate-200/80 p-1 flex items-end relative overflow-hidden">
                            <div
                                v-if="day.total > 0"
                                class="w-full rounded-xl transition-all duration-300 flex items-start justify-center pt-2"
                                :class="
                                    activeDay?.date === day.date
                                        ? 'bg-hatch-dark text-white shadow-md'
                                        : 'bg-gradient-to-t from-emerald-600 to-emerald-400 text-white opacity-90 group-hover:opacity-100'
                                "
                                :style="{
                                    height: `${Math.max((day.total / maxDailyTotal) * 100, 16)}%`,
                                }"
                            >
                                <span
                                    v-if="activeDay?.date === day.date"
                                    class="text-[9px] font-bold px-1.5 py-0.5 rounded-full bg-white/15 tabular-nums hidden sm:inline"
                                >
                                    {{ formatCompactRupiah(day.total) }}
                                </span>
                            </div>
                        </div>

                        <span
                            class="text-[11px] font-medium transition-colors"
                            :class="activeDay?.date === day.date ? 'text-slate-950 font-bold' : 'text-slate-500'"
                        >
                            {{ day.label }}
                        </span>
                    </div>
                </div>
            </div>

            <!-- Right 4 Cols: Segmented Staging Health Gauge -->
            <div class="lg:col-span-4 rounded-2xl border border-slate-200/80 bg-white p-6 card-elevated flex flex-col justify-between">
                <div class="flex items-center justify-between">
                    <div class="flex items-center gap-2">
                        <span
                            class="w-7 h-7 rounded-lg bg-slate-50 border border-slate-200 flex items-center justify-center text-slate-700"
                        >
                            <i class="ph ph-gauge text-sm"></i>
                        </span>
                        <h2 class="text-sm font-semibold text-slate-900">Kesehatan Sinkronisasi</h2>
                    </div>
                    <Link href="/staging" class="text-xs font-semibold text-slate-500 hover:text-slate-900">
                        Detail &rarr;
                    </Link>
                </div>

                <!-- Segmented Semicircle SVG Gauge -->
                <div class="relative flex flex-col items-center justify-center my-4">
                    <svg viewBox="0 0 240 130" class="w-full max-w-[230px] overflow-visible">
                        <path
                            v-for="(seg, idx) in gaugeSegments"
                            :key="idx"
                            :d="seg.d"
                            fill="none"
                            :stroke="seg.filled ? '#10b981' : '#f1f5f9'"
                            stroke-width="18"
                            stroke-linecap="round"
                            class="transition-colors duration-300"
                        />
                    </svg>
                    <div class="absolute bottom-2 text-center">
                        <p class="text-3xl font-bold text-slate-950 tracking-tight">
                            <NumberTicker :value="syncRatePercent" format="percent" />
                        </p>
                        <p class="text-[11px] text-slate-500 font-medium">Data Tersinkron CSV</p>
                    </div>
                </div>

                <div class="space-y-3">
                    <div class="grid grid-cols-2 gap-2.5">
                        <div class="rounded-xl bg-slate-50 border border-slate-200/70 p-3">
                            <p class="text-[11px] text-slate-500">Siap Ekspor</p>
                            <p class="mt-0.5 text-lg font-bold text-slate-950 tabular-nums">
                                {{ stagingOverview.pending_count }}
                            </p>
                        </div>
                        <div class="rounded-xl bg-slate-50 border border-slate-200/70 p-3">
                            <p class="text-[11px] text-slate-500">Sudah Synced</p>
                            <p class="mt-0.5 text-lg font-bold text-emerald-600 tabular-nums">
                                {{ stagingOverview.synced_count }}
                            </p>
                        </div>
                    </div>

                    <Link
                        href="/staging"
                        class="flex items-center justify-between rounded-xl pill-dark-gloss px-3.5 py-2.5 text-xs text-white"
                    >
                        <span class="flex items-center gap-2 truncate">
                            <span class="w-2 h-2 rounded-full bg-emerald-400 shrink-0"></span>
                            <span class="truncate">
                                {{
                                    stagingOverview.pending_count > 0
                                        ? `${stagingOverview.pending_count} barang menunggu ekspor CSV`
                                        : 'Seluruh master barang tersinkron'
                                }}
                            </span>
                        </span>
                        <i class="ph ph-arrow-right shrink-0 ml-2"></i>
                    </Link>
                </div>
            </div>
        </section>

        <!-- Bottom Row: Recent Transactions Table + Top Material Categories -->
        <section class="grid grid-cols-1 lg:grid-cols-12 gap-6">
            <!-- Left 8 Cols: Recent Material Transactions Table -->
            <div class="lg:col-span-8 rounded-2xl border border-slate-200/80 bg-white card-elevated overflow-hidden">
                <div class="px-5 py-4 border-b border-slate-100 flex items-center justify-between gap-3">
                    <div class="flex items-center gap-2.5">
                        <span
                            class="w-7 h-7 rounded-lg bg-slate-50 border border-slate-200 flex items-center justify-center text-slate-700"
                        >
                            <i class="ph ph-receipt text-sm"></i>
                        </span>
                        <div>
                            <h2 class="text-sm font-semibold text-slate-900">Transaksi Material Terbaru</h2>
                            <p class="text-[11px] text-slate-500">6 penjualan terakhir masuk ke staging</p>
                        </div>
                    </div>

                    <Link
                        href="/riwayat"
                        class="rounded-full border border-slate-200 bg-white hover:bg-slate-50 px-3 py-1.5 text-xs font-semibold text-slate-700 transition-colors"
                    >
                        Lihat Semua &rarr;
                    </Link>
                </div>

                <div v-if="recentTransactions.length === 0" class="p-10 text-center text-sm text-slate-500">
                    Belum ada transaksi tercatat. Buka <strong>Kasir Cepat</strong> untuk mulai mencatat penjualan.
                </div>

                <div v-else class="overflow-x-auto">
                    <table class="w-full text-left text-sm">
                        <thead class="bg-slate-50/80 text-[11px] uppercase tracking-wider text-slate-400 border-b border-slate-100">
                            <tr>
                                <th class="px-5 py-3 font-semibold">Material</th>
                                <th class="px-4 py-3 font-semibold">Waktu WIB</th>
                                <th class="px-4 py-3 font-semibold text-right">Qty</th>
                                <th class="px-4 py-3 font-semibold text-right">Subtotal</th>
                                <th class="px-5 py-3 font-semibold text-right">Status</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-slate-100">
                            <tr v-for="tx in recentTransactions" :key="tx.id" class="hover:bg-slate-50/70 transition-colors">
                                <td class="px-5 py-3.5">
                                    <div class="flex items-center gap-3">
                                        <span
                                            class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0"
                                            :class="getCategoryVisual(tx.category).colorClass"
                                        >
                                            <i class="text-lg" :class="getCategoryVisual(tx.category).icon"></i>
                                        </span>
                                        <div class="min-w-0">
                                            <p class="font-semibold text-slate-900 truncate">{{ tx.name }}</p>
                                            <p class="text-[11px] text-slate-500 truncate">
                                                {{ tx.size || 'Tanpa ukuran' }} &middot; {{ tx.category }}
                                            </p>
                                        </div>
                                    </div>
                                </td>
                                <td class="px-4 py-3.5 text-xs text-slate-500 whitespace-nowrap">
                                    {{ formatTimeWIB(tx.created_at) }}
                                </td>
                                <td class="px-4 py-3.5 text-right text-xs font-medium text-slate-700 tabular-nums whitespace-nowrap">
                                    {{ formatQty(tx.qty) }}<span v-if="tx.unit" class="text-slate-400"> {{ tx.unit }}</span>
                                </td>
                                <td class="px-4 py-3.5 text-right font-bold text-slate-950 tabular-nums whitespace-nowrap">
                                    {{ formatRupiah(tx.subtotal) }}
                                </td>
                                <td class="px-5 py-3.5 text-right whitespace-nowrap">
                                    <span
                                        class="inline-flex items-center gap-1 rounded-full bg-emerald-50 border border-emerald-200/70 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-700"
                                    >
                                        Tersimpan
                                    </span>
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </div>

            <!-- Right 4 Cols: Top Categories (Teknova Top Market Pill Rows) -->
            <div class="lg:col-span-4 rounded-2xl border border-slate-200/80 bg-white p-5 card-elevated flex flex-col">
                <div class="flex items-center justify-between mb-4">
                    <div class="flex items-center gap-2">
                        <span
                            class="w-7 h-7 rounded-lg bg-slate-50 border border-slate-200 flex items-center justify-center text-slate-700"
                        >
                            <i class="ph ph-squares-four text-sm"></i>
                        </span>
                        <h2 class="text-sm font-semibold text-slate-900">Kategori Terlaris</h2>
                    </div>
                    <span class="text-[11px] text-slate-400">Bulan ini</span>
                </div>

                <div
                    v-if="categoryBreakdown.length === 0"
                    class="flex-1 flex flex-col items-center justify-center py-8 text-center"
                >
                    <i class="ph ph-chart-pie-slice text-3xl text-slate-300 mb-2"></i>
                    <p class="text-xs text-slate-500">Belum ada data kategori bulan ini.</p>
                </div>

                <div v-else class="space-y-2.5 flex-1">
                    <div
                        v-for="cat in categoryBreakdown.slice(0, 5)"
                        :key="cat.category"
                        class="rounded-xl border border-slate-200/80 bg-slate-50/50 px-3.5 py-2.5 hover:border-slate-300 transition-colors"
                    >
                        <div class="flex items-center justify-between gap-2">
                            <div class="flex items-center gap-2.5 min-w-0">
                                <span
                                    class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0"
                                    :class="getCategoryVisual(cat.category).colorClass"
                                >
                                    <i class="text-sm" :class="getCategoryVisual(cat.category).icon"></i>
                                </span>
                                <span class="text-xs font-semibold text-slate-800 truncate">{{ cat.category }}</span>
                            </div>

                            <div class="flex items-center gap-2 shrink-0">
                                <span class="text-xs font-bold text-slate-950 tabular-nums">
                                    {{ formatCompactRupiah(cat.total) }}
                                </span>
                                <span
                                    class="rounded-full bg-emerald-50 border border-emerald-200/70 px-2 py-0.5 text-[10px] font-bold text-emerald-700 tabular-nums"
                                >
                                    {{ Math.round((cat.total / categoryTotalSum) * 100) }}%
                                </span>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </section>
    </AppLayout>
</template>
