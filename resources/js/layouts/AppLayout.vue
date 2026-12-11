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
const toastTitle = ref('Berhasil!');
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
            showToast('success', 'Berhasil!', next.toast);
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
    <div class="flex h-screen overflow-hidden bg-zinc-50 text-zinc-950">
        <!-- Desktop Sidebar (Shadcn Sidebar Style) -->
        <aside class="hidden lg:flex w-64 flex-col bg-white border-r border-zinc-200 z-20 shrink-0">
            <div class="h-16 px-5 border-b border-zinc-200 flex items-center gap-3">
                <div
                    class="w-9 h-9 bg-zinc-950 text-white rounded-lg flex items-center justify-center shadow-xs shrink-0"
                >
                    <i class="ph ph-buildings text-lg"></i>
                </div>
                <div class="min-w-0">
                    <h1 class="font-semibold text-sm leading-tight text-zinc-950 truncate">{{ storeName }}</h1>
                    <p class="text-[11px] text-zinc-500 font-medium truncate">Staging System v2.0</p>
                </div>
            </div>

            <nav class="flex-1 px-3 py-4 space-y-5 overflow-y-auto no-scrollbar">
                <div>
                    <p class="px-3 mb-2 text-[11px] font-semibold uppercase tracking-wider text-zinc-400">
                        Operasional
                    </p>
                    <div class="space-y-1">
                        <Link
                            href="/"
                            class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-sm transition-colors"
                            :class="
                                activeNav === 'dashboard'
                                    ? 'bg-zinc-950 text-white font-medium shadow-xs'
                                    : 'text-zinc-600 hover:text-zinc-950 hover:bg-zinc-100 font-medium'
                            "
                        >
                            <i
                                class="text-base"
                                :class="activeNav === 'dashboard' ? 'ph-fill ph-squares-four' : 'ph ph-squares-four'"
                            ></i>
                            <span>Dashboard</span>
                        </Link>

                        <Link
                            href="/kasir"
                            class="flex items-center justify-between gap-2.5 px-3 py-2 rounded-lg text-sm transition-colors"
                            :class="
                                activeNav === 'cashier'
                                    ? 'bg-zinc-950 text-white font-medium shadow-xs'
                                    : 'text-zinc-600 hover:text-zinc-950 hover:bg-zinc-100 font-medium'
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
                                        ? 'border-zinc-700 bg-zinc-800 text-zinc-300'
                                        : 'border-zinc-200 bg-zinc-50 text-zinc-400'
                                "
                            >
                                F2
                            </kbd>
                        </Link>
                    </div>
                </div>

                <div>
                    <p class="px-3 mb-2 text-[11px] font-semibold uppercase tracking-wider text-zinc-400">
                        Data &amp; Ekspor
                    </p>
                    <div class="space-y-1">
                        <Link
                            href="/riwayat"
                            class="flex items-center gap-2.5 px-3 py-2 rounded-lg text-sm transition-colors"
                            :class="
                                activeNav === 'history'
                                    ? 'bg-zinc-950 text-white font-medium shadow-xs'
                                    : 'text-zinc-600 hover:text-zinc-950 hover:bg-zinc-100 font-medium'
                            "
                        >
                            <i
                                class="text-base"
                                :class="activeNav === 'history' ? 'ph-fill ph-receipt' : 'ph ph-receipt'"
                            ></i>
                            <span>Riwayat Transaksi</span>
                        </Link>

                        <Link
                            href="/staging"
                            class="flex items-center justify-between gap-2.5 px-3 py-2 rounded-lg text-sm transition-colors"
                            :class="
                                activeNav === 'staging'
                                    ? 'bg-zinc-950 text-white font-medium shadow-xs'
                                    : 'text-zinc-600 hover:text-zinc-950 hover:bg-zinc-100 font-medium'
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
                                class="rounded-full px-2 py-0.5 text-[10px] font-semibold tabular-nums"
                                :class="
                                    activeNav === 'staging'
                                        ? 'bg-amber-400 text-zinc-950'
                                        : 'bg-amber-100 text-amber-800 border border-amber-200'
                                "
                            >
                                {{ pendingCount }}
                            </span>
                        </Link>
                    </div>
                </div>
            </nav>

            <div class="p-4 border-t border-zinc-200">
                <div class="bg-zinc-50 p-3 rounded-xl border border-zinc-200 flex items-center gap-3">
                    <div
                        class="w-9 h-9 rounded-full bg-zinc-950 text-white font-semibold flex items-center justify-center text-xs shrink-0"
                    >
                        AK
                    </div>
                    <div class="flex-1 min-w-0">
                        <p class="text-xs font-semibold text-zinc-950 truncate">Admin Kasir</p>
                        <p class="text-[11px] text-zinc-500 truncate flex items-center gap-1.5">
                            <span class="w-1.5 h-1.5 rounded-full bg-emerald-500 inline-block"></span>
                            Online &middot; WIB
                        </p>
                    </div>
                </div>
            </div>
        </aside>

        <!-- Main Content Area -->
        <div class="flex-1 flex flex-col h-full relative overflow-hidden">
            <!-- Mobile Header -->
            <header
                class="lg:hidden glass-panel border-b border-zinc-200 px-4 py-3 flex justify-between items-center z-20 sticky top-0"
            >
                <div class="flex items-center gap-2.5">
                    <div class="w-9 h-9 bg-zinc-950 text-white rounded-lg flex items-center justify-center">
                        <i class="ph ph-buildings text-base"></i>
                    </div>
                    <div>
                        <h1 class="text-sm font-semibold text-zinc-950 leading-tight">{{ storeName }}</h1>
                        <p class="text-[11px] text-zinc-500">Kasir &amp; Staging</p>
                    </div>
                </div>

                <Link
                    href="/staging"
                    class="h-9 px-3 bg-white border border-zinc-200 rounded-lg inline-flex items-center gap-1.5 text-xs font-medium text-zinc-700 shadow-2xs"
                >
                    <i class="ph ph-database text-sm"></i>
                    <span>Staging</span>
                    <span
                        v-if="pendingCount > 0"
                        class="rounded-full bg-amber-100 text-amber-800 px-1.5 py-0.2 text-[10px] font-semibold tabular-nums"
                    >
                        {{ pendingCount }}
                    </span>
                </Link>
            </header>

            <!-- Scrollable Content -->
            <main class="flex-1 overflow-y-auto no-scrollbar p-4 lg:p-8 pb-28 lg:pb-10">
                <div class="max-w-6xl mx-auto space-y-6">
                    <slot />
                </div>
            </main>

            <!-- Mobile Bottom Navigation -->
            <nav
                class="lg:hidden fixed bottom-4 left-4 right-4 bg-zinc-950 rounded-2xl px-4 py-2.5 flex justify-around items-center shadow-xl border border-zinc-800 z-40"
            >
                <Link
                    href="/"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 transition"
                    :class="activeNav === 'dashboard' ? 'text-white' : 'text-zinc-400 hover:text-white'"
                >
                    <i class="text-xl" :class="activeNav === 'dashboard' ? 'ph-fill ph-squares-four' : 'ph ph-squares-four'"></i>
                    <span class="text-[10px] font-medium">Dashboard</span>
                </Link>

                <Link
                    href="/kasir"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 transition"
                    :class="activeNav === 'cashier' ? 'text-white' : 'text-zinc-400 hover:text-white'"
                >
                    <i class="text-xl" :class="activeNav === 'cashier' ? 'ph-fill ph-cash-register' : 'ph ph-cash-register'"></i>
                    <span class="text-[10px] font-medium">Kasir</span>
                </Link>

                <button
                    type="button"
                    aria-label="Input barang cepat"
                    class="w-11 h-11 bg-emerald-500 rounded-full flex items-center justify-center shadow-md text-white hover:bg-emerald-400 transition cursor-pointer"
                    @click="handleFabClick"
                >
                    <i class="ph ph-plus text-xl font-bold"></i>
                </button>

                <Link
                    href="/riwayat"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 transition"
                    :class="activeNav === 'history' ? 'text-white' : 'text-zinc-400 hover:text-white'"
                >
                    <i class="text-xl" :class="activeNav === 'history' ? 'ph-fill ph-receipt' : 'ph ph-receipt'"></i>
                    <span class="text-[10px] font-medium">Riwayat</span>
                </Link>

                <Link
                    href="/staging"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 transition relative"
                    :class="activeNav === 'staging' ? 'text-white' : 'text-zinc-400 hover:text-white'"
                >
                    <i class="text-xl" :class="activeNav === 'staging' ? 'ph-fill ph-database' : 'ph ph-database'"></i>
                    <span class="text-[10px] font-medium">Staging</span>
                    <span
                        v-if="pendingCount > 0"
                        class="absolute top-0 right-1 w-2 h-2 rounded-full bg-amber-400"
                    ></span>
                </Link>
            </nav>

            <!-- Shadcn-style Floating Toast -->
            <div
                v-if="toastVisible"
                class="fixed top-20 lg:top-6 left-1/2 bg-zinc-950 text-white px-4 py-3 rounded-xl shadow-xl flex items-center gap-3 z-50 border border-zinc-800 toast-enter max-w-md"
            >
                <div
                    class="w-6 h-6 rounded-full flex items-center justify-center shrink-0"
                    :class="toastKind === 'error' ? 'bg-red-500' : 'bg-emerald-500'"
                >
                    <i
                        class="text-white text-xs"
                        :class="toastKind === 'error' ? 'ph-bold ph-warning' : 'ph-bold ph-check'"
                    ></i>
                </div>
                <div class="min-w-0 flex-1">
                    <p class="text-xs font-semibold leading-tight">{{ toastTitle }}</p>
                    <p class="text-[11px] text-zinc-300 truncate">{{ toastText }}</p>
                </div>
                <button
                    type="button"
                    class="text-zinc-400 hover:text-white text-xs ml-1 cursor-pointer"
                    aria-label="Tutup notifikasi"
                    @click="toastVisible = false"
                >
                    <i class="ph ph-x text-sm"></i>
                </button>
            </div>
        </div>
    </div>
</template>
