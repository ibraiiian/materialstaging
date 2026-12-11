<script setup lang="ts">
import EditStagingModal from '@/components/staging/EditStagingModal.vue';
import StagingExportBar from '@/components/staging/StagingExportBar.vue';
import StagingTable from '@/components/staging/StagingTable.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { StagingItemRecord, StagingStats } from '@/utils/cashier';
import { Head, router } from '@inertiajs/vue3';
import { ref, watch } from 'vue';

const props = defineProps<{
    items: StagingItemRecord[];
    stats: StagingStats;
    categories: string[];
    defaultUnits: string[];
    filters: { status: string; category: string; search: string };
}>();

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

    <AppLayout active-nav="staging" :pending-count="stats.pending_count">
        <!-- Desktop Top Bar -->
        <div class="hidden lg:flex justify-between items-center">
            <div>
                <h2 class="text-2xl font-bold text-zinc-900">Master Staging Data</h2>
                <p class="text-zinc-500 text-sm mt-0.5">
                    Audit, koreksi harga, deduplikasi barang, dan ekspor CSV siap sistem utama.
                </p>
            </div>
        </div>

        <StagingExportBar :stats="stats" />

        <section class="rounded-3xl bg-white border border-zinc-200 shadow-sm overflow-hidden">
            <div
                class="p-4 sm:p-5 border-b border-zinc-200 flex flex-col md:flex-row md:items-center md:justify-between gap-3"
            >
                <div class="flex flex-wrap items-center gap-1.5">
                    <button
                        v-for="tab in [
                            { key: 'all', label: `Semua (${stats.total_count})` },
                            { key: 'pending', label: `Pending (${stats.pending_count})` },
                            { key: 'synced', label: `Synced (${stats.synced_count})` },
                        ]"
                        :key="tab.key"
                        type="button"
                        class="rounded-xl px-3.5 py-2 text-xs font-bold transition-colors cursor-pointer"
                        :class="
                            statusFilter === tab.key
                                ? 'bg-brand-dark text-white shadow-xs'
                                : 'bg-zinc-100 text-zinc-600 hover:bg-zinc-200'
                        "
                        @click="selectStatus(tab.key)"
                    >
                        {{ tab.label }}
                    </button>
                </div>

                <div class="flex flex-wrap items-center gap-2">
                    <select
                        v-model="categoryFilter"
                        class="rounded-xl border border-zinc-200 bg-zinc-50 px-3 py-2 text-xs sm:text-sm text-zinc-800 focus:border-brand-dark focus:bg-white focus:outline-none"
                        @change="applyFilters"
                    >
                        <option value="">Semua Kategori</option>
                        <option v-for="cat in categories" :key="cat" :value="cat">{{ cat }}</option>
                    </select>

                    <div class="relative">
                        <i class="ph ph-magnifying-glass absolute left-3 top-1/2 -translate-y-1/2 text-zinc-400"></i>
                        <input
                            v-model="searchFilter"
                            type="search"
                            placeholder="Cari nama / ukuran / satuan..."
                            class="rounded-xl border border-zinc-200 bg-zinc-50 pl-9 pr-3 py-2 text-xs sm:text-sm focus:border-brand-dark focus:bg-white focus:outline-none"
                            @input="onSearchInput"
                        />
                    </div>
                </div>
            </div>

            <StagingTable :items="items" @edit="editingItem = $event" />
        </section>

        <EditStagingModal
            :item="editingItem"
            :categories="categories"
            :default-units="defaultUnits"
            @close="editingItem = null"
        />
    </AppLayout>
</template>
