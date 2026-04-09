// Zustand auth store — persists session for offline access

import { create } from "zustand";
import { createJSONStorage, persist } from "zustand/middleware";
import { JWT_STORAGE_KEY, REFRESH_STORAGE_KEY } from "../shared/constants";
import type { Account, Role } from "../shared/types";

export interface AuthState {
	account: Account | null;
	accessToken: string | null;
	refreshToken: string | null;
	isAuthenticated: boolean;
}

export interface AuthActions {
	login: (account: Account, accessToken: string, refreshToken: string) => void;
	logout: () => void;
	updateToken: (accessToken: string) => void;
}

export const useAuthStore = create<AuthState & AuthActions>()(
	persist(
		(set) => ({
			account: null,
			accessToken: null,
			refreshToken: null,
			isAuthenticated: false,

			login: (account, accessToken, refreshToken) => {
				// Also store tokens in localStorage for api.ts to read
				localStorage.setItem(JWT_STORAGE_KEY, accessToken);
				localStorage.setItem(REFRESH_STORAGE_KEY, refreshToken);
				set({
					account,
					accessToken,
					refreshToken,
					isAuthenticated: true,
				});
			},

			logout: () => {
				localStorage.removeItem(JWT_STORAGE_KEY);
				localStorage.removeItem(REFRESH_STORAGE_KEY);
				set({
					account: null,
					accessToken: null,
					refreshToken: null,
					isAuthenticated: false,
				});
			},

			updateToken: (accessToken) => {
				localStorage.setItem(JWT_STORAGE_KEY, accessToken);
				set({ accessToken });
			},
		}),
		{
			name: "hasu-auth",
			storage: createJSONStorage(() => localStorage),
			partialize: (state) => ({
				account: state.account,
				accessToken: state.accessToken,
				refreshToken: state.refreshToken,
				isAuthenticated: state.isAuthenticated,
			}),
		},
	),
);

// Derived selectors
export const selectBranchId = (state: AuthState) =>
	state.account?.branch_id ?? "";
export const selectRole = (state: AuthState): Role =>
	state.account?.role ?? "branch";
export const selectIsHQ = (state: AuthState) => state.account?.role === "hq";
