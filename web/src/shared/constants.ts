// API base and route constants

export const API_BASE = "/api/v1";

export const API = {
	auth: {
		login: `${API_BASE}/auth/login`,
		refresh: `${API_BASE}/auth/refresh`,
		logout: `${API_BASE}/auth/logout`,
		forgotPassword: `${API_BASE}/auth/forgot-password`,
	},
	branch: (branchId: string) => ({
		products: `${API_BASE}/branches/${branchId}/products`,
		product: (id: string) => `${API_BASE}/branches/${branchId}/products/${id}`,
		productBarcode: (barcode: string) =>
			`${API_BASE}/branches/${branchId}/products/barcode/${barcode}`,
		productPrice: (id: string) =>
			`${API_BASE}/branches/${branchId}/products/${id}/price`,
		conflicts: `${API_BASE}/branches/${branchId}/conflicts`,
		inventory: `${API_BASE}/branches/${branchId}/inventory`,
		inventoryProduct: (id: string) =>
			`${API_BASE}/branches/${branchId}/inventory/${id}`,
		inventoryAdjust: (id: string) =>
			`${API_BASE}/branches/${branchId}/inventory/${id}/adjust`,
		inventoryAdjustments: (id: string) =>
			`${API_BASE}/branches/${branchId}/inventory/${id}/adjustments`,
		inventoryImport: `${API_BASE}/branches/${branchId}/inventory/import`,
		inventoryNegative: `${API_BASE}/branches/${branchId}/inventory/negative`,
		promotions: `${API_BASE}/branches/${branchId}/promotions`,
		orders: `${API_BASE}/branches/${branchId}/orders`,
		order: (id: string) => `${API_BASE}/branches/${branchId}/orders/${id}`,
		returns: `${API_BASE}/branches/${branchId}/returns`,
		returnById: (id: string) =>
			`${API_BASE}/branches/${branchId}/returns/${id}`,
		reportsSales: `${API_BASE}/branches/${branchId}/reports/sales`,
		reportsNegativeStock: `${API_BASE}/branches/${branchId}/reports/negative-stock`,
		einvoice: `${API_BASE}/branches/${branchId}/einvoice`,
		einvoiceById: (id: string) =>
			`${API_BASE}/branches/${branchId}/einvoice/${id}`,
		syncPush: `${API_BASE}/branches/${branchId}/sync/push`,
		syncPull: `${API_BASE}/branches/${branchId}/sync/pull`,
		syncStatus: `${API_BASE}/branches/${branchId}/sync/status`,
		syncQueue: `${API_BASE}/branches/${branchId}/sync/queue`,
		syncRetry: `${API_BASE}/branches/${branchId}/sync/retry`,
	}),
	hq: {
		products: `${API_BASE}/hq/products`,
		conflictsPending: `${API_BASE}/hq/conflicts/pending`,
		conflict: (id: string) => `${API_BASE}/hq/conflicts/${id}`,
		conflictResolve: (id: string) => `${API_BASE}/hq/conflicts/${id}/resolve`,
		promotions: `${API_BASE}/hq/promotions`,
		promotion: (id: string) => `${API_BASE}/hq/promotions/${id}`,
		promotionToggle: (id: string) => `${API_BASE}/hq/promotions/${id}/toggle`,
		reportsSales: `${API_BASE}/hq/reports/sales`,
		reportsConsolidated: `${API_BASE}/hq/reports/consolidated`,
		reportsNegativeStock: `${API_BASE}/hq/reports/negative-stock`,
	},
	promotionsCalculate: `${API_BASE}/promotions/calculate`,
	export: {
		orders: `${API_BASE}/export/orders`,
		returns: `${API_BASE}/export/returns`,
		inventory: `${API_BASE}/export/inventory`,
		products: `${API_BASE}/export/products`,
		promotions: `${API_BASE}/export/promotions`,
		negativeStock: `${API_BASE}/export/negative-stock`,
	},
} as const;

export const ROUTES = {
	login: "/login",
	forgotPassword: "/forgot-password",
	// Branch routes
	pos: "/pos",
	returns: "/returns",
	admin: {
		root: "/admin",
		products: "/admin/products",
		inventory: "/admin/inventory",
		promotions: "/admin/promotions",
	},
	einvoice: "/einvoice",
	reports: "/reports",
	// HQ routes
	hq: {
		root: "/hq",
		dashboard: "/hq/dashboard",
		products: "/hq/products",
		conflicts: "/hq/conflicts",
		promotions: "/hq/promotions",
		reports: "/hq/reports",
		export: "/hq/export",
	},
} as const;

export const SYNC_INTERVAL_MS = 10 * 60 * 1000; // 10 minutes
export const JWT_STORAGE_KEY = "hasu_access_token";
export const REFRESH_STORAGE_KEY = "hasu_refresh_token";
