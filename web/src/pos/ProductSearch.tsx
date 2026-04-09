import type { KeyboardEvent } from "react";
import { useEffect, useMemo, useRef, useState } from "react";
import type { ProductWithPrice } from "../shared/types";

type Props = {
	products: ProductWithPrice[];
	searchValue: string;
	onSearchChange: (value: string) => void;
	onAddProduct: (product: ProductWithPrice) => void;
	onBarcodeSubmit: (barcode: string) => void;
	focusSignal: number;
	isLoading: boolean;
};

const formatCurrency = (value: number) => `${value.toLocaleString("vi-VN")} ₫`;

export function ProductSearch({
	products,
	searchValue,
	onSearchChange,
	onAddProduct,
	onBarcodeSubmit,
	focusSignal,
	isLoading,
}: Props) {
	const barcodeRef = useRef<HTMLInputElement | null>(null);
	const searchRef = useRef<HTMLInputElement | null>(null);
	const [barcodeValue, setBarcodeValue] = useState("");

	useEffect(() => {
		barcodeRef.current?.focus();
	}, [focusSignal]);

	const filteredProducts = useMemo(() => {
		const term = searchValue.trim().toLowerCase();
		if (!term) return products;
		return products.filter((product) =>
			[product.name, product.sku, product.barcode]
				.filter(Boolean)
				.some((value) => value?.toLowerCase().includes(term)),
		);
	}, [products, searchValue]);

	const handleBarcodeKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
		if (event.key !== "Enter") return;
		event.preventDefault();
		if (!barcodeValue.trim()) return;
		onBarcodeSubmit(barcodeValue.trim());
		setBarcodeValue("");
	};

	const handleSearchKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
		if (event.key !== "Enter") return;
		event.preventDefault();
		const match = filteredProducts[0];
		if (match) {
			onAddProduct(match);
			searchRef.current?.select();
		}
	};

	return (
		<div className="card pos-product-panel">
			<div className="card__header">
				<h2 className="card__title">Sản phẩm</h2>
			</div>
			<div className="form-group">
				<label className="form-label" htmlFor="barcode-input">
					Quét mã vạch
				</label>
				<input
					id="barcode-input"
					ref={barcodeRef}
					className="form-input"
					placeholder="Đưa máy quét vào đây"
					value={barcodeValue}
					onChange={(event) => setBarcodeValue(event.target.value)}
					onKeyDown={handleBarcodeKeyDown}
					autoComplete="off"
				/>
			</div>
			<div className="form-group">
				<label className="form-label" htmlFor="search-input">
					Tìm theo tên hoặc SKU
				</label>
				<input
					id="search-input"
					ref={searchRef}
					className="form-input"
					placeholder="Nhập tên hoặc SKU"
					value={searchValue}
					onChange={(event) => onSearchChange(event.target.value)}
					onKeyDown={handleSearchKeyDown}
					autoComplete="off"
				/>
			</div>
			{isLoading ? <p className="pos-muted">Đang tải sản phẩm...</p> : null}
			<div className="pos-product-list">
				{filteredProducts.length === 0 ? (
					<p className="pos-muted">Không tìm thấy sản phẩm phù hợp.</p>
				) : (
					filteredProducts.map((product) => (
						<button
							type="button"
							key={product.id}
							className="pos-product-item"
							onClick={() => onAddProduct(product)}
						>
							<div>
								<div className="pos-product-name">{product.name}</div>
								<div className="pos-product-meta">SKU: {product.sku}</div>
							</div>
							<div className="pos-product-price">
								{formatCurrency(product.price_inc_vat)}
							</div>
						</button>
					))
				)}
			</div>
		</div>
	);
}
