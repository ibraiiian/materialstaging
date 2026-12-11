export interface RevenueSummary {
    today_total: number;
    today_count: number;
    week_total: number;
    month_total: number;
    pending_stage_count: number;
}

export interface TransactionRecord {
    id: number;
    staging_item_id: number | null;
    name: string;
    size: string;
    unit: string;
    category: string;
    qty: number;
    price: number;
    subtotal: number;
    created_at: string;
    updated_at: string;
}

export interface StagingSuggestion {
    id: number;
    name: string;
    size: string;
    unit: string;
    category: string;
    latest_price: number;
}

export interface StagingItemRecord {
    id: number;
    name: string;
    size: string;
    unit: string;
    normalized_name: string;
    normalized_size: string;
    normalized_unit: string;
    category: string;
    latest_price: number;
    sync_status: 'pending' | 'synced';
    last_exported_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface StagingStats {
    total_count: number;
    pending_count: number;
    synced_count: number;
}

export function formatRupiah(amount: number): string {
    return 'Rp ' + new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 }).format(Math.round(amount));
}

export function formatQty(qty: number): string {
    return new Intl.NumberFormat('id-ID', { maximumFractionDigits: 3 }).format(qty);
}

export function formatTimeWIB(iso: string): string {
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) {
        return '-';
    }
    return new Intl.DateTimeFormat('id-ID', {
        timeZone: 'Asia/Jakarta',
        day: '2-digit',
        month: 'short',
        hour: '2-digit',
        minute: '2-digit',
    }).format(d);
}

const categoryRules: Array<{ category: string; keywords: string[] }> = [
    {
        category: 'Alat Pertukangan',
        keywords: ['palu', 'gergaji', 'obeng', 'tang', 'meteran', 'bor', 'gerinda', 'cangkul', 'sendok semen'],
    },
    {
        category: 'Pipa & Fitting',
        keywords: ['pipa', 'pvc', 'rucika', 'elbow', 'knee', 'tee', 'sok', 'valve', 'kran'],
    },
    {
        category: 'Semen & Material Dasar',
        keywords: ['semen', 'pasir', 'batu', 'bata', 'hebel', 'mortar', 'gresik', 'tiga roda', 'holcim'],
    },
    {
        category: 'Besi & Baja',
        keywords: ['besi', 'baja', 'holo', 'hollow', 'kanal', 'siku', 'wiremesh', 'beton', 'cnp', 'spandek', 'bondek'],
    },
    {
        category: 'Cat & Pelapis',
        keywords: ['cat', 'dulux', 'nippon', 'avitex', 'aquaproof', 'no drop', 'vernis', 'thinner', 'kuas', 'rol'],
    },
    {
        category: 'Paku, Baut & Mur',
        keywords: ['paku', 'baut', 'mur', 'sekrup', 'skrup', 'fisher', 'dynabolt', 'angkur', 'ring'],
    },
    {
        category: 'Kelistrikan',
        keywords: ['kabel', 'saklar', 'stop kontak', 'mcb', 'lampu', 'fitting', 'pipa conduit', 'broco'],
    },
    {
        category: 'Kayu & Triplek',
        keywords: ['kayu', 'kaso', 'reng', 'balok', 'triplek', 'multiplek', 'papan', 'mdf', 'hpl'],
    },
];

export function detectCategory(name: string): string {
    const lower = name.trim().toLowerCase();
    if (!lower) {
        return 'Lain-lain';
    }
    if (lower.includes('pipa conduit')) {
        return 'Kelistrikan';
    }
    for (const rule of categoryRules) {
        if (rule.keywords.some((kw) => lower.includes(kw))) {
            return rule.category;
        }
    }
    return 'Lain-lain';
}

