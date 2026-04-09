import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { api } from "../shared/api";
import { API, ROUTES } from "../shared/constants";
import type { ConsolidatedReportResponse, SKUConflict } from "../shared/types";

type NegativeStockResponse = { items: unknown[]; total: number };

const formatCurrency = (value: number) => `${value.toLocaleString("vi-VN")} ₫`;

const toISODate = (value: Date) => value.toISOString().slice(0, 10);

const addDays = (value: Date, days: number) => {
	const copy = new Date(value);
	copy.setDate(copy.getDate() + days);
	return copy;
};

export function HQDashboard() {
	const today = new Date();
	const dateFrom = toISODate(addDays(today, -6));
	const dateTo = toISODate(today);

	const [report, setReport] = useState<ConsolidatedReportResponse | null>(null);
	const [negativeStockTotal, setNegativeStockTotal] = useState(0);
	const [pendingConflictsTotal, setPendingConflictsTotal] = useState(0);
	const [isLoading, setIsLoading] = useState(true);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);

	useEffect(() => {
		let isMounted = true;
		const loadDashboard = async () => {
			setIsLoading(true);
			setErrorMessage(null);
			try {
				const consolidatedUrl = `${API.hq.reportsConsolidated}?${new URLSearchParams(
					{
						date_from: dateFrom,
						date_to: dateTo,
					},
				).toString()}`;
				const [consolidated, negativeStock, conflicts] = await Promise.all([
					api.get<ConsolidatedReportResponse>(consolidatedUrl),
					api.get<NegativeStockResponse>(API.hq.reportsNegativeStock),
					api.get<SKUConflict[]>(API.hq.conflictsPending),
				]);
				if (!isMounted) return;
				setReport(consolidated);
				setNegativeStockTotal(
					negativeStock.total ?? negativeStock.items.length,
				);
				setPendingConflictsTotal(conflicts.length);
			} catch (error) {
				if (!isMounted) return;
				setErrorMessage(
					error instanceof Error
						? error.message
						: "Không thể tải dữ liệu dashboard",
				);
			} finally {
				if (isMounted) setIsLoading(false);
			}
		};
		loadDashboard();
		return () => {
			isMounted = false;
		};
	}, [dateFrom, dateTo]);

	const summary = report?.total;

	return (
		<div style={{ display: "flex", flexDirection: "column", gap: "1.5rem" }}>
			<div className="page-header">
				<div>
					<h1 className="page-header__title">HQ Dashboard</h1>
					<p style={{ color: "var(--color-text-muted)" }}>
						Tổng quan 7 ngày gần nhất ({dateFrom} → {dateTo})
					</p>
				</div>
				<Link className="btn btn--secondary" to={ROUTES.hq.reports}>
					Xem báo cáo
				</Link>
			</div>

			{errorMessage && <div className="alert alert--error">{errorMessage}</div>}

			<div
				style={{
					display: "grid",
					gap: "1rem",
					gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
				}}
			>
				<div className="card">
					<h3 className="card__title">Tổng doanh thu</h3>
					<p style={{ fontSize: "1.5rem", fontWeight: 700 }}>
						{formatCurrency(summary?.gross_sales ?? 0)}
					</p>
				</div>
				<div className="card">
					<h3 className="card__title">Số đơn hàng</h3>
					<p style={{ fontSize: "1.5rem", fontWeight: 700 }}>
						{summary?.order_count ?? 0}
					</p>
				</div>
				<div className="card">
					<h3 className="card__title">Số đổi trả</h3>
					<p style={{ fontSize: "1.5rem", fontWeight: 700 }}>
						{summary?.return_count ?? 0}
					</p>
				</div>
				<div className="card">
					<h3 className="card__title">Doanh thu thuần</h3>
					<p style={{ fontSize: "1.5rem", fontWeight: 700 }}>
						{formatCurrency(summary?.revenue ?? 0)}
					</p>
				</div>
			</div>

			<div
				style={{
					display: "grid",
					gap: "1rem",
					gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
				}}
			>
				<div className="card">
					<h3 className="card__title">Cảnh báo tồn kho âm</h3>
					<p style={{ fontSize: "1.5rem", fontWeight: 700 }}>
						{negativeStockTotal}
					</p>
					<Link className="btn btn--secondary" to={ROUTES.hq.reports}>
						Xem tồn kho âm
					</Link>
				</div>
				<div className="card">
					<h3 className="card__title">Xung đột SKU đang chờ</h3>
					<p style={{ fontSize: "1.5rem", fontWeight: 700 }}>
						{pendingConflictsTotal}
					</p>
					<Link className="btn btn--secondary" to={ROUTES.hq.conflicts}>
						Xử lý xung đột
					</Link>
				</div>
			</div>

			<div
				className="card"
				style={{ display: "flex", gap: "0.75rem", flexWrap: "wrap" }}
			>
				<Link className="btn btn--primary" to={ROUTES.hq.products}>
					Quản lý sản phẩm HQ
				</Link>
				<Link className="btn btn--primary" to={ROUTES.hq.promotions}>
					Khuyến mãi HQ
				</Link>
				<Link className="btn btn--primary" to={ROUTES.hq.export}>
					Xuất CSV
				</Link>
			</div>

			{isLoading && <div className="alert">Đang tải dữ liệu...</div>}
		</div>
	);
}
