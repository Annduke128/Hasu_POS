import { useEffect, useMemo, useState } from "react";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type {
	ConsolidatedReportResponse,
	NegativeStockItem,
	SalesReportResponse,
	SalesSummary,
} from "../shared/types";

type NegativeStockResponse = { items: NegativeStockItem[]; total: number };

const formatCurrency = (value: number) => `${value.toLocaleString("vi-VN")} ₫`;

const toISODate = (value: Date) => value.toISOString().slice(0, 10);

const addDays = (value: Date, days: number) => {
	const copy = new Date(value);
	copy.setDate(copy.getDate() + days);
	return copy;
};

const summaryRow = (summary: SalesSummary | undefined) => [
	{ label: "Số đơn hàng", value: summary?.order_count ?? 0 },
	{ label: "Số đổi trả", value: summary?.return_count ?? 0 },
	{ label: "Tổng doanh thu", value: formatCurrency(summary?.gross_sales ?? 0) },
	{ label: "Doanh thu thuần", value: formatCurrency(summary?.revenue ?? 0) },
];

export function HQReports() {
	const today = new Date();
	const defaultFrom = toISODate(addDays(today, -6));
	const defaultTo = toISODate(today);

	const [activeTab, setActiveTab] = useState<
		"sales" | "consolidated" | "negative"
	>("sales");
	const [salesFrom, setSalesFrom] = useState(defaultFrom);
	const [salesTo, setSalesTo] = useState(defaultTo);
	const [salesGroupBy, setSalesGroupBy] = useState<"day" | "month">("day");
	const [salesBranch, setSalesBranch] = useState("");
	const [salesReport, setSalesReport] = useState<SalesReportResponse | null>(
		null,
	);
	const [consolidatedFrom, setConsolidatedFrom] = useState(defaultFrom);
	const [consolidatedTo, setConsolidatedTo] = useState(defaultTo);
	const [consolidatedReport, setConsolidatedReport] =
		useState<ConsolidatedReportResponse | null>(null);
	const [negativeStock, setNegativeStock] = useState<NegativeStockItem[]>([]);
	const [negativeTotal, setNegativeTotal] = useState(0);
	const [isLoading, setIsLoading] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);

	const loadSalesReport = async () => {
		setIsLoading(true);
		setErrorMessage(null);
		try {
			const params = new URLSearchParams({
				date_from: salesFrom,
				date_to: salesTo,
				group_by: salesGroupBy,
			});
			if (salesBranch.trim()) params.set("branch_id", salesBranch.trim());
			const url = `${API.hq.reportsSales}?${params.toString()}`;
			const data = await api.get<SalesReportResponse>(url);
			setSalesReport(data);
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không thể tải báo cáo",
			);
		} finally {
			setIsLoading(false);
		}
	};

	const loadConsolidated = async () => {
		setIsLoading(true);
		setErrorMessage(null);
		try {
			const params = new URLSearchParams({
				date_from: consolidatedFrom,
				date_to: consolidatedTo,
			});
			const url = `${API.hq.reportsConsolidated}?${params.toString()}`;
			const data = await api.get<ConsolidatedReportResponse>(url);
			setConsolidatedReport(data);
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không thể tải báo cáo",
			);
		} finally {
			setIsLoading(false);
		}
	};

	const loadNegativeStock = async () => {
		setIsLoading(true);
		setErrorMessage(null);
		try {
			const data = await api.get<NegativeStockResponse>(
				API.hq.reportsNegativeStock,
			);
			setNegativeStock(data.items);
			setNegativeTotal(data.total ?? data.items.length);
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không thể tải tồn kho âm",
			);
		} finally {
			setIsLoading(false);
		}
	};

	useEffect(() => {
		if (activeTab === "negative") loadNegativeStock();
	}, [activeTab]);

	const salesSummary = useMemo(
		() => summaryRow(salesReport?.summary),
		[salesReport],
	);
	const consolidatedSummary = useMemo(
		() => summaryRow(consolidatedReport?.total),
		[consolidatedReport],
	);

	return (
		<div style={{ display: "flex", flexDirection: "column", gap: "1.5rem" }}>
			<div className="page-header">
				<h1 className="page-header__title">Báo cáo HQ</h1>
			</div>

			<div style={{ display: "flex", gap: "0.5rem", flexWrap: "wrap" }}>
				<button
					type="button"
					className={`btn ${activeTab === "sales" ? "btn--primary" : "btn--secondary"}`}
					onClick={() => setActiveTab("sales")}
				>
					Báo cáo bán hàng
				</button>
				<button
					type="button"
					className={`btn ${activeTab === "consolidated" ? "btn--primary" : "btn--secondary"}`}
					onClick={() => setActiveTab("consolidated")}
				>
					Báo cáo tổng hợp
				</button>
				<button
					type="button"
					className={`btn ${activeTab === "negative" ? "btn--primary" : "btn--secondary"}`}
					onClick={() => setActiveTab("negative")}
				>
					Tồn kho âm
				</button>
			</div>

			{errorMessage && <div className="alert alert--error">{errorMessage}</div>}
			{isLoading && <div className="alert">Đang tải dữ liệu...</div>}

			{activeTab === "sales" && (
				<div
					className="card"
					style={{ display: "flex", flexDirection: "column", gap: "1rem" }}
				>
					<h2 className="card__title">Báo cáo bán hàng</h2>
					<div
						style={{
							display: "grid",
							gap: "1rem",
							gridTemplateColumns: "repeat(auto-fit, minmax(180px, 1fr))",
						}}
					>
						<div>
							<label className="form-label">Từ ngày</label>
							<input
								className="form-input"
								type="date"
								value={salesFrom}
								onChange={(event) => setSalesFrom(event.target.value)}
							/>
						</div>
						<div>
							<label className="form-label">Đến ngày</label>
							<input
								className="form-input"
								type="date"
								value={salesTo}
								onChange={(event) => setSalesTo(event.target.value)}
							/>
						</div>
						<div>
							<label className="form-label">Nhóm theo</label>
							<select
								className="form-input"
								value={salesGroupBy}
								onChange={(event) =>
									setSalesGroupBy(event.target.value as "day" | "month")
								}
							>
								<option value="day">Ngày</option>
								<option value="month">Tháng</option>
							</select>
						</div>
						<div>
							<label className="form-label">Chi nhánh (tuỳ chọn)</label>
							<input
								className="form-input"
								value={salesBranch}
								onChange={(event) => setSalesBranch(event.target.value)}
								placeholder="Nhập branch_id"
							/>
						</div>
					</div>
					<button
						type="button"
						className="btn btn--primary"
						onClick={loadSalesReport}
					>
						Tải báo cáo
					</button>

					<div
						style={{
							display: "grid",
							gap: "1rem",
							gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))",
						}}
					>
						{salesSummary.map((item) => (
							<div key={item.label} className="card">
								<h3 className="card__title">{item.label}</h3>
								<p style={{ fontSize: "1.25rem", fontWeight: 700 }}>
									{item.value}
								</p>
							</div>
						))}
					</div>

					<table className="data-table">
						<thead>
							<tr>
								<th>Thời gian</th>
								<th>Đơn hàng</th>
								<th>Đổi trả</th>
								<th>Doanh thu</th>
								<th>Doanh thu thuần</th>
								<th>Doanh thu thực</th>
							</tr>
						</thead>
						<tbody>
							{salesReport?.breakdown?.length ? (
								salesReport.breakdown.map((row) => (
									<tr key={row.period}>
										<td>{row.period}</td>
										<td>{row.order_count}</td>
										<td>{row.return_count}</td>
										<td>{formatCurrency(row.gross_sales)}</td>
										<td>{formatCurrency(row.net_sales)}</td>
										<td>{formatCurrency(row.revenue)}</td>
									</tr>
								))
							) : (
								<tr>
									<td colSpan={6}>Chưa có dữ liệu</td>
								</tr>
							)}
						</tbody>
					</table>
				</div>
			)}

			{activeTab === "consolidated" && (
				<div
					className="card"
					style={{ display: "flex", flexDirection: "column", gap: "1rem" }}
				>
					<h2 className="card__title">Báo cáo tổng hợp</h2>
					<div
						style={{
							display: "grid",
							gap: "1rem",
							gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))",
						}}
					>
						<div>
							<label className="form-label">Từ ngày</label>
							<input
								className="form-input"
								type="date"
								value={consolidatedFrom}
								onChange={(event) => setConsolidatedFrom(event.target.value)}
							/>
						</div>
						<div>
							<label className="form-label">Đến ngày</label>
							<input
								className="form-input"
								type="date"
								value={consolidatedTo}
								onChange={(event) => setConsolidatedTo(event.target.value)}
							/>
						</div>
					</div>
					<button
						type="button"
						className="btn btn--primary"
						onClick={loadConsolidated}
					>
						Tải báo cáo
					</button>

					<div
						style={{
							display: "grid",
							gap: "1rem",
							gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))",
						}}
					>
						{consolidatedSummary.map((item) => (
							<div key={item.label} className="card">
								<h3 className="card__title">{item.label}</h3>
								<p style={{ fontSize: "1.25rem", fontWeight: 700 }}>
									{item.value}
								</p>
							</div>
						))}
					</div>

					<table className="data-table">
						<thead>
							<tr>
								<th>Chi nhánh</th>
								<th>Mã CN</th>
								<th>Đơn hàng</th>
								<th>Đổi trả</th>
								<th>Doanh thu</th>
								<th>Doanh thu thuần</th>
								<th>Hoàn trả</th>
								<th>Doanh thu thực</th>
							</tr>
						</thead>
						<tbody>
							{consolidatedReport?.branches?.length ? (
								consolidatedReport.branches.map((row) => (
									<tr key={row.branch_id}>
										<td>{row.branch_name}</td>
										<td>{row.branch_code}</td>
										<td>{row.order_count}</td>
										<td>{row.return_count}</td>
										<td>{formatCurrency(row.gross_sales)}</td>
										<td>{formatCurrency(row.net_sales)}</td>
										<td>{formatCurrency(row.refunds)}</td>
										<td>{formatCurrency(row.revenue)}</td>
									</tr>
								))
							) : (
								<tr>
									<td colSpan={8}>Chưa có dữ liệu</td>
								</tr>
							)}
						</tbody>
					</table>
				</div>
			)}

			{activeTab === "negative" && (
				<div
					className="card"
					style={{ display: "flex", flexDirection: "column", gap: "1rem" }}
				>
					<h2 className="card__title">Tồn kho âm</h2>
					<p>Tổng số sản phẩm tồn kho âm: {negativeTotal}</p>
					<button
						type="button"
						className="btn btn--secondary"
						onClick={loadNegativeStock}
					>
						Tải lại dữ liệu
					</button>
					<table className="data-table">
						<thead>
							<tr>
								<th>Sản phẩm</th>
								<th>SKU</th>
								<th>Chi nhánh</th>
								<th>Mã CN</th>
								<th>Số lượng</th>
								<th>Cập nhật</th>
							</tr>
						</thead>
						<tbody>
							{negativeStock.length === 0 ? (
								<tr>
									<td colSpan={6}>Không có dữ liệu tồn kho âm</td>
								</tr>
							) : (
								negativeStock.map((item) => (
									<tr key={`${item.product_id}-${item.branch_id}`}>
										<td>{item.product_name}</td>
										<td>{item.product_sku}</td>
										<td>{item.branch_name}</td>
										<td>{item.branch_code}</td>
										<td>{item.quantity}</td>
										<td>{new Date(item.updated_at).toLocaleString("vi-VN")}</td>
									</tr>
								))
							)}
						</tbody>
					</table>
				</div>
			)}
		</div>
	);
}
