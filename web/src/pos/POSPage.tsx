import { useCallback, useEffect, useMemo, useState } from "react";
import { selectBranchId, useAuthStore } from "../app/store";
import { db } from "../offline/db";
import { ApiHttpError, api } from "../shared/api";
import { API } from "../shared/constants";
import type {
	CreateOrderItemRequest,
	CreateOrderRequest,
	CreateOrderResponse,
	OrderItem,
	OrderStatus,
	OrderWithItems,
	PaymentMethod,
	ProductListResponse,
	ProductWithPrice,
	StockWarning,
} from "../shared/types";
import { Cart } from "./Cart";
import { OrderSuccessDialog } from "./OrderSuccessDialog";
import { PaymentPanel } from "./PaymentPanel";
import { ProductSearch } from "./ProductSearch";
import { StockWarningDialog } from "./StockWarningDialog";
import "./pos.css";

type CartItem = {
	product: ProductWithPrice;
	quantity: number;
};

type PromotionItem = {
	product_id: string;
	promotion_id?: string;
	promotion_name?: string;
	discount_amount?: number;
};

type PromotionResponse = {
	items?: PromotionItem[];
	total_discount?: number;
	discount_amount?: number;
};

const formatCurrency = (value: number) => `${value.toLocaleString("vi-VN")} ₫`;

const createClientId = () =>
	typeof crypto !== "undefined" && "randomUUID" in crypto
		? crypto.randomUUID()
		: `${Date.now()}-${Math.random().toString(16).slice(2)}`;

