import { useCallback, useEffect, useMemo, useState } from "react";
import { selectBranchId, useAuthStore } from "../app/store";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type { InventoryItem, InventoryListResponse } from "../shared/types";
import { AdjustmentHistoryDialog } from "./AdjustmentHistoryDialog";

const pageSize = 20;

const formatNumber = (value: number) => value.toLocaleString("vi-VN");

export function StockList() {
	const branchId = useAuthStore(selectBranchId);
	const [items, setItems] = useState<InventoryItem[]>([]);
	const [page, setPage] = useState(1);
	const [total, setTotal] = useState(0);
	const [searchValue, setSearchValue] = useState("");
	const [negativeOnly, setNegativeOnly] = useState(false);
	const [isLoading, setIsLoading] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);
	const [selectedProduct, setSelectedProduct] = useState<InventoryItem | null>(
		null,
	);

	const totalPages = useMemo(
		() => Math.max(Math.ceil(total / pageSize), 1),
		[total],
	);

	const fetchInventory = useCallback(async () => {
		if (!branchId) return;
		setIsLoading(true);
		setErrorMessage(null);
		try {
			const params = new URLSearchParams({
				page: String(page),
				page_size: String(pageSize),
			});
			if (searchValue.trim()) {
				params.set("search", searchValue.trim());
			}
			if (negativeOnly) {
				params.set("negative_only", "true");
			}
			const url = `${API.branch(branchId).inventory}?${params.toString()}`;
			const data = await api.get<InventoryListResponse>(url);
			setItems(data.items ?? []);
			setTotal(data.total ?? 0);
		} catch {
			setErrorMessage("Không thể tải danh sách tồn kho.");
		} finally {
			setIsLoading(false);
		}
	}, [branchId, page, searchValue, negativeOnly]);

	useEffect(() => {
		const timeout = setTimeout(() => {
			void fetchInventory();
		}, 300);
		return () => clearTimeout(timeout);
	}, [fetchInventory]);

	useEffect(() => {
		setPage(1);
	}, [searchValue, negativeOnly]);

	return (
		<div className="card">
			<h2 className="card__title" style={{ marginBottom: "1rem" }}>
				Danh sách tồn kho
			</h2>
			<div
				style={{
					display: "grid",
					gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
					gap: "1rem",
					alignItems: "end",
				}}
			>
				<div className="form-group">
					<label className="form-label" htmlFor="inventorySearch">
						Tìm theo tên hoặc SKU
					</label>
					<input
						id="inventorySearch"
						className="form-input"
						value={searchValue}
						onChange={(event) => setSearchValue(event.target.value)}
						placeholder="Nhập tên hoặc SKU"
					/>
				</div>
				<div className="form-group" style={{ marginBottom: 0 }}>
					<label className="form-label" htmlFor="negativeOnly">
						Chỉ hiện âm kho
					</label>
					<div>
						<input
							id="negativeOnly"
							type="checkbox"
							checked={negativeOnly}
							onChange={(event) => setNegativeOnly(event.target.checked)}
						/>
					</div>
				</div>
			</div>

			{errorMessage ? (
				<div className="alert alert--error" style={{ marginTop: "1rem" }}>
					{errorMessage}
				</div>
			) : null}
			{isLoading ? <div style={{ marginTop: "1rem" }}>Đang tải...</div> : null}

			<table className="data-table" style={{ marginTop: "1rem" }}>
				<thead>
					<tr>
						<th>SKU</th>
						<th>Tên SP</th>
						<th>Barcode</th>
						<th>Số lượng</th>
						<th>Cập nhật</th>
					</tr>
				</thead>
				<tbody>
					{items.map((item) => (
						<tr
							key={item.id}
							style={{ cursor: "pointer" }}
							onClick={() => setSelectedProduct(item)}
						>
							<td>{item.product_sku}</td>
							<td>{item.product_name}</td>
							<td>{item.barcode ?? "-"}</td>
							<td
								style={{
									color: item.quantity < 0 ? "#c62828" : undefined,
									fontWeight: item.quantity < 0 ? 600 : undefined,
								}}
							>
								{formatNumber(item.quantity)}
							</td>
							<td>{new Date(item.updated_at).toLocaleString("vi-VN")}</td>
						</tr>
					))}
				</tbody>
			</table>

			{items.length === 0 && !isLoading ? (
				<div style={{ marginTop: "0.75rem" }}>Không có dữ liệu tồn kho.</div>
			) : null}

			<div
				style={{
					display: "flex",
					justifyContent: "space-between",
					alignItems: "center",
					gap: "1rem",
					marginTop: "1rem",
				}}
			>
				<span>
					Trang {page} / {totalPages}
				</span>
				<div style={{ display: "flex", gap: "0.5rem" }}>
					<button
						type="button"
						className="btn btn--secondary"
						onClick={() => setPage((prev) => Math.max(prev - 1, 1))}
						disabled={page === 1}
					>
						Trước
					</button>
					<button
						type="button"
						className="btn btn--secondary"
						onClick={() => setPage((prev) => Math.min(prev + 1, totalPages))}
						disabled={page >= totalPages}
					>
						Sau
					</button>
				</div>
			</div>

			<AdjustmentHistoryDialog
				open={!!selectedProduct}
				product={selectedProduct}
				onClose={() => setSelectedProduct(null)}
			/>
		</div>
	);
}
