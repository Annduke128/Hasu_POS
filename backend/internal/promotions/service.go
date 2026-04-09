package promotions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPromotionNotFound   = errors.New("promotion not found")
	ErrDuplicateCode       = errors.New("promotion code already exists")
	ErrInvalidPromoType    = errors.New("invalid promo_type")
	ErrInvalidScope        = errors.New("invalid scope")
	ErrInvalidDiscountType = errors.New("invalid discount_type")
)

// Service handles promotion operations
type Service struct {
	db *pgxpool.Pool
}

// NewService creates a new promotions service
func NewService(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

// CreatePromotion creates a new promotion with rules
func (s *Service) CreatePromotion(ctx context.Context, accountID string, req CreatePromotionRequest) (*PromotionWithRules, error) {
	if req.PromoType != "supplier" && req.PromoType != "store" {
		return nil, ErrInvalidPromoType
	}
	if req.Scope != "product" && req.Scope != "order" {
		return nil, ErrInvalidScope
	}
	if req.DiscountType != "percentage" && req.DiscountType != "fixed_amount" {
		return nil, ErrInvalidDiscountType
	}
	if req.DiscountValue <= 0 {
		return nil, ErrInvalidDiscountType
	}
	if req.DiscountType == "percentage" && req.DiscountValue > 100 {
		return nil, ErrInvalidDiscountType
	}

	startDate, err := time.Parse(time.RFC3339, req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("parse start_date: %w", err)
	}
	endDate, err := time.Parse(time.RFC3339, req.EndDate)
	if err != nil {
		return nil, fmt.Errorf("parse end_date: %w", err)
	}

	if accountID == "" {
		accountID = "00000000-0000-0000-0000-000000000000"
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	var p Promotion
	row := tx.QueryRow(ctx, `
		INSERT INTO promotions (code, name, description, promo_type, scope, discount_type, discount_value, min_quantity, min_order_amount, branch_id, start_date, end_date, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, code, name, description, promo_type, scope, discount_type, discount_value, min_quantity, min_order_amount, branch_id, start_date, end_date, is_active, created_by, created_at, updated_at
	`, req.Code, req.Name, req.Description, req.PromoType, req.Scope, req.DiscountType, req.DiscountValue, req.MinQuantity, req.MinOrderAmount, req.BranchID, startDate, endDate, accountID)

	if err := row.Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.PromoType, &p.Scope, &p.DiscountType, &p.DiscountValue, &p.MinQuantity, &p.MinOrderAmount, &p.BranchID, &p.StartDate, &p.EndDate, &p.IsActive, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
		if strings.Contains(err.Error(), "duplicate key") && strings.Contains(err.Error(), "promotions_code_key") {
			return nil, ErrDuplicateCode
		}
		return nil, fmt.Errorf("create promotion: %w", err)
	}

	rules := []PromoRule{}
	for _, r := range req.Rules {
		var rule PromoRule
		err := tx.QueryRow(ctx, `
			INSERT INTO promo_rules (promotion_id, product_id, category)
			VALUES ($1, $2, $3)
			RETURNING id, promotion_id, product_id, category, created_at
		`, p.ID, r.ProductID, r.Category).Scan(&rule.ID, &rule.PromotionID, &rule.ProductID, &rule.Category, &rule.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("create promo rule: %w", err)
		}
		rules = append(rules, rule)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit promotion: %w", err)
	}

	return &PromotionWithRules{Promotion: p, Rules: rules}, nil
}

// GetPromotion retrieves a promotion with rules
func (s *Service) GetPromotion(ctx context.Context, promotionID string) (*PromotionWithRules, error) {
	var p Promotion
	err := s.db.QueryRow(ctx, `
		SELECT id, code, name, description, promo_type, scope, discount_type, discount_value, min_quantity, min_order_amount, branch_id, start_date, end_date, is_active, created_by, created_at, updated_at
		FROM promotions WHERE id = $1
	`, promotionID).Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.PromoType, &p.Scope, &p.DiscountType, &p.DiscountValue, &p.MinQuantity, &p.MinOrderAmount, &p.BranchID, &p.StartDate, &p.EndDate, &p.IsActive, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPromotionNotFound
		}
		return nil, fmt.Errorf("get promotion: %w", err)
	}

	rules, err := s.getRulesByPromotionIDs(ctx, []string{promotionID})
	if err != nil {
		return nil, err
	}

	return &PromotionWithRules{Promotion: p, Rules: rules[promotionID]}, nil
}

