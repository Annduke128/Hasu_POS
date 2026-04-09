import { useEffect, useState } from "react";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type { SKUConflict } from "../shared/types";

type ResolvePayload = {
	resolution: "approve" | "reject" | "force_override";
	resolved_value?: string;
};

const formatDate = (value: string) => new Date(value).toLocaleString("vi-VN");

export function HQConflicts() {
	const [items, setItems] = useState<SKUConflict[]>([]);
	const [isLoading, setIsLoading] = useState(false);
	const [selected, setSelected] = useState<SKUConflict | null>(null);
	const [resolvedValue, setResolvedValue] = useState("");
	const [errorMessage, setErrorMessage] = useState<string | null>(null);
	const [successMessage, setSuccessMessage] = useState<string | null>(null);

	const loadConflicts = async () => {
		setIsLoading(true);
		setErrorMessage(null);
		try {
			const data = await api.get<SKUConflict[]>(API.hq.conflictsPending);
			setItems(data);
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không thể tải xung đột",
			);
		} finally {
			setIsLoading(false);
		}
	};

	useEffect(() => {
		loadConflicts();
	}, []);

	const handleSelect = (conflict: SKUConflict) => {
		setSelected(conflict);
		setResolvedValue(conflict.branch_value);
		setSuccessMessage(null);
	};

	const handleResolve = async (payload: ResolvePayload) => {
		if (!selected) return;
		setErrorMessage(null);
		setSuccessMessage(null);
		try {
			await api.post<SKUConflict>(API.hq.conflictResolve(selected.id), payload);
			setSuccessMessage("Đã xử lý xung đột thành công.");
			setSelected(null);
			await loadConflicts();
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không thể xử lý xung đột",
			);
		}
	};

	return (
		<div style={{ display: "flex", flexDirection: "column", gap: "1.5rem" }}>
			<div className="page-header">
				<h1 className="page-header__title">Xung đột SKU</h1>
			</div>

			{errorMessage && <div className="alert alert--error">{errorMessage}</div>}
			{successMessage && (
				<div className="alert alert--success">{successMessage}</div>
			)}
			{isLoading && <div className="alert">Đang tải dữ liệu...</div>}

			<table className="data-table">
				<thead>
					<tr>
						<th>Sản phẩm</th>
						<th>Chi nhánh</th>
						<th>Trường</th>
						<th>Giá trị HQ</th>
						<th>Giá trị CN</th>
						<th>Ngày</th>
						<th>Thao tác</th>
					</tr>
				</thead>
				<tbody>
					{items.length === 0 && (
						<tr>
							<td colSpan={7}>Không có xung đột chờ xử lý</td>
						</tr>
					)}
					{items.map((item) => (
						<tr key={item.id}>
							<td>{item.product_id}</td>
							<td>{item.branch_id}</td>
							<td>{item.field_name}</td>
							<td>{item.hq_value}</td>
							<td>{item.branch_value}</td>
							<td>{formatDate(item.created_at)}</td>
							<td>
								<button
									type="button"
									className="btn btn--secondary"
									onClick={() => handleSelect(item)}
								>
									Xử lý
								</button>
							</td>
						</tr>
					))}
				</tbody>
			</table>

			{selected && (
				<div
					className="card"
					style={{ display: "flex", flexDirection: "column", gap: "1rem" }}
				>
					<h3 className="card__title">Chi tiết xung đột</h3>
					<div>
						<p>
							<strong>Sản phẩm:</strong> {selected.product_id}
						</p>
						<p>
							<strong>Chi nhánh:</strong> {selected.branch_id}
						</p>
						<p>
							<strong>Trường:</strong> {selected.field_name}
						</p>
						<p>
							<strong>Giá trị HQ:</strong> {selected.hq_value}
						</p>
						<p>
							<strong>Giá trị CN:</strong> {selected.branch_value}
						</p>
					</div>
					<div>
						<label className="form-label" htmlFor="resolve-value">
							Giá trị ghi đè (force override)
						</label>
						<input
							id="resolve-value"
							className="form-input"
							value={resolvedValue}
							onChange={(event) => setResolvedValue(event.target.value)}
						/>
					</div>
					<div style={{ display: "flex", gap: "0.5rem", flexWrap: "wrap" }}>
						<button
							type="button"
							className="btn btn--success"
							onClick={() => handleResolve({ resolution: "approve" })}
						>
							Duyệt giá trị CN
						</button>
						<button
							type="button"
							className="btn btn--secondary"
							onClick={() => handleResolve({ resolution: "reject" })}
						>
							Giữ giá trị HQ
						</button>
						<button
							type="button"
							className="btn btn--danger"
							onClick={() =>
								handleResolve({
									resolution: "force_override",
									resolved_value: resolvedValue || selected.hq_value,
								})
							}
						>
							Ghi đè giá trị
						</button>
						<button
							type="button"
							className="btn btn--secondary"
							onClick={() => setSelected(null)}
						>
							Đóng
						</button>
					</div>
				</div>
			)}
		</div>
	);
}
