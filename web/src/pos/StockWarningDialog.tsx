import type { StockWarning } from "../shared/types";

type Props = {
	open: boolean;
	warnings: StockWarning[];
	onCancel: () => void;
	onConfirm: () => void;
};

const formatNumber = (value: number) => value.toLocaleString("vi-VN");

export function StockWarningDialog({
	open,
	warnings,
	onCancel,
	onConfirm,
}: Props) {
	if (!open) return null;

	return (
		<div className="pos-dialog-backdrop" role="presentation">
			<div className="pos-dialog" role="dialog" aria-modal="true">
				<h3 className="pos-dialog-title">Cảnh báo tồn kho âm</h3>
				<p className="pos-dialog-description">
					Một số sản phẩm không đủ tồn kho. Bạn có muốn tiếp tục bán âm không?
				</p>
				<div className="pos-dialog-table">
					<table className="data-table">
						<thead>
							<tr>
								<th>Sản phẩm</th>
								<th>Tồn hiện tại</th>
								<th>Yêu cầu</th>
								<th>Sau bán</th>
							</tr>
						</thead>
						<tbody>
							{warnings.map((warning) => (
								<tr key={warning.product_id}>
									<td>{warning.product_name}</td>
									<td>{formatNumber(warning.current_qty)}</td>
									<td>{formatNumber(warning.requested_qty)}</td>
									<td>{formatNumber(warning.resulting_qty)}</td>
								</tr>
							))}
						</tbody>
					</table>
				</div>
				<div className="pos-dialog-actions">
					<button
						type="button"
						className="btn btn--secondary"
						onClick={onCancel}
					>
						Hủy
					</button>
					<button type="button" className="btn btn--danger" onClick={onConfirm}>
						Bán âm
					</button>
				</div>
			</div>
		</div>
	);
}
