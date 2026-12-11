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
            <div class="rounded-3xl bg-white border border-zinc-200 p-5 shadow-sm">
                <p class="text-xs font-semibold uppercase tracking-wide text-zinc-500 flex items-center gap-2">
                    <i class="ph-fill ph-database text-zinc-700 text-base"></i> Total Master Staging
                </p>
                <p class="mt-2.5 text-3xl font-bold text-zinc-900 tabular-nums">{{ stats.total_count }} item</p>
                <p class="mt-1 text-xs text-zinc-500">Terdeduplikasi nama, ukuran &amp; satuan</p>
            </div>

            <div class="rounded-3xl bg-brand-dark text-white p-5 shadow-xl relative overflow-hidden">
                <div class="absolute top-0 right-0 w-28 h-28 bg-white opacity-5 rounded-full blur-2xl -mr-6 -mt-6"></div>
                <p class="text-xs font-semibold uppercase tracking-wide text-zinc-400 flex items-center gap-2">
                    <i class="ph-fill ph-clock-countdown text-brand-orange text-base"></i> Siap Ekspor (Pending)
                </p>
                <p class="mt-2.5 text-3xl font-bold tabular-nums">{{ stats.pending_count }} item</p>
                <p class="mt-1 text-xs text-zinc-400">Barang baru atau perubahan harga</p>
            </div>

            <div class="rounded-3xl bg-white border border-zinc-200 p-5 shadow-sm">
                <p class="text-xs font-semibold uppercase tracking-wide text-zinc-500 flex items-center gap-2">
                    <i class="ph-fill ph-check-circle text-brand-green text-base"></i> Sudah Sinkron (Synced)
                </p>
                <p class="mt-2.5 text-3xl font-bold text-zinc-900 tabular-nums">{{ stats.synced_count }} item</p>
                <p class="mt-1 text-xs text-zinc-500">Sudah pernah diekspor ke CSV</p>
            </div>
        </div>

        <div
            class="rounded-3xl bg-white border border-zinc-200 p-5 shadow-sm flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4"
        >
            <div>
                <h3 class="text-base font-bold text-zinc-900 flex items-center gap-2">
                    <i class="ph-fill ph-file-csv text-brand-green text-xl"></i>
                    <span>Ekspor CSV ke Sistem Utama</span>
                </h3>
                <p class="text-xs text-zinc-500 mt-0.5">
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
                        class="rounded-2xl bg-brand-dark px-5 py-2.5 text-xs sm:text-sm font-bold text-white hover:bg-zinc-800 disabled:opacity-40 inline-flex items-center gap-2 shadow-md cursor-pointer transition-colors"
                    >
                        <i class="ph ph-download-simple text-base"></i>
                        <span>
                            {{
                                exportingPending
                                    ? 'Menyiapkan CSV...'
                                    : `Ekspor Pending ke CSV (${stats.pending_count})`
                            }}
                        </span>
                    </button>
                </form>

                <form method="POST" action="/staging/export" @submit="onAllExportSubmit">
                    <input type="hidden" name="_token" :value="csrfToken" />
                    <input type="hidden" name="mode" value="all" />
                    <button
                        type="submit"
                        :disabled="stats.total_count === 0"
                        class="rounded-2xl border border-zinc-200 bg-white px-4 py-2.5 text-xs sm:text-sm font-semibold text-zinc-700 hover:bg-zinc-50 disabled:opacity-40 inline-flex items-center gap-2 cursor-pointer transition-colors"
                    >
                        <i class="ph ph-archive-box text-base"></i>
                        <span>Ekspor Semua (Backup)</span>
                    </button>
                </form>
            </div>
        </div>
    </section>
</template>
