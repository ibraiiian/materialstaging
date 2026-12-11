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
    <div class="min-h-screen flex flex-col bg-slate-50 text-slate-900">
        <!-- Clean Top Horizontal Header (POS / SaaS Style) -->
        <header class="sticky top-0 z-30 h-16 bg-white border-b border-slate-200/80">
            <div class="max-w-7xl mx-auto h-full px-4 sm:px-6 flex items-center justify-between gap-4">
                <!-- Brand -->
                <Link href="/" class="flex items-center gap-2.5 shrink-0">
                    <div
                        class="w-9 h-9 rounded-lg bg-blue-600 text-white flex items-center justify-center shadow-xs"
                    >
                        <i class="ph-bold ph-buildings text-lg"></i>
                    </div>
                    <div class="leading-tight">
                        <span class="block text-sm font-bold text-slate-900">{{ storeName }}</span>
                        <span class="block text-[11px] text-slate-500">Material POS &amp; Staging</span>
                    </div>
                </Link>

                <!-- Desktop Center Navigation -->
                <nav class="hidden md:flex items-center gap-1">
                    <Link
                        href="/"
                        class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg text-sm font-medium transition-colors"
                        :class="
                            activeNav === 'dashboard'
                                ? 'text-blue-600 bg-blue-50/80 font-semibold'
                                : 'text-slate-500 hover:text-slate-900 hover:bg-slate-100/70'
                        "
                    >
                        <i :class="activeNav === 'dashboard' ? 'ph-fill ph-house' : 'ph ph-house'" class="text-base"></i>
                        <span>Dashboard</span>
                    </Link>

                    <Link
                        href="/kasir"
                        class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg text-sm font-medium transition-colors"
                        :class="
                            activeNav === 'cashier'
                                ? 'text-blue-600 bg-blue-50/80 font-semibold'
                                : 'text-slate-500 hover:text-slate-900 hover:bg-slate-100/70'
                        "
                    >
                        <i
                            :class="activeNav === 'cashier' ? 'ph-fill ph-cash-register' : 'ph ph-cash-register'"
                            class="text-base"
                        ></i>
                        <span>Kasir Cepat</span>
                    </Link>

                    <Link
                        href="/riwayat"
                        class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg text-sm font-medium transition-colors"
                        :class="
                            activeNav === 'history'
                                ? 'text-blue-600 bg-blue-50/80 font-semibold'
                                : 'text-slate-500 hover:text-slate-900 hover:bg-slate-100/70'
                        "
                    >
                        <i
                            :class="activeNav === 'history' ? 'ph-fill ph-clock-counter-clockwise' : 'ph ph-clock-counter-clockwise'"
                            class="text-base"
                        ></i>
                        <span>Riwayat</span>
                    </Link>

                    <Link
                        href="/staging"
                        class="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg text-sm font-medium transition-colors"
                        :class="
                            activeNav === 'staging'
                                ? 'text-blue-600 bg-blue-50/80 font-semibold'
                                : 'text-slate-500 hover:text-slate-900 hover:bg-slate-100/70'
                        "
                    >
                        <i
                            :class="activeNav === 'staging' ? 'ph-fill ph-database' : 'ph ph-database'"
                            class="text-base"
                        ></i>
                        <span>Master Staging</span>
                        <span
                            v-if="pendingCount > 0"
                            class="rounded-full bg-amber-100 text-amber-800 border border-amber-200 px-1.5 py-0.2 text-[10px] font-bold tabular-nums"
                        >
                            {{ pendingCount }}
                        </span>
                    </Link>
                </nav>

                <!-- Right Profile / Status -->
                <div class="flex items-center gap-3 shrink-0">
                    <Link
                        href="/staging"
                        class="md:hidden inline-flex items-center gap-1.5 rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-semibold text-slate-700"
                    >
                        <i class="ph ph-database text-sm"></i>
                        <span>{{ pendingCount }}</span>
                    </Link>

                    <div class="hidden sm:flex items-center gap-2.5 pl-3 border-l border-slate-200">
                        <div class="relative">
                            <div
                                class="w-8 h-8 rounded-full bg-slate-900 text-white text-xs font-semibold flex items-center justify-center"
                            >
                                AK
                            </div>
                            <span
                                class="absolute bottom-0 right-0 w-2.5 h-2.5 rounded-full bg-emerald-500 border-2 border-white"
                            ></span>
                        </div>
                        <div class="leading-tight">
                            <p class="text-xs font-semibold text-slate-900">Admin Kasir</p>
                            <p class="text-[11px] text-slate-500">WIB &middot; Online</p>
                        </div>
                    </div>
                </div>
            </div>
        </header>

        <!-- Main Workspace -->
        <main class="flex-1 pb-24 md:pb-10">
            <div class="max-w-7xl mx-auto px-4 sm:px-6 py-6 space-y-6">
                <slot />
            </div>
        </main>

        <!-- Mobile Bottom Navigation -->
        <nav
            class="md:hidden fixed bottom-3 left-3 right-3 bg-white border border-slate-200 rounded-2xl px-3 py-2 flex justify-around items-center shadow-lg z-40"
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
            class="fixed top-20 right-4 sm:right-6 bg-white text-slate-900 px-4 py-3 rounded-xl shadow-lg flex items-center gap-3 z-50 border border-slate-200 max-w-sm"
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
</template>
