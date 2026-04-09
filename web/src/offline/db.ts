// Dexie IndexedDB setup for offline cache
// Caches: products, inventory, promotions, orders (offline queue), sync metadata

import Dexie, { type Table } from "dexie";

export interface CachedProduct {
	id: string;
	sku: string;
	barcode?: string;
	name: string;
	description?: string;
	category?: string;
	unit: string;
	base_price: number;
	cost_price: number;
	vat_rate: number;
	vat_included: boolean;
	effective_price: number;
	price_ex_vat: number;
	price_inc_vat: number;
	vat_amount: number;
	branch_price?: number;
	owner_type: string;
	is_active: boolean;
	image_url?: string;
	updated_at: string;
}

export interface CachedInventory {
	id: string;
	product_id: string;
	branch_id: string;
	quantity: number;
	updated_at: string;
}

export interface CachedPromotion {
	id: string;
	name: string;
	promotion_type: string;
	scope: string;
	discount_type: string;
	discount_value: number;
	min_quantity?: number;
	min_order_amount?: number;
	product_id?: string;
	start_date: string;
	end_date: string;
	is_active: boolean;
	updated_at: string;
}

export interface OfflineOrder {
	client_id: string; // UUID generated client-side
	branch_id: string;
	payload: string; // JSON-stringified CreateOrderRequest
	created_at: string;
	synced: boolean;
}

export interface SyncMeta {
	key: string;
	value: string;
	updated_at: string;
}

class HasuDB extends Dexie {
	products!: Table<CachedProduct, string>;
	inventory!: Table<CachedInventory, string>;
	promotions!: Table<CachedPromotion, string>;
	offlineOrders!: Table<OfflineOrder, string>;
	syncMeta!: Table<SyncMeta, string>;

	constructor() {
		super("hasu_pos");

		this.version(1).stores({
			products: "id, sku, barcode, name, category, is_active",
			inventory: "id, product_id, branch_id",
			promotions: "id, product_id, scope, is_active",
			offlineOrders: "client_id, branch_id, synced, created_at",
			syncMeta: "key",
		});
	}
}

export const db = new HasuDB();

// Helper: clear all cached data (on logout)
export async function clearOfflineData() {
	await Promise.all([
		db.products.clear(),
		db.inventory.clear(),
		db.promotions.clear(),
		db.offlineOrders.clear(),
		db.syncMeta.clear(),
	]);
}

// Helper: get last sync timestamp
export async function getLastSyncTime(): Promise<string | null> {
	const meta = await db.syncMeta.get("last_sync");
	return meta?.value ?? null;
}

// Helper: set last sync timestamp
export async function setLastSyncTime(timestamp: string) {
	await db.syncMeta.put({
		key: "last_sync",
		value: timestamp,
		updated_at: new Date().toISOString(),
	});
}
