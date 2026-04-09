// Full route definitions with role-based guards

import { Navigate, Route, Routes } from "react-router-dom";
import { ForgotPasswordPage, LoginPage } from "../auth";
import {
	HQConflicts,
	HQDashboard,
	HQExport,
	HQProducts,
	HQPromotions,
	HQReports,
} from "../hq";
import { InventoryPage } from "../inventory";
import { POSPage } from "../pos";
import { ReturnsPage } from "../returns";
import { ROUTES } from "../shared/constants";
import { RedirectIfAuth, RequireAuth, RequireRole } from "./AuthGuard";
import { AppLayout, PlaceholderPage } from "./Layout";

export function AppRouter() {
	return (
		<Routes>
			{/* Public routes */}
			<Route element={<RedirectIfAuth />}>
				<Route path={ROUTES.login} element={<LoginPage />} />
				<Route path={ROUTES.forgotPassword} element={<ForgotPasswordPage />} />
			</Route>

			{/* Authenticated routes */}
			<Route element={<RequireAuth />}>
				<Route element={<AppLayout />}>
					{/* Branch routes */}
					<Route element={<RequireRole role="branch" />}>
						<Route path={ROUTES.pos} element={<POSPage />} />
						<Route path={ROUTES.returns} element={<ReturnsPage />} />
						<Route path={ROUTES.admin.root}>
							<Route
								index
								element={<Navigate to={ROUTES.admin.products} replace />}
							/>
							<Route
								path="products"
								element={<PlaceholderPage title="Quản lý sản phẩm" />}
							/>
							<Route path="inventory" element={<InventoryPage />} />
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
							<Route path="dashboard" element={<HQDashboard />} />
							<Route path="products" element={<HQProducts />} />
							<Route path="conflicts" element={<HQConflicts />} />
							<Route path="promotions" element={<HQPromotions />} />
							<Route path="reports" element={<HQReports />} />
							<Route path="export" element={<HQExport />} />
						</Route>
					</Route>
				</Route>
			</Route>

			{/* Fallback */}
			<Route path="*" element={<Navigate to={ROUTES.login} replace />} />
		</Routes>
	);
}
