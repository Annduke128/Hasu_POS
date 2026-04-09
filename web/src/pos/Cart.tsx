import type { ProductWithPrice } from "../shared/types";

type CartItem = {
	product: ProductWithPrice;
	quantity: number;
};

type PromotionItem = {
	product_id: string;
	promotion_id?: string;
	promotion_name?: string;
	discount_amount?: number;
};

type Props = {
	items: CartItem[];
	promotionMap: Record<string, PromotionItem>;
	onUpdateQuantity: (productId: string, quantity: number) => void;
	onRemove: (productId: string) => void;
};

const formatCurrency = (value: number) => `${value.toLocaleString("vi-VN")} ₫`;

export function Cart({
	items,
	promotionMap,
	onUpdateQuantity,
	onRemove,
}: Props) {
	if (items.length === 0) {
		return <p className="pos-muted">Chưa có sản phẩm trong giỏ hàng.</p>;
	}

	return (
		<div className="pos-cart-items">
			{items.map((item) => {
				const promotion = promotionMap[item.product.id];
				const lineTotal =
					item.product.price_inc_vat * item.quantity -
					(promotion?.discount_amount ?? 0);
				return (
					<div key={item.product.id} className="pos-cart-item">
						<div className="pos-cart-info">
							<div className="pos-cart-title">{item.product.name}</div>
							<div className="pos-cart-meta">SKU: {item.product.sku}</div>
							{promotion?.promotion_name ? (
								<div className="pos-cart-promo">
									Ưu đãi: {promotion.promotion_name}
								</div>
							) : null}
						</div>
						<div className="pos-cart-price">
							<div>{formatCurrency(item.product.price_inc_vat)}</div>
							<div className="pos-cart-meta">Giá/đơn vị</div>
						</div>
						<div className="pos-cart-qty">
							<button
								type="button"
								className="btn btn--secondary"
								onClick={() =>
									onUpdateQuantity(item.product.id, item.quantity - 1)
								}
								disabled={item.quantity <= 1}
							>
								-
							</button>
							<input
								className="form-input pos-qty-input"
								type="number"
								min={1}
								value={item.quantity}
								onChange={(event) =>
									onUpdateQuantity(
										item.product.id,
										Number(event.target.value) || 1,
									)
								}
							/>
							<button
								type="button"
								className="btn btn--secondary"
								onClick={() =>
									onUpdateQuantity(item.product.id, item.quantity + 1)
								}
							>
								+
							</button>
						</div>
						<div className="pos-cart-total">
							<div>{formatCurrency(Math.max(lineTotal, 0))}</div>
							<div className="pos-cart-meta">Thành tiền</div>
						</div>
						<button
							type="button"
							className="btn btn--danger"
							onClick={() => onRemove(item.product.id)}
						>
							Xóa
						</button>
					</div>
				);
			})}
		</div>
	);
}
