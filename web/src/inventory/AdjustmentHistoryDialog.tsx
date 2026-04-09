import { useEffect, useMemo, useState } from "react";
import { selectBranchId, useAuthStore } from "../app/store";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type {
	AdjustmentListResponse,
	InventoryAdjustment,
	InventoryItem,
} from "../shared/types";

interface AdjustmentHistoryDialogProps {
	open: boolean;
	product: InventoryItem | null;
	onClose: () => void;
}

const pageSize = 10;

const adjustmentTypeLabel: Record<string, string> = {
	import: "Nhập kho",
	adjustment: "Điều chỉnh",
	order: "Bán hàng",
	return: "Đổi trả",
};

export function AdjustmentHistoryDialog({
	open,
	product,
	onClose,
}: AdjustmentHistoryDialogProps) {
	const branchId = useAuthStore(selectBranchId);
	const [adjustments, setAdjustments] = useState<InventoryAdjustment[]>([]);
	const [page, setPage] = useState(1);
	const [total, setTotal] = useState(0);
	const [isLoading, setIsLoading] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);

	const totalPages = useMemo(
		() => Math.max(Math.ceil(total / pageSize), 1),
		[total],
	);

	useEffect(() => {
		if (!open) {
			setAdjustments([]);
			setPage(1);
			setTotal(0);
			setErrorMessage(null);
		}
	}, [open]);

	useEffect(() => {
		if (!open || !product || !branchId) return;
		let cancelled = false;
		const run = async () => {
			setIsLoading(true);
			setErrorMessage(null);
			try {
				const params = new URLSearchParams({
					page: String(page),
					page_size: String(pageSize),
				});
				const url = `${API.branch(branchId).inventoryAdjustments(product.product_id)}?${params.toString()}`;
				const data = await api.get<AdjustmentListResponse>(url);
				if (!cancelled) {
					setAdjustments(data.adjustments ?? []);
					setTotal(data.total ?? 0);
				}
			} catch {
				if (!cancelled) {
					setErrorMessage("Không thể tải lịch sử điều chỉnh.");
				}
			} finally {
				if (!cancelled) setIsLoading(false);
			}
		};

		run();
		return () => {
			cancelled = true;
		};
	}, [branchId, open, page, product]);

	if (!open || !product) return null;

	return (
		<div
			style={{
				position: "fixed",
				inset: 0,
				background: "rgba(0, 0, 0, 0.4)",
				display: "flex",
				alignItems: "center",
				justifyContent: "center",
				zIndex: 200,
				padding: "1rem",
			}}
		>
			<div
				className="card"
				style={{
					width: "100%",
					maxWidth: "900px",
					maxHeight: "90vh",
					overflow: "auto",
				}}
			>
				<div
					style={{
						display: "flex",
						alignItems: "center",
						justifyContent: "space-between",
						marginBottom: "1rem",
					}}
				>
					<div>
						<h2 className="card__title">Lịch sử điều chỉnh</h2>
						<div style={{ color: "#6b7280" }}>
							{product.product_name} ({product.product_sku})
						</div>
					</div>
					<button
						type="button"
						className="btn btn--secondary"
						onClick={onClose}
					>
						Đóng
					</button>
				</div>

				{errorMessage ? (
					<div className="alert alert--error">{errorMessage}</div>
				) : null}
				{isLoading ? <div>Đang tải...</div> : null}

				<table className="data-table" style={{ marginTop: "0.75rem" }}>
					<thead>
						<tr>
							<th>Loại</th>
							<th>Thay đổi</th>
							<th>Trước</th>
							<th>Sau</th>
							<th>Lý do</th>
							<th>Ngày</th>
						</tr>
					</thead>
					<tbody>
						{adjustments.map((item) => (
							<tr key={item.id}>
								<td>
									{adjustmentTypeLabel[item.adjustment_type] ??
										item.adjustment_type}
								</td>
								<td>{item.quantity_change.toLocaleString("vi-VN")}</td>
								<td>{item.quantity_before.toLocaleString("vi-VN")}</td>
								<td>{item.quantity_after.toLocaleString("vi-VN")}</td>
								<td>{item.reason ?? "-"}</td>
								<td>{new Date(item.created_at).toLocaleString("vi-VN")}</td>
							</tr>
						))}
					</tbody>
				</table>

				{adjustments.length === 0 && !isLoading ? (
					<div style={{ marginTop: "0.75rem" }}>
						Chưa có lịch sử điều chỉnh.
					</div>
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
			</div>
		</div>
	);
}
