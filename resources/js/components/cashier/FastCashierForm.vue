<script setup lang="ts">
import type { StagingSuggestion } from '@/utils/cashier';
import { detectCategory, formatRupiah } from '@/utils/cashier';
import { useForm } from '@inertiajs/vue3';
import { computed, nextTick, onMounted, ref } from 'vue';

const props = defineProps<{
    suggestions: StagingSuggestion[];
    categories: string[];
    defaultUnits: string[];
}>();

const nameInputRef = ref<HTMLInputElement | null>(null);
const qtyInputRef = ref<HTMLInputElement | null>(null);
const showSuggestions = ref(false);
const activeIndex = ref(-1);
const categoryManuallySet = ref(false);

const form = useForm({
    name: '',
    size: '',
    unit: '',
    category: 'Lain-lain',
    qty: 1 as number | string,
    price: '' as number | string,
});

const filteredSuggestions = computed(() => {
    const q = form.name.trim().toLowerCase();
    if (!q) {
        return [];
    }
    return props.suggestions
        .filter((item) => {
            const haystack = `${item.name} ${item.size} ${item.unit}`.toLowerCase();
            return haystack.includes(q);
        })
        .slice(0, 8);
});

const liveSubtotal = computed(() => {
    const qty = Number(form.qty);
    const price = Number(form.price);
    if (!Number.isFinite(qty) || !Number.isFinite(price) || qty <= 0 || price <= 0) {
        return 0;
    }
    return Math.round(qty * price);
});

onMounted(() => {
    nameInputRef.value?.focus();
});

function onNameInput() {
    showSuggestions.value = true;
    activeIndex.value = -1;
    if (!categoryManuallySet.value) {
        form.category = detectCategory(form.name);
    }
}

function selectSuggestion(item: StagingSuggestion) {
    form.name = item.name;
    form.size = item.size;
    form.unit = item.unit;
    form.category = item.category;
    form.price = item.latest_price;
    categoryManuallySet.value = true;
    showSuggestions.value = false;
    activeIndex.value = -1;
    void nextTick(() => {
        qtyInputRef.value?.focus();
        qtyInputRef.value?.select();
    });
}

function onNameKeydown(e: KeyboardEvent) {
    if (!showSuggestions.value || filteredSuggestions.value.length === 0) {
        return;
    }
    if (e.key === 'ArrowDown') {
        e.preventDefault();
        activeIndex.value = (activeIndex.value + 1) % filteredSuggestions.value.length;
    } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        activeIndex.value =
            activeIndex.value <= 0 ? filteredSuggestions.value.length - 1 : activeIndex.value - 1;
    } else if (e.key === 'Enter' && activeIndex.value >= 0) {
        e.preventDefault();
        selectSuggestion(filteredSuggestions.value[activeIndex.value]);
    } else if (e.key === 'Escape') {
        showSuggestions.value = false;
        activeIndex.value = -1;
    }
}

function closeSuggestionsDelayed() {
    setTimeout(() => {
        showSuggestions.value = false;
    }, 150);
}

function onCategoryChange() {
    categoryManuallySet.value = true;
}

function submit() {
    form.transform((data) => ({
        ...data,
        qty: Number(data.qty),
        price: Math.round(Number(data.price) || 0),
    })).post('/transactions', {
        preserveScroll: true,
        onSuccess: () => {
            form.reset();
            form.qty = 1;
            form.category = 'Lain-lain';
            categoryManuallySet.value = false;
            showSuggestions.value = false;
            void nextTick(() => {
                nameInputRef.value?.focus();
            });
        },
    });
}
</script>

