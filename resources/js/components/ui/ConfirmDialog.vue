<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue';

const props = withDefaults(
    defineProps<{
        open: boolean;
        title?: string;
        description: string;
        confirmLabel?: string;
        cancelLabel?: string;
        processing?: boolean;
    }>(),
    {
        title: 'Konfirmasi Hapus',
        confirmLabel: 'Ya, Hapus',
        cancelLabel: 'Batal',
        processing: false,
    },
);

const emit = defineEmits<{
    confirm: [];
    cancel: [];
}>();

function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape' && props.open && !props.processing) {
        emit('cancel');
    }
}

onMounted(() => window.addEventListener('keydown', onKeydown));
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown));
</script>

<template>
    <Teleport to="body">
        <div
            v-if="open"
            class="fixed inset-0 z-50 flex items-center justify-center bg-zinc-950/60 backdrop-blur-xs p-4"
            @click.self="!processing && emit('cancel')"
        >
            <div
                class="w-full max-w-md rounded-2xl bg-white border border-zinc-200 p-6 shadow-2xl animate-in fade-in zoom-in-95"
                role="alertdialog"
                aria-modal="true"
            >
                <div class="flex items-start gap-4">
                    <div
                        class="w-11 h-11 rounded-xl bg-red-50 border border-red-100 text-red-600 flex items-center justify-center shrink-0"
                    >
                        <i class="ph-fill ph-warning-circle text-2xl"></i>
                    </div>

                    <div class="flex-1 min-w-0">
                        <h3 class="text-base font-bold text-zinc-950">{{ title }}</h3>
                        <p class="mt-1.5 text-sm text-zinc-600 leading-relaxed">{{ description }}</p>
                    </div>
                </div>

                <div class="mt-6 flex items-center justify-end gap-2.5">
                    <button
                        type="button"
                        :disabled="processing"
                        class="rounded-xl border border-zinc-200 bg-white px-4 py-2 text-xs sm:text-sm font-semibold text-zinc-700 hover:bg-zinc-50 disabled:opacity-50 cursor-pointer transition-colors"
                        @click="emit('cancel')"
                    >
                        {{ cancelLabel }}
                    </button>
                    <button
                        type="button"
                        :disabled="processing"
                        class="rounded-xl bg-red-600 px-4 py-2 text-xs sm:text-sm font-semibold text-white hover:bg-red-700 disabled:opacity-50 inline-flex items-center gap-1.5 shadow-xs cursor-pointer transition-colors"
                        @click="emit('confirm')"
                    >
                        <i class="ph ph-trash text-base"></i>
                        <span>{{ processing ? 'Menghapus...' : confirmLabel }}</span>
                    </button>
                </div>
            </div>
        </div>
    </Teleport>
</template>

