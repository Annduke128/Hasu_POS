import { useState } from "react";
import { API, JWT_STORAGE_KEY } from "../shared/constants";

type ExportItem = {
	label: string;
	url: string;
	filename: string;
};

const exportsList: ExportItem[] = [
	{ label: "Đơn hàng", url: API.export.orders, filename: "don_hang.csv" },
	{ label: "Đổi trả", url: API.export.returns, filename: "doi_tra.csv" },
	{ label: "Tồn kho", url: API.export.inventory, filename: "ton_kho.csv" },
	{ label: "Sản phẩm", url: API.export.products, filename: "san_pham.csv" },
	{
		label: "Khuyến mãi",
		url: API.export.promotions,
		filename: "khuyen_mai.csv",
	},
	{
		label: "Tồn kho âm",
		url: API.export.negativeStock,
		filename: "ton_kho_am.csv",
	},
];

export function HQExport() {
	const [apiKey, setApiKey] = useState("");
	const [errorMessage, setErrorMessage] = useState<string | null>(null);
	const [isDownloading, setIsDownloading] = useState(false);

	const downloadCSV = async (url: string, filename: string) => {
		setErrorMessage(null);
		setIsDownloading(true);
		try {
			const token = localStorage.getItem(JWT_STORAGE_KEY);
			const res = await fetch(url, {
				headers: {
					...(token ? { Authorization: `Bearer ${token}` } : {}),
					...(apiKey ? { "X-API-Key": apiKey } : {}),
				},
			});
			if (!res.ok) {
				throw new Error(`HTTP ${res.status}`);
			}
			const blob = await res.blob();
			const link = document.createElement("a");
			link.href = URL.createObjectURL(blob);
			link.download = filename;
			link.click();
			URL.revokeObjectURL(link.href);
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không thể tải CSV",
			);
		} finally {
			setIsDownloading(false);
		}
	};

	return (
		<div style={{ display: "flex", flexDirection: "column", gap: "1.5rem" }}>
			<div className="page-header">
				<h1 className="page-header__title">Xuất dữ liệu CSV</h1>
			</div>

			<div
				className="card"
				style={{ display: "flex", flexDirection: "column", gap: "1rem" }}
			>
				<h2 className="card__title">API Key (nếu cần)</h2>
				<input
					className="form-input"
					value={apiKey}
					onChange={(event) => setApiKey(event.target.value)}
					placeholder="Nhập X-API-Key"
				/>
				<p style={{ color: "var(--color-text-muted)" }}>
					Nếu backend yêu cầu API key cho export, vui lòng nhập tại đây.
				</p>
			</div>

			{errorMessage && <div className="alert alert--error">{errorMessage}</div>}
			{isDownloading && <div className="alert">Đang tải file...</div>}

			<div className="card" style={{ display: "grid", gap: "0.75rem" }}>
				{exportsList.map((item) => (
					<button
						type="button"
						key={item.url}
						className="btn btn--secondary"
						onClick={() => downloadCSV(item.url, item.filename)}
						disabled={isDownloading}
					>
						Tải {item.label}
					</button>
				))}
			</div>
		</div>
	);
}
