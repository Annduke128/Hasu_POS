// Sync service: push offline orders, pull fresh data, track status

import { db, getLastSyncTime, setLastSyncTime } from "../offline/db";
import { api } from "../shared/api";
import { API } from "../shared/constants";

export interface SyncState {
	isOnline: boolean;
	isSyncing: boolean;
	pendingOrders: number;
	lastSyncAt: string | null;
	serverPending: number;
	serverFailed: number;
	lastError: string | null;
}

export const initialSyncState: SyncState = {
	isOnline: navigator.onLine,
	isSyncing: false,
	pendingOrders: 0,
	lastSyncAt: null,
	serverPending: 0,
	serverFailed: 0,
	lastError: null,
};

interface SyncStatusResponse {
	branch_id: string;
	pending_count: number;
	failed_count: number;
	conflict_count: number;
	last_sync_at: string | null;
}

interface PushOperation {
	entity_type: string;
	entity_id: string;
	operation: string;
	payload: unknown;
	client_timestamp: string;
	client_id?: string;
}

interface PushRequest {
	operations: PushOperation[];
}

interface PushResultItem {
	entity_id: string;
	status: "completed" | "failed" | "conflict";
	error?: string;
	server_timestamp: string;
}

interface PushResponse {
	results: PushResultItem[];
	completed: number;
	failed: number;
	conflicts: number;
}

/** Count un-synced offline orders in IndexedDB */
export async function countPendingOrders(): Promise<number> {
	return db.offlineOrders.where("synced").equals(0).count();
}

/** Get last sync time from IndexedDB */
export async function loadLastSync(): Promise<string | null> {
	return getLastSyncTime();
}

/** Fetch server-side sync queue status */
export async function fetchSyncStatus(
	branchId: string,
): Promise<SyncStatusResponse> {
	return api.get<SyncStatusResponse>(API.branch(branchId).syncStatus);
}

/** Push all un-synced offline orders to the server */
export async function pushOfflineOrders(
	branchId: string,
): Promise<{ pushed: number; failed: number }> {
	const pending = await db.offlineOrders.where("synced").equals(0).toArray();

	if (pending.length === 0) {
		return { pushed: 0, failed: 0 };
	}

	const operations: PushOperation[] = pending.map((order) => ({
		entity_type: "order",
		entity_id: order.client_id,
		operation: "create",
		payload: JSON.parse(order.payload),
		client_timestamp: order.created_at,
		client_id: order.client_id,
	}));

	const request: PushRequest = { operations };
	const response = await api.post<PushResponse>(
		API.branch(branchId).syncPush,
		request,
	);

	// Mark completed orders as synced
	const completedIds = response.results
		.filter((r) => r.status === "completed")
		.map((r) => r.entity_id);

	for (const clientId of completedIds) {
		await db.offlineOrders.update(clientId, { synced: true });
	}

	return { pushed: response.completed, failed: response.failed };
}

/** Pull latest data from server and update local caches */
export async function pullServerData(branchId: string): Promise<void> {
	const lastSync = await getLastSyncTime();
	const params = new URLSearchParams();
	if (lastSync) {
		params.set("since", lastSync);
	}

	const url = `${API.branch(branchId).syncPull}?${params.toString()}`;

	interface PullEntity {
		entity_type: string;
		entity_id: string;
		operation: string;
		data: Record<string, unknown>;
		updated_at: string;
	}

	interface PullResponse {
		entities: PullEntity[];
		timestamp: string;
		has_more: boolean;
	}

	const response = await api.get<PullResponse>(url);

	// Update local caches based on entity type
	for (const entity of response.entities) {
		switch (entity.entity_type) {
			case "product":
				if (entity.operation === "delete") {
					await db.products.delete(entity.entity_id);
				} else {
					await db.products.put(entity.data as never);
				}
				break;
			case "inventory":
				if (entity.operation === "delete") {
					await db.inventory.delete(entity.entity_id);
				} else {
					await db.inventory.put(entity.data as never);
				}
				break;
			case "promotion":
				if (entity.operation === "delete") {
					await db.promotions.delete(entity.entity_id);
				} else {
					await db.promotions.put(entity.data as never);
				}
				break;
		}
	}

	// Update last sync timestamp
	await setLastSyncTime(response.timestamp);
}

/** Full sync cycle: push then pull */
export async function runFullSync(
	branchId: string,
): Promise<{ pushed: number; failed: number }> {
	const result = await pushOfflineOrders(branchId);
	await pullServerData(branchId);
	return result;
}
