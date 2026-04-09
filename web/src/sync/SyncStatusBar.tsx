// Enhanced sync status bar with real sync data

import { useCallback, useEffect, useRef, useState } from "react";
import { selectBranchId, selectIsHQ, useAuthStore } from "../app/store";
import { SYNC_INTERVAL_MS } from "../shared/constants";
import type { SyncState } from "./SyncService";
import {
	countPendingOrders,
	fetchSyncStatus,
	loadLastSync,
	runFullSync,
} from "./SyncService";

const initialState: SyncState = {
	isOnline: navigator.onLine,
	isSyncing: false,
	pendingOrders: 0,
	lastSyncAt: null,
	serverPending: 0,
	serverFailed: 0,
	lastError: null,
};

function formatRelativeTime(iso: string | null): string {
	if (!iso) return "Chưa đồng bộ";
	const diff = Date.now() - new Date(iso).getTime();
	const minutes = Math.floor(diff / 60000);
	if (minutes < 1) return "Vừa xong";
	if (minutes < 60) return `${minutes} phút trước`;
	const hours = Math.floor(minutes / 60);
	if (hours < 24) return `${hours} giờ trước`;
	const days = Math.floor(hours / 24);
	return `${days} ngày trước`;
}

export function SyncStatusBar() {
	const [state, setState] = useState<SyncState>(initialState);
	const branchId = useAuthStore(selectBranchId);
	const isHQ = useAuthStore(selectIsHQ);
	const intervalRef = useRef<ReturnType<typeof setInterval> | null>(null);

	// Refresh local counts (IndexedDB)
	const refreshLocal = useCallback(async () => {
		const [pendingOrders, lastSyncAt] = await Promise.all([
			countPendingOrders(),
			loadLastSync(),
		]);
		setState((prev) => ({ ...prev, pendingOrders, lastSyncAt }));
	}, []);

	// Refresh server status
	const refreshServer = useCallback(async () => {
		if (!branchId) return;
		try {
			const status = await fetchSyncStatus(branchId);
			setState((prev) => ({
				...prev,
				serverPending: status.pending_count,
				serverFailed: status.failed_count,
				lastSyncAt: status.last_sync_at ?? prev.lastSyncAt,
			}));
		} catch {
			// Silently ignore — may be offline
		}
	}, [branchId]);

	// Run full sync
	const handleSync = useCallback(async () => {
		if (!branchId || state.isSyncing) return;
		setState((prev) => ({ ...prev, isSyncing: true, lastError: null }));
		try {
			await runFullSync(branchId);
			await refreshLocal();
			await refreshServer();
		} catch {
			setState((prev) => ({
				...prev,
				lastError: "Đồng bộ thất bại",
			}));
		} finally {
			setState((prev) => ({ ...prev, isSyncing: false }));
		}
	}, [branchId, state.isSyncing, refreshLocal, refreshServer]);

	// Online/offline listeners
	useEffect(() => {
		const goOnline = () => setState((prev) => ({ ...prev, isOnline: true }));
		const goOffline = () => setState((prev) => ({ ...prev, isOnline: false }));
		window.addEventListener("online", goOnline);
		window.addEventListener("offline", goOffline);
		return () => {
			window.removeEventListener("online", goOnline);
			window.removeEventListener("offline", goOffline);
		};
	}, []);

	// Initial load + interval
	useEffect(() => {
		refreshLocal();
		if (!isHQ && branchId) {
			refreshServer();
			intervalRef.current = setInterval(() => {
				refreshLocal();
				refreshServer();
			}, SYNC_INTERVAL_MS);
		}
		return () => {
			if (intervalRef.current) clearInterval(intervalRef.current);
		};
	}, [branchId, isHQ, refreshLocal, refreshServer]);

	// HQ users don't sync
	if (isHQ) {
		return (
			<div
				className={`sync-bar ${state.isOnline ? "sync-bar--online" : "sync-bar--offline"}`}
			>
				<span className="sync-bar__dot" />
				<span className="sync-bar__text">
					{state.isOnline ? "Online" : "Offline"}
				</span>
			</div>
		);
	}

	const totalPending = state.pendingOrders + state.serverPending;

	return (
		<div
			className={`sync-bar ${state.isOnline ? "sync-bar--online" : "sync-bar--offline"}`}
		>
			<div className="sync-bar__row">
				<span className="sync-bar__dot" />
				<span className="sync-bar__text">
					{state.isOnline ? "Online" : "Offline"}
				</span>
				{totalPending > 0 && (
					<span className="sync-bar__badge">{totalPending}</span>
				)}
			</div>

			<div className="sync-bar__row sync-bar__details">
				<span className="sync-bar__time">
					{formatRelativeTime(state.lastSyncAt)}
				</span>
				{state.serverFailed > 0 && (
					<span className="sync-bar__failed">{state.serverFailed} lỗi</span>
				)}
			</div>

			{state.lastError && (
				<div className="sync-bar__error">{state.lastError}</div>
			)}

			<button
				type="button"
				className="sync-bar__btn"
				onClick={handleSync}
				disabled={state.isSyncing || !state.isOnline}
				title="Đồng bộ ngay"
			>
				{state.isSyncing ? "Đang đồng bộ..." : "Đồng bộ"}
			</button>
		</div>
	);
}
