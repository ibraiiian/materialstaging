<script setup lang="ts">
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import type { StagingItemRecord } from '@/utils/cashier';
import { formatRupiah, formatTimeWIB, getCategoryVisual } from '@/utils/cashier';
import { router } from '@inertiajs/vue3';
import { ref } from 'vue';

defineProps<{
    items: StagingItemRecord[];
}>();

const emit = defineEmits<{
    edit: [item: StagingItemRecord];
}>();

const deletingItem = ref<StagingItemRecord | null>(null);
const deletingBusy = ref(false);

function resetToPending(item: StagingItemRecord) {
    router.post(
        `/staging/${item.id}/reset-status`,
        {},
        {
            preserveScroll: true,
        },
    );
}

function requestDelete(item: StagingItemRecord) {
    deletingItem.value = item;
}

function executeDelete() {
    if (!deletingItem.value || deletingBusy.value) {
        return;
    }
    deletingBusy.value = true;
    router.delete(`/staging/${deletingItem.value.id}`, {
        preserveScroll: true,
        onFinish: () => {
            deletingBusy.value = false;
            deletingItem.value = null;
        },
    });
}
</script>

<template>
    <div v-if="items.length === 0" class="p-12 text-center text-sm text-zinc-500">
        <i class="ph ph-magnifying-glass text-3xl text-zinc-300 block mb-2"></i>
        Tidak ada item staging yang sesuai filter.
    </div>

    <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-sm">
            <thead class="bg-zinc-50 text-[11px] uppercase tracking-wider text-zinc-500 border-b border-zinc-200">
                <tr>
                    <th class="px-5 py-3.5 font-semibold">Barang</th>
                    <th class="px-4 py-3.5 font-semibold">Ukuran</th>
                    <th class="px-4 py-3.5 font-semibold">Satuan</th>
                    <th class="px-4 py-3.5 font-semibold">Kategori</th>
                    <th class="px-4 py-3.5 font-semibold text-right">Harga Terakhir</th>
                    <th class="px-4 py-3.5 font-semibold">Status</th>
                    <th class="px-4 py-3.5 font-semibold">Update (WIB)</th>
                    <th class="px-5 py-3.5 font-semibold text-right">Aksi</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-zinc-100">
                <tr v-for="item in items" :key="item.id" class="hover:bg-zinc-50/70 transition-colors">
                    <td class="px-5 py-3.5">
                        <div class="flex items-center gap-3">
                            <span
                                class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0"
                                :class="getCategoryVisual(item.category).colorClass"
                            >
                                <i class="text-lg" :class="getCategoryVisual(item.category).icon"></i>
                            </span>
                            <span class="font-bold text-zinc-900">{{ item.name }}</span>
                        </div>
                    </td>
                    <td class="px-4 py-3.5 text-zinc-600">{{ item.size || '-' }}</td>
                    <td class="px-4 py-3.5 text-zinc-600">{{ item.unit || '-' }}</td>
                    <td class="px-4 py-3.5">
                        <span
                            class="inline-flex rounded-full bg-zinc-100 px-2.5 py-0.5 text-xs font-medium text-zinc-700"
                        >
                            {{ item.category }}
                        </span>
                    </td>
                    <td class="px-4 py-3.5 text-right font-bold tabular-nums text-zinc-900">
                        {{ formatRupiah(item.latest_price) }}
                    </td>
                    <td class="px-4 py-3.5">
                        <span
                            v-if="item.sync_status === 'pending'"
                            class="inline-flex items-center gap-1 rounded-full bg-amber-100 text-amber-800 px-2.5 py-0.5 text-xs font-bold"
                        >
                            <span class="w-1.5 h-1.5 rounded-full bg-brand-orange"></span>
                            Pending
                        </span>
                        <span
                            v-else
                            class="inline-flex items-center gap-1 rounded-full bg-emerald-100 text-emerald-800 px-2.5 py-0.5 text-xs font-bold"
                        >
                            <i class="ph-fill ph-check-circle"></i>
                            Synced
                        </span>
                    </td>
                    <td class="px-4 py-3.5 text-xs text-zinc-500 whitespace-nowrap">
                        {{ formatTimeWIB(item.updated_at) }}
                    </td>
                    <td class="px-5 py-3.5 text-right whitespace-nowrap space-x-2">
                        <button
                            type="button"
                            class="text-xs font-semibold text-zinc-700 hover:text-brand-dark cursor-pointer"
                            @click="emit('edit', item)"
                        >
                            Edit
                        </button>
                        <button
                            v-if="item.sync_status === 'synced'"
                            type="button"
                            class="text-xs font-semibold text-brand-blue hover:underline cursor-pointer"
                            @click="resetToPending(item)"
                        >
                            Reset Pending
                        </button>
                        <button
                            type="button"
                            class="text-xs font-semibold text-red-600 hover:text-red-800 cursor-pointer"
                            @click="requestDelete(item)"
                        >
                            Hapus
                        </button>
                    </td>
                </tr>
            </tbody>
        </table>
    </div>

    <ConfirmDialog
        :open="deletingItem !== null"
        title="Hapus Item Staging?"
        :description="
            deletingItem
                ? `Item &quot;${deletingItem.name}&quot; akan dihapus dari master staging. Riwayat transaksi & omzet tetap aman tersimpan.`
                : ''
        "
        confirm-label="Hapus Item"
        :processing="deletingBusy"
        @cancel="deletingItem = null"
        @confirm="executeDelete"
    />
</template>
