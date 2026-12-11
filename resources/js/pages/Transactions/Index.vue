<script setup lang="ts">
import EditTransactionModal from '@/components/cashier/EditTransactionModal.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { RevenueSummary, TransactionRecord } from '@/utils/cashier';
import { formatQty, formatRupiah, formatTimeWIB, getCategoryVisual } from '@/utils/cashier';
import { Head, Link, router } from '@inertiajs/vue3';
import { ref, watch } from 'vue';

const props = defineProps<{
    summary: RevenueSummary;
    transactions: TransactionRecord[];
    filteredTotal: number;
    categories: string[];
    defaultUnits: string[];
    filters: { date: string; search: string };
    todayWIB: string;
}>();

const editingTx = ref<TransactionRecord | null>(null);
const dateFilter = ref(props.filters.date || 'all');
const searchFilter = ref(props.filters.search || '');
let searchTimer: ReturnType<typeof setTimeout> | null = null;

watch(
    () => props.filters,
    (next) => {
        dateFilter.value = next.date || 'all';
        searchFilter.value = next.search || '';
    },
);

function applyFilters() {
    router.get(
        '/riwayat',
        {
            date: dateFilter.value,
            search: searchFilter.value,
        },
        {
            preserveState: true,
            preserveScroll: true,
            replace: true,
        },
    );
}

function onSearchInput() {
    if (searchTimer) {
        clearTimeout(searchTimer);
    }
    searchTimer = setTimeout(applyFilters, 250);
}

const deletingTx = ref<TransactionRecord | null>(null);
const deletingBusy = ref(false);

function requestVoid(tx: TransactionRecord) {
    deletingTx.value = tx;
}

function executeVoid() {
    if (!deletingTx.value || deletingBusy.value) {
        return;
    }
    deletingBusy.value = true;
    router.delete(`/transactions/${deletingTx.value.id}`, {
        preserveScroll: true,
        onFinish: () => {
            deletingBusy.value = false;
            deletingTx.value = null;
        },
    });
}
</script>

