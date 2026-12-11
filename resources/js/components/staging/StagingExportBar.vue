<script setup lang="ts">
import type { StagingStats } from '@/utils/cashier';
import { router } from '@inertiajs/vue3';
import { onMounted, ref } from 'vue';

defineProps<{
    stats: StagingStats;
}>();

const csrfToken = ref('');
const exportingPending = ref(false);

onMounted(() => {
    csrfToken.value =
        document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content || '';
});

function refreshTokenFromDOM() {
    csrfToken.value =
        document.querySelector<HTMLMetaElement>('meta[name="csrf-token"]')?.content || csrfToken.value;
}

function onPendingExportSubmit() {
    refreshTokenFromDOM();
    exportingPending.value = true;
    setTimeout(() => {
        router.reload({
            only: ['items', 'stats'],
            onFinish: () => {
                exportingPending.value = false;
            },
        });
    }, 800);
}

function onAllExportSubmit() {
    refreshTokenFromDOM();
}
</script>

<template>
    <section class="space-y-4">
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div class="rounded-xl bg-white border border-stone-200 p-4 shadow-xs">
                <p class="text-xs font-medium uppercase tracking-wide text-stone-500">Total Master Staging</p>
                <p class="mt-2 text-2xl font-bold text-stone-900 tabular-nums">{{ stats.total_count }} item</p>
                <p class="mt-1 text-xs text-stone-500">Terdeduplikasi nama, ukuran &amp; satuan</p>
            </div>

            <div class="rounded-xl bg-amber-50 border border-amber-200 p-4 shadow-xs">
                <p class="text-xs font-medium uppercase tracking-wide text-amber-800">Siap Ekspor (Pending)</p>
                <p class="mt-2 text-2xl font-bold text-amber-900 tabular-nums">{{ stats.pending_count }} item</p>
                <p class="mt-1 text-xs text-amber-700">Barang baru atau harga berubah</p>
            </div>

            <div class="rounded-xl bg-emerald-50 border border-emerald-200 p-4 shadow-xs">
                <p class="text-xs font-medium uppercase tracking-wide text-emerald-800">Sudah Sinkron (Synced)</p>
                <p class="mt-2 text-2xl font-bold text-emerald-900 tabular-nums">{{ stats.synced_count }} item</p>
                <p class="mt-1 text-xs text-emerald-700">Sudah pernah diekspor ke CSV</p>
            </div>
        </div>

        <div class="rounded-2xl bg-white border border-stone-200 p-4 sm:p-5 shadow-xs flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
            <div>
                <h2 class="text-base font-semibold text-stone-900">Ekspor CSV ke Sistem Utama</h2>
                <p class="text-xs text-stone-500">
                    Format UTF-8 BOM (kompatibel Excel), delimiter koma, harga bulat. Item pending otomatis ditandai synced.
                </p>
            </div>

            <div class="flex flex-wrap items-center gap-2.5">
                <form method="POST" action="/staging/export" @submit="onPendingExportSubmit">
                    <input type="hidden" name="_token" :value="csrfToken" />
                    <input type="hidden" name="mode" value="pending" />
                    <button
                        type="submit"
                        :disabled="stats.pending_count === 0 || exportingPending"
                        class="rounded-lg bg-stone-900 px-4 py-2 text-xs sm:text-sm font-semibold text-white hover:bg-stone-800 disabled:opacity-40 cursor-pointer transition-colors"
                    >
                        {{
                            exportingPending
                                ? 'Menyiapkan CSV...'
                                : `Ekspor Pending ke CSV (${stats.pending_count})`
                        }}
                    </button>
                </form>

                <form method="POST" action="/staging/export" @submit="onAllExportSubmit">
                    <input type="hidden" name="_token" :value="csrfToken" />
                    <input type="hidden" name="mode" value="all" />
                    <button
                        type="submit"
                        :disabled="stats.total_count === 0"
                        class="rounded-lg border border-stone-300 bg-white px-4 py-2 text-xs sm:text-sm font-semibold text-stone-700 hover:bg-stone-50 disabled:opacity-40 cursor-pointer transition-colors"
                    >
                        Ekspor Semua (Backup)
                    </button>
                </form>
            </div>
        </div>
    </section>
</template>
