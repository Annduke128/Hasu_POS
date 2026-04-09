import type { FormEvent } from "react";
import { useCallback, useEffect, useMemo, useState } from "react";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type { ProductListResponse, ProductWithPrice } from "../shared/types";

const formatCurrency = (value: number) => `${value.toLocaleString("vi-VN")} ₫`;

export function HQProducts() {
	const [items, setItems] = useState<ProductWithPrice[]>([]);
	const [total, setTotal] = useState(0);
	const [page, setPage] = useState(1);
	const [pageSize] = useState(20);
	const [searchInput, setSearchInput] = useState("");
	const [searchQuery, setSearchQuery] = useState("");
	const [isLoading, setIsLoading] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);

	const totalPages = Math.max(1, Math.ceil(total / pageSize));

	const fetchProducts = useCallback(
		async (targetPage: number, keyword: string) => {
			setIsLoading(true);
			setErrorMessage(null);
			try {
				const params = new URLSearchParams({
					page: String(targetPage),
					page_size: String(pageSize),
				});
				if (keyword.trim()) params.set("search", keyword.trim());
				const url = `${API.hq.products}?${params.toString()}`;
				const data = await api.get<ProductListResponse>(url);
				setItems(data.products);
				setTotal(data.total);
				setPage(data.page);
			} catch (error) {
				setErrorMessage(
					error instanceof Error ? error.message : "Không thể tải sản phẩm",
				);
			} finally {
				setIsLoading(false);
			}
		},
		[pageSize],
	);

	useEffect(() => {
		fetchProducts(page, searchQuery);
	}, [fetchProducts, page, searchQuery]);

	const handleSearchSubmit = (event: FormEvent) => {
		event.preventDefault();
		setPage(1);
		setSearchQuery(searchInput);
	};

	const handlePrev = () => setPage((prev) => Math.max(1, prev - 1));
	const handleNext = () => setPage((prev) => Math.min(totalPages, prev + 1));

	const rows = useMemo(
		() =>
			items.map((item) => ({
				...item,
				statusLabel: item.is_active ? "Đang bán" : "Ngừng bán",
				vatLabel: `${Math.round(item.vat_rate * 100)}%`,
			})),
		[items],
	);

	return (
		<div style={{ display: "flex", flexDirection: "column", gap: "1.5rem" }}>
			<div className="page-header">
				<h1 className="page-header__title">Danh sách sản phẩm HQ</h1>
			</div>

			<form onSubmit={handleSearchSubmit} className="card">
				<div style={{ display: "flex", gap: "1rem", flexWrap: "wrap" }}>
					<div style={{ flex: 1, minWidth: "220px" }}>
						<label className="form-label" htmlFor="hq-product-search">
							Tìm kiếm SKU / tên sản phẩm
						</label>
						<input
							id="hq-product-search"
							className="form-input"
							value={searchInput}
							onChange={(event) => setSearchInput(event.target.value)}
							placeholder="Nhập từ khóa..."
						/>
					</div>
					<button type="submit" className="btn btn--primary">
						Tìm kiếm
					</button>
				</div>
			</form>

			{errorMessage && <div className="alert alert--error">{errorMessage}</div>}
			{isLoading && <div className="alert">Đang tải dữ liệu...</div>}

			<table className="data-table">
				<thead>
					<tr>
						<th>SKU</th>
						<th>Tên SP</th>
						<th>Danh mục</th>
						<th>Giá gốc</th>
						<th>Giá bán</th>
						<th>VAT</th>
						<th>Trạng thái</th>
					</tr>
				</thead>
				<tbody>
					{rows.length === 0 && (
						<tr>
							<td colSpan={7}>Không có sản phẩm</td>
						</tr>
					)}
					{rows.map((item) => (
						<tr key={item.id}>
							<td>{item.sku}</td>
							<td>{item.name}</td>
							<td>{item.category || "-"}</td>
							<td>{formatCurrency(item.base_price)}</td>
							<td>{formatCurrency(item.effective_price)}</td>
							<td>{item.vatLabel}</td>
							<td>{item.statusLabel}</td>
						</tr>
					))}
				</tbody>
			</table>

			<div
				style={{
					display: "flex",
					justifyContent: "space-between",
					alignItems: "center",
					gap: "1rem",
				}}
			>
				<span>
					Trang {page}/{totalPages} — Tổng {total} sản phẩm
				</span>
				<div style={{ display: "flex", gap: "0.5rem" }}>
					<button
						type="button"
						className="btn btn--secondary"
						onClick={handlePrev}
						disabled={page <= 1}
					>
						Trang trước
					</button>
					<button
						type="button"
						className="btn btn--secondary"
						onClick={handleNext}
						disabled={page >= totalPages}
					>
						Trang sau
					</button>
				</div>
			</div>
		</div>
	);
}