<template>
    <section class="rounded-2xl bg-white border border-stone-200 p-5 sm:p-6 shadow-xs">
        <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
            <div>
                <h2 class="text-lg font-semibold text-stone-900">Input Transaksi Cepat</h2>
                <p class="text-xs text-stone-500">
                    1 barang per submit &middot; Ketik nama barang untuk autocomplete harga &amp; ukuran terakhir.
                </p>
            </div>
            <div class="rounded-lg bg-stone-100 px-3 py-1.5 text-right">
                <span class="text-[11px] uppercase tracking-wide text-stone-500 block">Subtotal</span>
                <span class="text-lg font-bold text-stone-900 tabular-nums">{{ formatRupiah(liveSubtotal) }}</span>
            </div>
        </div>

        <form class="space-y-4" @submit.prevent="submit">
            <div class="grid grid-cols-1 md:grid-cols-12 gap-4">
                <!-- Nama Barang + Autocomplete -->
                <div class="md:col-span-5 relative">
                    <label for="tx-name" class="block text-xs font-medium text-stone-700 mb-1">
                        Nama Barang <span class="text-red-600">*</span>
                    </label>
                    <input
                        id="tx-name"
                        ref="nameInputRef"
                        v-model="form.name"
                        type="text"
                        autocomplete="off"
                        placeholder="mis. Pipa PVC Rucika AW"
                        class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-amber-500 focus:outline-none focus:ring-2 focus:ring-amber-200"
                        @input="onNameInput"
                        @focus="showSuggestions = true"
                        @blur="closeSuggestionsDelayed"
                        @keydown="onNameKeydown"
                    />
                    <p v-if="form.errors.name" class="mt-1 text-xs text-red-600">{{ form.errors.name }}</p>

                    <div
                        v-if="showSuggestions && filteredSuggestions.length > 0"
                        class="absolute z-20 mt-1 w-full rounded-xl border border-stone-200 bg-white shadow-lg max-h-64 overflow-y-auto"
                    >
                        <button
                            v-for="(item, idx) in filteredSuggestions"
                            :key="item.id"
                            type="button"
                            class="w-full text-left px-3 py-2 text-sm flex items-center justify-between gap-2 border-b border-stone-100 last:border-b-0 hover:bg-amber-50"
                            :class="{ 'bg-amber-50': idx === activeIndex }"
                            @mousedown.prevent="selectSuggestion(item)"
                        >
                            <div class="min-w-0">
                                <p class="font-medium text-stone-900 truncate">{{ item.name }}</p>
                                <p class="text-xs text-stone-500 truncate">
                                    {{ item.size || 'Tanpa ukuran' }}
                                    <span v-if="item.unit">&middot; {{ item.unit }}</span>
                                    &middot; {{ item.category }}
                                </p>
                            </div>
                            <span class="text-xs font-semibold text-amber-800 shrink-0 tabular-nums">
                                {{ formatRupiah(item.latest_price) }}
                            </span>
                        </button>
                    </div>
                </div>

                <!-- Ukuran -->
                <div class="md:col-span-2">
                    <label for="tx-size" class="block text-xs font-medium text-stone-700 mb-1">Ukuran</label>
                    <input
                        id="tx-size"
                        v-model="form.size"
                        type="text"
                        placeholder='mis. 4x4, 3/4"'
                        class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-amber-500 focus:outline-none focus:ring-2 focus:ring-amber-200"
                    />
                    <p v-if="form.errors.size" class="mt-1 text-xs text-red-600">{{ form.errors.size }}</p>
                </div>

                <!-- Satuan -->
                <div class="md:col-span-2">
                    <label for="tx-unit" class="block text-xs font-medium text-stone-700 mb-1">Satuan</label>
                    <input
                        id="tx-unit"
                        v-model="form.unit"
                        type="text"
                        list="unit-options"
                        placeholder="pcs / batang / kg"
                        class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm focus:border-amber-500 focus:outline-none focus:ring-2 focus:ring-amber-200"
                    />
                    <datalist id="unit-options">
                        <option v-for="u in defaultUnits" :key="u" :value="u" />
                    </datalist>
                    <p v-if="form.errors.unit" class="mt-1 text-xs text-red-600">{{ form.errors.unit }}</p>
                </div>

                <!-- Kategori -->
                <div class="md:col-span-3">
                    <label for="tx-category" class="block text-xs font-medium text-stone-700 mb-1">Kategori</label>
                    <select
                        id="tx-category"
                        v-model="form.category"
                        class="w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm focus:border-amber-500 focus:outline-none focus:ring-2 focus:ring-amber-200"
                        @change="onCategoryChange"
                    >
                        <option v-for="cat in categories" :key="cat" :value="cat">{{ cat }}</option>
                    </select>
                    <p v-if="form.errors.category" class="mt-1 text-xs text-red-600">{{ form.errors.category }}</p>
                </div>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-12 gap-4 items-end">
                <!-- Qty -->
                <div class="sm:col-span-3">
                    <label for="tx-qty" class="block text-xs font-medium text-stone-700 mb-1">
                        Qty <span class="text-red-600">*</span>
                    </label>
                    <input
                        id="tx-qty"
                        ref="qtyInputRef"
                        v-model="form.qty"
                        type="number"
                        step="any"
                        min="0.001"
                        placeholder="1"
                        class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm tabular-nums focus:border-amber-500 focus:outline-none focus:ring-2 focus:ring-amber-200"
                    />
                    <p v-if="form.errors.qty" class="mt-1 text-xs text-red-600">{{ form.errors.qty }}</p>
                </div>

                <!-- Harga Jual -->
                <div class="sm:col-span-5">
                    <label for="tx-price" class="block text-xs font-medium text-stone-700 mb-1">
                        Harga Jual (Rp) <span class="text-red-600">*</span>
                    </label>
                    <input
                        id="tx-price"
                        v-model="form.price"
                        type="number"
                        step="1"
                        min="1"
                        placeholder="mis. 45000"
                        class="w-full rounded-lg border border-stone-300 px-3 py-2 text-sm tabular-nums focus:border-amber-500 focus:outline-none focus:ring-2 focus:ring-amber-200"
                    />
                    <p v-if="form.errors.price" class="mt-1 text-xs text-red-600">{{ form.errors.price }}</p>
                </div>

                <!-- Submit -->
                <div class="sm:col-span-4">
                    <button
                        type="submit"
                        :disabled="form.processing"
                        class="w-full rounded-lg bg-stone-900 px-4 py-2.5 text-sm font-semibold text-white hover:bg-stone-800 disabled:opacity-50 transition-colors cursor-pointer"
                    >
                        {{ form.processing ? 'Menyimpan...' : 'Catat Transaksi' }}
                    </button>
                </div>
            </div>

            <!-- Quick pick satuan -->
            <div class="flex flex-wrap items-center gap-1.5 pt-1">
                <span class="text-[11px] text-stone-500 mr-1">Satuan cepat:</span>
                <button
                    v-for="u in defaultUnits.slice(0, 8)"
                    :key="u"
                    type="button"
                    class="rounded-md border px-2 py-0.5 text-xs transition-colors cursor-pointer"
                    :class="
                        form.unit === u
                            ? 'border-amber-500 bg-amber-50 text-amber-800 font-medium'
                            : 'border-stone-200 bg-stone-50 text-stone-600 hover:bg-stone-100'
                    "
                    @click="form.unit = form.unit === u ? '' : u"
                >
                    {{ u }}
                </button>
            </div>
        </form>
    </section>
</template>