<template>
    <Head title="Riwayat Transaksi — Sistem Staging Toko Bangunan" />

    <AppLayout active-nav="history" :pending-count="summary.pending_stage_count">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
            <div>
                <h2 class="text-2xl font-bold tracking-tight text-zinc-950">Riwayat Transaksi</h2>
                <p class="text-sm text-zinc-500 mt-0.5">
                    Cari, audit, edit, atau hapus catatan transaksi penjualan.
                </p>
            </div>

            <div class="flex items-center gap-3">
                <div class="rounded-xl border border-zinc-200 bg-white px-4 py-2 shadow-2xs">
                    <p class="text-[10px] font-medium uppercase tracking-wider text-zinc-400">
                        Total Filter ({{ transactions.length }} tx)
                    </p>
                    <p class="text-sm font-bold text-zinc-950 tabular-nums">{{ formatRupiah(filteredTotal) }}</p>
                </div>

                <Link
                    href="/kasir"
                    class="inline-flex items-center gap-2 rounded-lg bg-zinc-950 px-4 py-2.5 text-xs sm:text-sm font-medium text-white hover:bg-zinc-800 shadow-xs"
                >
                    <i class="ph ph-plus"></i>
                    <span>Transaksi Baru</span>
                </Link>
            </div>
        </div>

        <section class="rounded-xl border border-zinc-200 bg-white shadow-2xs overflow-hidden">
            <div class="p-4 border-b border-zinc-200 flex flex-wrap items-center justify-between gap-3">
                <div class="flex items-center gap-1.5">
                    <button
                        type="button"
                        class="rounded-lg px-3 py-1.5 text-xs font-medium cursor-pointer transition-colors"
                        :class="
                            dateFilter === 'all'
                                ? 'bg-zinc-950 text-white'
                                : 'bg-zinc-100 text-zinc-600 hover:bg-zinc-200'
                        "
                        @click="
                            dateFilter = 'all';
                            applyFilters();
                        "
                    >
                        Semua Tanggal
                    </button>
                    <button
                        type="button"
                        class="rounded-lg px-3 py-1.5 text-xs font-medium cursor-pointer transition-colors"
                        :class="
                            dateFilter === todayWIB
                                ? 'bg-zinc-950 text-white'
                                : 'bg-zinc-100 text-zinc-600 hover:bg-zinc-200'
                        "
                        @click="
                            dateFilter = todayWIB;
                            applyFilters();
                        "
                    >
                        Hari Ini
                    </button>
                </div>

                <div class="flex flex-wrap items-center gap-2">
                    <input
                        type="date"
                        :value="dateFilter === 'all' ? '' : dateFilter"
                        class="rounded-lg border border-zinc-200 bg-zinc-50 px-3 py-1.5 text-xs text-zinc-700 focus:border-zinc-950 focus:bg-white focus:outline-none"
                        @change="
                            (e) => {
                                const val = (e.target as HTMLInputElement).value;
                                dateFilter = val || 'all';
                                applyFilters();
                            }
                        "
                    />
                    <div class="relative">
                        <i class="ph ph-magnifying-glass absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400"></i>
                        <input
                            v-model="searchFilter"
                            type="search"
                            placeholder="Cari barang / kategori..."
                            class="rounded-lg border border-zinc-200 bg-zinc-50 pl-9 pr-3 py-1.5 text-xs sm:text-sm focus:border-zinc-950 focus:bg-white focus:outline-none"
                            @input="onSearchInput"
                        />
                    </div>
                </div>
            </div>

            <div v-if="transactions.length === 0" class="p-12 text-center text-sm text-zinc-500">
                <i class="ph ph-receipt text-3xl text-zinc-300 block mb-2"></i>
                Tidak ada transaksi yang cocok dengan filter ini.
            </div>

            <div v-else class="overflow-x-auto">
                <table class="w-full text-left text-sm">
                    <thead class="bg-zinc-50 text-[11px] uppercase tracking-wider text-zinc-500 border-b border-zinc-200">
                        <tr>
                            <th class="px-5 py-3 font-semibold">Waktu (WIB)</th>
                            <th class="px-4 py-3 font-semibold">Barang</th>
                            <th class="px-4 py-3 font-semibold">Kategori</th>
                            <th class="px-4 py-3 font-semibold text-right">Qty</th>
                            <th class="px-4 py-3 font-semibold text-right">Harga</th>
                            <th class="px-4 py-3 font-semibold text-right">Subtotal</th>
                            <th class="px-5 py-3 font-semibold text-right">Aksi</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-zinc-100">
                        <tr v-for="tx in transactions" :key="tx.id" class="hover:bg-zinc-50/70">
                            <td class="px-5 py-3 text-xs text-zinc-500 whitespace-nowrap">
                                {{ formatTimeWIB(tx.created_at) }}
                            </td>
                            <td class="px-4 py-3">
                                <div class="flex items-center gap-2.5">
                                    <span
                                        class="w-8 h-8 rounded-lg flex items-center justify-center shrink-0"
                                        :class="getCategoryVisual(tx.category).colorClass"
                                    >
                                        <i class="text-base" :class="getCategoryVisual(tx.category).icon"></i>
                                    </span>
                                    <div>
                                        <p class="font-medium text-zinc-950">{{ tx.name }}</p>
                                        <p class="text-xs text-zinc-500">
                                            {{ tx.size || 'Tanpa ukuran' }}
                                            <span v-if="tx.unit">&middot; {{ tx.unit }}</span>
                                        </p>
                                    </div>
                                </div>
                            </td>
                            <td class="px-4 py-3">
                                <span class="inline-flex rounded-full bg-zinc-100 px-2.5 py-0.5 text-xs font-medium text-zinc-700">
                                    {{ tx.category }}
                                </span>
                            </td>
                            <td class="px-4 py-3 text-right tabular-nums text-zinc-700">
                                {{ formatQty(tx.qty) }}<span v-if="tx.unit" class="text-xs text-zinc-500"> {{ tx.unit }}</span>
                            </td>
                            <td class="px-4 py-3 text-right tabular-nums text-zinc-700">
                                {{ formatRupiah(tx.price) }}
                            </td>
                            <td class="px-4 py-3 text-right tabular-nums font-semibold text-zinc-950">
                                {{ formatRupiah(tx.subtotal) }}
                            </td>
                            <td class="px-5 py-3 text-right whitespace-nowrap space-x-2">
                                <button
                                    type="button"
                                    class="text-xs font-medium text-zinc-700 hover:text-zinc-950 cursor-pointer"
                                    @click="editingTx = tx"
                                >
                                    Edit
                                </button>
                                <button
                                    type="button"
                                    class="text-xs font-medium text-red-600 hover:text-red-800 cursor-pointer"
                                    @click="requestVoid(tx)"
                                >
                                    Hapus
                                </button>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </section>

        <EditTransactionModal
            :transaction="editingTx"
            :categories="categories"
            :default-units="defaultUnits"
            @close="editingTx = null"
        />

        <ConfirmDialog
            :open="deletingTx !== null"
            title="Hapus Transaksi?"
            :description="
                deletingTx
                    ? `Transaksi ${deletingTx.name} senilai ${formatRupiah(deletingTx.subtotal)} akan dihapus dan omzet akan dihitung ulang.`
                    : ''
            "
            confirm-label="Hapus Transaksi"
            :processing="deletingBusy"
            @cancel="deletingTx = null"
            @confirm="executeVoid"
        />
    </AppLayout>
</template>

