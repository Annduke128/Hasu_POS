import type { PaymentMethod } from "../shared/types";

type Props = {
	paymentMethod: PaymentMethod;
	paymentAmount: number;
	totalAmount: number;
	changeAmount: number;
	onPaymentMethodChange: (method: PaymentMethod) => void;
	onPaymentAmountChange: (amount: number) => void;
	onSubmit: () => void;
	isSubmitting: boolean;
	disabled: boolean;
};

const formatCurrency = (value: number) => `${value.toLocaleString("vi-VN")} ₫`;

export function PaymentPanel({
	paymentMethod,
	paymentAmount,
	totalAmount,
	changeAmount,
	onPaymentMethodChange,
	onPaymentAmountChange,
	onSubmit,
	isSubmitting,
	disabled,
}: Props) {
	return (
		<div className="card pos-payment-panel">
			<div className="card__header">
				<h2 className="card__title">Thanh toán</h2>
			</div>
			<div className="form-group">
				<label className="form-label" htmlFor="payment-method">
					Phương thức
				</label>
				<select
					id="payment-method"
					className="form-input"
					value={paymentMethod}
					onChange={(event) =>
						onPaymentMethodChange(event.target.value as PaymentMethod)
					}
				>
					<option value="cash">Tiền mặt</option>
					<option value="transfer">Chuyển khoản</option>
					<option value="card">Thẻ</option>
				</select>
			</div>
			<div className="form-group">
				<label className="form-label" htmlFor="payment-amount">
					Khách đưa
				</label>
				<input
					id="payment-amount"
					className="form-input"
					type="number"
					min={0}
					value={paymentAmount}
					onChange={(event) =>
						onPaymentAmountChange(Number(event.target.value) || 0)
					}
				/>
			</div>
			<div className="pos-payment-summary">
				<div>
					<span>Tổng cần thu</span>
					<span>{formatCurrency(totalAmount)}</span>
				</div>
				<div>
					<span>Tiền thối</span>
					<span>{formatCurrency(changeAmount)}</span>
				</div>
			</div>
			<button
				type="button"
				className="btn btn--primary btn--full"
				onClick={onSubmit}
				disabled={disabled || isSubmitting}
			>
				{isSubmitting ? "Đang xử lý..." : "Thanh toán"}
			</button>
		</div>
	);
}
