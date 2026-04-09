import { ReceiptTemplate } from "../printing";
import type { OrderWithItems } from "../shared/types";

type Props = {
	open: boolean;
	order: OrderWithItems | null;
	isUnsynced: boolean;
	onClose: () => void;
};

export function OrderSuccessDialog({
	open,
	order,
	isUnsynced,
	onClose,
}: Props) {
	if (!open || !order) return null;

	return (
		<div className="pos-dialog-backdrop" role="presentation">
			<div className="pos-dialog" role="dialog" aria-modal="true">
				<h3 className="pos-dialog-title">Thanh toán thành công</h3>
				<p className="pos-dialog-description">
					Mã đơn hàng: <strong>{order.order_number}</strong>
				</p>
				{isUnsynced ? (
					<div className="alert alert--warning">
						Đơn hàng được lưu ngoại tuyến và sẽ đồng bộ khi có mạng.
					</div>
				) : null}
				<ReceiptTemplate order={order} />
				<div className="pos-dialog-actions">
					<button
						type="button"
						className="btn btn--secondary"
						onClick={onClose}
					>
						Đóng
					</button>
					<button
						type="button"
						className="btn btn--primary"
						onClick={() => window.print()}
					>
						In hóa đơn
					</button>
				</div>
			</div>
		</div>
	);
}
