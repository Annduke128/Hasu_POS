// Forgot password page — mock email reset flow

import { type FormEvent, useState } from "react";
import { Link } from "react-router-dom";
import { API, ROUTES } from "../shared/constants";
import type { ApiError } from "../shared/types";

export function ForgotPasswordPage() {
	const [phone, setPhone] = useState("");
	const [error, setError] = useState("");
	const [success, setSuccess] = useState(false);
	const [loading, setLoading] = useState(false);

	async function handleSubmit(e: FormEvent) {
		e.preventDefault();
		setError("");
		setSuccess(false);

		const trimmedPhone = phone.trim();
		if (!trimmedPhone) {
			setError("Vui lòng nhập số điện thoại");
			return;
		}

		setLoading(true);
		try {
			const res = await fetch(API.auth.forgotPassword, {
				method: "POST",
				headers: { "Content-Type": "application/json" },
				body: JSON.stringify({ phone: trimmedPhone }),
			});

			if (!res.ok) {
				const body: ApiError = await res.json().catch(() => ({
					error: "Lỗi kết nối đến server",
				}));
				setError(body.error || `Lỗi ${res.status}`);
				return;
			}

			// Backend always returns 200 regardless of phone existence (security)
			setSuccess(true);
		} catch {
			setError("Không thể kết nối đến server. Kiểm tra lại mạng.");
		} finally {
			setLoading(false);
		}
	}

	return (
		<div className="login-page">
			<div className="login-card">
				<h1 className="login-card__title">Quên mật khẩu</h1>
				<p className="login-card__subtitle">
					Nhập số điện thoại để nhận email đặt lại mật khẩu
				</p>

				{error && <div className="alert alert--error">{error}</div>}

				{success ? (
					<div>
						<div className="alert alert--success">
							Nếu số điện thoại có trong hệ thống và đã liên kết email, bạn sẽ
							nhận được email đặt lại mật khẩu. Link hết hạn sau 30 phút.
						</div>
						<div style={{ textAlign: "center", marginTop: "1rem" }}>
							<Link to={ROUTES.login} className="btn btn--primary btn--full">
								Quay lại đăng nhập
							</Link>
						</div>
					</div>
				) : (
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

						<button
							type="submit"
							className="btn btn--primary btn--full"
							disabled={loading}
						>
							{loading ? "Đang gửi..." : "Gửi yêu cầu"}
						</button>

						<div style={{ textAlign: "center", marginTop: "1rem" }}>
							<Link
								to={ROUTES.login}
								style={{
									color: "var(--color-primary)",
									fontSize: "0.875rem",
									textDecoration: "none",
								}}
							>
								Quay lại đăng nhập
							</Link>
						</div>
					</form>
				)}
			</div>
		</div>
	);
}
