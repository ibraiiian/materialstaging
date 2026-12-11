<script setup lang="ts">
import type { TransactionRecord } from '@/utils/cashier';
import { formatQty, formatRupiah, formatTimeWIB, getCategoryVisual } from '@/utils/cashier';
import { router } from '@inertiajs/vue3';
import { ref, watch } from 'vue';

const props = defineProps<{
    transactions: TransactionRecord[];
    filters: { date: string; search: string };
    todayWIB: string;
}>();

const emit = defineEmits<{
    edit: [tx: TransactionRecord];
}>();

const dateFilter = ref(props.filters.date || props.todayWIB);
const searchFilter = ref(props.filters.search || '');
let searchTimer: ReturnType<typeof setTimeout> | null = null;

watch(
    () => props.filters,
    (next) => {
        dateFilter.value = next.date || props.todayWIB;
        searchFilter.value = next.search || '';
    },
);

function applyFilters() {
    router.get(
        '/',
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

function showAllDates() {
    dateFilter.value = 'all';
    applyFilters();
}

function showToday() {
    dateFilter.value = props.todayWIB;
    applyFilters();
}

function confirmVoid(tx: TransactionRecord) {
    if (!window.confirm(`Hapus transaksi "${tx.name}" (${formatRupiah(tx.subtotal)})?`)) {
        return;
    }
    router.delete(`/transactions/${tx.id}`, {
        preserveScroll: true,
    });
}
</script>

<template>
    <div class="flex flex-col">
        <div class="flex flex-wrap justify-between items-center gap-2 mb-4">
            <h3 class="text-lg font-bold text-zinc-900">Transaksi Terakhir</h3>
            <div class="flex items-center gap-2">
                <button
                    v-if="dateFilter !== todayWIB"
                    type="button"
                    class="text-xs font-semibold text-zinc-600 hover:text-zinc-900 cursor-pointer"
                    @click="showToday"
                >
                    Hari Ini
                </button>
                <button
                    v-if="dateFilter !== 'all'"
                    type="button"
                    class="text-sm font-semibold text-brand-blue hover:underline cursor-pointer"
                    @click="showAllDates"
                >
                    Lihat Semua
                </button>
            </div>
        </div>

        <!-- Compact Search & Date Filter -->
        <div class="flex flex-wrap items-center gap-2 mb-3">
            <div class="relative flex-1 min-w-[180px]">
                <i class="ph ph-magnifying-glass absolute left-3.5 top-1/2 -translate-y-1/2 text-zinc-400"></i>
                <input
                    v-model="searchFilter"
                    type="search"
                    placeholder="Cari transaksi / kategori..."
                    class="w-full rounded-xl border border-zinc-200 bg-white pl-9 pr-3 py-2 text-xs text-zinc-900 focus:border-brand-dark focus:outline-none"
                    @input="onSearchInput"
                />
            </div>
            <input
                v-if="dateFilter !== 'all'"
                v-model="dateFilter"
                type="date"
                class="rounded-xl border border-zinc-200 bg-white px-3 py-2 text-xs text-zinc-700 focus:border-brand-dark focus:outline-none"
                @change="applyFilters"
            />
        </div>

        <div
            v-if="transactions.length === 0"
            class="bg-white rounded-3xl p-10 text-center border border-zinc-200 text-sm text-zinc-500"
        >
            <i class="ph ph-receipt text-3xl text-zinc-300 block mb-2"></i>
            Belum ada transaksi untuk filter ini.
        </div>

        <div v-else class="flex flex-col gap-3 max-h-[540px] overflow-y-auto no-scrollbar pr-0.5">
            <div
                v-for="tx in transactions"
                :key="tx.id"
                class="bg-white rounded-2xl p-4 flex items-center gap-4 shadow-sm border border-zinc-200 hover:border-zinc-300 transition"
            >
                <div
                    class="w-12 h-12 rounded-xl flex items-center justify-center shrink-0"
                    :class="getCategoryVisual(tx.category).colorClass"
                >
                    <i class="text-2xl" :class="getCategoryVisual(tx.category).icon"></i>
                </div>

                <div class="flex-1 min-w-0">
                    <h4 class="text-sm font-bold text-zinc-900 truncate">{{ tx.name }}</h4>
                    <p class="text-xs text-zinc-500 mt-0.5 truncate">
                        {{ tx.size || 'Tanpa ukuran' }}
                        &bull; Qty: {{ formatQty(tx.qty) }}<span v-if="tx.unit"> {{ tx.unit }}</span>
                        &bull; {{ formatTimeWIB(tx.created_at) }}
                    </p>
                </div>

                <div class="text-right shrink-0">
                    <p class="text-sm font-bold text-zinc-900 tabular-nums">{{ formatRupiah(tx.subtotal) }}</p>
                    <div class="mt-1 flex items-center justify-end gap-2">
                        <span class="text-[10px] font-bold text-brand-green inline-flex items-center gap-0.5">
                            <i class="ph-fill ph-check-circle"></i> TERSIMPAN
                        </span>
                        <button
                            type="button"
                            class="text-zinc-400 hover:text-zinc-900 cursor-pointer"
                            title="Edit transaksi"
                            aria-label="Edit transaksi"
                            @click="emit('edit', tx)"
                        >
                            <i class="ph ph-pencil-simple text-sm"></i>
                        </button>
                        <button
                            type="button"
                            class="text-zinc-400 hover:text-red-600 cursor-pointer"
                            title="Hapus transaksi"
                            aria-label="Hapus transaksi"
                            @click="confirmVoid(tx)"
                        >
                            <i class="ph ph-trash text-sm"></i>
                        </button>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>
