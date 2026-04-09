// Route guards for authentication and role-based access

import { Navigate, Outlet, useLocation } from "react-router-dom";
import { ROUTES } from "../shared/constants";
import type { Role } from "../shared/types";
import { useAuthStore } from "./store";

/** Requires authenticated user. Redirects to login if not. */
export function RequireAuth() {
	const isAuthenticated = useAuthStore((s) => s.isAuthenticated);
	const location = useLocation();

	if (!isAuthenticated) {
		return <Navigate to={ROUTES.login} state={{ from: location }} replace />;
	}

	return <Outlet />;
}

/** Requires specific role. Redirects to appropriate landing if wrong role. */
export function RequireRole({ role }: { role: Role }) {
	const userRole = useAuthStore((s) => s.account?.role);

	if (userRole !== role) {
		// Redirect HQ users to HQ dashboard, branch users to POS
		const redirect = userRole === "hq" ? ROUTES.hq.dashboard : ROUTES.pos;
		return <Navigate to={redirect} replace />;
	}

	return <Outlet />;
}

/** Redirect authenticated users away from login page */
export function RedirectIfAuth() {
	const isAuthenticated = useAuthStore((s) => s.isAuthenticated);
	const role = useAuthStore((s) => s.account?.role);

	if (isAuthenticated) {
		const redirect = role === "hq" ? ROUTES.hq.dashboard : ROUTES.pos;
		return <Navigate to={redirect} replace />;
	}

	return <Outlet />;
}
