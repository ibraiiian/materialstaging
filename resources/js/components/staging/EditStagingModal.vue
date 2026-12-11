<script setup lang="ts">
import type { StagingItemRecord } from '@/utils/cashier';
import { formatRupiah } from '@/utils/cashier';
import { useForm } from '@inertiajs/vue3';
import { watch } from 'vue';

const props = defineProps<{
    item: StagingItemRecord | null;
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
    latest_price: 0 as number | string,
});

watch(
    () => props.item,
    (next) => {
        if (!next) {
            return;
        }
        form.name = next.name;
        form.size = next.size;
        form.unit = next.unit;
        form.category = next.category;
        form.latest_price = next.latest_price;
        form.clearErrors();
    },
    { immediate: true },
);

function submit() {
    if (!props.item) {
        return;
    }
    form.transform((data) => ({
        ...data,
        latest_price: Math.round(Number(data.latest_price) || 0),
    })).put(`/staging/${props.item.id}`, {
        preserveScroll: true,
        onSuccess: () => {
            emit('close');
        },
    });
}
</script>

<template>
    <div
        v-if="item"
        class="fixed inset-0 z-40 flex items-center justify-center bg-stone-900/50 p-4"
        @click.self="emit('close')"
    >
        <div class="w-full max-w-lg rounded-2xl bg-white border border-stone-200 p-6 shadow-xl">
            <div class="flex items-center justify-between mb-4">
                <div>
                    <h3 class="text-lg font-semibold text-stone-900">Edit Item Staging</h3>
                    <p class="text-xs text-stone-500">
                        Harga saat ini: {{ formatRupiah(item.latest_price) }} &middot; Perubahan menandai item ke pending.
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

            <form class="space-y-4" @submit.prevent="submit">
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
                            list="staging-edit-unit-options"
                            class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-amber-500 focus:outline-none"
                        />
                        <datalist id="staging-edit-unit-options">
                            <option v-for="u in defaultUnits" :key="u" :value="u" />
                        </datalist>
                    </div>
                </div>

                <div class="grid grid-cols-2 gap-3">
                    <div>
                        <label class="block text-xs font-medium text-stone-700 mb-1">Kategori</label>
                        <select
                            v-model="form.category"
                            class="w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm focus:border-amber-500 focus:outline-none"
                        >
                            <option v-for="cat in categories" :key="cat" :value="cat">{{ cat }}</option>
                        </select>
                    </div>
                    <div>
                        <label class="block text-xs font-medium text-stone-700 mb-1">Harga Terakhir (Rp)</label>
                        <input
                            v-model="form.latest_price"
                            type="number"
                            step="1"
                            min="1"
                            class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm tabular-nums focus:border-amber-500 focus:outline-none"
                        />
                        <p v-if="form.errors.latest_price" class="mt-1 text-xs text-red-600">
                            {{ form.errors.latest_price }}
                        </p>
                    </div>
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
