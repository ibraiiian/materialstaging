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
    <div class="flex h-screen overflow-hidden bg-[#f6f7f9] text-slate-900">
        <!-- Desktop Left Sidebar -->
        <aside class="hidden lg:flex w-64 flex-col bg-white border-r border-slate-200/80 z-20 shrink-0">
            <!-- Brand Header -->
            <div class="px-5 pt-5 pb-4 flex items-center justify-between border-b border-slate-100">
                <Link href="/" class="flex items-center gap-3 min-w-0">
                    <div
                        class="w-9 h-9 rounded-xl pill-dark-gloss text-white flex items-center justify-center shrink-0"
                    >
                        <i class="ph-bold ph-buildings text-base"></i>
                    </div>
                    <div class="min-w-0">
                        <div class="flex items-center gap-1.5">
                            <h1 class="font-bold text-sm text-slate-950 truncate">{{ storeName }}</h1>
                            <span
                                class="rounded-full bg-emerald-50 border border-emerald-200 px-1.5 py-0.2 text-[10px] font-bold text-emerald-700"
                            >
                                POS
                            </span>
                        </div>
                        <p class="text-[11px] text-slate-500 font-medium truncate">Material &amp; Staging</p>
                    </div>
                </Link>
            </div>

            <!-- Navigation Menu -->
            <nav class="flex-1 px-3 py-5 space-y-6 overflow-y-auto no-scrollbar">
                <div>
                    <p class="px-3 mb-2 text-[10px] font-bold uppercase tracking-widest text-slate-400">
                        Menu Utama
                    </p>
                    <div class="space-y-1">
                        <Link
                            href="/"
                            class="flex items-center gap-3 px-3.5 py-2.5 rounded-full text-[13px] transition-all"
                            :class="
                                activeNav === 'dashboard'
                                    ? 'pill-dark-gloss text-white font-semibold'
                                    : 'text-slate-600 hover:text-slate-950 hover:bg-slate-100/80 font-medium'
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
                            class="flex items-center justify-between gap-2.5 px-3.5 py-2.5 rounded-full text-[13px] transition-all"
                            :class="
                                activeNav === 'cashier'
                                    ? 'pill-dark-gloss text-white font-semibold'
                                    : 'text-slate-600 hover:text-slate-950 hover:bg-slate-100/80 font-medium'
                            "
                        >
                            <span class="flex items-center gap-3">
                                <i
                                    class="text-base"
                                    :class="activeNav === 'cashier' ? 'ph-fill ph-cash-register' : 'ph ph-cash-register'"
                                ></i>
                                <span>Kasir Cepat</span>
                            </span>
                            <kbd
                                class="text-[10px] px-1.5 py-0.5 rounded-md font-mono"
                                :class="
                                    activeNav === 'cashier'
                                        ? 'bg-white/15 text-white border border-white/20'
                                        : 'bg-slate-100 text-slate-500 border border-slate-200'
                                "
                            >
                                F2
                            </kbd>
                        </Link>
                    </div>
                </div>

                <div>
                    <p class="px-3 mb-2 text-[10px] font-bold uppercase tracking-widest text-slate-400">
                        Data &amp; Laporan
                    </p>
                    <div class="space-y-1">
                        <Link
                            href="/riwayat"
                            class="flex items-center gap-3 px-3.5 py-2.5 rounded-full text-[13px] transition-all"
                            :class="
                                activeNav === 'history'
                                    ? 'pill-dark-gloss text-white font-semibold'
                                    : 'text-slate-600 hover:text-slate-950 hover:bg-slate-100/80 font-medium'
                            "
                        >
                            <i
                                class="text-base"
                                :class="
                                    activeNav === 'history'
                                        ? 'ph-fill ph-clock-counter-clockwise'
                                        : 'ph ph-clock-counter-clockwise'
                                "
                            ></i>
                            <span>Riwayat Transaksi</span>
                        </Link>

                        <Link
                            href="/staging"
                            class="flex items-center justify-between gap-2.5 px-3.5 py-2.5 rounded-full text-[13px] transition-all"
                            :class="
                                activeNav === 'staging'
                                    ? 'pill-dark-gloss text-white font-semibold'
                                    : 'text-slate-600 hover:text-slate-950 hover:bg-slate-100/80 font-medium'
                            "
                        >
                            <span class="flex items-center gap-3">
                                <i
                                    class="text-base"
                                    :class="activeNav === 'staging' ? 'ph-fill ph-database' : 'ph ph-database'"
                                ></i>
                                <span>Master Staging</span>
                            </span>
                            <span
                                v-if="pendingCount > 0"
                                class="rounded-full px-2 py-0.5 text-[10px] font-bold tabular-nums"
                                :class="
                                    activeNav === 'staging'
                                        ? 'bg-emerald-400 text-slate-950'
                                        : 'bg-amber-500 text-white'
                                "
                            >
                                {{ pendingCount }}
                            </span>
                        </Link>
                    </div>
                </div>
            </nav>

            <!-- Sidebar Bottom Widgets -->
            <div class="p-3.5 space-y-3 border-t border-slate-100">
                <!-- Sync Queue Card (Vigil-inspired sidebar widget) -->
                <Link
                    href="/staging"
                    class="block rounded-2xl p-3.5 text-white relative overflow-hidden transition-transform hover:scale-[1.01]"
                    style="background: linear-gradient(135deg, #18181b 0%, #09090b 100%);"
                >
                    <div
                        class="absolute -right-6 -top-6 w-20 h-20 rounded-full bg-emerald-500/20 blur-xl pointer-events-none"
                    ></div>
                    <div class="flex items-center justify-between text-[11px] text-zinc-400">
                        <span class="font-medium">Antrean Ekspor CSV</span>
                        <span
                            class="w-5 h-5 rounded-md bg-white/10 flex items-center justify-center text-emerald-400"
                        >
                            <i class="ph-bold ph-arrows-clockwise text-xs"></i>
                        </span>
                    </div>
                    <p class="mt-1.5 text-lg font-bold tracking-tight tabular-nums">
                        {{ pendingCount }} <span class="text-xs font-normal text-zinc-400">item pending</span>
                    </p>
                    <div class="mt-2.5 flex items-center justify-between text-[11px]">
                        <span class="text-emerald-400 font-medium">
                            {{ pendingCount > 0 ? 'Siap sinkron ke CSV' : 'Semua data tersinkron' }}
                        </span>
                        <span class="text-zinc-300 font-semibold">Kelola &rarr;</span>
                    </div>
                </Link>

                <!-- Cashier Profile Row -->
                <div class="px-2 py-1.5 flex items-center gap-3">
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
                        <p class="text-[11px] text-slate-500 truncate">Zona Waktu WIB</p>
                    </div>
                </div>
            </div>
        </aside>

        <!-- Main Workspace -->
        <div class="flex-1 flex flex-col h-full relative overflow-hidden">
            <!-- Mobile Header -->
            <header
                class="lg:hidden glass-panel border-b border-slate-200 px-4 py-3 flex justify-between items-center z-20 sticky top-0"
            >
                <Link href="/" class="flex items-center gap-2.5">
                    <div class="w-9 h-9 rounded-xl pill-dark-gloss text-white flex items-center justify-center">
                        <i class="ph-bold ph-buildings text-base"></i>
                    </div>
                    <div>
                        <h1 class="text-sm font-bold text-slate-900 leading-tight">{{ storeName }}</h1>
                        <p class="text-[11px] text-slate-500">Material POS &amp; Staging</p>
                    </div>
                </Link>

                <Link
                    href="/staging"
                    class="h-9 px-3 bg-white border border-slate-200 rounded-full inline-flex items-center gap-1.5 text-xs font-semibold text-slate-700 shadow-2xs"
                >
                    <i class="ph ph-database text-sm"></i>
                    <span>Staging</span>
                    <span
                        v-if="pendingCount > 0"
                        class="rounded-full bg-amber-500 text-white px-1.5 py-0.2 text-[10px] font-bold tabular-nums"
                    >
                        {{ pendingCount }}
                    </span>
                </Link>
            </header>

            <!-- Scrollable Content -->
            <main class="flex-1 overflow-y-auto no-scrollbar p-4 lg:px-8 lg:py-7 pb-28 lg:pb-10">
                <div class="max-w-7xl mx-auto space-y-6">
                    <slot />
                </div>
            </main>

            <!-- Mobile Bottom Navigation -->
            <nav
                class="lg:hidden fixed bottom-3 left-3 right-3 bg-white/95 backdrop-blur-md border border-slate-200 rounded-2xl px-3 py-2 flex justify-around items-center shadow-xl z-40"
            >
                <Link
                    href="/"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 text-[10px] font-medium"
                    :class="activeNav === 'dashboard' ? 'text-slate-950 font-bold' : 'text-slate-400'"
                >
                    <i
                        class="text-lg"
                        :class="activeNav === 'dashboard' ? 'ph-fill ph-squares-four' : 'ph ph-squares-four'"
                    ></i>
                    <span>Dashboard</span>
                </Link>

                <Link
                    href="/kasir"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 text-[10px] font-medium"
                    :class="activeNav === 'cashier' ? 'text-slate-950 font-bold' : 'text-slate-400'"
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
                    class="w-11 h-11 rounded-full pill-dark-gloss text-white flex items-center justify-center cursor-pointer"
                    @click="handleFabClick"
                >
                    <i class="ph-bold ph-plus text-lg"></i>
                </button>

                <Link
                    href="/riwayat"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 text-[10px] font-medium"
                    :class="activeNav === 'history' ? 'text-slate-950 font-bold' : 'text-slate-400'"
                >
                    <i
                        class="text-lg"
                        :class="
                            activeNav === 'history'
                                ? 'ph-fill ph-clock-counter-clockwise'
                                : 'ph ph-clock-counter-clockwise'
                        "
                    ></i>
                    <span>Riwayat</span>
                </Link>

                <Link
                    href="/staging"
                    class="flex flex-col items-center gap-0.5 px-2 py-1 text-[10px] font-medium relative"
                    :class="activeNav === 'staging' ? 'text-slate-950 font-bold' : 'text-slate-400'"
                >
                    <i class="text-lg" :class="activeNav === 'staging' ? 'ph-fill ph-database' : 'ph ph-database'"></i>
                    <span>Staging</span>
                    <span
                        v-if="pendingCount > 0"
                        class="absolute top-0 right-1 w-2 h-2 rounded-full bg-amber-500"
                    ></span>
                </Link>
            </nav>

            <!-- Floating Toast -->
            <div
                v-if="toastVisible"
                class="fixed top-20 lg:top-6 right-4 lg:right-8 bg-slate-950 text-white px-4 py-3 rounded-2xl shadow-2xl flex items-center gap-3 z-50 border border-slate-800 max-w-sm"
            >
                <div
                    class="w-7 h-7 rounded-full flex items-center justify-center shrink-0"
                    :class="toastKind === 'error' ? 'bg-red-500/20 text-red-400' : 'bg-emerald-500/20 text-emerald-400'"
                >
                    <i
                        class="text-base"
                        :class="toastKind === 'error' ? 'ph-fill ph-warning-circle' : 'ph-fill ph-check-circle'"
                    ></i>
                </div>
                <div class="min-w-0 flex-1">
                    <p class="text-xs font-semibold leading-tight">{{ toastTitle }}</p>
                    <p class="text-[11px] text-slate-300 truncate">{{ toastText }}</p>
                </div>
                <button
                    type="button"
                    class="text-slate-400 hover:text-white cursor-pointer"
                    aria-label="Tutup"
                    @click="toastVisible = false"
                >
                    <i class="ph ph-x text-sm"></i>
                </button>
            </div>
        </div>
    </div>
</template>
