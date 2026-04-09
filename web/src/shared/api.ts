// Fetch wrapper with JWT auth and error handling

import { API, JWT_STORAGE_KEY, REFRESH_STORAGE_KEY } from "./constants";
import type { ApiError, RefreshResponse } from "./types";

let isRefreshing = false;
let refreshPromise: Promise<string | null> | null = null;

function getAccessToken(): string | null {
	return localStorage.getItem(JWT_STORAGE_KEY);
}

function getRefreshToken(): string | null {
	return localStorage.getItem(REFRESH_STORAGE_KEY);
}

function setTokens(access: string, refresh?: string) {
	localStorage.setItem(JWT_STORAGE_KEY, access);
	if (refresh) localStorage.setItem(REFRESH_STORAGE_KEY, refresh);
}

export function clearTokens() {
	localStorage.removeItem(JWT_STORAGE_KEY);
	localStorage.removeItem(REFRESH_STORAGE_KEY);
}

async function refreshAccessToken(): Promise<string | null> {
	const refresh = getRefreshToken();
	if (!refresh) return null;

	try {
		const res = await fetch(API.auth.refresh, {
			method: "POST",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify({ refresh_token: refresh }),
		});

		if (!res.ok) {
			clearTokens();
			return null;
		}

		const data: RefreshResponse = await res.json();
		setTokens(data.access_token);
		return data.access_token;
	} catch {
		clearTokens();
		return null;
	}
}

export class ApiHttpError extends Error {
	status: number;
	body: ApiError;

	constructor(status: number, body: ApiError) {
		super(body.error || `HTTP ${status}`);
		this.name = "ApiHttpError";
		this.status = status;
		this.body = body;
	}
}

export async function apiFetch<T>(
	url: string,
	options: RequestInit = {},
): Promise<T> {
	const token = getAccessToken();

	const headers: Record<string, string> = {
		"Content-Type": "application/json",
		...(options.headers as Record<string, string>),
	};

	if (token) {
		headers["Authorization"] = `Bearer ${token}`;
	}

	let res = await fetch(url, { ...options, headers });

	// Auto-refresh on 401
	if (res.status === 401 && getRefreshToken()) {
		if (!isRefreshing) {
			isRefreshing = true;
			refreshPromise = refreshAccessToken().finally(() => {
				isRefreshing = false;
				refreshPromise = null;
			});
		}

		const newToken = await refreshPromise;
		if (newToken) {
			headers["Authorization"] = `Bearer ${newToken}`;
			res = await fetch(url, { ...options, headers });
		} else {
			// Redirect to login
			window.location.href = "/login";
			throw new ApiHttpError(401, { error: "Session expired" });
		}
	}

	if (!res.ok) {
		const body: ApiError = await res.json().catch(() => ({
			error: `HTTP ${res.status}`,
		}));
		throw new ApiHttpError(res.status, body);
	}

	// Handle 204 No Content
	if (res.status === 204) return undefined as T;

	return res.json();
}

// Convenience methods
export const api = {
	get: <T>(url: string) => apiFetch<T>(url),

	post: <T>(url: string, body?: unknown) =>
		apiFetch<T>(url, {
			method: "POST",
			body: body ? JSON.stringify(body) : undefined,
		}),

	put: <T>(url: string, body?: unknown) =>
		apiFetch<T>(url, {
			method: "PUT",
			body: body ? JSON.stringify(body) : undefined,
		}),

	patch: <T>(url: string, body?: unknown) =>
		apiFetch<T>(url, {
			method: "PATCH",
			body: body ? JSON.stringify(body) : undefined,
		}),

	delete: <T>(url: string) => apiFetch<T>(url, { method: "DELETE" }),
};
