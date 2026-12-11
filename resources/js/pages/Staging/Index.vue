<script setup lang="ts">
import EditStagingModal from '@/components/staging/EditStagingModal.vue';
import StagingExportBar from '@/components/staging/StagingExportBar.vue';
import StagingTable from '@/components/staging/StagingTable.vue';
import type { StagingItemRecord, StagingStats } from '@/utils/cashier';
import { Head, Link, router, usePage } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';

const props = defineProps<{
    items: StagingItemRecord[];
    stats: StagingStats;
    categories: string[];
    defaultUnits: string[];
    filters: { status: string; category: string; search: string };
}>();

const page = usePage();
const editingItem = ref<StagingItemRecord | null>(null);
const statusFilter = ref(props.filters.status || 'all');
const categoryFilter = ref(props.filters.category || '');
const searchFilter = ref(props.filters.search || '');
let searchTimer: ReturnType<typeof setTimeout> | null = null;

watch(
    () => props.filters,
    (next) => {
        statusFilter.value = next.status || 'all';
        categoryFilter.value = next.category || '';
        searchFilter.value = next.search || '';
    },
);

const toastMessage = computed(() => {
    const flash = (page as unknown as { flash?: Record<string, unknown> }).flash;
    return typeof flash?.toast === 'string' ? flash.toast : '';
});

const errorMessage = computed(() => {
    const flash = (page as unknown as { flash?: Record<string, unknown> }).flash;
    return typeof flash?.error === 'string' ? flash.error : '';
});

function applyFilters() {
    router.get(
        '/staging',
        {
            status: statusFilter.value,
            category: categoryFilter.value,
            search: searchFilter.value,
        },
        {
            preserveState: true,
            preserveScroll: true,
            replace: true,
        },
    );
}

function selectStatus(status: string) {
    statusFilter.value = status;
    applyFilters();
}

function onSearchInput() {
    if (searchTimer) {
        clearTimeout(searchTimer);
    }
    searchTimer = setTimeout(applyFilters, 250);
}
</script>

<template>
    <Head title="Master Staging — Sistem Staging Toko Bangunan" />

    <div class="min-h-screen bg-stone-100 text-stone-900">
        <header class="bg-white border-b border-stone-200 sticky top-0 z-30">
            <div class="max-w-6xl mx-auto px-4 sm:px-6 h-14 flex items-center justify-between gap-4">
                <div class="flex items-center gap-3">
                    <span class="h-8 w-8 rounded-lg bg-amber-500 text-white font-bold flex items-center justify-center text-sm">
                        TB
                    </span>
                    <div>
                        <h1 class="text-sm sm:text-base font-semibold text-stone-900 leading-tight">
                            Master Staging &amp; Ekspor CSV
                        </h1>
                        <p class="text-[11px] text-stone-500 hidden sm:block">Toko Bangunan &middot; Zona Waktu WIB</p>
                    </div>
                </div>

                <nav class="flex items-center gap-2">
                    <Link
                        href="/"
                        class="rounded-lg border border-stone-300 bg-white text-stone-700 hover:bg-stone-50 px-3 py-1.5 text-xs font-semibold"
                    >
                        Kasir Cepat
                    </Link>
                    <Link
                        href="/staging"
                        class="rounded-lg bg-stone-900 text-white px-3 py-1.5 text-xs font-semibold flex items-center gap-1.5"
                    >
                        <span>Master Staging</span>
                        <span
                            v-if="stats.pending_count > 0"
                            class="rounded-full bg-amber-500 text-white px-1.5 py-0.2 text-[10px] font-bold"
                        >
                            {{ stats.pending_count }}
                        </span>
                    </Link>
                </nav>
            </div>
        </header>

        <main class="max-w-6xl mx-auto px-4 sm:px-6 py-6 space-y-6">
            <div
                v-if="toastMessage"
                class="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900 font-medium"
            >
                {{ toastMessage }}
            </div>

            <div
                v-if="errorMessage"
                class="rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-800 font-medium"
            >
                {{ errorMessage }}
            </div>

            <StagingExportBar :stats="stats" />

            <section class="rounded-2xl bg-white border border-stone-200 shadow-xs overflow-hidden">
                <div class="p-4 sm:p-5 border-b border-stone-200 flex flex-col md:flex-row md:items-center md:justify-between gap-3">
                    <div class="flex items-center gap-1.5">
                        <button
                            v-for="tab in [
                                { key: 'all', label: `Semua (${stats.total_count})` },
                                { key: 'pending', label: `Pending (${stats.pending_count})` },
                                { key: 'synced', label: `Synced (${stats.synced_count})` },
                            ]"
                            :key="tab.key"
                            type="button"
                            class="rounded-lg px-3 py-1.5 text-xs font-semibold transition-colors cursor-pointer"
                            :class="
                                statusFilter === tab.key
                                    ? 'bg-stone-900 text-white'
                                    : 'bg-stone-100 text-stone-700 hover:bg-stone-200'
                            "
                            @click="selectStatus(tab.key)"
                        >
                            {{ tab.label }}
                        </button>
                    </div>

                    <div class="flex flex-wrap items-center gap-2">
                        <select
                            v-model="categoryFilter"
                            class="rounded-lg border border-stone-300 bg-white px-3 py-1.5 text-sm focus:border-amber-500 focus:outline-none"
                            @change="applyFilters"
                        >
                            <option value="">Semua Kategori</option>
                            <option v-for="cat in categories" :key="cat" :value="cat">{{ cat }}</option>
                        </select>

                        <input
                            v-model="searchFilter"
                            type="search"
                            placeholder="Cari nama / ukuran / satuan..."
                            class="rounded-lg border border-stone-300 px-3 py-1.5 text-sm focus:border-amber-500 focus:outline-none"
                            @input="onSearchInput"
                        />
                    </div>
                </div>

                <StagingTable :items="items" @edit="editingItem = $event" />
            </section>
        </main>

        <EditStagingModal
            :item="editingItem"
            :categories="categories"
            :default-units="defaultUnits"
            @close="editingItem = null"
        />
    </div>
</template>
