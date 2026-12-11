<script setup lang="ts">
import type { StagingSuggestion } from '@/utils/cashier';
import { detectCategory, formatQty, formatRupiah } from '@/utils/cashier';
import { useForm } from '@inertiajs/vue3';
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue';

const props = defineProps<{
    suggestions: StagingSuggestion[];
    categories: string[];
    defaultUnits: string[];
}>();

const emit = defineEmits<{
    'selected-change': [item: { id: number | null; qty: number }];
}>();

const nameInputRef = ref<HTMLInputElement | null>(null);
const qtyInputRef = ref<HTMLInputElement | null>(null);
const showSuggestions = ref(false);
const activeIndex = ref(-1);
const categoryManuallySet = ref(false);
const selectedSuggestionId = ref<number | null>(null);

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
        .slice(0, 6);
});

const numericQty = computed(() => {
    const q = Number(form.qty);
    return Number.isFinite(q) && q > 0 ? q : 0;
});

const numericPrice = computed(() => {
    const p = Number(form.price);
    return Number.isFinite(p) && p > 0 ? Math.round(p) : 0;
});

const liveSubtotal = computed(() => {
    if (numericQty.value <= 0 || numericPrice.value <= 0) {
        return 0;
    }
    return Math.round(numericQty.value * numericPrice.value);
});

function emitSelection() {
    emit('selected-change', {
        id: selectedSuggestionId.value,
        qty: numericQty.value,
    });
}

function focusNameInput() {
    nameInputRef.value?.focus();
    nameInputRef.value?.scrollIntoView({ behavior: 'smooth', block: 'center' });
}

function applyFromCatalog(item: StagingSuggestion, delta = 1) {
    if (selectedSuggestionId.value === item.id) {
        const nextQty = Math.max(0, Number((numericQty.value + delta).toFixed(3)));
        if (nextQty === 0) {
            clearForm();
            return;
        }
        form.qty = nextQty;
        emitSelection();
        return;
    }
    if (delta < 0) {
        return;
    }
    selectSuggestion(item, false);
}

function clearForm() {
    form.reset();
    form.clearErrors();
    form.qty = 1;
    form.category = 'Lain-lain';
    categoryManuallySet.value = false;
    selectedSuggestionId.value = null;
    showSuggestions.value = false;
    emitSelection();
    void nextTick(() => {
        nameInputRef.value?.focus();
    });
}

defineExpose({ focusNameInput, applyFromCatalog, clearForm });

function handleGlobalShortcut(e: KeyboardEvent) {
    if (e.key === 'F2') {
        e.preventDefault();
        focusNameInput();
    }
}

onMounted(() => {
    window.addEventListener('keydown', handleGlobalShortcut);
});

onBeforeUnmount(() => {
    window.removeEventListener('keydown', handleGlobalShortcut);
});

function onNameInput() {
    selectedSuggestionId.value = null;
    showSuggestions.value = true;
    activeIndex.value = -1;
    if (!categoryManuallySet.value) {
        form.category = detectCategory(form.name);
    }
    emitSelection();
}

function selectSuggestion(item: StagingSuggestion, focusQty = true) {
    selectedSuggestionId.value = item.id;
    form.name = item.name;
    form.size = item.size;
    form.unit = item.unit;
    form.category = item.category;
    form.price = item.latest_price;
    form.qty = 1;
    categoryManuallySet.value = true;
    showSuggestions.value = false;
    activeIndex.value = -1;
    emitSelection();
    if (focusQty) {
        void nextTick(() => {
            qtyInputRef.value?.focus();
            qtyInputRef.value?.select();
        });
    }
}

function stepQty(delta: number) {
    const next = Math.max(0.5, Number((numericQty.value + delta).toFixed(3)));
    form.qty = next;
    emitSelection();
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
            clearForm();
        },
    });
}
</script>