export function POSPage() {
	const account = useAuthStore((state) => state.account);
	const branchId = useAuthStore(selectBranchId);
	const [products, setProducts] = useState<ProductWithPrice[]>([]);
	const [isLoadingProducts, setIsLoadingProducts] = useState(false);
	const [searchValue, setSearchValue] = useState("");
	const [cartItems, setCartItems] = useState<CartItem[]>([]);
	const [promotionMap, setPromotionMap] = useState<
		Record<string, PromotionItem>
	>({});
	const [promotionDiscount, setPromotionDiscount] = useState(0);
	const [paymentMethod, setPaymentMethod] = useState<PaymentMethod>("cash");
	const [paymentAmount, setPaymentAmount] = useState(0);
	const [isSubmitting, setIsSubmitting] = useState(false);
	const [stockWarnings, setStockWarnings] = useState<StockWarning[]>([]);
	const [showStockDialog, setShowStockDialog] = useState(false);
	const [orderSuccess, setOrderSuccess] = useState<OrderWithItems | null>(null);
	const [orderUnsynced, setOrderUnsynced] = useState(false);
	const [errorMessage, setErrorMessage] = useState<string | null>(null);
	const [focusSignal, setFocusSignal] = useState(0);

	const subtotal = useMemo(
		() =>
			cartItems.reduce(
				(sum, item) => sum + item.product.price_ex_vat * item.quantity,
				0,
			),
		[cartItems],
	);

	const vatAmount = useMemo(
		() =>
			cartItems.reduce(
				(sum, item) => sum + item.product.vat_amount * item.quantity,
				0,
			),
		[cartItems],
	);

	const grossAmount = useMemo(
		() =>
			cartItems.reduce(
				(sum, item) => sum + item.product.price_inc_vat * item.quantity,
				0,
			),
		[cartItems],
	);

	const totalAmount = useMemo(
		() => Math.max(grossAmount - promotionDiscount, 0),
		[grossAmount, promotionDiscount],
	);

	const changeAmount = useMemo(
		() => Math.max(paymentAmount - totalAmount, 0),
		[paymentAmount, totalAmount],
	);

	const fetchProducts = useCallback(
		async (search?: string) => {
			if (!branchId) return;
			setIsLoadingProducts(true);
			setErrorMessage(null);
			try {
				const params = new URLSearchParams({
					page: "1",
					page_size: "50",
				});
				if (search) params.set("search", search);
				const url = `${API.branch(branchId).products}?${params.toString()}`;
				const data = await api.get<ProductListResponse>(url);
				setProducts(data.products);
			} catch {
				setErrorMessage("Không thể tải danh sách sản phẩm. Vui lòng thử lại.");
			} finally {
				setIsLoadingProducts(false);
			}
		},
		[branchId],
	);

	useEffect(() => {
		if (!branchId) return;
		fetchProducts();
	}, [branchId, fetchProducts]);

	useEffect(() => {
		const timeout = setTimeout(() => {
			fetchProducts(searchValue.trim());
		}, 300);
		return () => clearTimeout(timeout);
	}, [fetchProducts, searchValue]);

	useEffect(() => {
		if (cartItems.length === 0) {
			setPromotionMap({});
			setPromotionDiscount(0);
			return;
		}

		let cancelled = false;
		const run = async () => {
			try {
				const payload = {
					branch_id: branchId,
					items: cartItems.map((item) => ({
						product_id: item.product.id,
						quantity: item.quantity,
					})),
				};
				const data = await api.post<PromotionResponse>(
					API.promotionsCalculate,
					payload,
				);
				if (cancelled) return;
				const items = Array.isArray(data.items) ? data.items : [];
				const mapped: Record<string, PromotionItem> = {};
				items.forEach((item) => {
					mapped[item.product_id] = item;
				});
				const totalDiscount =
					typeof data.total_discount === "number"
						? data.total_discount
						: typeof data.discount_amount === "number"
							? data.discount_amount
							: items.reduce(
									(sum, item) => sum + (item.discount_amount ?? 0),
									0,
								);
				setPromotionMap(mapped);
				setPromotionDiscount(totalDiscount);
			} catch {
				if (!cancelled) {
					setPromotionMap({});
					setPromotionDiscount(0);
				}
			}
		};

		run();
		return () => {
			cancelled = true;
		};
	}, [branchId, cartItems]);

	useEffect(() => {
		if (cartItems.length === 0) {
			setPaymentAmount(0);
			return;
		}
		if (paymentAmount === 0) {
			setPaymentAmount(totalAmount);
		}
	}, [cartItems.length, paymentAmount, totalAmount]);

	const addToCart = useCallback((product: ProductWithPrice) => {
		setCartItems((prev) => {
			const existing = prev.find((item) => item.product.id === product.id);
			if (existing) {
				return prev.map((item) =>
					item.product.id === product.id
						? { ...item, quantity: item.quantity + 1 }
						: item,
				);
			}
			return [...prev, { product, quantity: 1 }];
		});
		setFocusSignal((value) => value + 1);
	}, []);

	const updateQuantity = useCallback((productId: string, quantity: number) => {
		setCartItems((prev) =>
			prev
				.map((item) =>
					item.product.id === productId
						? { ...item, quantity: Math.max(1, quantity) }
						: item,
				)
				.filter((item) => item.quantity > 0),
		);
	}, []);

	const removeItem = useCallback((productId: string) => {
		setCartItems((prev) =>
			prev.filter((item) => item.product.id !== productId),
		);
	}, []);

	const handleBarcodeSubmit = useCallback(
		async (barcode: string) => {
			if (!barcode.trim() || !branchId) return;
			setErrorMessage(null);
			try {
				const product = await api.get<ProductWithPrice>(
					API.branch(branchId).productBarcode(encodeURIComponent(barcode)),
				);
				addToCart(product);
			} catch (error) {
				if (error instanceof ApiHttpError && error.status === 404) {
					setErrorMessage("Không tìm thấy sản phẩm theo mã vạch.");
				} else {
					setErrorMessage("Không thể tra cứu mã vạch. Vui lòng thử lại.");
				}
			}
		},
		[addToCart, branchId],
	);

	const buildOrderItems = (allowNegativeStockIds?: Set<string>) =>
		cartItems.map((item) => ({
			product_id: item.product.id,
			quantity: item.quantity,
			...(allowNegativeStockIds?.has(item.product.id)
				? { allow_negative_stock: true }
				: {}),
		}));

	const submitOrder = useCallback(
		async (items: CreateOrderItemRequest[]) => {
			const buildLocalOrder = (
				orderItems: CreateOrderItemRequest[],
				cId: string,
			): OrderWithItems => {
				const now = new Date().toISOString();
				const orderStatus: OrderStatus = "completed";
				const mappedItems: OrderItem[] = orderItems.map((item) => {
					const product = cartItems.find(
						(entry) => entry.product.id === item.product_id,
					)?.product;
					const promotion = promotionMap[item.product_id];
					const quantity = item.quantity;
					const unitPrice = product?.price_inc_vat ?? 0;
					const discountAmt = promotion?.discount_amount ?? 0;
					const lineTotal = Math.max(unitPrice * quantity - discountAmt, 0);
					return {
						id: `${cId}-${item.product_id}`,
						order_id: cId,
						product_id: item.product_id,
						product_name: product?.name ?? "",
						product_sku: product?.sku ?? "",
						quantity,
						unit_price: unitPrice,
						discount_amount: discountAmt,
						vat_rate: product?.vat_rate ?? 0,
						vat_included: product?.vat_included ?? true,
						vat_amount: (product?.vat_amount ?? 0) * quantity,
						line_total: lineTotal,
						promotion_id: promotion?.promotion_id,
						promotion_name: promotion?.promotion_name,
						created_at: now,
					};
				});

				const discountTotal = mappedItems.reduce(
					(sum, item) => sum + item.discount_amount,
					0,
				);
				const subtotalAmount = cartItems.reduce(
					(sum, item) => sum + item.product.price_ex_vat * item.quantity,
					0,
				);
				const vatAmountTotal = cartItems.reduce(
					(sum, item) => sum + item.product.vat_amount * item.quantity,
					0,
				);
				const totalAmountCalc = mappedItems.reduce(
					(sum, item) => sum + item.line_total,
					0,
				);

				return {
					id: cId,
					order_number: `OFFLINE-${cId.slice(0, 8).toUpperCase()}`,
					branch_id: branchId,
					created_by: account?.id ?? "",
					subtotal: subtotalAmount,
					discount_amount: discountTotal,
					vat_amount: vatAmountTotal,
					total_amount: totalAmountCalc,
					payment_method: paymentMethod,
					payment_amount: paymentAmount,
					change_amount: Math.max(paymentAmount - totalAmountCalc, 0),
					status: orderStatus,
					is_synced: false,
					client_id: cId,
					created_at: now,
					updated_at: now,
					items: mappedItems,
				};
			};
			if (!branchId) return;
			const payload: CreateOrderRequest = {
				items,
				payment_method: paymentMethod,
				payment_amount: paymentAmount,
			};

			setIsSubmitting(true);
			setErrorMessage(null);
			try {
				const response = await api.post<CreateOrderResponse>(
					API.branch(branchId).orders,
					payload,
				);

				if (response.stock_warnings?.length) {
					setStockWarnings(response.stock_warnings);
					setShowStockDialog(true);
					return;
				}

				setOrderSuccess(response.order);
				setOrderUnsynced(false);
				setCartItems([]);
				setPaymentAmount(0);
				setFocusSignal((value) => value + 1);
			} catch (error) {
				if (error instanceof ApiHttpError) {
					setErrorMessage(
						error.body?.error ?? "Thanh toán thất bại. Vui lòng thử lại.",
					);
					return;
				}

				const clientId = createClientId();
				const offlinePayload: CreateOrderRequest = {
					...payload,
					is_synced: false,
					client_id: clientId,
				};
				await db.offlineOrders.add({
					client_id: clientId,
					branch_id: branchId,
					payload: JSON.stringify(offlinePayload),
					created_at: new Date().toISOString(),
					synced: false,
				});
				setOrderSuccess(buildLocalOrder(items, clientId));
				setOrderUnsynced(true);
				setCartItems([]);
				setPaymentAmount(0);
				setFocusSignal((value) => value + 1);
			} finally {
				setIsSubmitting(false);
				setShowStockDialog(false);
			}
		},
		[
			account?.id,
			branchId,
			cartItems,
			paymentAmount,
			paymentMethod,
			promotionMap,
		],
	);

	const handleSubmit = () => {
		if (cartItems.length === 0) return;
		const items = buildOrderItems();
		submitOrder(items);
	};

	const handleConfirmNegativeStock = () => {
		const warningIds = new Set(stockWarnings.map((warn) => warn.product_id));
		const items = buildOrderItems(warningIds);
		submitOrder(items);
	};

	return (
		<div>
			<div className="page-header">
				<h1 className="page-header__title">Bán hàng (POS)</h1>
			</div>

			{errorMessage ? (
				<div className="alert alert--error">{errorMessage}</div>
			) : null}

			<div className="pos-layout">
				<div className="pos-panel">
					<ProductSearch
						products={products}
						searchValue={searchValue}
						onSearchChange={setSearchValue}
						onAddProduct={addToCart}
						onBarcodeSubmit={handleBarcodeSubmit}
						focusSignal={focusSignal}
						isLoading={isLoadingProducts}
					/>
				</div>

				<div className="pos-panel">
					<div className="card">
						<div className="card__header">
							<h2 className="card__title">Giỏ hàng</h2>
						</div>
						<Cart
							items={cartItems}
							promotionMap={promotionMap}
							onUpdateQuantity={updateQuantity}
							onRemove={removeItem}
						/>

						<div className="pos-totals">
							<div className="pos-total-row">
								<span>Tạm tính</span>
								<span>{formatCurrency(subtotal)}</span>
							</div>
							<div className="pos-total-row">
								<span>Giảm giá</span>
								<span>-{formatCurrency(promotionDiscount)}</span>
							</div>
							<div className="pos-total-row">
								<span>VAT</span>
								<span>{formatCurrency(vatAmount)}</span>
							</div>
							<div className="pos-total-row pos-total-row--grand">
								<span>Tổng cộng</span>
								<span>{formatCurrency(totalAmount)}</span>
							</div>
						</div>
					</div>

					<PaymentPanel
						paymentMethod={paymentMethod}
						paymentAmount={paymentAmount}
						totalAmount={totalAmount}
						changeAmount={changeAmount}
						onPaymentMethodChange={setPaymentMethod}
						onPaymentAmountChange={setPaymentAmount}
						onSubmit={handleSubmit}
						isSubmitting={isSubmitting}
						disabled={cartItems.length === 0 || paymentAmount < totalAmount}
					/>
				</div>
			</div>

			<StockWarningDialog
				open={showStockDialog}
				warnings={stockWarnings}
				onCancel={() => setShowStockDialog(false)}
				onConfirm={handleConfirmNegativeStock}
			/>
			<OrderSuccessDialog
				open={!!orderSuccess}
				order={orderSuccess}
				isUnsynced={orderUnsynced}
				onClose={() => setOrderSuccess(null)}
			/>
		</div>
	);
}
