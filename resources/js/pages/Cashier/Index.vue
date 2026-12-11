<script setup lang="ts">
import EditTransactionModal from '@/components/cashier/EditTransactionModal.vue';
import FastCashierForm from '@/components/cashier/FastCashierForm.vue';
import RevenueCards from '@/components/cashier/RevenueCards.vue';
import TransactionHistory from '@/components/cashier/TransactionHistory.vue';
import type { RevenueSummary, StagingSuggestion, TransactionRecord } from '@/utils/cashier';
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

defineProps<{
    summary: RevenueSummary;
    transactions: TransactionRecord[];
    stagingSuggestions: StagingSuggestion[];
    categories: string[];
    defaultUnits: string[];
    filters: { date: string; search: string };
    todayWIB: string;
}>();

const page = usePage();
const editingTx = ref<TransactionRecord | null>(null);
const toastMessage = computed(() => {
    const flash = (page as unknown as { flash?: Record<string, unknown> }).flash;
    return typeof flash?.toast === 'string' ? flash.toast : '';
});
</script>

<template>
    <Head title="Kasir Cepat — Sistem Staging Toko Bangunan" />

    <div class="min-h-screen bg-stone-100 text-stone-900">
        <header class="bg-white border-b border-stone-200 sticky top-0 z-30">
            <div class="max-w-6xl mx-auto px-4 sm:px-6 h-14 flex items-center justify-between gap-4">
                <div class="flex items-center gap-3">
                    <span class="h-8 w-8 rounded-lg bg-amber-500 text-white font-bold flex items-center justify-center text-sm">
                        TB
                    </span>
                    <div>
                        <h1 class="text-sm sm:text-base font-semibold text-stone-900 leading-tight">
                            Kasir Cepat &amp; Staging Harga
                        </h1>
                        <p class="text-[11px] text-stone-500 hidden sm:block">Toko Bangunan &middot; Zona Waktu WIB</p>
                    </div>
                </div>

                <nav class="flex items-center gap-2">
                    <Link
                        href="/"
                        class="rounded-lg bg-stone-900 text-white px-3 py-1.5 text-xs font-semibold"
                    >
                        Kasir Cepat
                    </Link>
                    <Link
                        href="/staging"
                        class="rounded-lg border border-stone-300 bg-white text-stone-700 hover:bg-stone-50 px-3 py-1.5 text-xs font-semibold flex items-center gap-1.5"
                    >
                        <span>Master Staging</span>
                        <span
                            v-if="summary.pending_stage_count > 0"
                            class="rounded-full bg-amber-500 text-white px-1.5 py-0.2 text-[10px] font-bold"
                        >
                            {{ summary.pending_stage_count }}
                        </span>
                    </Link>
                </nav>
            </div>
        </header>

        <main class="max-w-6xl mx-auto px-4 sm:px-6 py-6 space-y-6">
            <div
                v-if="toastMessage"
                class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 font-medium"
            >
                {{ toastMessage }}
            </div>

            <RevenueCards :summary="summary" />

            <FastCashierForm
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
        </main>

        <EditTransactionModal
            :transaction="editingTx"
            :categories="categories"
            :default-units="defaultUnits"
            @close="editingTx = null"
        />
    </div>
</template>