// UpdatePromotion updates a promotion
func (s *Service) UpdatePromotion(ctx context.Context, promotionID string, req UpdatePromotionRequest) (*Promotion, error) {
	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if req.Name != nil {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *req.Name)
		argIdx++
	}
	if req.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *req.Description)
		argIdx++
	}
	if req.DiscountValue != nil {
		if *req.DiscountValue <= 0 {
			return nil, ErrInvalidDiscountType
		}
		setClauses = append(setClauses, fmt.Sprintf("discount_value = $%d", argIdx))
		args = append(args, *req.DiscountValue)
		argIdx++
	}
	if req.MinQuantity != nil {
		setClauses = append(setClauses, fmt.Sprintf("min_quantity = $%d", argIdx))
		args = append(args, *req.MinQuantity)
		argIdx++
	}
	if req.MinOrderAmount != nil {
		setClauses = append(setClauses, fmt.Sprintf("min_order_amount = $%d", argIdx))
		args = append(args, *req.MinOrderAmount)
		argIdx++
	}
	if req.StartDate != nil {
		startDate, err := time.Parse(time.RFC3339, *req.StartDate)
		if err != nil {
			return nil, fmt.Errorf("parse start_date: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("start_date = $%d", argIdx))
		args = append(args, startDate)
		argIdx++
	}
	if req.EndDate != nil {
		endDate, err := time.Parse(time.RFC3339, *req.EndDate)
		if err != nil {
			return nil, fmt.Errorf("parse end_date: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("end_date = $%d", argIdx))
		args = append(args, endDate)
		argIdx++
	}
	if req.IsActive != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *req.IsActive)
		argIdx++
	}

	if len(setClauses) == 0 {
		pwr, err := s.GetPromotion(ctx, promotionID)
		if err != nil {
			return nil, err
		}
		return &pwr.Promotion, nil
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, promotionID)

	query := fmt.Sprintf(`
		UPDATE promotions SET %s WHERE id = $%d
		RETURNING id, code, name, description, promo_type, scope, discount_type, discount_value, min_quantity, min_order_amount, branch_id, start_date, end_date, is_active, created_by, created_at, updated_at
	`, strings.Join(setClauses, ", "), argIdx)

	var p Promotion
	err := s.db.QueryRow(ctx, query, args...).Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.PromoType, &p.Scope, &p.DiscountType, &p.DiscountValue, &p.MinQuantity, &p.MinOrderAmount, &p.BranchID, &p.StartDate, &p.EndDate, &p.IsActive, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPromotionNotFound
		}
		return nil, fmt.Errorf("update promotion: %w", err)
	}

	return &p, nil
}

// TogglePromotion toggles promotion active status
func (s *Service) TogglePromotion(ctx context.Context, promotionID string, isActive bool) (*Promotion, error) {
	var p Promotion
	err := s.db.QueryRow(ctx, `
		UPDATE promotions SET is_active = $1, updated_at = NOW() WHERE id = $2
		RETURNING id, code, name, description, promo_type, scope, discount_type, discount_value, min_quantity, min_order_amount, branch_id, start_date, end_date, is_active, created_by, created_at, updated_at
	`, isActive, promotionID).Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.PromoType, &p.Scope, &p.DiscountType, &p.DiscountValue, &p.MinQuantity, &p.MinOrderAmount, &p.BranchID, &p.StartDate, &p.EndDate, &p.IsActive, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPromotionNotFound
		}
		return nil, fmt.Errorf("toggle promotion: %w", err)
	}

	return &p, nil
}

