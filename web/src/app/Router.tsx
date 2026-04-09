// Full route definitions with role-based guards

import { Navigate, Route, Routes } from "react-router-dom";
import { ROUTES } from "../shared/constants";
import { RedirectIfAuth, RequireAuth, RequireRole } from "./AuthGuard";
import { AppLayout, PlaceholderPage } from "./Layout";

// Lazy-loaded pages will be added as tasks progress.
// For now, placeholders.

export function AppRouter() {
	return (
		<Routes>
			{/* Public routes */}
			<Route element={<RedirectIfAuth />}>
				<Route
					path={ROUTES.login}
					element={<PlaceholderPage title="Đăng nhập" />}
				/>
				<Route
					path={ROUTES.forgotPassword}
					element={<PlaceholderPage title="Quên mật khẩu" />}
				/>
			</Route>

			{/* Authenticated routes */}
			<Route element={<RequireAuth />}>
				<Route element={<AppLayout />}>
					{/* Branch routes */}
					<Route element={<RequireRole role="branch" />}>
						<Route
							path={ROUTES.pos}
							element={<PlaceholderPage title="Bán hàng (POS)" />}
						/>
						<Route
							path={ROUTES.returns}
							element={<PlaceholderPage title="Đổi trả" />}
						/>
						<Route path={ROUTES.admin.root}>
							<Route
								index
								element={<Navigate to={ROUTES.admin.products} replace />}
							/>
							<Route
								path="products"
								element={<PlaceholderPage title="Quản lý sản phẩm" />}
							/>
							<Route
								path="inventory"
								element={<PlaceholderPage title="Quản lý tồn kho" />}
							/>
							<Route
								path="promotions"
								element={<PlaceholderPage title="Khuyến mãi" />}
							/>
						</Route>
						<Route
							path={ROUTES.einvoice}
							element={<PlaceholderPage title="Hóa đơn điện tử" />}
						/>
						<Route
							path={ROUTES.reports}
							element={<PlaceholderPage title="Báo cáo" />}
						/>
					</Route>

					{/* HQ routes */}
					<Route element={<RequireRole role="hq" />}>
						<Route path={ROUTES.hq.root}>
							<Route
								index
								element={<Navigate to={ROUTES.hq.dashboard} replace />}
							/>
							<Route
								path="dashboard"
								element={<PlaceholderPage title="HQ Dashboard" />}
							/>
							<Route
								path="products"
								element={<PlaceholderPage title="HQ - Sản phẩm" />}
							/>
							<Route
								path="conflicts"
								element={<PlaceholderPage title="Xung đột SKU" />}
							/>
							<Route
								path="promotions"
								element={<PlaceholderPage title="HQ - Khuyến mãi" />}
							/>
							<Route
								path="reports"
								element={<PlaceholderPage title="HQ - Báo cáo" />}
							/>
							<Route
								path="export"
								element={<PlaceholderPage title="Xuất dữ liệu CSV" />}
							/>
						</Route>
					</Route>
				</Route>
			</Route>

			{/* Fallback */}
			<Route path="*" element={<Navigate to={ROUTES.login} replace />} />
		</Routes>
	);
}
