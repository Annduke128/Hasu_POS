import type {
	CreateReturnItemRequest,
	OrderItem,
	OrderWithItems,
} from "../shared/types";

interface ReturnItemSelectorProps {
	order: OrderWithItems;
	selectedItems: CreateReturnItemRequest[];
	onChange: (items: CreateReturnItemRequest[]) => void;
}

function getSelectedQuantity(
	items: CreateReturnItemRequest[],
	orderItemId: string,
) {
	return (
		items.find((item) => item.order_item_id === orderItemId)?.quantity ?? 0
	);
}

function buildItemLabel(item: OrderItem) {
	return `${item.product_name} (${item.product_sku})`;
}

export function ReturnItemSelector({
	order,
	selectedItems,
	onChange,
}: ReturnItemSelectorProps) {
	const toggleItem = (orderItem: OrderItem, checked: boolean) => {
		if (!checked) {
			onChange(
				selectedItems.filter((item) => item.order_item_id !== orderItem.id),
			);
			return;
		}
		const existingQty = getSelectedQuantity(selectedItems, orderItem.id);
		const newQty = existingQty > 0 ? existingQty : 1;
		onChange([
			...selectedItems.filter((item) => item.order_item_id !== orderItem.id),
			{ order_item_id: orderItem.id, quantity: newQty },
		]);
	};

	const updateQuantity = (orderItem: OrderItem, quantity: number) => {
		const safeQuantity = Math.min(Math.max(quantity, 1), orderItem.quantity);
		const updated = selectedItems.map((item) =>
			item.order_item_id === orderItem.id
				? { ...item, quantity: safeQuantity }
				: item,
		);
		onChange(updated);
	};

	return (
		<table className="data-table">
			<thead>
				<tr>
					<th>Chọn</th>
					<th>Sản phẩm</th>
					<th>Số lượng mua</th>
					<th>Số lượng trả</th>
					<th>Đơn giá</th>
					<th>Thành tiền</th>
				</tr>
			</thead>
			<tbody>
				{order.items.map((item) => {
					const selectedQty = getSelectedQuantity(selectedItems, item.id);
					const isChecked = selectedQty > 0;
					return (
						<tr key={item.id}>
							<td>
								<input
									type="checkbox"
									checked={isChecked}
									onChange={(event) => toggleItem(item, event.target.checked)}
								/>
							</td>
							<td>{buildItemLabel(item)}</td>
							<td>{item.quantity}</td>
							<td>
								<input
									type="number"
									className="form-input"
									value={selectedQty || ""}
									min={1}
									max={item.quantity}
									disabled={!isChecked}
									onChange={(event) =>
										updateQuantity(item, Number(event.target.value))
									}
									style={{ width: "90px" }}
								/>
							</td>
							<td>{item.unit_price.toLocaleString("vi-VN")} ₫</td>
							<td>{item.line_total.toLocaleString("vi-VN")} ₫</td>
						</tr>
					);
				})}
			</tbody>
		</table>
	);
}
