import { useMemo, useState } from "react";
import { useAuthStore } from "../app/store";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type {
	CreateReturnItemRequest,
	CreateReturnRequest,
	OrderWithItems,
	PaymentMethod,
	ReturnWithItems,
} from "../shared/types";
import { OrderLookup } from "./OrderLookup";
import { ReturnHistoryList } from "./ReturnHistoryList";
import { ReturnItemSelector } from "./ReturnItemSelector";

const formatCurrency = (value: number) => `${value.toLocaleString("vi-VN")} ₫`;

const refundMethodLabel: Record<PaymentMethod, string> = {
	cash: "Tiền mặt",
	transfer: "Chuyển khoản",
	card: "Thẻ",
};

type TabKey = "create" | "history";

export function ReturnsPage() {
	const account = useAuthStore((state) => state.account);
	const branchId = account?.branch_id ?? "";
	const [activeTab, setActiveTab] = useState<TabKey>("create");
	const [selectedOrder, setSelectedOrder] = useState<OrderWithItems | null>(
		null,
	);
	const [selectedItems, setSelectedItems] = useState<CreateReturnItemRequest[]>(
		[],
	);
	const [refundMethod, setRefundMethod] = useState<PaymentMethod>("cash");
	const [reason, setReason] = useState("");
	const [isSubmitting, setIsSubmitting] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);
	const [successReturn, setSuccessReturn] = useState<ReturnWithItems | null>(
		null,
	);
	const [historyRefreshKey, setHistoryRefreshKey] = useState(0);

	const selectedQuantity = useMemo(
		() => selectedItems.reduce((sum, item) => sum + item.quantity, 0),
		[selectedItems],
	);

	const handleOrderSelected = (order: OrderWithItems) => {
		setSelectedOrder(order);
		setSelectedItems([]);
		setReason("");
		setErrorMessage(null);
		setSuccessReturn(null);
	};

	const handleSubmit = async () => {
		if (!branchId) return;
		if (!selectedOrder) {
			setErrorMessage("Vui lòng chọn đơn hàng cần đổi trả.");
			return;
		}
		if (selectedItems.length === 0) {
			setErrorMessage("Vui lòng chọn sản phẩm cần đổi trả.");
			return;
		}

		const payload: CreateReturnRequest = {
			order_id: selectedOrder.id,
			items: selectedItems,
			refund_method: refundMethod,
			reason: reason.trim() ? reason.trim() : undefined,
		};

		setIsSubmitting(true);
		setErrorMessage(null);
		try {
			const response = await api.post<ReturnWithItems>(
				API.branch(branchId).returns,
				payload,
			);
			setSuccessReturn(response);
			setSelectedItems([]);
			setReason("");
			setHistoryRefreshKey((value) => value + 1);
		} catch (error) {
			const message =
				error instanceof Error
					? error.message
					: "Không thể tạo phiếu đổi trả. Vui lòng thử lại.";
			setErrorMessage(message);
		} finally {
			setIsSubmitting(false);
		}
	};

	return (
		<div>
			<div className="page-header">
				<h1 className="page-header__title">Đổi trả</h1>
			</div>

			<div className="card" style={{ marginBottom: "1rem" }}>
				<div style={{ display: "flex", gap: "0.5rem", flexWrap: "wrap" }}>
					<button
						type="button"
						className={`btn ${activeTab === "create" ? "btn--primary" : "btn--secondary"}`}
						onClick={() => setActiveTab("create")}
					>
						Tạo đổi trả
					</button>
					<button
						type="button"
						className={`btn ${activeTab === "history" ? "btn--primary" : "btn--secondary"}`}
						onClick={() => setActiveTab("history")}
					>
						Lịch sử đổi trả
					</button>
				</div>
			</div>

			{activeTab === "create" ? (
				<div className="card">
					<h2 className="card__title" style={{ marginBottom: "1rem" }}>
						Tạo đổi trả
					</h2>

					{errorMessage ? (
						<div className="alert alert--error">{errorMessage}</div>
					) : null}
					{successReturn ? (
						<div className="alert alert--success">
							Tạo phiếu đổi trả thành công: {successReturn.return_number} - Hoàn
							tiền {formatCurrency(successReturn.refund_amount)}.
						</div>
					) : null}

					<OrderLookup branchId={branchId} onSelect={handleOrderSelected} />

					{selectedOrder ? (
						<div style={{ marginTop: "1.5rem" }}>
							<div
								style={{
									display: "flex",
									gap: "1rem",
									flexWrap: "wrap",
									marginBottom: "1rem",
								}}
							>
								<div>
									<strong>Đơn hàng:</strong> {selectedOrder.order_number}
								</div>
								<div>
									<strong>Tổng tiền:</strong>{" "}
									{formatCurrency(selectedOrder.total_amount)}
								</div>
								<div>
									<strong>Trạng thái:</strong> {selectedOrder.status}
								</div>
							</div>

							<ReturnItemSelector
								order={selectedOrder}
								selectedItems={selectedItems}
								onChange={setSelectedItems}
							/>

							<div style={{ marginTop: "1rem" }}>
								<div className="form-group">
									<label className="form-label" htmlFor="refundMethod">
										Phương thức hoàn tiền
									</label>
									<select
										id="refundMethod"
										className="form-input"
										value={refundMethod}
										onChange={(event) =>
											setRefundMethod(event.target.value as PaymentMethod)
										}
									>
										{(Object.keys(refundMethodLabel) as PaymentMethod[]).map(
											(method) => (
												<option key={method} value={method}>
													{refundMethodLabel[method]}
												</option>
											),
										)}
									</select>
								</div>

								<div className="form-group">
									<label className="form-label" htmlFor="returnReason">
										Lý do đổi trả (tuỳ chọn)
									</label>
									<textarea
										id="returnReason"
										className="form-input"
										rows={3}
										value={reason}
										onChange={(event) => setReason(event.target.value)}
										placeholder="Nhập lý do đổi trả"
									/>
								</div>

								<div
									style={{
										display: "flex",
										alignItems: "center",
										justifyContent: "space-between",
										gap: "1rem",
										flexWrap: "wrap",
									}}
								>
									<div>
										Đã chọn {selectedItems.length} sản phẩm, tổng số lượng
										{selectedQuantity}
									</div>
									<button
										type="button"
										className="btn btn--primary"
										onClick={handleSubmit}
										disabled={isSubmitting || selectedItems.length === 0}
									>
										{isSubmitting ? "Đang xử lý..." : "Tạo phiếu đổi trả"}
									</button>
								</div>
							</div>
						</div>
					) : null}
				</div>
			) : (
				<ReturnHistoryList branchId={branchId} refreshKey={historyRefreshKey} />
			)}
		</div>
	);
}
