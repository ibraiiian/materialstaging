<script setup lang="ts">
import type { TransactionRecord } from '@/utils/cashier';
import { formatQty, formatRupiah } from '@/utils/cashier';
import { useForm } from '@inertiajs/vue3';
import { computed, watch } from 'vue';

const props = defineProps<{
    transaction: TransactionRecord | null;
    categories: string[];
    defaultUnits: string[];
}>();

const emit = defineEmits<{
    close: [];
}>();

const form = useForm({
    name: '',
    size: '',
    unit: '',
    category: 'Lain-lain',
    qty: 1 as number | string,
    price: 0 as number | string,
});

watch(
    () => props.transaction,
    (tx) => {
        if (!tx) {
            return;
        }
        form.name = tx.name;
        form.size = tx.size;
        form.unit = tx.unit;
        form.category = tx.category;
        form.qty = tx.qty;
        form.price = tx.price;
        form.clearErrors();
    },
    { immediate: true },
);

const previewSubtotal = computed(() => {
    const q = Number(form.qty);
    const p = Number(form.price);
    if (!Number.isFinite(q) || !Number.isFinite(p) || q <= 0 || p <= 0) {
        return 0;
    }
    return Math.round(q * p);
});

function submitEdit() {
    if (!props.transaction) {
        return;
    }
    form.transform((data) => ({
        ...data,
        qty: Number(data.qty),
        price: Math.round(Number(data.price) || 0),
    })).put(`/transactions/${props.transaction.id}`, {
        preserveScroll: true,
        onSuccess: () => {
            emit('close');
        },
    });
}
</script>

<template>
    <div
        v-if="transaction"
        class="fixed inset-0 z-40 flex items-center justify-center bg-stone-900/50 p-4"
        @click.self="emit('close')"
    >
        <div class="w-full max-w-lg rounded-2xl bg-white border border-stone-200 p-6 shadow-xl">
            <div class="flex items-center justify-between mb-4">
                <div>
                    <h3 class="text-lg font-semibold text-stone-900">Edit Transaksi</h3>
                    <p class="text-xs text-stone-500">
                        {{ formatQty(transaction.qty) }} &times; {{ formatRupiah(transaction.price) }}
                    </p>
                </div>
                <button
                    type="button"
                    class="rounded-lg px-2 py-1 text-sm text-stone-500 hover:bg-stone-100 cursor-pointer"
                    @click="emit('close')"
                >
                    Tutup
                </button>
            </div>

            <form class="space-y-4" @submit.prevent="submitEdit">
                <div>
                    <label class="block text-xs font-medium text-stone-700 mb-1">Nama Barang</label>
                    <input
                        v-model="form.name"
                        type="text"
                        class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-amber-500 focus:outline-none"
                    />
                    <p v-if="form.errors.name" class="mt-1 text-xs text-red-600">{{ form.errors.name }}</p>
                </div>

                <div class="grid grid-cols-2 gap-3">
                    <div>
                        <label class="block text-xs font-medium text-stone-700 mb-1">Ukuran</label>
                        <input
                            v-model="form.size"
                            type="text"
                            class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-amber-500 focus:outline-none"
                        />
                    </div>
                    <div>
                        <label class="block text-xs font-medium text-stone-700 mb-1">Satuan</label>
                        <input
                            v-model="form.unit"
                            type="text"
                            list="edit-unit-options"
                            class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-amber-500 focus:outline-none"
                        />
                        <datalist id="edit-unit-options">
                            <option v-for="u in defaultUnits" :key="u" :value="u" />
                        </datalist>
                    </div>
                </div>

                <div>
                    <label class="block text-xs font-medium text-stone-700 mb-1">Kategori</label>
                    <select
                        v-model="form.category"
                        class="w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm focus:border-amber-500 focus:outline-none"
                    >
                        <option v-for="cat in categories" :key="cat" :value="cat">{{ cat }}</option>
                    </select>
                </div>

                <div class="grid grid-cols-2 gap-3">
                    <div>
                        <label class="block text-xs font-medium text-stone-700 mb-1">Qty</label>
                        <input
                            v-model="form.qty"
                            type="number"
                            step="any"
                            min="0.001"
                            class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm tabular-nums focus:border-amber-500 focus:outline-none"
                        />
                        <p v-if="form.errors.qty" class="mt-1 text-xs text-red-600">{{ form.errors.qty }}</p>
                    </div>
                    <div>
                        <label class="block text-xs font-medium text-stone-700 mb-1">Harga Jual (Rp)</label>
                        <input
                            v-model="form.price"
                            type="number"
                            step="1"
                            min="1"
                            class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm tabular-nums focus:border-amber-500 focus:outline-none"
                        />
                        <p v-if="form.errors.price" class="mt-1 text-xs text-red-600">{{ form.errors.price }}</p>
                    </div>
                </div>

                <div class="flex items-center justify-between rounded-lg bg-stone-50 px-3 py-2 text-sm">
                    <span class="text-stone-600">Subtotal Baru</span>
                    <span class="font-bold text-stone-900 tabular-nums">{{ formatRupiah(previewSubtotal) }}</span>
                </div>

                <div class="flex justify-end gap-2 pt-2">
                    <button
                        type="button"
                        class="rounded-lg border border-stone-300 px-4 py-2 text-sm font-medium text-stone-700 hover:bg-stone-50 cursor-pointer"
                        @click="emit('close')"
                    >
                        Batal
                    </button>
                    <button
                        type="submit"
                        :disabled="form.processing"
                        class="rounded-lg bg-stone-900 px-4 py-2 text-sm font-semibold text-white hover:bg-stone-800 disabled:opacity-50 cursor-pointer"
                    >
                        {{ form.processing ? 'Menyimpan...' : 'Simpan Perubahan' }}
                    </button>
                </div>
            </form>
        </div>
    </div>
</template>

