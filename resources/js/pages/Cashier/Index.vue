<script setup lang="ts">
import EditTransactionModal from '@/components/cashier/EditTransactionModal.vue';
import FastCashierForm from '@/components/cashier/FastCashierForm.vue';
import TransactionHistory from '@/components/cashier/TransactionHistory.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { RevenueSummary, StagingSuggestion, TransactionRecord } from '@/utils/cashier';
import { formatRupiah } from '@/utils/cashier';
import { Head, Link } from '@inertiajs/vue3';
import { ref } from 'vue';

defineProps<{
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

function focusQuickInput() {
    cashierFormRef.value?.focusNameInput();
}
</script>

<template>
    <Head title="Kasir Cepat — Sistem Staging Toko Bangunan" />

    <AppLayout
        active-nav="cashier"
        :pending-count="summary.pending_stage_count"
        @quick-add="focusQuickInput"
    >
        <!-- Focused Cashier Header -->
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
            <div>
                <h2 class="text-2xl font-bold tracking-tight text-zinc-950">Kasir Cepat</h2>
                <p class="text-sm text-zinc-500 mt-0.5">
                    Input 1 barang per submit dengan autocomplete harga &amp; auto-kategori.
                </p>
            </div>

            <div class="flex items-center gap-2.5">
                <div class="rounded-xl border border-zinc-200 bg-white px-4 py-2 shadow-2xs flex items-center gap-3">
                    <div>
                        <p class="text-[10px] font-medium uppercase tracking-wider text-zinc-400">Omzet Hari Ini</p>
                        <p class="text-sm font-bold text-zinc-950 tabular-nums">
                            {{ formatRupiah(summary.today_total) }}
                        </p>
                    </div>
                    <span class="h-6 w-px bg-zinc-200"></span>
                    <div class="text-right">
                        <p class="text-[10px] font-medium uppercase tracking-wider text-zinc-400">Transaksi</p>
                        <p class="text-sm font-bold text-zinc-950 tabular-nums">{{ summary.today_count }}</p>
                    </div>
                </div>

                <Link
                    href="/staging"
                    class="rounded-xl border border-zinc-200 bg-white px-3.5 py-2.5 text-xs font-semibold text-zinc-700 hover:bg-zinc-50 shadow-2xs hidden sm:inline-flex items-center gap-1.5"
                >
                    <i class="ph ph-database text-base"></i>
                    <span>{{ summary.pending_stage_count }} Pending</span>
                </Link>
            </div>
        </div>

        <!-- 2-Column Cashier Workspace -->
        <section class="grid grid-cols-1 lg:grid-cols-2 gap-6 items-start">
            <FastCashierForm
                ref="cashierFormRef"
                :suggestions="stagingSuggestions"
                :categories="categories"
                :default-units="defaultUnits"
            />

            <TransactionHistory
                base-path="/kasir"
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
