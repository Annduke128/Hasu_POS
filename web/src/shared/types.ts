// Core domain types matching backend models

export type Role = "branch" | "hq";
export type PaymentMethod = "cash" | "transfer" | "card";
export type OrderStatus = "completed" | "returned" | "partially_returned";
export type ReturnStatus = "completed";
export type ConflictStatus =
	| "pending"
	| "approved"
	| "rejected"
	| "force_overridden";
export type EInvoiceStatus = "draft" | "previewed";
export type SyncStatus = "pending" | "synced" | "failed";
export type OwnerType = "hq" | "branch";
export type PromotionType = "supplier" | "store";
export type PromotionScope = "product" | "order";
export type DiscountType = "percentage" | "fixed_amount";

// --- Auth ---

export interface Account {
	id: string;
	branch_id: string;
	phone: string;
	email?: string;
	full_name: string;
	role: Role;
	is_active: boolean;
	last_login_at?: string;
	created_at: string;
	updated_at: string;
}

export interface LoginRequest {
	phone: string;
	password: string;
}

export interface LoginResponse {
	access_token: string;
	refresh_token: string;
	expires_in: number;
	account: Account;
}

export interface RefreshResponse {
	access_token: string;
	expires_in: number;
}

// --- Branch ---

export interface Branch {
	id: string;
	name: string;
	code: string;
	address?: string;
	phone?: string;
	timezone: string;
	is_active: boolean;
	created_at: string;
	updated_at: string;
}

// --- Products ---

export interface Product {
	id: string;
	sku: string;
	barcode?: string;
	name: string;
	description?: string;
	category?: string;
	unit: string;
	base_price: number;
	cost_price: number;
	vat_rate: number;
	vat_included: boolean;
	owner_type: OwnerType;
	owner_branch_id?: string;
	is_active: boolean;
	image_url?: string;
	created_at: string;
	updated_at: string;
}

export interface ProductWithPrice extends Product {
	branch_price?: number;
	effective_price: number;
	price_ex_vat: number;
	price_inc_vat: number;
	vat_amount: number;
}

export interface ProductListResponse {
	products: ProductWithPrice[];
	total: number;
	page: number;
	page_size: number;
}

// --- Inventory ---

export interface InventoryItem {
	id: string;
	product_id: string;
	branch_id: string;
	quantity: number;
	product_name: string;
	product_sku: string;
	barcode?: string;
	created_at: string;
	updated_at: string;
}

export interface InventoryAdjustment {
	id: string;
	product_id: string;
	branch_id: string;
	adjustment_type: string;
	quantity_change: number;
	quantity_before: number;
	quantity_after: number;
	reason?: string;
	reference_id?: string;
	reference_type?: string;
	created_by?: string;
	created_at: string;
}

export interface AdjustStockRequest {
	quantity_change: number;
	reason: string;
}

export interface ImportStockItem {
	product_id: string;
	quantity: number;
}

export interface ImportStockRequest {
	items: ImportStockItem[];
}

export interface InventoryListResponse {
	items: InventoryItem[];
	total: number;
	page: number;
	page_size: number;
}

export interface AdjustmentListResponse {
	adjustments: InventoryAdjustment[];
	total: number;
	page: number;
	page_size: number;
}

export interface StockWarning {
	product_id: string;
	product_name: string;
	current_qty: number;
	requested_qty: number;
	resulting_qty: number;
}

// --- Promotions ---

export interface Promotion {
	id: string;
	code: string;
	name: string;
	description?: string;
	promo_type: PromotionType;
	scope: PromotionScope;
	discount_type: DiscountType;
	discount_value: number;
	min_quantity?: number;
	min_order_amount?: number;
	branch_id?: string;
	start_date: string;
	end_date: string;
	is_active: boolean;
	created_by?: string;
	created_at: string;
	updated_at: string;
}

export interface PromoRule {
	id: string;
	promotion_id: string;
	product_id?: string;
	category?: string;
	created_at: string;
}

export interface PromotionWithRules extends Promotion {
	rules: PromoRule[];
}

export interface CreatePromoRuleRequest {
	product_id?: string;
	category?: string;
}

export interface CreatePromotionRequest {
	code: string;
	name: string;
	description?: string;
	promo_type: PromotionType;
	scope: PromotionScope;
	discount_type: DiscountType;
	discount_value: number;
	min_quantity?: number;
	min_order_amount?: number;
	branch_id?: string;
	start_date: string;
	end_date: string;
	rules: CreatePromoRuleRequest[];
}

export interface UpdatePromotionRequest {
	name?: string;
	description?: string;
	discount_value?: number;
	min_quantity?: number;
	min_order_amount?: number;
	start_date?: string;
	end_date?: string;
	is_active?: boolean;
}

export interface TogglePromotionRequest {
	is_active: boolean;
}

