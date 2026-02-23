package services

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
	"github.com/jackc/pgx/v5"
)

func (service *ServiceManager) CreatePaymentMethod(ctx context.Context, paymentMethod ports.NewPaymentMethod) (pgsqlc.CreatePaymentMethodRow, *domainerr.DomainError) {
	if paymentMethod.Type != "cash" && paymentMethod.Type != "card" {
		return pgsqlc.CreatePaymentMethodRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"type": "must be cash or card"}, errors.New("invalid payment method type"))
	}

	if err := service.store.EnsureDefaultCashPaymentMethod(ctx, paymentMethod.MerchantID); err != nil {
		return pgsqlc.CreatePaymentMethodRow{}, domainerr.MatchPostgresError(err)
	}

	createdPaymentMethod, err := service.store.CreatePaymentMethod(ctx, pgsqlc.CreatePaymentMethodParams{
		MerchantID: paymentMethod.MerchantID,
		Type:       pgsqlc.PaymentMethodType(paymentMethod.Type),
		Label:      paymentMethod.Label,
		IsDefault:  paymentMethod.IsDefault,
	})
	if err != nil {
		return pgsqlc.CreatePaymentMethodRow{}, domainerr.MatchPostgresError(err)
	}

	return createdPaymentMethod, nil
}

func (service *ServiceManager) ListPaymentMethods(ctx context.Context, merchantID uuid.UUID) ([]pgsqlc.ListPaymentMethodsByMerchantRow, *domainerr.DomainError) {
	if err := service.store.EnsureDefaultCashPaymentMethod(ctx, merchantID); err != nil {
		return nil, domainerr.MatchPostgresError(err)
	}

	paymentMethods, err := service.store.ListPaymentMethodsByMerchant(ctx, merchantID)
	if err != nil {
		return nil, domainerr.MatchPostgresError(err)
	}

	return paymentMethods, nil
}

func (service *ServiceManager) PayOrder(ctx context.Context, payOrder ports.PayOrder) (pgsqlc.MarkOrderPaidByMerchantRow, *domainerr.DomainError) {
	if payOrder.Amount <= 0 {
		return pgsqlc.MarkOrderPaidByMerchantRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"amount": "must be greater than 0"}, errors.New("invalid amount"))
	}

	order, orderErr := service.store.GetOrderByMerchantAndID(ctx, pgsqlc.GetOrderByMerchantAndIDParams{MerchantID: payOrder.MerchantID, ID: payOrder.OrderID})
	if orderErr != nil {
		return pgsqlc.MarkOrderPaidByMerchantRow{}, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant order", orderErr)
	}

	if order.IsPaid {
		return pgsqlc.MarkOrderPaidByMerchantRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"order": "order already paid"}, errors.New("order already paid"))
	}

	if payOrder.Amount != order.Total {
		return pgsqlc.MarkOrderPaidByMerchantRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"amount": "must match order total"}, errors.New("amount mismatch"))
	}

	paymentMethodID, paymentMethodErr := service.resolvePaymentMethodID(ctx, payOrder.MerchantID, payOrder.PaymentMethodRef)
	if paymentMethodErr != nil {
		return pgsqlc.MarkOrderPaidByMerchantRow{}, paymentMethodErr
	}

	paidOrder, markPaidErr := service.store.MarkOrderPaidByMerchant(ctx, pgsqlc.MarkOrderPaidByMerchantParams{
		MerchantID:      payOrder.MerchantID,
		ID:              payOrder.OrderID,
		PaymentMethodID: paymentMethodID,
	})
	if markPaidErr != nil {
		if errors.Is(markPaidErr, pgx.ErrNoRows) {
			return pgsqlc.MarkOrderPaidByMerchantRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"order": "order already paid"}, markPaidErr)
		}
		return pgsqlc.MarkOrderPaidByMerchantRow{}, domainerr.MatchPostgresError(markPaidErr)
	}

	return paidOrder, nil
}

func (service *ServiceManager) resolvePaymentMethodID(ctx context.Context, merchantID uuid.UUID, paymentMethodRef string) (uuid.UUID, *domainerr.DomainError) {
	if paymentMethodRef == "cash" {
		if err := service.store.EnsureDefaultCashPaymentMethod(ctx, merchantID); err != nil {
			return uuid.Nil, domainerr.MatchPostgresError(err)
		}
		cashMethod, err := service.store.GetDefaultCashPaymentMethodByMerchant(ctx, merchantID)
		if err != nil {
			return uuid.Nil, domainerr.MatchPostgresError(err)
		}
		return cashMethod.ID, nil
	}

	parsedID, parseErr := uuid.Parse(paymentMethodRef)
	if parseErr != nil {
		return uuid.Nil, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"payment_method_id": "must be cash or a valid uuid"}, parseErr)
	}

	paymentMethod, paymentMethodErr := service.store.GetPaymentMethodByMerchantAndID(ctx, pgsqlc.GetPaymentMethodByMerchantAndIDParams{MerchantID: merchantID, ID: parsedID})
	if paymentMethodErr != nil {
		return uuid.Nil, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant payment method", paymentMethodErr)
	}

	return paymentMethod.ID, nil
}
