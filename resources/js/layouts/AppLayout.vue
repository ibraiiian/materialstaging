<script setup lang="ts">
import { Link, router, usePage } from '@inertiajs/vue3';
import { computed, onBeforeUnmount, ref, watch } from 'vue';

export type NavSection = 'dashboard' | 'cashier' | 'history' | 'staging';

const props = withDefaults(
    defineProps<{
        activeNav: NavSection;
        pendingCount: number;
        storeName?: string;
    }>(),
    {
        storeName: 'Toko Makmur',
    },
);

const emit = defineEmits<{
    'quick-add': [];
}>();

const page = usePage();
const toastVisible = ref(false);
const toastKind = ref<'success' | 'error'>('success');
const toastTitle = ref('Berhasil');
const toastText = ref('');
let toastTimer: ReturnType<typeof setTimeout> | null = null;

const flashState = computed(() => {
    const flash = (page as unknown as { flash?: Record<string, unknown> }).flash;
    return {
        toast: typeof flash?.toast === 'string' ? flash.toast : '',
        error: typeof flash?.error === 'string' ? flash.error : '',
    };
});

function showToast(kind: 'success' | 'error', title: string, text: string) {
    toastKind.value = kind;
    toastTitle.value = title;
    toastText.value = text;
    toastVisible.value = true;
    if (toastTimer) {
        clearTimeout(toastTimer);
    }
    toastTimer = setTimeout(() => {
        toastVisible.value = false;
    }, 3500);
}

watch(
    flashState,
    (next) => {
        if (next.error) {
            showToast('error', 'Perhatian', next.error);
        } else if (next.toast) {
            showToast('success', 'Berhasil', next.toast);
        }
    },
    { immediate: true },
);

onBeforeUnmount(() => {
    if (toastTimer) {
        clearTimeout(toastTimer);
    }
});

function handleFabClick() {
    if (props.activeNav === 'cashier') {
        emit('quick-add');
        return;
    }
    router.visit('/kasir');
}
</script>

