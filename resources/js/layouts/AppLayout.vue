<script setup lang="ts">
import { Link, router, usePage } from '@inertiajs/vue3';
import { computed, onBeforeUnmount, ref, watch } from 'vue';

const props = withDefaults(
    defineProps<{
        activeNav: 'cashier' | 'staging';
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
    router.visit('/');
}
</script>

<template>
    <div class="flex h-screen overflow-hidden bg-zinc-100 text-zinc-900">
        <!-- Desktop Sidebar -->
        <aside class="hidden lg:flex w-72 flex-col bg-white border-r border-zinc-200 z-20 shrink-0">
            <div class="p-6 flex items-center gap-3">
                <div
                    class="w-10 h-10 bg-brand-dark text-white rounded-xl flex items-center justify-center font-bold text-xl shadow-md"
                >
                    <i class="ph ph-buildings"></i>
                </div>
                <div>
                    <h1 class="font-bold text-lg leading-tight text-zinc-900">{{ storeName }}</h1>
                    <p class="text-xs text-zinc-500 font-medium">Staging System v2.0</p>
                </div>
            </div>

            <nav class="flex-1 px-4 flex flex-col gap-1.5 mt-2">
                <Link
                    href="/"
                    class="flex items-center gap-3 px-4 py-3 rounded-xl font-medium transition"
                    :class="
                        activeNav === 'cashier'
                            ? 'bg-zinc-100 text-brand-dark font-semibold'
                            : 'text-zinc-500 hover:text-brand-dark hover:bg-zinc-50'
                    "
                >
                    <i
                        class="text-xl"
                        :class="activeNav === 'cashier' ? 'ph-fill ph-squares-four' : 'ph ph-squares-four'"
                    ></i>
                    <span>Kasir &amp; Dashboard</span>
                </Link>

                <Link
                    href="/staging"
                    class="flex items-center justify-between gap-3 px-4 py-3 rounded-xl font-medium transition"
                    :class="
                        activeNav === 'staging'
                            ? 'bg-zinc-100 text-brand-dark font-semibold'
                            : 'text-zinc-500 hover:text-brand-dark hover:bg-zinc-50'
                    "
                >
                    <span class="flex items-center gap-3">
                        <i
                            class="text-xl"
                            :class="activeNav === 'staging' ? 'ph-fill ph-database' : 'ph ph-database'"
                        ></i>
                        <span>Master Staging</span>
                    </span>
                    <span
                        v-if="pendingCount > 0"
                        class="rounded-full bg-amber-100 text-amber-800 border border-amber-200 px-2 py-0.5 text-[11px] font-bold tabular-nums"
                    >
                        {{ pendingCount }}
                    </span>
                </Link>
            </nav>

            <div class="p-6">
                <div class="bg-zinc-50 p-4 rounded-2xl border border-zinc-200 flex items-center gap-3">
                    <div
                        class="w-10 h-10 rounded-full bg-brand-dark text-white font-bold flex items-center justify-center text-sm shadow-sm shrink-0"
                    >
                        AK
                    </div>
                    <div class="flex-1 min-w-0">
                        <p class="text-sm font-bold text-zinc-900 truncate">Admin Kasir</p>
                        <p class="text-xs text-zinc-500 truncate flex items-center gap-1.5">
                            <span class="w-1.5 h-1.5 rounded-full bg-brand-green inline-block"></span>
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
                class="lg:hidden glass-panel border-b border-zinc-200 px-4 sm:px-6 py-3.5 flex justify-between items-center z-20 sticky top-0"
            >
                <div class="flex items-center gap-3">
                    <div
                        class="w-10 h-10 bg-brand-dark text-white rounded-xl flex items-center justify-center shadow-sm"
                    >
                        <i class="ph ph-buildings text-lg"></i>
                    </div>
                    <div>
                        <h1 class="text-base font-bold text-zinc-900 leading-tight">{{ storeName }}</h1>
                        <p class="text-xs text-zinc-500 font-medium">Kasir &amp; Staging</p>
                    </div>
                </div>

                <Link
                    href="/staging"
                    class="w-10 h-10 bg-white border border-zinc-200 rounded-full flex items-center justify-center shadow-sm relative"
                    aria-label="Master Staging"
                >
                    <i class="ph ph-database text-lg text-zinc-700"></i>
                    <span
                        v-if="pendingCount > 0"
                        class="absolute -top-1 -right-1 min-w-5 h-5 px-1 bg-brand-orange text-white text-[10px] font-bold rounded-full border-2 border-white flex items-center justify-center tabular-nums"
                    >
                        {{ pendingCount }}
                    </span>
                </Link>
            </header>

            <!-- Scrollable Content -->
            <main class="flex-1 overflow-y-auto no-scrollbar p-4 lg:p-8 pb-32 lg:pb-10">
                <div class="max-w-6xl mx-auto space-y-6">
                    <slot />
                </div>
            </main>

            <!-- Floating Bottom Navigation (Mobile Only) -->
            <nav
                class="lg:hidden absolute bottom-5 left-4 right-4 bg-brand-dark rounded-3xl px-8 py-3.5 flex justify-between items-center shadow-2xl border border-zinc-800 z-40"
            >
                <Link
                    href="/"
                    class="flex flex-col items-center gap-1 transition"
                    :class="activeNav === 'cashier' ? 'text-white' : 'text-zinc-500 hover:text-white'"
                >
                    <i
                        class="text-2xl"
                        :class="activeNav === 'cashier' ? 'ph-fill ph-house' : 'ph ph-house'"
                    ></i>
                    <span class="text-[10px] font-bold">Kasir</span>
                </Link>

                <button
                    type="button"
                    aria-label="Input barang cepat"
                    class="w-14 h-14 bg-brand-green rounded-full flex items-center justify-center shadow-lg transform -translate-y-6 border-4 border-brand-dark hover:scale-105 transition-transform text-white cursor-pointer"
                    @click="handleFabClick"
                >
                    <i class="ph ph-plus text-2xl font-bold"></i>
                </button>

                <Link
                    href="/staging"
                    class="flex flex-col items-center gap-1 transition relative"
                    :class="activeNav === 'staging' ? 'text-white' : 'text-zinc-500 hover:text-white'"
                >
                    <i
                        class="text-2xl"
                        :class="activeNav === 'staging' ? 'ph-fill ph-database' : 'ph ph-database'"
                    ></i>
                    <span class="text-[10px] font-bold">Staging</span>
                    <span
                        v-if="pendingCount > 0"
                        class="absolute -top-1 -right-2 w-4 h-4 rounded-full bg-brand-orange text-white text-[9px] font-bold flex items-center justify-center"
                    >
                        {{ pendingCount }}
                    </span>
                </Link>
            </nav>

            <!-- Custom Floating Toast Notification -->
            <div
                v-if="toastVisible"
                class="fixed top-20 lg:top-6 left-1/2 bg-zinc-900 text-white px-5 py-3.5 rounded-2xl shadow-2xl flex items-center gap-3 z-50 border border-zinc-700 toast-enter max-w-md"
            >
                <div
                    class="w-7 h-7 rounded-full flex items-center justify-center shrink-0 shadow-inner"
                    :class="toastKind === 'error' ? 'bg-red-500' : 'bg-brand-green'"
                >
                    <i
                        class="text-white text-sm"
                        :class="toastKind === 'error' ? 'ph-bold ph-warning' : 'ph-bold ph-check'"
                    ></i>
                </div>
                <div class="min-w-0 flex-1">
                    <p class="text-sm font-bold leading-tight">{{ toastTitle }}</p>
                    <p class="text-[11px] text-zinc-300 font-medium truncate">{{ toastText }}</p>
                </div>
                <button
                    type="button"
                    class="text-zinc-400 hover:text-white text-xs ml-1 cursor-pointer"
                    aria-label="Tutup notifikasi"
                    @click="toastVisible = false"
                >
                    <i class="ph ph-x text-base"></i>
                </button>
            </div>
        </div>
    </div>
</template>
