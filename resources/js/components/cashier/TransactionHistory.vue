<script setup lang="ts">
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import type { TransactionRecord } from '@/utils/cashier';
import { formatQty, formatRupiah, formatTimeWIB, getCategoryVisual } from '@/utils/cashier';
import { router } from '@inertiajs/vue3';
import { ref, watch } from 'vue';

const props = withDefaults(
    defineProps<{
        transactions: TransactionRecord[];
        filters: { date: string; search: string };
        todayWIB: string;
        basePath?: string;
    }>(),
    {
        basePath: '/kasir',
    },
);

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
        props.basePath,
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
    <div class="flex flex-col">
        <div class="flex flex-wrap justify-between items-center gap-2 mb-3">
            <h3 class="text-base font-semibold text-zinc-950">Transaksi Terakhir</h3>
            <div class="flex items-center gap-2">
                <button
                    v-if="dateFilter !== todayWIB"
                    type="button"
                    class="text-xs font-medium text-zinc-600 hover:text-zinc-950 cursor-pointer"
                    @click="showToday"
                >
                    Hari Ini
                </button>
                <button
                    v-if="dateFilter !== 'all'"
                    type="button"
                    class="text-xs font-semibold text-blue-600 hover:underline cursor-pointer"
                    @click="showAllDates"
                >
                    Lihat Semua
                </button>
            </div>
        </div>

        <div class="flex flex-wrap items-center gap-2 mb-3">
            <div class="relative flex-1 min-w-[180px]">
                <i class="ph ph-magnifying-glass absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400"></i>
                <input
                    v-model="searchFilter"
                    type="search"
                    placeholder="Cari transaksi / kategori..."
                    class="w-full rounded-lg border border-zinc-200 bg-white pl-9 pr-3 py-2 text-xs text-zinc-950 focus:border-zinc-950 focus:outline-none"
                    @input="onSearchInput"
                />
            </div>
            <input
                v-if="dateFilter !== 'all'"
                v-model="dateFilter"
                type="date"
                class="rounded-lg border border-zinc-200 bg-white px-3 py-2 text-xs text-zinc-700 focus:border-zinc-950 focus:outline-none"
                @change="applyFilters"
            />
        </div>

        <div
            v-if="transactions.length === 0"
            class="bg-white rounded-xl p-10 text-center border border-zinc-200 text-sm text-zinc-500"
        >
            <i class="ph ph-receipt text-3xl text-zinc-300 block mb-2"></i>
            Belum ada transaksi untuk filter ini.
        </div>

        <div v-else class="flex flex-col gap-2.5 max-h-[540px] overflow-y-auto no-scrollbar pr-0.5">
            <div
                v-for="tx in transactions"
                :key="tx.id"
                class="bg-white rounded-xl p-3.5 flex items-center gap-3.5 shadow-2xs border border-zinc-200 hover:border-zinc-300 transition"
            >
                <div
                    class="w-10 h-10 rounded-lg flex items-center justify-center shrink-0"
                    :class="getCategoryVisual(tx.category).colorClass"
                >
                    <i class="text-xl" :class="getCategoryVisual(tx.category).icon"></i>
                </div>

                <div class="flex-1 min-w-0">
                    <h4 class="text-sm font-semibold text-zinc-950 truncate">{{ tx.name }}</h4>
                    <p class="text-xs text-zinc-500 mt-0.5 truncate">
                        {{ tx.size || 'Tanpa ukuran' }}
                        &bull; Qty: {{ formatQty(tx.qty) }}<span v-if="tx.unit"> {{ tx.unit }}</span>
                        &bull; {{ formatTimeWIB(tx.created_at) }}
                    </p>
                </div>

                <div class="text-right shrink-0">
                    <p class="text-sm font-semibold text-zinc-950 tabular-nums">{{ formatRupiah(tx.subtotal) }}</p>
                    <div class="mt-1 flex items-center justify-end gap-2">
                        <span class="text-[10px] font-semibold text-emerald-600 inline-flex items-center gap-0.5">
                            <i class="ph-fill ph-check-circle"></i> TERSIMPAN
                        </span>
                        <button
                            type="button"
                            class="text-zinc-400 hover:text-zinc-950 cursor-pointer"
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
                            @click="requestVoid(tx)"
                        >
                            <i class="ph ph-trash text-sm"></i>
                        </button>
                    </div>
                </div>
            </div>
        </div>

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
    </div>
</template>
