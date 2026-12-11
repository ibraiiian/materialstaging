<script setup lang="ts">
import type { TransactionRecord } from '@/utils/cashier';
import { formatQty, formatRupiah, formatTimeWIB } from '@/utils/cashier';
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
    <section class="rounded-2xl bg-white border border-stone-200 shadow-xs overflow-hidden">
        <div class="p-5 border-b border-stone-200 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
            <div>
                <h2 class="text-lg font-semibold text-stone-900">Riwayat Transaksi</h2>
                <p class="text-xs text-stone-500">
                    Edit atau hapus transaksi salah input. Omzet &amp; harga staging otomatis disesuaikan.
                </p>
            </div>

            <div class="flex flex-wrap items-center gap-2">
                <input
                    v-model="searchFilter"
                    type="search"
                    placeholder="Cari barang / kategori..."
                    class="rounded-lg border border-stone-300 px-3 py-1.5 text-sm focus:border-amber-500 focus:outline-none"
                    @input="onSearchInput"
                />
                <input
                    v-if="dateFilter !== 'all'"
                    v-model="dateFilter"
                    type="date"
                    class="rounded-lg border border-stone-300 px-2.5 py-1.5 text-sm focus:border-amber-500 focus:outline-none"
                    @change="applyFilters"
                />
                <button
                    v-if="dateFilter !== todayWIB"
                    type="button"
                    class="rounded-lg border border-stone-300 px-3 py-1.5 text-xs font-medium text-stone-700 hover:bg-stone-50 cursor-pointer"
                    @click="showToday"
                >
                    Hari Ini
                </button>
                <button
                    v-if="dateFilter !== 'all'"
                    type="button"
                    class="rounded-lg border border-stone-300 px-3 py-1.5 text-xs font-medium text-stone-700 hover:bg-stone-50 cursor-pointer"
                    @click="showAllDates"
                >
                    Semua Tanggal
                </button>
            </div>
        </div>

        <div v-if="transactions.length === 0" class="p-10 text-center text-sm text-stone-500">
            Belum ada transaksi untuk filter ini.
        </div>

        <div v-else class="overflow-x-auto">
            <table class="w-full text-left text-sm">
                <thead class="bg-stone-50 text-xs uppercase tracking-wide text-stone-500 border-b border-stone-200">
                    <tr>
                        <th class="px-4 py-3 font-medium">Waktu (WIB)</th>
                        <th class="px-4 py-3 font-medium">Barang</th>
                        <th class="px-4 py-3 font-medium">Kategori</th>
                        <th class="px-4 py-3 font-medium text-right">Qty</th>
                        <th class="px-4 py-3 font-medium text-right">Harga</th>
                        <th class="px-4 py-3 font-medium text-right">Subtotal</th>
                        <th class="px-4 py-3 font-medium text-right">Aksi</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-stone-100">
                    <tr v-for="tx in transactions" :key="tx.id" class="hover:bg-stone-50/60">
                        <td class="px-4 py-3 text-xs text-stone-500 whitespace-nowrap">
                            {{ formatTimeWIB(tx.created_at) }}
                        </td>
                        <td class="px-4 py-3">
                            <p class="font-medium text-stone-900">{{ tx.name }}</p>
                            <p class="text-xs text-stone-500">
                                <span v-if="tx.size">{{ tx.size }}</span>
                                <span v-else>Tanpa ukuran</span>
                                <span v-if="tx.unit"> &middot; {{ tx.unit }}</span>
                            </p>
                        </td>
                        <td class="px-4 py-3">
                            <span
                                class="inline-flex rounded-full bg-stone-100 px-2.5 py-0.5 text-xs font-medium text-stone-700"
                            >
                                {{ tx.category }}
                            </span>
                        </td>
                        <td class="px-4 py-3 text-right tabular-nums text-stone-700">
                            {{ formatQty(tx.qty) }}<span v-if="tx.unit" class="text-xs text-stone-500"> {{ tx.unit }}</span>
                        </td>
                        <td class="px-4 py-3 text-right tabular-nums text-stone-700">
                            {{ formatRupiah(tx.price) }}
                        </td>
                        <td class="px-4 py-3 text-right tabular-nums font-semibold text-stone-900">
                            {{ formatRupiah(tx.subtotal) }}
                        </td>
                        <td class="px-4 py-3 text-right whitespace-nowrap space-x-2">
                            <button
                                type="button"
                                class="text-xs font-medium text-amber-700 hover:text-amber-900 cursor-pointer"
                                @click="emit('edit', tx)"
                            >
                                Edit
                            </button>
                            <button
                                type="button"
                                class="text-xs font-medium text-red-600 hover:text-red-800 cursor-pointer"
                                @click="confirmVoid(tx)"
                            >
                                Hapus
                            </button>
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>
    </section>
</template>

