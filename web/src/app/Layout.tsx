// App shell layout with sidebar navigation

import { NavLink, Outlet, useNavigate } from "react-router-dom";
import { clearOfflineData } from "../offline/db";
import { api, clearTokens } from "../shared/api";
import { API, ROUTES } from "../shared/constants";
import { SyncStatusBar } from "../sync";
import { selectIsHQ, useAuthStore } from "./store";

interface NavItem {
	label: string;
	to: string;
	icon: string;
}

const branchNav: NavItem[] = [
	{ label: "Bán hàng", to: ROUTES.pos, icon: "🛒" },
	{ label: "Đổi trả", to: ROUTES.returns, icon: "↩️" },
	{ label: "Sản phẩm", to: ROUTES.admin.products, icon: "📦" },
	{ label: "Tồn kho", to: ROUTES.admin.inventory, icon: "📊" },
	{ label: "Khuyến mãi", to: ROUTES.admin.promotions, icon: "🏷️" },
	{ label: "Hóa đơn ĐT", to: ROUTES.einvoice, icon: "📄" },
	{ label: "Báo cáo", to: ROUTES.reports, icon: "📈" },
];

const hqNav: NavItem[] = [
	{ label: "Dashboard", to: ROUTES.hq.dashboard, icon: "📊" },
	{ label: "Sản phẩm", to: ROUTES.hq.products, icon: "📦" },
	{ label: "Xung đột SKU", to: ROUTES.hq.conflicts, icon: "⚠️" },
	{ label: "Khuyến mãi", to: ROUTES.hq.promotions, icon: "🏷️" },
	{ label: "Báo cáo", to: ROUTES.hq.reports, icon: "📈" },
	{ label: "Xuất CSV", to: ROUTES.hq.export, icon: "📥" },
];

function SidebarLink({ item }: { item: NavItem }) {
	return (
		<NavLink
			to={item.to}
			className={({ isActive }) =>
				`sidebar-link ${isActive ? "sidebar-link--active" : ""}`
			}
		>
			<span className="sidebar-link__icon">{item.icon}</span>
			<span className="sidebar-link__label">{item.label}</span>
		</NavLink>
	);
}

export function AppLayout() {
	const account = useAuthStore((s) => s.account);
	const isHQ = useAuthStore(selectIsHQ);
	const logout = useAuthStore((s) => s.logout);
	const navigate = useNavigate();

	const navItems = isHQ ? hqNav : branchNav;

	const handleLogout = async () => {
		try {
			await api.post(API.auth.logout);
		} catch {
			// Ignore logout API errors
		}
		clearTokens();
		await clearOfflineData();
		logout();
		navigate(ROUTES.login);
	};

	return (
		<div className="app-layout">
			<aside className="sidebar">
				<div className="sidebar__header">
					<h2 className="sidebar__title">Hasu POS</h2>
					<span className="sidebar__role">
						{isHQ ? "HQ" : account?.full_name}
					</span>
				</div>
				<nav className="sidebar__nav">
					{navItems.map((item) => (
						<SidebarLink key={item.to} item={item} />
					))}
				</nav>
				<div className="sidebar__footer">
					<SyncStatusBar />
					<button
						type="button"
						className="sidebar__logout"
						onClick={handleLogout}
					>
						Đăng xuất
					</button>
				</div>
			</aside>
			<main className="app-main">
				<Outlet />
			</main>
		</div>
	);
}

// Simple placeholder pages for routes not yet implemented
export function PlaceholderPage({ title }: { title: string }) {
	return (
		<div className="placeholder-page">
			<h1>{title}</h1>
			<p>Trang này đang được phát triển...</p>
		</div>
	);
}