<template>
    <div class="rounded-2xl bg-white border border-slate-200/80 p-5 card-elevated">
        <div class="flex items-center justify-between mb-4 pb-3 border-b border-slate-100">
            <div>
                <h3 class="text-base font-bold text-slate-950">Detail Transaksi</h3>
                <p class="text-xs text-slate-500">Pilih dari katalog atau ketik barang baru</p>
            </div>
            <button
                type="button"
                class="rounded-full bg-red-50 hover:bg-red-100 px-2.5 py-1 text-[11px] font-semibold text-red-600 cursor-pointer transition-colors"
                @click="clearForm"
            >
                Reset
            </button>
        </div>

        <form class="space-y-3.5" @submit.prevent="submit">
            <!-- Nama Barang + Autocomplete -->
            <div class="relative">
                <label for="tx-name" class="block text-xs font-semibold text-slate-700 mb-1">
                    Nama Barang <span class="text-red-500">*</span>
                </label>
                <div class="relative">
                    <i class="ph ph-package absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 text-base"></i>
                    <input
                        id="tx-name"
                        ref="nameInputRef"
                        v-model="form.name"
                        type="text"
                        autocomplete="off"
                        placeholder="cth: Semen Tiga Roda, Cat Avian"
                        class="w-full rounded-xl border border-slate-200 bg-slate-50/70 pl-9 pr-3 py-2.5 text-sm text-slate-900 focus:border-blue-600 focus:bg-white focus:outline-none transition"
                        @input="onNameInput"
                        @focus="showSuggestions = true"
                        @blur="closeSuggestionsDelayed"
                        @keydown="onNameKeydown"
                    />
                </div>
                <p v-if="form.errors.name" class="mt-1 text-xs text-red-600">{{ form.errors.name }}</p>

                <div
                    v-if="showSuggestions && filteredSuggestions.length > 0"
                    class="absolute z-30 mt-1 w-full rounded-xl border border-slate-200 bg-white shadow-lg max-h-56 overflow-y-auto"
                >
                    <button
                        v-for="(item, idx) in filteredSuggestions"
                        :key="item.id"
                        type="button"
                        class="w-full text-left px-3 py-2 text-xs flex items-center justify-between gap-2 border-b border-slate-100 last:border-b-0 hover:bg-blue-50/60 cursor-pointer"
                        :class="{ 'bg-blue-50/60': idx === activeIndex }"
                        @mousedown.prevent="selectSuggestion(item)"
                    >
                        <div class="min-w-0">
                            <p class="font-semibold text-slate-900 truncate">{{ item.name }}</p>
                            <p class="text-[11px] text-slate-500 truncate">
                                {{ item.size || 'Tanpa ukuran' }}
                                <span v-if="item.unit">&middot; {{ item.unit }}</span>
                            </p>
                        </div>
                        <span class="font-bold text-blue-600 shrink-0 tabular-nums">
                            {{ formatRupiah(item.latest_price) }}
                        </span>
                    </button>
                </div>
            </div>

            <!-- Ukuran & Satuan -->
            <div class="grid grid-cols-2 gap-2.5">
                <div>
                    <label for="tx-size" class="block text-xs font-semibold text-slate-700 mb-1">
                        Ukuran / Kemasan
                    </label>
                    <input
                        id="tx-size"
                        v-model="form.size"
                        type="text"
                        placeholder='5kg, 4x4, 3/4"'
                        class="w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:bg-white focus:outline-none transition"
                    />
                    <p v-if="form.errors.size" class="mt-1 text-xs text-red-600">{{ form.errors.size }}</p>
                </div>

                <div>
                    <label for="tx-unit" class="block text-xs font-semibold text-slate-700 mb-1">
                        Satuan Jual
                    </label>
                    <input
                        id="tx-unit"
                        v-model="form.unit"
                        type="text"
                        list="unit-options"
                        placeholder="sak, kaleng, pcs"
                        class="w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:bg-white focus:outline-none transition"
                    />
                    <datalist id="unit-options">
                        <option v-for="u in defaultUnits" :key="u" :value="u" />
                    </datalist>
                    <p v-if="form.errors.unit" class="mt-1 text-xs text-red-600">{{ form.errors.unit }}</p>
                </div>
            </div>

            <!-- Quick pick satuan -->
            <div class="flex flex-wrap items-center gap-1">
                <button
                    v-for="u in defaultUnits.slice(0, 7)"
                    :key="u"
                    type="button"
                    class="rounded-md border px-2 py-0.5 text-[11px] transition-colors cursor-pointer"
                    :class="
                        form.unit === u
                            ? 'border-blue-600 bg-blue-50 text-blue-700 font-semibold'
                            : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'
                    "
                    @click="form.unit = form.unit === u ? '' : u"
                >
                    {{ u }}
                </button>
            </div>

            <!-- Qty & Harga -->
            <div class="grid grid-cols-12 gap-2.5">
                <div class="col-span-5">
                    <label for="tx-qty" class="block text-xs font-semibold text-slate-700 mb-1">
                        Qty <span class="text-red-500">*</span>
                    </label>
                    <div class="flex items-center rounded-xl border border-slate-200 bg-slate-50/70 overflow-hidden">
                        <button
                            type="button"
                            class="px-2.5 py-2 text-slate-600 hover:bg-slate-200/70 cursor-pointer"
                            aria-label="Kurangi qty"
                            @click="stepQty(-1)"
                        >
                            <i class="ph ph-minus text-xs"></i>
                        </button>
                        <input
                            id="tx-qty"
                            ref="qtyInputRef"
                            v-model="form.qty"
                            type="number"
                            step="any"
                            min="0.001"
                            class="w-full bg-transparent text-center text-sm font-semibold text-slate-900 focus:outline-none tabular-nums"
                            @input="emitSelection"
                        />
                        <button
                            type="button"
                            class="px-2.5 py-2 text-slate-600 hover:bg-slate-200/70 cursor-pointer"
                            aria-label="Tambah qty"
                            @click="stepQty(1)"
                        >
                            <i class="ph ph-plus text-xs"></i>
                        </button>
                    </div>
                    <p v-if="form.errors.qty" class="mt-1 text-xs text-red-600">{{ form.errors.qty }}</p>
                </div>

                <div class="col-span-7">
                    <label for="tx-price" class="block text-xs font-semibold text-slate-700 mb-1">
                        Harga Jual (Rp) <span class="text-red-500">*</span>
                    </label>
                    <div class="relative">
                        <span class="absolute left-3 top-1/2 -translate-y-1/2 text-xs font-bold text-slate-500">Rp</span>
                        <input
                            id="tx-price"
                            v-model="form.price"
                            type="number"
                            step="1"
                            min="1"
                            placeholder="100000"
                            class="w-full rounded-xl border border-slate-200 bg-slate-50/70 pl-9 pr-3 py-2 text-sm font-semibold text-slate-900 tabular-nums focus:border-blue-600 focus:bg-white focus:outline-none transition"
                        />
                    </div>
                    <p v-if="form.errors.price" class="mt-1 text-xs text-red-600">{{ form.errors.price }}</p>
                </div>
            </div>

            <!-- Kategori -->
            <div>
                <label for="tx-category" class="block text-xs font-semibold text-slate-700 mb-1">
                    Kategori Material
                </label>
                <select
                    id="tx-category"
                    v-model="form.category"
                    class="w-full rounded-xl border border-slate-200 bg-slate-50/70 px-3 py-2 text-sm text-slate-900 focus:border-blue-600 focus:bg-white focus:outline-none transition"
                    @change="onCategoryChange"
                >
                    <option v-for="cat in categories" :key="cat" :value="cat">{{ cat }}</option>
                </select>
                <p v-if="form.errors.category" class="mt-1 text-xs text-red-600">{{ form.errors.category }}</p>
            </div>

            <!-- Payment Summary Box (like Cashy POS) -->
            <div class="rounded-xl bg-slate-50 border border-slate-200/80 p-3.5 space-y-2">
                <p class="text-xs font-semibold text-slate-700">Ringkasan Transaksi</p>
                <div class="flex items-center justify-between text-xs text-slate-500">
                    <span>Harga Satuan</span>
                    <span class="tabular-nums font-medium text-slate-700">{{ formatRupiah(numericPrice) }}</span>
                </div>
                <div class="flex items-center justify-between text-xs text-slate-500">
                    <span>Jumlah</span>
                    <span class="tabular-nums font-medium text-slate-700">
                        {{ formatQty(numericQty) }}<span v-if="form.unit"> {{ form.unit }}</span>
                    </span>
                </div>
                <div class="pt-2 border-t border-slate-200 flex items-center justify-between">
                    <span class="text-xs font-semibold text-slate-900">Total Tagihan</span>
                    <span class="text-base font-bold text-emerald-600 tabular-nums">{{ formatRupiah(liveSubtotal) }}</span>
                </div>
            </div>

            <button
                type="submit"
                :disabled="form.processing"
                class="w-full rounded-full pill-dark-gloss disabled:opacity-50 py-3 text-sm font-semibold text-white transition-all flex items-center justify-center gap-2 cursor-pointer"
            >
                <i class="ph-bold ph-check-circle text-base text-emerald-400"></i>
                <span>{{ form.processing ? 'Menyimpan...' : 'Catat & Simpan Staging' }}</span>
            </button>
        </form>
    </div>
</template>
