import type { FormEvent } from "react";
import { useMemo, useState } from "react";
import { api } from "../shared/api";
import { API } from "../shared/constants";
import type {
	CreatePromoRuleRequest,
	CreatePromotionRequest,
	PromotionWithRules,
	UpdatePromotionRequest,
} from "../shared/types";

type RuleDraft = CreatePromoRuleRequest & { id: string };

const todayISO = () => new Date().toISOString().slice(0, 10);

const createId = () =>
	typeof crypto !== "undefined" && "randomUUID" in crypto
		? crypto.randomUUID()
		: `${Date.now()}-${Math.random().toString(16).slice(2)}`;

const newRule = (): RuleDraft => ({ id: createId(), product_id: "" });

export function HQPromotions() {
	const [createForm, setCreateForm] = useState<CreatePromotionRequest>({
		code: "",
		name: "",
		description: "",
		promo_type: "store",
		scope: "product",
		discount_type: "percentage",
		discount_value: 0,
		min_quantity: undefined,
		min_order_amount: undefined,
		branch_id: undefined,
		start_date: todayISO(),
		end_date: todayISO(),
		rules: [],
	});
	const [ruleDrafts, setRuleDrafts] = useState<RuleDraft[]>([newRule()]);
	const [lookupId, setLookupId] = useState("");
	const [promotion, setPromotion] = useState<PromotionWithRules | null>(null);
	const [updateForm, setUpdateForm] = useState<UpdatePromotionRequest>({});
	const [isSubmitting, setIsSubmitting] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);
	const [successMessage, setSuccessMessage] = useState<string | null>(null);

	const rulesForCreate = useMemo(
		() =>
			ruleDrafts
				.map((rule) => ({
					product_id: rule.product_id?.trim() || undefined,
					category: rule.category?.trim() || undefined,
				}))
				.filter((rule) => rule.product_id || rule.category),
		[ruleDrafts],
	);

	const handleCreate = async (event: FormEvent) => {
		event.preventDefault();
		setIsSubmitting(true);
		setErrorMessage(null);
		setSuccessMessage(null);
		try {
			const payload: CreatePromotionRequest = {
				...createForm,
				rules: rulesForCreate,
			};
			const created = await api.post<PromotionWithRules>(
				API.hq.promotions,
				payload,
			);
			setSuccessMessage("Tạo khuyến mãi thành công.");
			setPromotion(created);
			setLookupId(created.id);
			setUpdateForm({
				name: created.name,
				description: created.description,
				discount_value: created.discount_value,
				min_quantity: created.min_quantity,
				min_order_amount: created.min_order_amount,
				start_date: created.start_date,
				end_date: created.end_date,
				is_active: created.is_active,
			});
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không thể tạo khuyến mãi",
			);
		} finally {
			setIsSubmitting(false);
		}
	};

	const handleLookup = async () => {
		if (!lookupId.trim()) {
			setErrorMessage("Vui lòng nhập ID khuyến mãi.");
			return;
		}
		setErrorMessage(null);
		setSuccessMessage(null);
		try {
			const data = await api.get<PromotionWithRules>(
				API.hq.promotion(lookupId.trim()),
			);
			setPromotion(data);
			setUpdateForm({
				name: data.name,
				description: data.description,
				discount_value: data.discount_value,
				min_quantity: data.min_quantity,
				min_order_amount: data.min_order_amount,
				start_date: data.start_date,
				end_date: data.end_date,
				is_active: data.is_active,
			});
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không tìm thấy khuyến mãi",
			);
		}
	};

	const handleUpdate = async () => {
		if (!promotion) return;
		setIsSubmitting(true);
		setErrorMessage(null);
		setSuccessMessage(null);
		try {
			const updated = await api.put<PromotionWithRules>(
				API.hq.promotion(promotion.id),
				updateForm,
			);
			setPromotion(updated);
			setSuccessMessage("Đã cập nhật khuyến mãi.");
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không thể cập nhật",
			);
		} finally {
			setIsSubmitting(false);
		}
	};

	const handleToggle = async () => {
		if (!promotion) return;
		setIsSubmitting(true);
		setErrorMessage(null);
		setSuccessMessage(null);
		try {
			const updated = await api.patch<PromotionWithRules>(
				API.hq.promotionToggle(promotion.id),
				{
					is_active: !promotion.is_active,
				},
			);
			setPromotion(updated);
			setUpdateForm((prev) => ({ ...prev, is_active: updated.is_active }));
			setSuccessMessage("Đã cập nhật trạng thái khuyến mãi.");
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không thể đổi trạng thái",
			);
		} finally {
			setIsSubmitting(false);
		}
	};

	const handleDelete = async () => {
		if (!promotion) return;
		setIsSubmitting(true);
		setErrorMessage(null);
		setSuccessMessage(null);
		try {
			await api.delete<{ message: string }>(API.hq.promotion(promotion.id));
			setPromotion(null);
			setLookupId("");
			setSuccessMessage("Đã xoá khuyến mãi.");
		} catch (error) {
			setErrorMessage(
				error instanceof Error ? error.message : "Không thể xoá khuyến mãi",
			);
		} finally {
			setIsSubmitting(false);
		}
	};

	const handleRuleChange = (
		id: string,
		field: "product_id" | "category",
		value: string,
	) => {
		setRuleDrafts((prev) =>
			prev.map((rule) => (rule.id === id ? { ...rule, [field]: value } : rule)),
		);
	};

	const addRule = () => setRuleDrafts((prev) => [...prev, newRule()]);
	const removeRule = (id: string) =>
		setRuleDrafts((prev) => prev.filter((rule) => rule.id !== id));

	return (
		<div style={{ display: "flex", flexDirection: "column", gap: "1.5rem" }}>
			<div className="page-header">
				<h1 className="page-header__title">Khuyến mãi HQ</h1>
			</div>

			{errorMessage && <div className="alert alert--error">{errorMessage}</div>}
			{successMessage && (
				<div className="alert alert--success">{successMessage}</div>
			)}

			<div className="card">
				<h2 className="card__title">Tạo khuyến mãi</h2>
				<form onSubmit={handleCreate} style={{ display: "grid", gap: "1rem" }}>
					<div
						style={{
							display: "grid",
							gap: "1rem",
							gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
						}}
					>
						<div>
							<label className="form-label" htmlFor="promo-code">
								Mã khuyến mãi
							</label>
							<input
								id="promo-code"
								className="form-input"
								required
								value={createForm.code}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										code: event.target.value,
									}))
								}
							/>
						</div>
						<div>
							<label className="form-label" htmlFor="promo-name">
								Tên khuyến mãi
							</label>
							<input
								id="promo-name"
								className="form-input"
								required
								value={createForm.name}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										name: event.target.value,
									}))
								}
							/>
						</div>
						<div>
							<label className="form-label" htmlFor="promo-type">
								Loại khuyến mãi
							</label>
							<select
								id="promo-type"
								className="form-input"
								value={createForm.promo_type}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										promo_type: event.target
											.value as CreatePromotionRequest["promo_type"],
									}))
								}
							>
								<option value="store">Cửa hàng</option>
								<option value="supplier">Nhà cung cấp</option>
							</select>
						</div>
						<div>
							<label className="form-label" htmlFor="promo-scope">
								Phạm vi
							</label>
							<select
								id="promo-scope"
								className="form-input"
								value={createForm.scope}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										scope: event.target
											.value as CreatePromotionRequest["scope"],
									}))
								}
							>
								<option value="product">Theo sản phẩm</option>
								<option value="order">Theo đơn hàng</option>
							</select>
						</div>
						<div>
							<label className="form-label" htmlFor="promo-discount-type">
								Hình thức giảm giá
							</label>
							<select
								id="promo-discount-type"
								className="form-input"
								value={createForm.discount_type}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										discount_type: event.target
											.value as CreatePromotionRequest["discount_type"],
									}))
								}
							>
								<option value="percentage">Phần trăm</option>
								<option value="fixed_amount">Số tiền cố định</option>
							</select>
						</div>
						<div>
							<label className="form-label" htmlFor="promo-discount-value">
								Giá trị giảm
							</label>
							<input
								id="promo-discount-value"
								className="form-input"
								type="number"
								value={createForm.discount_value}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										discount_value: Number(event.target.value),
									}))
								}
							/>
						</div>
						<div>
							<label className="form-label" htmlFor="promo-min-qty">
								Số lượng tối thiểu
							</label>
							<input
								id="promo-min-qty"
								className="form-input"
								type="number"
								value={createForm.min_quantity ?? ""}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										min_quantity: event.target.value
											? Number(event.target.value)
											: undefined,
									}))
								}
							/>
						</div>
						<div>
							<label className="form-label" htmlFor="promo-min-order">
								Giá trị đơn tối thiểu
							</label>
							<input
								id="promo-min-order"
								className="form-input"
								type="number"
								value={createForm.min_order_amount ?? ""}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										min_order_amount: event.target.value
											? Number(event.target.value)
											: undefined,
									}))
								}
							/>
						</div>
						<div>
							<label className="form-label" htmlFor="promo-branch">
								Chi nhánh áp dụng (tuỳ chọn)
							</label>
							<input
								id="promo-branch"
								className="form-input"
								value={createForm.branch_id ?? ""}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										branch_id: event.target.value || undefined,
									}))
								}
							/>
						</div>
						<div>
							<label className="form-label" htmlFor="promo-start">
								Ngày bắt đầu
							</label>
							<input
								id="promo-start"
								className="form-input"
								type="date"
								value={createForm.start_date}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										start_date: event.target.value,
									}))
								}
							/>
						</div>
						<div>
							<label className="form-label" htmlFor="promo-end">
								Ngày kết thúc
							</label>
							<input
								id="promo-end"
								className="form-input"
								type="date"
								value={createForm.end_date}
								onChange={(event) =>
									setCreateForm((prev) => ({
										...prev,
										end_date: event.target.value,
									}))
								}
							/>
						</div>
					</div>

					<div>
						<label className="form-label" htmlFor="promo-desc">
							Mô tả
						</label>
						<textarea
							id="promo-desc"
							className="form-input"
							rows={3}
							value={createForm.description ?? ""}
							onChange={(event) =>
								setCreateForm((prev) => ({
									...prev,
									description: event.target.value,
								}))
							}
						/>
					</div>

					<div
						style={{ display: "flex", flexDirection: "column", gap: "0.75rem" }}
					>
						<div
							style={{
								display: "flex",
								justifyContent: "space-between",
								alignItems: "center",
							}}
						>
							<h3 className="card__title">Luật áp dụng</h3>
							<button
								type="button"
								className="btn btn--secondary"
								onClick={addRule}
							>
								Thêm luật
							</button>
						</div>
						{ruleDrafts.map((rule) => (
							<div
								key={rule.id}
								style={{
									display: "grid",
									gap: "0.5rem",
									gridTemplateColumns: "repeat(auto-fit, minmax(200px, 1fr))",
									alignItems: "end",
								}}
							>
								<div>
									<label className="form-label">Product ID</label>
									<input
										className="form-input"
										value={rule.product_id ?? ""}
										onChange={(event) =>
											handleRuleChange(
												rule.id,
												"product_id",
												event.target.value,
											)
										}
									/>
								</div>
								<div>
									<label className="form-label">Danh mục</label>
									<input
										className="form-input"
										value={rule.category ?? ""}
										onChange={(event) =>
											handleRuleChange(rule.id, "category", event.target.value)
										}
									/>
								</div>
								<button
									type="button"
									className="btn btn--secondary"
									onClick={() => removeRule(rule.id)}
									disabled={ruleDrafts.length === 1}
								>
									Xoá luật
								</button>
							</div>
						))}
					</div>

					<button
						type="submit"
						className="btn btn--primary"
						disabled={isSubmitting}
					>
						Tạo khuyến mãi
					</button>
				</form>
			</div>

			<div
				className="card"
				style={{ display: "flex", flexDirection: "column", gap: "1rem" }}
			>
				<h2 className="card__title">Tra cứu khuyến mãi theo ID</h2>
				<div style={{ display: "flex", gap: "0.75rem", flexWrap: "wrap" }}>
					<input
						className="form-input"
						value={lookupId}
						onChange={(event) => setLookupId(event.target.value)}
						placeholder="Nhập promotion ID"
					/>
					<button
						type="button"
						className="btn btn--secondary"
						onClick={handleLookup}
					>
						Tra cứu
					</button>
				</div>
				{promotion && (
					<div style={{ display: "grid", gap: "0.75rem" }}>
						<div>
							<p>
								<strong>Trạng thái:</strong>{" "}
								{promotion.is_active ? "Đang áp dụng" : "Tạm dừng"}
							</p>
							<p>
								<strong>Mã:</strong> {promotion.code}
							</p>
							<p>
								<strong>Tên:</strong> {promotion.name}
							</p>
							<p>
								<strong>Phạm vi:</strong> {promotion.scope}
							</p>
						</div>
						<div
							style={{
								display: "grid",
								gap: "0.75rem",
								gridTemplateColumns: "repeat(auto-fit, minmax(220px, 1fr))",
							}}
						>
							<div>
								<label className="form-label">Tên</label>
								<input
									className="form-input"
									value={updateForm.name ?? ""}
									onChange={(event) =>
										setUpdateForm((prev) => ({
											...prev,
											name: event.target.value,
										}))
									}
								/>
							</div>
							<div>
								<label className="form-label">Giá trị giảm</label>
								<input
									className="form-input"
									type="number"
									value={updateForm.discount_value ?? ""}
									onChange={(event) =>
										setUpdateForm((prev) => ({
											...prev,
											discount_value: event.target.value
												? Number(event.target.value)
												: undefined,
										}))
									}
								/>
							</div>
							<div>
								<label className="form-label">Số lượng tối thiểu</label>
								<input
									className="form-input"
									type="number"
									value={updateForm.min_quantity ?? ""}
									onChange={(event) =>
										setUpdateForm((prev) => ({
											...prev,
											min_quantity: event.target.value
												? Number(event.target.value)
												: undefined,
										}))
									}
								/>
							</div>
							<div>
								<label className="form-label">Giá trị đơn tối thiểu</label>
								<input
									className="form-input"
									type="number"
									value={updateForm.min_order_amount ?? ""}
									onChange={(event) =>
										setUpdateForm((prev) => ({
											...prev,
											min_order_amount: event.target.value
												? Number(event.target.value)
												: undefined,
										}))
									}
								/>
							</div>
							<div>
								<label className="form-label">Ngày bắt đầu</label>
								<input
									className="form-input"
									type="date"
									value={updateForm.start_date ?? ""}
									onChange={(event) =>
										setUpdateForm((prev) => ({
											...prev,
											start_date: event.target.value,
										}))
									}
								/>
							</div>
							<div>
								<label className="form-label">Ngày kết thúc</label>
								<input
									className="form-input"
									type="date"
									value={updateForm.end_date ?? ""}
									onChange={(event) =>
										setUpdateForm((prev) => ({
											...prev,
											end_date: event.target.value,
										}))
									}
								/>
							</div>
						</div>

						<div>
							<label className="form-label">Mô tả</label>
							<textarea
								className="form-input"
								rows={3}
								value={updateForm.description ?? ""}
								onChange={(event) =>
									setUpdateForm((prev) => ({
										...prev,
										description: event.target.value,
									}))
								}
							/>
						</div>

						<div style={{ display: "flex", gap: "0.5rem", flexWrap: "wrap" }}>
							<button
								type="button"
								className="btn btn--primary"
								onClick={handleUpdate}
								disabled={isSubmitting}
							>
								Cập nhật
							</button>
							<button
								type="button"
								className="btn btn--secondary"
								onClick={handleToggle}
								disabled={isSubmitting}
							>
								{promotion.is_active ? "Tạm dừng" : "Kích hoạt"}
							</button>
							<button
								type="button"
								className="btn btn--danger"
								onClick={handleDelete}
								disabled={isSubmitting}
							>
								Xoá
							</button>
						</div>
					</div>
				)}
			</div>
		</div>
	);
}
