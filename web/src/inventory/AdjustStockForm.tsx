import type { FormEvent } from "react";
import { useCallback, useEffect, useMemo, useState } from "react";
import { selectBranchId, useAuthStore } from "../app/store";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type {
	AdjustStockRequest,
	InventoryItem,
	InventoryListResponse,
} from "../shared/types";

const pageSize = 10;

export function AdjustStockForm() {
	const branchId = useAuthStore(selectBranchId);
	const [searchValue, setSearchValue] = useState("");
	const [items, setItems] = useState<InventoryItem[]>([]);
	const [isLoading, setIsLoading] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);
	const [selectedProduct, setSelectedProduct] = useState<InventoryItem | null>(
		null,
	);
	const [quantityChange, setQuantityChange] = useState(0);
	const [reason, setReason] = useState("");
	const [isSubmitting, setIsSubmitting] = useState(false);
	const [successMessage, setSuccessMessage] = useState<string | null>(null);

	const canSubmit = useMemo(
		() => !!selectedProduct && reason.trim().length > 0 && !isSubmitting,
		[selectedProduct, reason, isSubmitting],
	);

	const fetchProducts = useCallback(async () => {
		if (!branchId) return;
		setIsLoading(true);
		setErrorMessage(null);
		try {
			const params = new URLSearchParams({
				page: "1",
				page_size: String(pageSize),
			});
			if (searchValue.trim()) {
				params.set("search", searchValue.trim());
			}
			const url = `${API.branch(branchId).inventory}?${params.toString()}`;
			const data = await api.get<InventoryListResponse>(url);
			setItems(data.items ?? []);
		} catch {
			setErrorMessage("Không thể tải danh sách sản phẩm.");
		} finally {
			setIsLoading(false);
		}
	}, [branchId, searchValue]);

	useEffect(() => {
		const timeout = setTimeout(() => {
			void fetchProducts();
		}, 300);
		return () => clearTimeout(timeout);
	}, [fetchProducts]);

	useEffect(() => {
		setSuccessMessage(null);
	}, [selectedProduct]);

	const handleSubmit = async (event: FormEvent) => {
		event.preventDefault();
		if (!branchId || !selectedProduct) return;
		setIsSubmitting(true);
		setErrorMessage(null);
		setSuccessMessage(null);
		const payload: AdjustStockRequest = {
			quantity_change: quantityChange,
			reason: reason.trim(),
		};
		try {
			const url = API.branch(branchId).inventoryAdjust(
				selectedProduct.product_id,
			);
			const updated = await api.post<InventoryItem>(url, payload);
			setSelectedProduct(updated);
			setQuantityChange(0);
			setReason("");
			setSuccessMessage("Điều chỉnh tồn kho thành công.");
		} catch {
			setErrorMessage("Không thể điều chỉnh tồn kho. Vui lòng thử lại.");
		} finally {
			setIsSubmitting(false);
		}
	};

	return (
		<div className="card">
			<h2 className="card__title" style={{ marginBottom: "1rem" }}>
				Điều chỉnh tồn kho
			</h2>
			<div className="form-group">
				<label className="form-label" htmlFor="adjust-search">
					Tìm sản phẩm theo tên hoặc SKU
				</label>
				<input
					id="adjust-search"
					className="form-input"
					value={searchValue}
					onChange={(event) => setSearchValue(event.target.value)}
					placeholder="Nhập tên hoặc SKU"
				/>
			</div>

			{isLoading ? <div>Đang tải...</div> : null}
			{errorMessage ? (
				<div className="alert alert--error">{errorMessage}</div>
			) : null}
			{successMessage ? (
				<div className="alert alert--success">{successMessage}</div>
			) : null}

			<div style={{ display: "grid", gap: "0.5rem", marginTop: "0.5rem" }}>
				{items.map((item) => (
					<button
						key={item.id}
						type="button"
						className={`btn ${selectedProduct?.id === item.id ? "btn--primary" : "btn--secondary"}`}
						onClick={() => setSelectedProduct(item)}
					>
						{item.product_name} ({item.product_sku}) - Tồn: {item.quantity}
					</button>
				))}
			</div>

			{selectedProduct ? (
				<form onSubmit={handleSubmit} style={{ marginTop: "1rem" }}>
					<div
						style={{
							display: "grid",
							gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
							gap: "1rem",
						}}
					>
						<div className="form-group">
							<label className="form-label">Tồn hiện tại</label>
							<div className="form-input" style={{ paddingTop: "0.45rem" }}>
								{selectedProduct.quantity}
							</div>
						</div>
						<div className="form-group">
							<label className="form-label" htmlFor="quantity-change">
								Số lượng thay đổi
							</label>
							<input
								id="quantity-change"
								type="number"
								className="form-input"
								value={quantityChange}
								onChange={(event) =>
									setQuantityChange(Number(event.target.value))
								}
							/>
						</div>
						<div className="form-group" style={{ gridColumn: "1 / -1" }}>
							<label className="form-label" htmlFor="reason">
								Lý do
							</label>
							<input
								id="reason"
								className="form-input"
								value={reason}
								onChange={(event) => setReason(event.target.value)}
								placeholder="Nhập lý do điều chỉnh"
								required
							/>
						</div>
					</div>
					<button
						type="submit"
						className="btn btn--primary"
						disabled={!canSubmit}
					>
						{isSubmitting ? "Đang lưu..." : "Lưu điều chỉnh"}
					</button>
				</form>
			) : (
				<div style={{ marginTop: "1rem" }}>
					Chọn một sản phẩm để điều chỉnh tồn kho.
				</div>
			)}
		</div>
	);
}