export interface PromotionListResponse {
	promotions: PromotionWithRules[];
	total: number;
	page: number;
	page_size: number;
}

// --- Orders ---

export interface Order {
	id: string;
	order_number: string;
	branch_id: string;
	created_by: string;
	subtotal: number;
	discount_amount: number;
	vat_amount: number;
	total_amount: number;
	payment_method: PaymentMethod;
	payment_amount: number;
	change_amount: number;
	status: OrderStatus;
	is_synced: boolean;
	synced_at?: string;
	client_id?: string;
	notes?: string;
	created_at: string;
	updated_at: string;
}

export interface OrderItem {
	id: string;
	order_id: string;
	product_id: string;
	product_name: string;
	product_sku: string;
	quantity: number;
	unit_price: number;
	discount_amount: number;
	vat_rate: number;
	vat_included: boolean;
	vat_amount: number;
	line_total: number;
	promotion_id?: string;
	promotion_name?: string;
	created_at: string;
}

export interface OrderWithItems extends Order {
	items: OrderItem[];
}

export interface CreateOrderItemRequest {
	product_id: string;
	quantity: number;
	allow_negative_stock?: boolean;
}

export interface CreateOrderRequest {
	items: CreateOrderItemRequest[];
	payment_method: PaymentMethod;
	payment_amount: number;
	notes?: string;
	is_synced?: boolean;
	client_id?: string;
}

export interface CreateOrderResponse {
	order: OrderWithItems;
	stock_warnings: StockWarning[];
}

// --- Returns ---

export interface Return {
	id: string;
	return_number: string;
	order_id: string;
	branch_id: string;
	created_by: string;
	subtotal: number;
	discount_adjustment: number;
	vat_adjustment: number;
	refund_amount: number;
	refund_method: PaymentMethod;
	reason?: string;
	is_synced: boolean;
	synced_at?: string;
	client_id?: string;
	created_at: string;
	updated_at: string;
}

export interface ReturnItem {
	id: string;
	return_id: string;
	order_item_id: string;
	product_id: string;
	quantity: number;
	unit_price: number;
	refund_amount: number;
	created_at: string;
}

export interface ReturnWithItems extends Return {
	items: ReturnItem[];
}

export interface CreateReturnItemRequest {
	order_item_id: string;
	quantity: number;
}

export interface CreateReturnRequest {
	order_id: string;
	items: CreateReturnItemRequest[];
	refund_method: PaymentMethod;
	reason?: string;
	is_synced?: boolean;
	client_id?: string;
}

export interface ReturnListResponse {
	returns: Return[];
	total: number;
	page: number;
	page_size: number;
}

// --- SKU Conflicts ---

export interface SKUConflict {
	id: string;
	product_id: string;
	branch_id: string;
	field_name: string;
	hq_value: string;
	branch_value: string;
	status: ConflictStatus;
	resolved_by?: string;
	resolved_at?: string;
	created_at: string;
	updated_at: string;
}

// --- E-Invoice ---

export interface EInvoicePreview {
	id: string;
	order_id: string;
	branch_id: string;
	status: EInvoiceStatus;
	buyer_name: string;
	buyer_tax_code: string;
	buyer_address: string;
	invoice_data: string;
	created_at: string;
	updated_at: string;
}

// --- Sync ---

export interface SyncQueueItem {
	id: string;
	branch_id: string;
	entity_type: string;
	entity_id: string;
	action: string;
	payload: string;
	status: SyncStatus;
	retry_count: number;
	last_error?: string;
	created_at: string;
	updated_at: string;
}

// --- Reports ---

export interface SalesSummary {
	period: string;
	order_count: number;
	return_count: number;
	gross_sales: number;
	total_discount: number;
	total_vat: number;
	net_sales: number;
	total_refunds: number;
	revenue: number;
	cash_amount: number;
	transfer_amount: number;
	card_amount: number;
}

export interface SalesReportResponse {
	branch_id?: string;
	date_from: string;
	date_to: string;
	group_by: string;
	summary: SalesSummary;
	breakdown: SalesSummary[];
}

export interface BranchSalesSummary {
	branch_id: string;
	branch_name: string;
	branch_code: string;
	order_count: number;
	return_count: number;
	gross_sales: number;
	net_sales: number;
	refunds: number;
	revenue: number;
}

export interface ConsolidatedReportResponse {
	date_from: string;
	date_to: string;
	total: SalesSummary;
	branches: BranchSalesSummary[];
}

export interface NegativeStockItem {
	product_id: string;
	product_name: string;
	product_sku: string;
	branch_id: string;
	branch_name: string;
	branch_code: string;
	quantity: number;
	updated_at: string;
}

// --- API common ---

export interface ApiError {
	error: string;
}

export interface PaginatedParams {
	page?: number;
	page_size?: number;
	search?: string;
}