// DeletePromotion deletes a promotion
func (s *Service) DeletePromotion(ctx context.Context, promotionID string) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM promotions WHERE id = $1`, promotionID)
	if err != nil {
		return fmt.Errorf("delete promotion: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrPromotionNotFound
	}
	return nil
}

// ListPromotions lists promotions with filters and pagination
func (s *Service) ListPromotions(ctx context.Context, params PromotionListParams) (*PromotionListResponse, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.PageSize < 1 || params.PageSize > 100 {
		params.PageSize = 20
	}

	whereClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if params.BranchID != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("(branch_id IS NULL OR branch_id = $%d)", argIdx))
		args = append(args, params.BranchID)
		argIdx++
	}
	if params.PromoType != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("promo_type = $%d", argIdx))
		args = append(args, params.PromoType)
		argIdx++
	}
	if params.Scope != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("scope = $%d", argIdx))
		args = append(args, params.Scope)
		argIdx++
	}
	if params.Active != nil {
		whereClauses = append(whereClauses, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *params.Active)
		argIdx++
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM promotions %s", whereSQL)
	var total int
	err := s.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("count promotions: %w", err)
	}

	offset := (params.Page - 1) * params.PageSize
	query := fmt.Sprintf(`
		SELECT id, code, name, description, promo_type, scope, discount_type, discount_value, min_quantity, min_order_amount, branch_id, start_date, end_date, is_active, created_by, created_at, updated_at
		FROM promotions
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereSQL, argIdx, argIdx+1)
	args = append(args, params.PageSize, offset)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list promotions: %w", err)
	}
	defer rows.Close()

	promotions := []Promotion{}
	promotionIDs := []string{}
	for rows.Next() {
		var p Promotion
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.PromoType, &p.Scope, &p.DiscountType, &p.DiscountValue, &p.MinQuantity, &p.MinOrderAmount, &p.BranchID, &p.StartDate, &p.EndDate, &p.IsActive, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan promotion: %w", err)
		}
		promotions = append(promotions, p)
		promotionIDs = append(promotionIDs, p.ID)
	}

	rulesByPromo := map[string][]PromoRule{}
	if len(promotionIDs) > 0 {
		rulesByPromo, err = s.getRulesByPromotionIDs(ctx, promotionIDs)
		if err != nil {
			return nil, err
		}
	}

	result := []PromotionWithRules{}
	for _, p := range promotions {
		result = append(result, PromotionWithRules{
			Promotion: p,
			Rules:     rulesByPromo[p.ID],
		})
	}

	return &PromotionListResponse{
		Promotions: result,
		Total:      total,
		Page:       params.Page,
		PageSize:   params.PageSize,
	}, nil
}

// CalculatePromotions resolves applicable promotions for cart
func (s *Service) CalculatePromotions(ctx context.Context, req CalculatePromosRequest) (*CalculatePromosResponse, error) {
	if req.OrderTotal < 0 {
		req.OrderTotal = 0
	}

	where := `WHERE is_active = TRUE AND NOW() BETWEEN start_date AND end_date`
	args := []interface{}{}
	if req.BranchID != "" {
		where += " AND (branch_id IS NULL OR branch_id = $1)"
		args = append(args, req.BranchID)
	}

	query := fmt.Sprintf(`
		SELECT id, code, name, description, promo_type, scope, discount_type, discount_value, min_quantity, min_order_amount, branch_id, start_date, end_date, is_active, created_by, created_at, updated_at
		FROM promotions
		%s
	`, where)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("fetch promotions: %w", err)
	}
	defer rows.Close()

	promos := []Promotion{}
	promoIDs := []string{}
	for rows.Next() {
		var p Promotion
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.PromoType, &p.Scope, &p.DiscountType, &p.DiscountValue, &p.MinQuantity, &p.MinOrderAmount, &p.BranchID, &p.StartDate, &p.EndDate, &p.IsActive, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan promotion: %w", err)
		}
		promos = append(promos, p)
		promoIDs = append(promoIDs, p.ID)
	}

	rulesByPromo := map[string][]PromoRule{}
	if len(promoIDs) > 0 {
		rulesByPromo, err = s.getRulesByPromotionIDs(ctx, promoIDs)
		if err != nil {
			return nil, err
		}
	}

	itemDiscounts := map[string]ApplicablePromo{}
	itemDiscountTotals := map[string]float64{}
	orderSubtotal := req.OrderTotal
	if orderSubtotal <= 0 {
		for _, item := range req.Items {
			orderSubtotal += item.LineTotal
		}
	}

	for _, item := range req.Items {
		bestByType := map[string]ApplicablePromo{}
		bestByTypeAmount := map[string]float64{}

		for _, promo := range promos {
			if promo.Scope != "product" {
				continue
			}
			rules := rulesByPromo[promo.ID]
			if !ruleMatchesItem(rules, item) {
				continue
			}
			if promo.MinQuantity != nil && item.Quantity < *promo.MinQuantity {
				continue
			}
			discountAmount := calculateDiscountAmount(promo, item.LineTotal)
			if discountAmount <= 0 {
				continue
			}

			ap := ApplicablePromo{
				PromotionID:    promo.ID,
				Code:           promo.Code,
				Name:           promo.Name,
				PromoType:      promo.PromoType,
				Scope:          promo.Scope,
				DiscountType:   promo.DiscountType,
				DiscountValue:  promo.DiscountValue,
				DiscountAmount: discountAmount,
			}

			if curr, ok := bestByTypeAmount[promo.PromoType]; !ok || discountAmount > curr {
				bestByTypeAmount[promo.PromoType] = discountAmount
				bestByType[promo.PromoType] = ap
			}
		}

		bestPromo := pickBestPromo(bestByType)
		if bestPromo != nil {
			itemDiscounts[item.ProductID] = *bestPromo
			itemDiscountTotals[item.ProductID] = bestPromo.DiscountAmount
			orderSubtotal -= bestPromo.DiscountAmount
		}
	}

	if orderSubtotal < 0 {
		orderSubtotal = 0
	}

	orderBestByType := map[string]ApplicablePromo{}
	orderBestAmount := map[string]float64{}
	for _, promo := range promos {
		if promo.Scope != "order" {
			continue
		}
		if promo.MinOrderAmount != nil && orderSubtotal < *promo.MinOrderAmount {
			continue
		}

		discountAmount := calculateDiscountAmount(promo, orderSubtotal)
		if discountAmount <= 0 {
			continue
		}

		ap := ApplicablePromo{
			PromotionID:    promo.ID,
			Code:           promo.Code,
			Name:           promo.Name,
			PromoType:      promo.PromoType,
			Scope:          promo.Scope,
			DiscountType:   promo.DiscountType,
			DiscountValue:  promo.DiscountValue,
			DiscountAmount: discountAmount,
		}
		if curr, ok := orderBestAmount[promo.PromoType]; !ok || discountAmount > curr {
			orderBestAmount[promo.PromoType] = discountAmount
			orderBestByType[promo.PromoType] = ap
		}
	}

	var orderDiscount *ApplicablePromo
	bestOrder := pickBestPromo(orderBestByType)
	if bestOrder != nil {
		orderDiscount = bestOrder
		orderSubtotal -= bestOrder.DiscountAmount
	}

	if orderSubtotal < 0 {
		orderSubtotal = 0
	}

	totalDiscount := 0.0
	for _, v := range itemDiscountTotals {
		totalDiscount += v
	}
	if orderDiscount != nil {
		totalDiscount += orderDiscount.DiscountAmount
	}

	finalTotal := req.OrderTotal
	if finalTotal <= 0 {
		finalTotal = orderSubtotal
	} else {
		finalTotal = req.OrderTotal - totalDiscount
		if finalTotal < 0 {
			finalTotal = 0
		}
	}

	return &CalculatePromosResponse{
		ItemDiscounts: itemDiscounts,
		OrderDiscount: orderDiscount,
		TotalDiscount: totalDiscount,
		FinalTotal:    finalTotal,
	}, nil
}

