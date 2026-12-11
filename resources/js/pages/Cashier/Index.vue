<script setup lang="ts">
import EditTransactionModal from '@/components/cashier/EditTransactionModal.vue';
import FastCashierForm from '@/components/cashier/FastCashierForm.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { RevenueSummary, StagingSuggestion, TransactionRecord } from '@/utils/cashier';
import { formatQty, formatRupiah, formatTimeWIB, getCategoryVisual } from '@/utils/cashier';
import { Head, Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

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
const deletingTx = ref<TransactionRecord | null>(null);
const deletingBusy = ref(false);
const cashierFormRef = ref<InstanceType<typeof FastCashierForm> | null>(null);

const selectedCategory = ref('all');
const catalogSearch = ref('');
const activeCatalogSelection = ref<{ id: number | null; qty: number }>({ id: null, qty: 0 });

const filteredCatalog = computed(() => {
    const q = catalogSearch.value.trim().toLowerCase();
    return props.stagingSuggestions.filter((item) => {
        if (selectedCategory.value !== 'all' && item.category !== selectedCategory.value) {
            return false;
        }
        if (!q) {
            return true;
        }
        return `${item.name} ${item.size} ${item.unit} ${item.category}`.toLowerCase().includes(q);
    });
});

function focusQuickInput() {
    cashierFormRef.value?.clearForm();
}

function selectCatalogItem(item: StagingSuggestion, delta: number) {
    cashierFormRef.value?.applyFromCatalog(item, delta);
}

function getItemQty(itemId: number): number {
    if (activeCatalogSelection.value.id === itemId) {
        return activeCatalogSelection.value.qty;
    }
    return 0;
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
    <Head title="Kasir Cepat — Toko Makmur Material POS" />

    <AppLayout
        active-nav="cashier"
        :pending-count="summary.pending_stage_count"
        @quick-add="focusQuickInput"
    >
        <!-- Top Recent Transactions Strip (Order List style) -->
        <section class="space-y-3">
            <div class="flex items-center justify-between gap-3">
                <div class="flex items-center gap-3">
                    <h2 class="text-base font-bold text-slate-900">Transaksi Hari Ini</h2>
                    <span
                        class="rounded-full bg-slate-200/80 text-slate-700 px-2.5 py-0.5 text-xs font-semibold tabular-nums"
                    >
                        {{ summary.today_count }} &middot; {{ formatRupiah(summary.today_total) }}
                    </span>
                </div>

                <Link
                    href="/riwayat"
                    class="rounded-xl bg-blue-600 hover:bg-blue-700 px-3.5 py-1.5 text-xs font-semibold text-white transition-colors"
                >
                    Lihat Semua
                </Link>
            </div>

            <div
                v-if="transactions.length === 0"
                class="rounded-xl border border-dashed border-slate-300 bg-white/80 px-4 py-5 text-center text-xs text-slate-500"
            >
                Belum ada transaksi hari ini. Pilih material di katalog bawah atau ketik barang baru di panel kanan.
            </div>

            <div v-else class="flex gap-3 overflow-x-auto no-scrollbar pb-1">
                <div
                    v-for="tx in transactions.slice(0, 8)"
                    :key="tx.id"
                    class="min-w-[230px] max-w-[250px] shrink-0 rounded-xl border border-slate-200 bg-white p-3.5 shadow-2xs hover:border-blue-300 transition-colors"
                >
                    <div class="flex items-center justify-between gap-2 text-[11px] text-slate-400">
                        <span>{{ formatTimeWIB(tx.created_at) }}</span>
                        <span class="rounded-md bg-emerald-50 text-emerald-700 px-2 py-0.5 font-semibold">
                            Tersimpan
                        </span>
                    </div>

                    <h3 class="mt-2 text-sm font-bold text-slate-900 truncate">{{ tx.name }}</h3>
                    <p class="text-xs text-slate-500 truncate mt-0.5">
                        {{ tx.size || 'Tanpa ukuran' }} &middot; Qty: {{ formatQty(tx.qty) }}
                        <span v-if="tx.unit">{{ tx.unit }}</span>
                    </p>

                    <div class="mt-3 pt-2 border-t border-slate-100 flex items-center justify-between">
                        <span class="text-xs font-bold text-slate-900 tabular-nums">
                            {{ formatRupiah(tx.subtotal) }}
                        </span>
                        <div class="flex items-center gap-1.5">
                            <button
                                type="button"
                                class="p-1 text-slate-400 hover:text-blue-600 cursor-pointer"
                                title="Edit"
                                @click="editingTx = tx"
                            >
                                <i class="ph ph-pencil-simple text-sm"></i>
                            </button>
                            <button
                                type="button"
                                class="p-1 text-slate-400 hover:text-red-600 cursor-pointer"
                                title="Hapus"
                                @click="deletingTx = tx"
                            >
                                <i class="ph ph-trash text-sm"></i>
                            </button>
                        </div>
                    </div>
                </div>
            </div>
        </section>

        <!-- Main POS 2-Column Split: Catalog Grid (Left) + Checkout Panel (Right) -->
        <section class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
            <!-- Left: Material Catalog -->
            <div class="lg:col-span-8 space-y-4">
                <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
                    <h2 class="text-base font-bold text-slate-900">Katalog Material Staging</h2>

                    <div class="flex items-center gap-2">
                        <div class="relative flex-1 sm:w-64">
                            <i class="ph ph-magnifying-glass absolute left-3 top-1/2 -translate-y-1/2 text-slate-400"></i>
                            <input
                                v-model="catalogSearch"
                                type="search"
                                placeholder="Cari semen, pipa, cat..."
                                class="w-full rounded-xl border border-slate-200 bg-white pl-9 pr-3 py-2 text-xs sm:text-sm text-slate-900 focus:border-blue-600 focus:outline-none"
                            />
                        </div>
                        <button
                            type="button"
                            class="rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-semibold text-slate-700 hover:bg-slate-50 inline-flex items-center gap-1.5 shrink-0 cursor-pointer"
                            @click="focusQuickInput"
                        >
                            <i class="ph ph-plus text-sm"></i>
                            <span class="hidden sm:inline">Barang Baru</span>
                        </button>
                    </div>
                </div>

                <!-- Category Filter Pills -->
                <div class="flex gap-2 overflow-x-auto no-scrollbar pb-1">
                    <button
                        type="button"
                        class="rounded-full border px-3.5 py-1.5 text-xs font-semibold whitespace-nowrap transition-colors cursor-pointer"
                        :class="
                            selectedCategory === 'all'
                                ? 'border-blue-500 bg-blue-50 text-blue-600'
                                : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'
                        "
                        @click="selectedCategory = 'all'"
                    >
                        Semua Material ({{ stagingSuggestions.length }})
                    </button>
                    <button
                        v-for="cat in categories"
                        :key="cat"
                        type="button"
                        class="rounded-full border px-3.5 py-1.5 text-xs font-medium whitespace-nowrap transition-colors cursor-pointer"
                        :class="
                            selectedCategory === cat
                                ? 'border-blue-500 bg-blue-50 text-blue-600 font-semibold'
                                : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'
                        "
                        @click="selectedCategory = cat"
                    >
                        {{ cat }}
                    </button>
                </div>

                <!-- Empty Catalog State -->
                <div
                    v-if="filteredCatalog.length === 0"
                    class="rounded-2xl border border-slate-200 bg-white p-12 text-center"
                >
                    <i class="ph ph-bricks text-4xl text-slate-300 block mb-2"></i>
                    <p class="text-sm font-semibold text-slate-700">Belum ada material di katalog</p>
                    <p class="text-xs text-slate-500 mt-1">
                        Catat barang pertama lewat panel <strong>Detail Transaksi</strong> di kanan, otomatis masuk ke katalog.
                    </p>
                </div>

                <!-- 3-Column Material Cards (Cashy POS Card Grid) -->
                <div v-else class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-3.5">
                    <div
                        v-for="item in filteredCatalog"
                        :key="item.id"
                        class="rounded-2xl border bg-white p-3.5 shadow-2xs transition-all flex flex-col justify-between gap-3"
                        :class="
                            getItemQty(item.id) > 0
                                ? 'border-blue-500 ring-2 ring-blue-100'
                                : 'border-slate-200 hover:border-blue-300'
                        "
                    >
                        <div class="flex items-start gap-3 cursor-pointer" @click="selectCatalogItem(item, 1)">
                            <div
                                class="w-12 h-12 rounded-xl flex items-center justify-center shrink-0"
                                :class="getCategoryVisual(item.category).colorClass"
                            >
                                <i class="text-2xl" :class="getCategoryVisual(item.category).icon"></i>
                            </div>

                            <div class="min-w-0 flex-1">
                                <h3 class="text-sm font-bold text-slate-900 truncate">{{ item.name }}</h3>
                                <p class="text-[11px] text-slate-500 truncate mt-0.5">
                                    {{ item.size || 'Tanpa ukuran' }}
                                    <span v-if="item.unit">&middot; {{ item.unit }}</span>
                                </p>
                                <p class="text-xs font-bold text-slate-900 mt-1 tabular-nums">
                                    {{ formatRupiah(item.latest_price) }}
                                </p>
                            </div>
                        </div>

                        <div class="flex items-center justify-between gap-2 pt-2 border-t border-slate-100">
                            <button
                                type="button"
                                :disabled="getItemQty(item.id) === 0"
                                class="w-8 h-8 rounded-lg border border-slate-200 bg-slate-50 text-slate-600 hover:bg-slate-100 disabled:opacity-35 flex items-center justify-center cursor-pointer"
                                aria-label="Kurangi"
                                @click="selectCatalogItem(item, -1)"
                            >
                                <i class="ph ph-minus text-xs"></i>
                            </button>

                            <span class="text-xs font-bold text-slate-800 tabular-nums">
                                {{ getItemQty(item.id) > 0 ? formatQty(getItemQty(item.id)) : 0 }}
                            </span>

                            <button
                                type="button"
                                class="w-8 h-8 rounded-lg flex items-center justify-center cursor-pointer transition-colors"
                                :class="
                                    getItemQty(item.id) > 0
                                        ? 'bg-blue-600 text-white hover:bg-blue-700'
                                        : 'border border-slate-200 bg-white text-blue-600 hover:bg-blue-600 hover:text-white hover:border-blue-600'
                                "
                                aria-label="Pilih / Tambah"
                                @click="selectCatalogItem(item, 1)"
                            >
                                <i class="ph ph-plus text-xs font-bold"></i>
                            </button>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Right: Sticky Checkout / Entry Panel -->
            <div class="lg:col-span-4 lg:sticky lg:top-22">
                <FastCashierForm
                    ref="cashierFormRef"
                    :suggestions="stagingSuggestions"
                    :categories="categories"
                    :default-units="defaultUnits"
                    @selected-change="activeCatalogSelection = $event"
                />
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
