<script setup lang="ts">
import EditTransactionModal from '@/components/cashier/EditTransactionModal.vue';
import FastCashierForm from '@/components/cashier/FastCashierForm.vue';
import TransactionHistory from '@/components/cashier/TransactionHistory.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { RevenueSummary, StagingSuggestion, TransactionRecord } from '@/utils/cashier';
import { formatCompactRupiah, formatRupiah } from '@/utils/cashier';
import { Head, Link, router } from '@inertiajs/vue3';
import { defineAsyncComponent, onMounted, ref } from 'vue';

const ThreeMaterialScene = defineAsyncComponent(
    () => import('@/components/cashier/ThreeMaterialScene.vue'),
);

const props = defineProps<{
    summary: RevenueSummary;
    transactions: TransactionRecord[];
    stagingSuggestions: StagingSuggestion[];
    categories: string[];
    defaultUnits: string[];
    filters: { date: string; search: string };
    todayWIB: string;
}>();

const editingTx = ref<TransactionRecord | null>(null);
const cashierFormRef = ref<InstanceType<typeof FastCashierForm> | null>(null);
const csrfToken = ref('');

onMounted(() => {
    csrfToken.value =
        document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content || '';
});

function focusQuickInput() {
    cashierFormRef.value?.focusNameInput();
}

function resetTodayFilter() {
    router.get(
        '/',
        { date: props.todayWIB, search: '' },
        { preserveState: true, preserveScroll: true, replace: true },
    );
}

function onExportSubmit() {
    csrfToken.value =
        document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content || csrfToken.value;
    setTimeout(() => {
        router.reload({ only: ['summary'] });
    }, 800);
}
</script>

<template>
    <Head title="Kasir Cepat — Sistem Staging Toko Bangunan" />

    <AppLayout
        active-nav="cashier"
        :pending-count="summary.pending_stage_count"
        @quick-add="focusQuickInput"
    >
        <!-- Desktop Top Bar -->
        <div class="hidden lg:flex justify-between items-center">
            <div>
                <h2 class="text-2xl font-bold text-zinc-900">Dashboard Overview</h2>
                <p class="text-zinc-500 text-sm mt-0.5">
                    Pantau omzet WIB dan staging data material bangunan secara real-time.
                </p>
            </div>
            <div class="flex items-center gap-3">
                <button
                    type="button"
                    class="bg-white border border-zinc-200 text-zinc-700 py-2.5 px-4 rounded-xl text-sm font-semibold inline-flex items-center gap-2 hover:bg-zinc-50 transition shadow-sm cursor-pointer"
                    @click="resetTodayFilter"
                >
                    <i class="ph ph-calendar-blank text-lg"></i>
                    <span>Hari Ini</span>
                </button>

                <form method="POST" action="/staging/export" @submit="onExportSubmit">
                    <input type="hidden" name="_token" :value="csrfToken" />
                    <input type="hidden" name="mode" value="pending" />
                    <button
                        type="submit"
                        :disabled="summary.pending_stage_count === 0"
                        class="bg-brand-dark text-white py-2.5 px-4 rounded-xl text-sm font-semibold inline-flex items-center gap-2 hover:bg-zinc-800 disabled:opacity-40 transition shadow-md cursor-pointer"
                    >
                        <i class="ph ph-download-simple text-lg"></i>
                        <span>Export CSV ({{ summary.pending_stage_count }})</span>
                    </button>
                </form>
            </div>
        </div>

        <!-- Hero Section: Omzet Card & 3D Interactive Scene -->
        <section class="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <div
                class="lg:col-span-1 bg-brand-dark rounded-3xl p-6 lg:p-7 text-white shadow-xl relative overflow-hidden flex flex-col justify-between min-h-[240px]"
            >
                <div class="absolute top-0 right-0 w-48 h-48 bg-white opacity-5 rounded-full blur-3xl -mr-10 -mt-10"></div>

                <div>
                    <p class="text-sm text-zinc-400 font-medium mb-2 flex items-center gap-2">
                        <i class="ph-fill ph-wallet text-brand-green"></i>
                        <span>Pendapatan Hari Ini</span>
                    </p>
                    <h2 class="text-3xl sm:text-4xl font-bold tracking-tight tabular-nums">
                        {{ formatRupiah(summary.today_total) }}
                    </h2>
                    <p class="text-xs text-zinc-400 mt-1.5">{{ summary.today_count }} transaksi tercatat (WIB)</p>
                </div>

                <div class="mt-6 grid grid-cols-3 gap-2.5">
                    <Link
                        href="/staging"
                        class="bg-white/10 backdrop-blur-md rounded-2xl p-3 border border-white/10 hover:bg-white/15 transition"
                    >
                        <p class="text-[11px] text-zinc-400 mb-0.5">Pending</p>
                        <p class="text-xs sm:text-sm font-bold tabular-nums">{{ summary.pending_stage_count }} Item</p>
                    </Link>

                    <div class="bg-white/10 backdrop-blur-md rounded-2xl p-3 border border-white/10">
                        <p class="text-[11px] text-zinc-400 mb-0.5">Minggu Ini</p>
                        <p class="text-xs sm:text-sm font-bold tabular-nums">
                            {{ formatCompactRupiah(summary.week_total) }}
                        </p>
                    </div>

                    <div class="bg-white/10 backdrop-blur-md rounded-2xl p-3 border border-white/10">
                        <p class="text-[11px] text-zinc-400 mb-0.5">Bulan Ini</p>
                        <p class="text-xs sm:text-sm font-bold tabular-nums">
                            {{ formatCompactRupiah(summary.month_total) }}
                        </p>
                    </div>
                </div>
            </div>

            <div class="lg:col-span-2">
                <ThreeMaterialScene />
            </div>
        </section>

        <!-- Main Action Area -->
        <section class="grid grid-cols-1 lg:grid-cols-2 gap-6 pt-1">
            <FastCashierForm
                ref="cashierFormRef"
                :suggestions="stagingSuggestions"
                :categories="categories"
                :default-units="defaultUnits"
            />

            <TransactionHistory
                :transactions="transactions"
                :filters="filters"
                :today-w-i-b="todayWIB"
                @edit="editingTx = $event"
            />
        </section>

        <EditTransactionModal
            :transaction="editingTx"
            :categories="categories"
            :default-units="defaultUnits"
            @close="editingTx = null"
        />
    </AppLayout>
</template>
