import { useEffect, useState } from "react";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type { Order, OrderWithItems } from "../shared/types";

interface OrderLookupProps {
	branchId: string;
	onSelect: (order: OrderWithItems) => void;
}

export function OrderLookup({ branchId, onSelect }: OrderLookupProps) {
	const [searchValue, setSearchValue] = useState("");
	const [orders, setOrders] = useState<Order[]>([]);
	const [isLoading, setIsLoading] = useState(false);
	const [selectedId, setSelectedId] = useState<string | null>(null);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);

	useEffect(() => {
		if (!branchId) return;
		if (!searchValue.trim()) {
			setOrders([]);
			return;
		}

		let cancelled = false;
		const run = async () => {
			setIsLoading(true);
			setErrorMessage(null);
			try {
				const params = new URLSearchParams({
					page: "1",
					page_size: "20",
					search: searchValue.trim(),
				});
				const url = `${API.branch(branchId).orders}?${params.toString()}`;
				const data = await api.get<{ orders: Order[] }>(url);
				if (!cancelled) {
					setOrders(data.orders ?? []);
				}
			} catch {
				if (!cancelled) {
					setErrorMessage("Không thể tìm kiếm đơn hàng. Vui lòng thử lại.");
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
	}, [branchId, searchValue]);

	const handleSelect = async (orderId: string) => {
		if (!branchId) return;
		setSelectedId(orderId);
		setErrorMessage(null);
		try {
			const order = await api.get<OrderWithItems>(
				API.branch(branchId).order(orderId),
			);
			onSelect(order);
		} catch {
			setErrorMessage("Không thể tải chi tiết đơn hàng.");
		} finally {
			setSelectedId(null);
		}
	};

	return (
		<div>
			<div className="form-group">
				<label className="form-label" htmlFor="orderSearch">
					Tìm đơn hàng theo mã
				</label>
				<input
					id="orderSearch"
					type="text"
					className="form-input"
					value={searchValue}
					onChange={(event) => setSearchValue(event.target.value)}
					placeholder="Nhập mã đơn hàng"
				/>
			</div>

			{errorMessage ? (
				<div className="alert alert--error">{errorMessage}</div>
			) : null}

			{isLoading ? <div>Đang tìm kiếm...</div> : null}

			{orders.length > 0 ? (
				<table className="data-table" style={{ marginTop: "0.75rem" }}>
					<thead>
						<tr>
							<th>Mã đơn</th>
							<th>Tổng tiền</th>
							<th>Trạng thái</th>
							<th>Thao tác</th>
						</tr>
					</thead>
					<tbody>
						{orders.map((order) => (
							<tr key={order.id}>
								<td>{order.order_number}</td>
								<td>{order.total_amount.toLocaleString("vi-VN")} ₫</td>
								<td>{order.status}</td>
								<td>
									<button
										type="button"
										className="btn btn--secondary"
										onClick={() => handleSelect(order.id)}
										disabled={selectedId === order.id}
									>
										{selectedId === order.id ? "Đang tải..." : "Chọn"}
									</button>
								</td>
							</tr>
						))}
					</tbody>
				</table>
			) : null}
		</div>
	);
}
