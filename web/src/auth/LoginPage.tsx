// Login page — phone + password, JWT session, offline cache

import { type FormEvent, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useAuthStore } from "../app/store";
import { API, ROUTES } from "../shared/constants";
import type { ApiError, LoginResponse } from "../shared/types";

export function LoginPage() {
	const [phone, setPhone] = useState("");
	const [password, setPassword] = useState("");
	const [error, setError] = useState("");
	const [loading, setLoading] = useState(false);

	const login = useAuthStore((s) => s.login);
	const navigate = useNavigate();
	const location = useLocation();

	// Redirect target after login (from RequireAuth redirect state)
	const from =
		(location.state as { from?: { pathname: string } })?.from?.pathname ?? null;

	async function handleSubmit(e: FormEvent) {
		e.preventDefault();
		setError("");

		const trimmedPhone = phone.trim();
		if (!trimmedPhone) {
			setError("Vui lòng nhập số điện thoại");
			return;
		}
		if (!password) {
			setError("Vui lòng nhập mật khẩu");
			return;
		}

		setLoading(true);
		try {
			const res = await fetch(API.auth.login, {
				method: "POST",
				headers: { "Content-Type": "application/json" },
				body: JSON.stringify({ phone: trimmedPhone, password }),
			});

			if (!res.ok) {
				const body: ApiError = await res.json().catch(() => ({
					error: "Lỗi kết nối đến server",
				}));
				setError(body.error || `Lỗi ${res.status}`);
				return;
			}

			const data: LoginResponse = await res.json();

			// Persist session to Zustand (+ localStorage for offline)
			login(data.account, data.access_token, data.refresh_token);

			// Navigate to intended page or role-based landing
			const landing =
				from ?? (data.account.role === "hq" ? ROUTES.hq.dashboard : ROUTES.pos);
			navigate(landing, { replace: true });
		} catch {
			setError("Không thể kết nối đến server. Kiểm tra lại mạng.");
		} finally {
			setLoading(false);
		}
	}

	return (
		<div className="login-page">
			<div className="login-card">
				<h1 className="login-card__title">Hasu POS</h1>
				<p className="login-card__subtitle">Đăng nhập để tiếp tục</p>

				{error && <div className="alert alert--error">{error}</div>}

				<form onSubmit={handleSubmit}>
					<div className="form-group">
						<label htmlFor="phone" className="form-label">
							Số điện thoại
						</label>
						<input
							id="phone"
							type="tel"
							className={`form-input${error && !phone.trim() ? " form-input--error" : ""}`}
							placeholder="0901234567"
							value={phone}
							onChange={(e) => setPhone(e.target.value)}
							autoComplete="tel"
							autoFocus
							disabled={loading}
						/>
					</div>

					<div className="form-group">
						<label htmlFor="password" className="form-label">
							Mật khẩu
						</label>
						<input
							id="password"
							type="password"
							className={`form-input${error && !password ? " form-input--error" : ""}`}
							placeholder="Nhập mật khẩu"
							value={password}
							onChange={(e) => setPassword(e.target.value)}
							autoComplete="current-password"
							disabled={loading}
						/>
					</div>

					<button
						type="submit"
						className="btn btn--primary btn--full"
						disabled={loading}
					>
						{loading ? "Đang đăng nhập..." : "Đăng nhập"}
					</button>
				</form>

				<div style={{ textAlign: "center", marginTop: "1rem" }}>
					<Link
						to={ROUTES.forgotPassword}
						style={{
							color: "var(--color-primary)",
							fontSize: "0.875rem",
							textDecoration: "none",
						}}
					>
						Quên mật khẩu?
					</Link>
				</div>
			</div>
		</div>
	);
}
