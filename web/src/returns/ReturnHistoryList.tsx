import { useEffect, useMemo, useState } from "react";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type { Return, ReturnListResponse } from "../shared/types";
import { ReturnDetailDialog } from "./ReturnDetailDialog";

interface ReturnHistoryListProps {
	branchId: string;
	refreshKey?: number;
}

const refundMethodLabel: Record<string, string> = {
	cash: "Tiền mặt",
	transfer: "Chuyển khoản",
	card: "Thẻ",
};

export function ReturnHistoryList({
	branchId,
	refreshKey = 0,
}: ReturnHistoryListProps) {
	const [searchValue, setSearchValue] = useState("");
	const [returns, setReturns] = useState<Return[]>([]);
	const [page, setPage] = useState(1);
	const [total, setTotal] = useState(0);
	const [isLoading, setIsLoading] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);
	const [selectedReturnId, setSelectedReturnId] = useState<string | null>(null);

	const pageSize = 20;
	const totalPages = useMemo(
		() => Math.max(Math.ceil(total / pageSize), 1),
		[total],
	);

	useEffect(() => {
		if (!branchId) return;
		let cancelled = false;
		const run = async () => {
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
				const url = `${API.branch(branchId).returns}?${params.toString()}`;
				const data = await api.get<ReturnListResponse>(url);
				if (!cancelled) {
					setReturns(data.returns ?? []);
					setTotal(data.total ?? 0);
				}
			} catch {
				if (!cancelled) {
					setErrorMessage("Không thể tải lịch sử đổi trả. Vui lòng thử lại.");
				}
			} finally {
				if (!cancelled) setIsLoading(false);
			}
		};
		const timeout = setTimeout(run, 300);
		return () => {
			cancelled = true;
			clearTimeout(timeout);
		};
	}, [branchId, page, pageSize, refreshKey, searchValue]);

	useEffect(() => {
		setPage(1);
	}, [searchValue]);

	return (
		<div className="card">
			<h2 className="card__title" style={{ marginBottom: "1rem" }}>
				Lịch sử đổi trả
			</h2>

			<div className="form-group">
				<label className="form-label" htmlFor="returnSearch">
					Tìm theo mã đổi trả hoặc mã đơn
				</label>
				<input
					id="returnSearch"
					className="form-input"
					value={searchValue}
					onChange={(event) => setSearchValue(event.target.value)}
					placeholder="Nhập mã đổi trả hoặc mã đơn"
				/>
			</div>

			{errorMessage ? (
				<div className="alert alert--error">{errorMessage}</div>
			) : null}
			{isLoading ? <div>Đang tải dữ liệu...</div> : null}

			<table className="data-table" style={{ marginTop: "0.75rem" }}>
				<thead>
					<tr>
						<th>Mã đổi trả</th>
						<th>Mã đơn</th>
						<th>Hoàn tiền</th>
						<th>Phương thức</th>
						<th>Ngày tạo</th>
						<th></th>
					</tr>
				</thead>
				<tbody>
					{returns.map((item) => (
						<tr key={item.id}>
							<td>{item.return_number}</td>
							<td>{item.order_id}</td>
							<td>{item.refund_amount.toLocaleString("vi-VN")} ₫</td>
							<td>
								{refundMethodLabel[item.refund_method] ?? item.refund_method}
							</td>
							<td>{new Date(item.created_at).toLocaleString("vi-VN")}</td>
							<td>
								<button
									type="button"
									className="btn btn--secondary"
									onClick={() => setSelectedReturnId(item.id)}
								>
									Xem
								</button>
							</td>
						</tr>
					))}
				</tbody>
			</table>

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

			<ReturnDetailDialog
				open={!!selectedReturnId}
				returnId={selectedReturnId}
				branchId={branchId}
				onClose={() => setSelectedReturnId(null)}
			/>
		</div>
	);
}