func (s *Service) getRulesByPromotionIDs(ctx context.Context, promoIDs []string) (map[string][]PromoRule, error) {
	if len(promoIDs) == 0 {
		return map[string][]PromoRule{}, nil
	}

	placeholders := []string{}
	args := []interface{}{}
	for i, id := range promoIDs {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
		args = append(args, id)
	}

	query := fmt.Sprintf(`
		SELECT id, promotion_id, product_id, category, created_at
		FROM promo_rules
		WHERE promotion_id IN (%s)
		ORDER BY created_at ASC
	`, strings.Join(placeholders, ", "))

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list promo rules: %w", err)
	}
	defer rows.Close()

	result := map[string][]PromoRule{}
	for rows.Next() {
		var r PromoRule
		if err := rows.Scan(&r.ID, &r.PromotionID, &r.ProductID, &r.Category, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan promo rule: %w", err)
		}
		result[r.PromotionID] = append(result[r.PromotionID], r)
	}

	return result, nil
}

func ruleMatchesItem(rules []PromoRule, item CartItem) bool {
	if len(rules) == 0 {
		return true
	}
	for _, r := range rules {
		if r.ProductID != nil && *r.ProductID == item.ProductID {
			return true
		}
		if r.Category != nil && *r.Category == item.Category {
			return true
		}
	}
	return false
}

func calculateDiscountAmount(p Promotion, base float64) float64 {
	if base <= 0 {
		return 0
	}
	if p.DiscountType == "percentage" {
		return base * p.DiscountValue / 100
	}
	if p.DiscountType == "fixed_amount" {
		if p.DiscountValue > base {
			return base
		}
		return p.DiscountValue
	}
	return 0
}

func pickBestPromo(bestByType map[string]ApplicablePromo) *ApplicablePromo {
	var best *ApplicablePromo
	for _, ap := range bestByType {
		if best == nil || ap.DiscountAmount > best.DiscountAmount {
			copy := ap
			best = &copy
		}
	}
	return best
}
