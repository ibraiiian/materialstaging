<script setup lang="ts">
import type { StagingItemRecord } from '@/utils/cashier';
import { formatRupiah, formatTimeWIB } from '@/utils/cashier';
import { router } from '@inertiajs/vue3';

defineProps<{
    items: StagingItemRecord[];
}>();

const emit = defineEmits<{
    edit: [item: StagingItemRecord];
}>();

function resetToPending(item: StagingItemRecord) {
    router.post(
        `/staging/${item.id}/reset-status`,
        {},
        {
            preserveScroll: true,
        },
    );
}

function confirmDelete(item: StagingItemRecord) {
    if (
        !window.confirm(
            `Hapus item staging "${item.name}"? Riwayat transaksi & omzet tetap aman tersimpan.`,
        )
    ) {
        return;
    }
    router.delete(`/staging/${item.id}`, {
        preserveScroll: true,
    });
}
</script>

<template>
    <div v-if="items.length === 0" class="p-10 text-center text-sm text-stone-500">
        Tidak ada item staging yang sesuai filter.
    </div>

    <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-sm">
            <thead class="bg-stone-50 text-xs uppercase tracking-wide text-stone-500 border-b border-stone-200">
                <tr>
                    <th class="px-4 py-3 font-medium">Barang</th>
                    <th class="px-4 py-3 font-medium">Ukuran</th>
                    <th class="px-4 py-3 font-medium">Satuan</th>
                    <th class="px-4 py-3 font-medium">Kategori</th>
                    <th class="px-4 py-3 font-medium text-right">Harga Terakhir</th>
                    <th class="px-4 py-3 font-medium">Status</th>
                    <th class="px-4 py-3 font-medium">Update (WIB)</th>
                    <th class="px-4 py-3 font-medium text-right">Aksi</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-stone-100">
                <tr v-for="item in items" :key="item.id" class="hover:bg-stone-50/60">
                    <td class="px-4 py-3 font-medium text-stone-900">{{ item.name }}</td>
                    <td class="px-4 py-3 text-stone-600">{{ item.size || '-' }}</td>
                    <td class="px-4 py-3 text-stone-600">{{ item.unit || '-' }}</td>
                    <td class="px-4 py-3">
                        <span
                            class="inline-flex rounded-full bg-stone-100 px-2.5 py-0.5 text-xs font-medium text-stone-700"
                        >
                            {{ item.category }}
                        </span>
                    </td>
                    <td class="px-4 py-3 text-right font-semibold tabular-nums text-stone-900">
                        {{ formatRupiah(item.latest_price) }}
                    </td>
                    <td class="px-4 py-3">
                        <span
                            v-if="item.sync_status === 'pending'"
                            class="inline-flex rounded-full bg-amber-100 text-amber-800 px-2.5 py-0.5 text-xs font-semibold"
                        >
                            Pending
                        </span>
                        <span
                            v-else
                            class="inline-flex rounded-full bg-emerald-100 text-emerald-800 px-2.5 py-0.5 text-xs font-semibold"
                        >
                            Synced
                        </span>
                    </td>
                    <td class="px-4 py-3 text-xs text-stone-500 whitespace-nowrap">
                        {{ formatTimeWIB(item.updated_at) }}
                    </td>
                    <td class="px-4 py-3 text-right whitespace-nowrap space-x-2">
                        <button
                            type="button"
                            class="text-xs font-medium text-amber-700 hover:text-amber-900 cursor-pointer"
                            @click="emit('edit', item)"
                        >
                            Edit
                        </button>
                        <button
                            v-if="item.sync_status === 'synced'"
                            type="button"
                            class="text-xs font-medium text-sky-700 hover:text-sky-900 cursor-pointer"
                            @click="resetToPending(item)"
                        >
                            Reset Pending
                        </button>
                        <button
                            type="button"
                            class="text-xs font-medium text-red-600 hover:text-red-800 cursor-pointer"
                            @click="confirmDelete(item)"
                        >
                            Hapus
                        </button>
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>
