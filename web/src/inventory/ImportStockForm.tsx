import type { FormEvent } from "react";
import { useCallback, useEffect, useMemo, useState } from "react";
import { selectBranchId, useAuthStore } from "../app/store";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type {
	ImportStockItem,
	ImportStockRequest,
	InventoryItem,
	InventoryListResponse,
} from "../shared/types";

interface ImportRow {
	id: string;
	search: string;
	product: InventoryItem | null;
	quantity: number;
}

const pageSize = 10;

const createRow = (): ImportRow => ({
	id: crypto.randomUUID(),
	search: "",
	product: null,
	quantity: 0,
});

export function ImportStockForm() {
	const branchId = useAuthStore(selectBranchId);
	const [rows, setRows] = useState<ImportRow[]>([createRow()]);
	const [options, setOptions] = useState<InventoryItem[]>([]);
	const [isLoading, setIsLoading] = useState(false);
	const [isSubmitting, setIsSubmitting] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);
	const [successMessage, setSuccessMessage] = useState<string | null>(null);

	const canSubmit = useMemo(
		() => rows.some((row) => row.product && row.quantity > 0) && !isSubmitting,
		[rows, isSubmitting],
	);

	const fetchOptions = useCallback(
		async (search: string) => {
			if (!branchId || !search.trim()) return;
			setIsLoading(true);
			try {
				const params = new URLSearchParams({
					page: "1",
					page_size: String(pageSize),
					search: search.trim(),
				});
				const url = `${API.branch(branchId).inventory}?${params.toString()}`;
				const data = await api.get<InventoryListResponse>(url);
				setOptions(data.items ?? []);
			} catch {
				setErrorMessage("Không thể tải danh sách sản phẩm.");
			} finally {
				setIsLoading(false);
			}
		},
		[branchId],
	);

	useEffect(() => {
		const activeSearch = rows.find((row) => row.search.trim())?.search;
		if (!activeSearch) return;
		const timeout = setTimeout(() => {
			void fetchOptions(activeSearch);
		}, 300);
		return () => clearTimeout(timeout);
	}, [fetchOptions, rows]);

	const handleRowSearch = (rowId: string, value: string) => {
		setRows((prev) =>
			prev.map((row) =>
				row.id === rowId ? { ...row, search: value, product: null } : row,
			),
		);
	};

	const handleSelectProduct = (
		rowId: string,
		product: InventoryItem | null,
	) => {
		setRows((prev) =>
			prev.map((row) =>
				row.id === rowId ? { ...row, product, search: "" } : row,
			),
		);
	};

	const handleQuantityChange = (rowId: string, value: number) => {
		setRows((prev) =>
			prev.map((row) => (row.id === rowId ? { ...row, quantity: value } : row)),
		);
	};

	const addRow = () => {
		setRows((prev) => [...prev, createRow()]);
	};

	const removeRow = (rowId: string) => {
		setRows((prev) => prev.filter((row) => row.id !== rowId));
	};

	const handleSubmit = async (event: FormEvent) => {
		event.preventDefault();
		if (!branchId) return;
		setIsSubmitting(true);
		setErrorMessage(null);
		setSuccessMessage(null);

		const items: ImportStockItem[] = rows
			.filter((row) => row.product && row.quantity > 0)
			.map((row) => ({
				product_id: row.product?.product_id ?? "",
				quantity: row.quantity,
			}));

		const payload: ImportStockRequest = { items };

		try {
			const url = API.branch(branchId).inventoryImport;
			const result = await api.post<InventoryItem[]>(url, payload);
			setRows([createRow()]);
			setSuccessMessage(`Nhập kho thành công ${result.length} sản phẩm.`);
		} catch {
			setErrorMessage("Không thể nhập kho. Vui lòng thử lại.");
		} finally {
			setIsSubmitting(false);
		}
	};

	return (
		<div className="card">
			<h2 className="card__title" style={{ marginBottom: "1rem" }}>
				Nhập kho
			</h2>
			{errorMessage ? (
				<div className="alert alert--error">{errorMessage}</div>
			) : null}
			{successMessage ? (
				<div className="alert alert--success">{successMessage}</div>
			) : null}

			<form onSubmit={handleSubmit}>
				<div style={{ display: "grid", gap: "1rem" }}>
					{rows.map((row, index) => (
						<div
							key={row.id}
							style={{
								display: "grid",
								gridTemplateColumns: "2fr 1fr auto",
								gap: "0.75rem",
								alignItems: "end",
							}}
						>
							<div className="form-group">
								<label
									className="form-label"
									htmlFor={`import-search-${row.id}`}
								>
									Sản phẩm {index + 1}
								</label>
								{row.product ? (
									<div className="form-input" style={{ paddingTop: "0.45rem" }}>
										{row.product.product_name} ({row.product.product_sku})
									</div>
								) : (
									<input
										id={`import-search-${row.id}`}
										className="form-input"
										value={row.search}
										onChange={(event) =>
											handleRowSearch(row.id, event.target.value)
										}
										placeholder="Tìm theo tên hoặc SKU"
									/>
								)}
								{row.search.trim() && options.length > 0 ? (
									<div
										style={{
											border: "1px solid #e5e7eb",
											borderRadius: "8px",
											padding: "0.5rem",
											marginTop: "0.5rem",
											background: "#fff",
											display: "grid",
											gap: "0.35rem",
										}}
									>
										{options.map((option) => (
											<button
												key={option.id}
												type="button"
												className="btn btn--secondary"
												onClick={() => handleSelectProduct(row.id, option)}
											>
												{option.product_name} ({option.product_sku})
											</button>
										))}
									</div>
								) : null}
							</div>
							<div className="form-group">
								<label className="form-label" htmlFor={`import-qty-${row.id}`}>
									Số lượng
								</label>
								<input
									id={`import-qty-${row.id}`}
									type="number"
									className="form-input"
									value={row.quantity}
									min={0}
									onChange={(event) =>
										handleQuantityChange(row.id, Number(event.target.value))
									}
								/>
							</div>
							<div style={{ display: "flex", gap: "0.5rem" }}>
								{row.product ? (
									<button
										type="button"
										className="btn btn--secondary"
										onClick={() => handleSelectProduct(row.id, null)}
									>
										Đổi sản phẩm
									</button>
								) : null}
								<button
									type="button"
									className="btn btn--secondary"
									onClick={() => removeRow(row.id)}
									disabled={rows.length === 1}
								>
									Xóa
								</button>
							</div>
						</div>
					))}
				</div>

				<div style={{ display: "flex", gap: "0.75rem", marginTop: "1rem" }}>
					<button type="button" className="btn btn--secondary" onClick={addRow}>
						Thêm dòng
					</button>
					<button
						type="submit"
						className="btn btn--primary"
						disabled={!canSubmit}
					>
						{isSubmitting ? "Đang nhập..." : "Nhập kho"}
					</button>
				</div>
			</form>
			{isLoading ? (
				<div style={{ marginTop: "0.5rem" }}>Đang tải...</div>
			) : null}
		</div>
	);
}
