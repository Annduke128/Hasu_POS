import { useEffect, useMemo, useState } from "react";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type {
	OrderItem,
	OrderWithItems,
	ReturnWithItems,
} from "../shared/types";

interface ReturnDetailDialogProps {
	open: boolean;
	returnId: string | null;
	branchId: string;
	onClose: () => void;
}

const refundMethodLabel: Record<string, string> = {
	cash: "Tiền mặt",
	transfer: "Chuyển khoản",
	card: "Thẻ",
};

export function ReturnDetailDialog({
	open,
	returnId,
	branchId,
	onClose,
}: ReturnDetailDialogProps) {
	const [returnData, setReturnData] = useState<ReturnWithItems | null>(null);
	const [orderData, setOrderData] = useState<OrderWithItems | null>(null);
	const [isLoading, setIsLoading] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);

	useEffect(() => {
		if (!open || !returnId || !branchId) return;
		let cancelled = false;
		const run = async () => {
			setIsLoading(true);
			setErrorMessage(null);
			try {
				const data = await api.get<ReturnWithItems>(
					API.branch(branchId).returnById(returnId),
				);
				if (cancelled) return;
				setReturnData(data);
				const order = await api.get<OrderWithItems>(
					API.branch(branchId).order(data.order_id),
				);
				if (!cancelled) {
					setOrderData(order);
				}
			} catch {
				if (!cancelled) {
					setErrorMessage("Không thể tải chi tiết đổi trả.");
				}
			} finally {
				if (!cancelled) setIsLoading(false);
			}
		};

		run();
		return () => {
			cancelled = true;
		};
	}, [branchId, open, returnId]);

	useEffect(() => {
		if (!open) {
			setReturnData(null);
			setOrderData(null);
			setErrorMessage(null);
		}
	}, [open]);

	const orderItemMap = useMemo(() => {
		const map = new Map<string, OrderItem>();
		orderData?.items.forEach((item) => map.set(item.id, item));
		return map;
	}, [orderData]);

	if (!open) return null;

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
					<h2 className="card__title">Chi tiết đổi trả</h2>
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
				{returnData ? (
					<div>
						<div
							style={{
								display: "grid",
								gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))",
								gap: "0.75rem",
								marginBottom: "1rem",
							}}
						>
							<div>
								<strong>Mã đổi trả:</strong> {returnData.return_number}
							</div>
							<div>
								<strong>Mã đơn:</strong> {returnData.order_id}
							</div>
							<div>
								<strong>Hoàn tiền:</strong>{" "}
								{returnData.refund_amount.toLocaleString("vi-VN")} ₫
							</div>
							<div>
								<strong>Phương thức:</strong>{" "}
								{refundMethodLabel[returnData.refund_method] ??
									returnData.refund_method}
							</div>
							<div>
								<strong>Ngày tạo:</strong>{" "}
								{new Date(returnData.created_at).toLocaleString("vi-VN")}
							</div>
							{returnData.reason ? (
								<div>
									<strong>Lý do:</strong> {returnData.reason}
								</div>
							) : null}
						</div>

						<table className="data-table">
							<thead>
								<tr>
									<th>Sản phẩm</th>
									<th>Số lượng trả</th>
									<th>Đơn giá</th>
									<th>Hoàn tiền</th>
								</tr>
							</thead>
							<tbody>
								{returnData.items.map((item) => {
									const orderItem = orderItemMap.get(item.order_item_id);
									const label = orderItem
										? `${orderItem.product_name} (${orderItem.product_sku})`
										: item.product_id;
									return (
										<tr key={item.id}>
											<td>{label}</td>
											<td>{item.quantity}</td>
											<td>{item.unit_price.toLocaleString("vi-VN")} ₫</td>
											<td>{item.refund_amount.toLocaleString("vi-VN")} ₫</td>
										</tr>
									);
								})}
							</tbody>
						</table>
					</div>
				) : null}
			</div>
		</div>
	);
}