<template>
    <div class="flex h-screen overflow-hidden bg-slate-50 text-slate-900">
        <!-- Desktop Sidebar -->
        <aside class="hidden lg:flex w-64 flex-col bg-white border-r border-slate-200 z-20 shrink-0">
            <div class="h-16 px-5 border-b border-slate-200 flex items-center gap-3">
                <div
                    class="w-9 h-9 bg-blue-600 text-white rounded-lg flex items-center justify-center shadow-xs shrink-0"
                >
                    <i class="ph-bold ph-buildings text-lg"></i>
                </div>
                <div class="min-w-0">
                    <h1 class="font-bold text-sm leading-tight text-slate-900 truncate">{{ storeName }}</h1>
                    <p class="text-[11px] text-slate-500 font-medium truncate">Material POS &amp; Staging</p>
                </div>
            </div>

            <nav class="flex-1 px-3 py-4 space-y-5 overflow-y-auto no-scrollbar">
                <div>
                    <p class="px-3 mb-2 text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                        Operasional
                    </p>
                    <div class="space-y-1">
                        <Link
                            href="/"
                            class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-sm transition-colors"
                            :class="
                                activeNav === 'dashboard'
                                    ? 'bg-blue-50 text-blue-600 font-semibold'
                                    : 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/70 font-medium'
                            "
                        >
                            <i
                                class="text-base"
                                :class="activeNav === 'dashboard' ? 'ph-fill ph-house' : 'ph ph-house'"
                            ></i>
                            <span>Dashboard</span>
                        </Link>

                        <Link
                            href="/kasir"
                            class="flex items-center justify-between gap-2.5 px-3 py-2 rounded-lg text-sm transition-colors"
                            :class="
                                activeNav === 'cashier'
                                    ? 'bg-blue-50 text-blue-600 font-semibold'
                                    : 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/70 font-medium'
                            "
                        >
                            <span class="flex items-center gap-2.5">
                                <i
                                    class="text-base"
                                    :class="activeNav === 'cashier' ? 'ph-fill ph-cash-register' : 'ph ph-cash-register'"
                                ></i>
                                <span>Kasir Cepat</span>
                            </span>
                            <kbd
                                class="text-[10px] px-1.5 py-0.5 rounded border font-mono"
                                :class="
                                    activeNav === 'cashier'
                                        ? 'border-blue-200 bg-white text-blue-600'
                                        : 'border-slate-200 bg-slate-50 text-slate-400'
                                "
                            >
                                F2
                            </kbd>
                        </Link>
                    </div>
                </div>

                <div>
                    <p class="px-3 mb-2 text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                        Data &amp; Ekspor
                    </p>
                    <div class="space-y-1">
                        <Link
                            href="/riwayat"
                            class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-sm transition-colors"
                            :class="
                                activeNav === 'history'
                                    ? 'bg-blue-50 text-blue-600 font-semibold'
                                    : 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/70 font-medium'
                            "
                        >
                            <i
                                class="text-base"
                                :class="activeNav === 'history' ? 'ph-fill ph-clock-counter-clockwise' : 'ph ph-clock-counter-clockwise'"
                            ></i>
                            <span>Riwayat Transaksi</span>
                        </Link>

                        <Link
                            href="/staging"
                            class="flex items-center justify-between gap-2.5 px-3 py-2 rounded-lg text-sm transition-colors"
                            :class="
                                activeNav === 'staging'
                                    ? 'bg-blue-50 text-blue-600 font-semibold'
                                    : 'text-slate-600 hover:text-slate-900 hover:bg-slate-100/70 font-medium'
                            "
                        >
                            <span class="flex items-center gap-2.5">
                                <i
                                    class="text-base"
                                    :class="activeNav === 'staging' ? 'ph-fill ph-database' : 'ph ph-database'"
                                ></i>
                                <span>Master Staging</span>
                            </span>
                            <span
                                v-if="pendingCount > 0"
                                class="rounded-full bg-amber-100 text-amber-800 border border-amber-200 px-2 py-0.5 text-[10px] font-bold tabular-nums"
                            >
                                {{ pendingCount }}
                            </span>
                        </Link>
                    </div>
                </div>
            </nav>

            <div class="p-4 border-t border-slate-200">
                <div class="bg-slate-50 p-3 rounded-xl border border-slate-200 flex items-center gap-3">
                    <div class="relative shrink-0">
                        <div
                            class="w-9 h-9 rounded-full bg-slate-900 text-white font-semibold flex items-center justify-center text-xs"
                        >
                            AK
                        </div>
                        <span
                            class="absolute bottom-0 right-0 w-2.5 h-2.5 rounded-full bg-emerald-500 border-2 border-white"
                        ></span>
                    </div>
                    <div class="flex-1 min-w-0">
                        <p class="text-xs font-semibold text-slate-900 truncate">Admin Kasir</p>
                        <p class="text-[11px] text-slate-500 truncate">Online &middot; WIB</p>
                    </div>
                </div>
            </div>
        </aside>

        <!-- Main Content Area -->
        <div class="flex-1 flex flex-col h-full relative overflow-hidden">
            <!-- Mobile Header -->
            <header
                class="lg:hidden glass-panel border-b border-slate-200 px-4 py-3 flex justify-between items-center z-20 sticky top-0"
            >
                <Link href="/" class="flex items-center gap-2.5">
                    <div class="w-9 h-9 bg-blue-600 text-white rounded-lg flex items-center justify-center">
                        <i class="ph-bold ph-buildings text-base"></i>
                    </div>
                    <div>
                        <h1 class="text-sm font-bold text-slate-900 leading-tight">{{ storeName }}</h1>
                        <p class="text-[11px] text-slate-500">Material POS &amp; Staging</p>
                    </div>
                </Link>

                <Link
                    href="/staging"
                    class="h-9 px-3 bg-white border border-slate-200 rounded-lg inline-flex items-center gap-1.5 text-xs font-semibold text-slate-700 shadow-2xs"
                >
                    <i class="ph ph-database text-sm"></i>
                    <span>Staging</span>
                    <span
                        v-if="pendingCount > 0"
                        class="rounded-full bg-amber-100 text-amber-800 px-1.5 py-0.2 text-[10px] font-bold tabular-nums"
                    >
                        {{ pendingCount }}
                    </span>
                </Link>
            </header>

            <!-- Scrollable Content -->
            <main class="flex-1 overflow-y-auto no-scrollbar p-4 lg:p-8 pb-28 lg:pb-10">
                <div class="max-w-7xl mx-auto space-y-6">
                    <slot />
                </div>
            </main>

            <!-- Mobile Bottom Navigation -->
            <nav
                class="lg:hidden fixed bottom-3 left-3 right-3 bg-white border border-slate-200 rounded-2xl px-3 py-2 flex justify-around items-center shadow-lg z-40"
            >
                <Link
                    href="/"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 text-[10px] font-medium"
                    :class="activeNav === 'dashboard' ? 'text-blue-600 font-semibold' : 'text-slate-500'"
                >
                    <i class="text-lg" :class="activeNav === 'dashboard' ? 'ph-fill ph-house' : 'ph ph-house'"></i>
                    <span>Dashboard</span>
                </Link>

                <Link
                    href="/kasir"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 text-[10px] font-medium"
                    :class="activeNav === 'cashier' ? 'text-blue-600 font-semibold' : 'text-slate-500'"
                >
                    <i
                        class="text-lg"
                        :class="activeNav === 'cashier' ? 'ph-fill ph-cash-register' : 'ph ph-cash-register'"
                    ></i>
                    <span>Kasir</span>
                </Link>

                <button
                    type="button"
                    aria-label="Input cepat"
                    class="w-10 h-10 rounded-xl bg-blue-600 text-white flex items-center justify-center shadow-sm cursor-pointer"
                    @click="handleFabClick"
                >
                    <i class="ph-bold ph-plus text-lg"></i>
                </button>

                <Link
                    href="/riwayat"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 text-[10px] font-medium"
                    :class="activeNav === 'history' ? 'text-blue-600 font-semibold' : 'text-slate-500'"
                >
                    <i
                        class="text-lg"
                        :class="activeNav === 'history' ? 'ph-fill ph-clock-counter-clockwise' : 'ph ph-clock-counter-clockwise'"
                    ></i>
                    <span>Riwayat</span>
                </Link>

                <Link
                    href="/staging"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 text-[10px] font-medium relative"
                    :class="activeNav === 'staging' ? 'text-blue-600 font-semibold' : 'text-slate-500'"
                >
                    <i class="text-lg" :class="activeNav === 'staging' ? 'ph-fill ph-database' : 'ph ph-database'"></i>
                    <span>Staging</span>
                    <span
                        v-if="pendingCount > 0"
                        class="absolute top-0 right-1 w-2 h-2 rounded-full bg-amber-500"
                    ></span>
                </Link>
            </nav>

            <!-- Clean Floating Toast -->
            <div
                v-if="toastVisible"
                class="fixed top-20 lg:top-6 right-4 lg:right-6 bg-white text-slate-900 px-4 py-3 rounded-xl shadow-lg flex items-center gap-3 z-50 border border-slate-200 max-w-sm"
            >
                <div
                    class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0"
                    :class="toastKind === 'error' ? 'bg-red-50 text-red-600' : 'bg-emerald-50 text-emerald-600'"
                >
                    <i
                        class="text-base"
                        :class="toastKind === 'error' ? 'ph-fill ph-warning-circle' : 'ph-fill ph-check-circle'"
                    ></i>
                </div>
                <div class="min-w-0 flex-1">
                    <p class="text-xs font-semibold leading-tight">{{ toastTitle }}</p>
                    <p class="text-[11px] text-slate-500 truncate">{{ toastText }}</p>
                </div>
                <button
                    type="button"
                    class="text-slate-400 hover:text-slate-700 cursor-pointer"
                    aria-label="Tutup"
                    @click="toastVisible = false"
                >
                    <i class="ph ph-x text-sm"></i>
                </button>
            </div>
        </div>
    </div>
</template>
