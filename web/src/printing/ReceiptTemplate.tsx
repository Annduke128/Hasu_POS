import type { OrderWithItems } from "../shared/types";

type Props = {
	order: OrderWithItems;
};

const formatCurrency = (value: number) => `${value.toLocaleString("vi-VN")} ₫`;

export function ReceiptTemplate({ order }: Props) {
	const createdAt = new Date(order.created_at).toLocaleString("vi-VN");
	return (
		<div className="receipt">
			<div className="receipt__header">
				<div className="receipt__title">HASU POS</div>
				<div className="receipt__meta">Hóa đơn bán hàng</div>
				<div className="receipt__meta">Mã đơn: {order.order_number}</div>
				<div className="receipt__meta">Thời gian: {createdAt}</div>
			</div>
			<div className="receipt__items">
				{order.items.map((item) => (
					<div key={item.id} className="receipt__item">
						<div>
							<div>{item.product_name}</div>
							<div className="receipt__meta">
								{item.quantity} x {formatCurrency(item.unit_price)}
							</div>
							{item.promotion_name ? (
								<div className="receipt__meta">
									Ưu đãi: {item.promotion_name}
								</div>
							) : null}
						</div>
						<div>{formatCurrency(item.line_total)}</div>
					</div>
				))}
			</div>
			<div className="receipt__totals">
				<div className="receipt__total-row">
					<span>Tạm tính</span>
					<span>{formatCurrency(order.subtotal)}</span>
				</div>
				<div className="receipt__total-row">
					<span>Giảm giá</span>
					<span>-{formatCurrency(order.discount_amount)}</span>
				</div>
				<div className="receipt__total-row">
					<span>VAT</span>
					<span>{formatCurrency(order.vat_amount)}</span>
				</div>
				<div className="receipt__total-row receipt__total-row--grand">
					<span>Tổng cộng</span>
					<span>{formatCurrency(order.total_amount)}</span>
				</div>
				<div className="receipt__total-row">
					<span>Khách đưa</span>
					<span>{formatCurrency(order.payment_amount)}</span>
				</div>
				<div className="receipt__total-row">
					<span>Tiền thối</span>
					<span>{formatCurrency(order.change_amount)}</span>
				</div>
			</div>
		</div>
	);
}
