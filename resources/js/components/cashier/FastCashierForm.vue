<script setup lang="ts">
import type { StagingSuggestion } from '@/utils/cashier';
import { detectCategory, formatRupiah } from '@/utils/cashier';
import { useForm } from '@inertiajs/vue3';
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue';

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

function focusNameInput() {
    nameInputRef.value?.focus();
    nameInputRef.value?.scrollIntoView({ behavior: 'smooth', block: 'center' });
}

defineExpose({ focusNameInput });

function handleGlobalShortcut(e: KeyboardEvent) {
    if (e.key === 'F2') {
        e.preventDefault();
        focusNameInput();
    }
}

onMounted(() => {
    nameInputRef.value?.focus();
    window.addEventListener('keydown', handleGlobalShortcut);
});

onBeforeUnmount(() => {
    window.removeEventListener('keydown', handleGlobalShortcut);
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
    if (form.processing) {
        return;
    }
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
    <div class="flex flex-col">
        <div class="flex justify-between items-center mb-4">
            <h3 class="text-lg font-bold text-zinc-900 flex items-center gap-2">
                <i class="ph-fill ph-cash-register text-zinc-800"></i>
                <span>Kasir Cepat</span>
            </h3>
            <span
                class="text-[10px] font-bold text-emerald-700 bg-emerald-100 border border-emerald-200 px-2.5 py-1 rounded-md uppercase tracking-wider"
            >
                Staging Aktif &middot; F2 Fokus
            </span>
        </div>

        <form
            class="bg-white rounded-3xl p-6 shadow-sm border border-zinc-200 flex flex-col gap-4"
            @submit.prevent="submit"
        >
            <!-- Nama Barang + Autocomplete -->
            <div class="relative group">
                <label for="tx-name" class="block text-xs font-semibold text-zinc-700 mb-1.5">
                    Nama Barang <span class="text-red-500">*</span>
                </label>
                <div class="relative">
                    <div
                        class="absolute inset-y-0 left-4 flex items-center pointer-events-none transition-colors group-focus-within:text-brand-dark text-zinc-400"
                    >
                        <i class="ph ph-package text-xl"></i>
                    </div>
                    <input
                        id="tx-name"
                        ref="nameInputRef"
                        v-model="form.name"
                        type="text"
                        autocomplete="off"
                        placeholder="cth: Cat Avian, Cat Romatex, Pipa PVC Rucika"
                        class="w-full bg-zinc-50 text-sm text-zinc-900 rounded-2xl pl-12 pr-4 py-3 border border-zinc-200 focus:outline-none focus:border-brand-dark focus:bg-white transition placeholder-zinc-400"
                        @input="onNameInput"
                        @focus="showSuggestions = true"
                        @blur="closeSuggestionsDelayed"
                        @keydown="onNameKeydown"
                    />
                </div>
                <p v-if="form.errors.name" class="mt-1.5 text-xs text-red-600 font-medium px-1">
                    {{ form.errors.name }}
                </p>

                <div
                    v-if="showSuggestions && filteredSuggestions.length > 0"
                    class="absolute z-30 mt-1.5 w-full rounded-2xl border border-zinc-200 bg-white shadow-xl max-h-64 overflow-y-auto"
                >
                    <button
                        v-for="(item, idx) in filteredSuggestions"
                        :key="item.id"
                        type="button"
                        class="w-full text-left px-4 py-2.5 text-sm flex items-center justify-between gap-2 border-b border-zinc-100 last:border-b-0 hover:bg-zinc-50 cursor-pointer"
                        :class="{ 'bg-zinc-100': idx === activeIndex }"
                        @mousedown.prevent="selectSuggestion(item)"
                    >
                        <div class="min-w-0">
                            <p class="font-semibold text-zinc-900 truncate">{{ item.name }}</p>
                            <p class="text-xs text-zinc-500 truncate">
                                {{ item.size || 'Tanpa ukuran' }}
                                <span v-if="item.unit">&middot; {{ item.unit }}</span>
                                &middot; {{ item.category }}
                            </p>
                        </div>
                        <span class="text-xs font-bold text-emerald-700 shrink-0 tabular-nums">
                            {{ formatRupiah(item.latest_price) }}
                        </span>
                    </button>
                </div>
            </div>

            <!-- Ukuran + Satuan + Qty -->
            <div class="grid grid-cols-12 gap-3">
                <div class="col-span-5">
                    <label for="tx-size" class="block text-xs font-semibold text-zinc-700 mb-1.5">
                        Ukuran / Kemasan
                    </label>
                    <input
                        id="tx-size"
                        v-model="form.size"
                        type="text"
                        placeholder='mis. 5kg, 4x4, 3/4"'
                        class="w-full bg-zinc-50 text-sm text-zinc-900 rounded-2xl px-4 py-3 border border-zinc-200 focus:outline-none focus:border-brand-dark focus:bg-white transition placeholder-zinc-400"
                    />
                    <p v-if="form.errors.size" class="mt-1 text-xs text-red-600">{{ form.errors.size }}</p>
                </div>

                <div class="col-span-4">
                    <label for="tx-unit" class="block text-xs font-semibold text-zinc-700 mb-1.5">
                        Satuan Jual
                    </label>
                    <input
                        id="tx-unit"
                        v-model="form.unit"
                        type="text"
                        list="unit-options"
                        placeholder="kaleng, pail, pcs"
                        class="w-full bg-zinc-50 text-sm text-zinc-900 rounded-2xl px-4 py-3 border border-zinc-200 focus:outline-none focus:border-brand-dark focus:bg-white transition placeholder-zinc-400"
                    />
                    <datalist id="unit-options">
                        <option v-for="u in defaultUnits" :key="u" :value="u" />
                    </datalist>
                    <p v-if="form.errors.unit" class="mt-1 text-xs text-red-600">{{ form.errors.unit }}</p>
                </div>

                <div class="col-span-3">
                    <label for="tx-qty" class="block text-xs font-semibold text-zinc-700 mb-1.5">
                        Qty <span class="text-red-500">*</span>
                    </label>
                    <input
                        id="tx-qty"
                        ref="qtyInputRef"
                        v-model="form.qty"
                        type="number"
                        step="any"
                        min="0.001"
                        placeholder="1"
                        class="w-full bg-zinc-50 text-sm text-zinc-900 rounded-2xl px-3 py-3 border border-zinc-200 focus:outline-none focus:border-brand-dark focus:bg-white transition placeholder-zinc-400 text-center tabular-nums font-medium"
                    />
                    <p v-if="form.errors.qty" class="mt-1 text-xs text-red-600">{{ form.errors.qty }}</p>
                </div>
            </div>

            <!-- Quick pick satuan -->
            <div class="flex flex-wrap items-center gap-1.5">
                <span class="text-[11px] text-zinc-400 font-medium mr-1">Satuan:</span>
                <button
                    v-for="u in defaultUnits.slice(0, 8)"
                    :key="u"
                    type="button"
                    class="rounded-lg border px-2 py-0.5 text-[11px] transition-colors cursor-pointer"
                    :class="
                        form.unit === u
                            ? 'border-brand-dark bg-brand-dark text-white font-semibold'
                            : 'border-zinc-200 bg-zinc-50 text-zinc-600 hover:bg-zinc-100'
                    "
                    @click="form.unit = form.unit === u ? '' : u"
                >
                    {{ u }}
                </button>
            </div>

            <!-- Harga Jual + Kategori -->
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                    <label for="tx-price" class="block text-xs font-semibold text-zinc-700 mb-1.5">
                        Harga Jual Satuan <span class="text-red-500">*</span>
                    </label>
                    <div class="relative group">
                        <div class="absolute inset-y-0 left-4 flex items-center pointer-events-none">
                            <span class="text-zinc-500 font-bold text-sm transition-colors group-focus-within:text-brand-dark">
                                Rp
                            </span>
                        </div>
                        <input
                            id="tx-price"
                            v-model="form.price"
                            type="number"
                            step="1"
                            min="1"
                            placeholder="100000"
                            class="w-full bg-zinc-50 text-sm text-zinc-900 rounded-2xl pl-11 pr-4 py-3 border border-zinc-200 focus:outline-none focus:border-brand-dark focus:bg-white transition placeholder-zinc-400 font-medium tabular-nums"
                        />
                    </div>
                    <p v-if="form.errors.price" class="mt-1 text-xs text-red-600">{{ form.errors.price }}</p>
                </div>

                <div>
                    <label for="tx-category" class="block text-xs font-semibold text-zinc-700 mb-1.5">
                        Kategori (Otomatis)
                    </label>
                    <select
                        id="tx-category"
                        v-model="form.category"
                        class="w-full bg-zinc-50 text-sm text-zinc-900 rounded-2xl px-4 py-3 border border-zinc-200 focus:outline-none focus:border-brand-dark focus:bg-white transition font-medium"
                        @change="onCategoryChange"
                    >
                        <option v-for="cat in categories" :key="cat" :value="cat">{{ cat }}</option>
                    </select>
                    <p v-if="form.errors.category" class="mt-1 text-xs text-red-600">{{ form.errors.category }}</p>
                </div>
            </div>

            <!-- Live Subtotal Bar -->
            <div class="flex items-center justify-between rounded-2xl bg-zinc-50 border border-zinc-200 px-4 py-2.5">
                <span class="text-xs font-medium text-zinc-500">Estimasi Subtotal</span>
                <span class="text-base font-bold text-zinc-900 tabular-nums">{{ formatRupiah(liveSubtotal) }}</span>
            </div>

            <button
                type="submit"
                :disabled="form.processing"
                class="w-full bg-brand-dark text-white font-bold rounded-2xl py-4 hover:bg-zinc-800 active:scale-[0.98] disabled:opacity-50 transition-all flex justify-center items-center gap-2 shadow-lg shadow-zinc-900/15 cursor-pointer"
            >
                <i class="ph-fill ph-plus-circle text-xl"></i>
                <span>{{ form.processing ? 'Menyimpan...' : 'Catat & Masukkan Staging' }}</span>
            </button>
        </form>
    </div>
</template>
