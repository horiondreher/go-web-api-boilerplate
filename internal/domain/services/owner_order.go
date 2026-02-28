package services

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/horiondreher/go-web-api-boilerplate/internal/adapters/pgsqlc"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/domainerr"
	"github.com/horiondreher/go-web-api-boilerplate/internal/domain/ports"
	"github.com/horiondreher/go-web-api-boilerplate/internal/geo"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (service *ServiceManager) CreateOrder(ctx context.Context, order ports.NewOrder) (pgsqlc.CreateOrderRow, *domainerr.DomainError) {
	fulfillmentType := pgsqlc.FulfillmentType(order.FulfillmentType)
	if fulfillmentType != pgsqlc.FulfillmentTypePickup && fulfillmentType != pgsqlc.FulfillmentTypeDelivery {
		return pgsqlc.CreateOrderRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"fulfillment_type": "must be pickup or delivery"}, errors.New("invalid fulfillment type"))
	}

	deliveryAddress := pgtype.Text{}
	deliveryCity := pgtype.Text{}
	deliveryLat := pgtype.Numeric{}
	deliveryLng := pgtype.Numeric{}
	branchID := uuid.Nil
	paymentMethodType, paymentTypeErr := service.resolvePaymentMethodTypeForOrder(ctx, order.MerchantID, order.PaymentMethodRef)
	if paymentTypeErr != nil {
		return pgsqlc.CreateOrderRow{}, paymentTypeErr
	}
	if fulfillmentType == pgsqlc.FulfillmentTypeDelivery {
		if order.Location == nil || strings.TrimSpace(order.Location.AddressLine) == "" || strings.TrimSpace(order.Location.City) == "" {
			return pgsqlc.CreateOrderRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"location": "delivery location is required"}, errors.New("missing delivery location"))
		}
		if order.Location.Lat < -90 || order.Location.Lat > 90 || order.Location.Lng < -180 || order.Location.Lng > 180 {
			return pgsqlc.CreateOrderRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"location": "invalid coordinates"}, errors.New("invalid coordinates"))
		}

		resolvedBranchID, resolveErr := service.resolveDeliveryBranchID(ctx, order.MerchantID, order.Location.Lat, order.Location.Lng)
		if resolveErr != nil {
			return pgsqlc.CreateOrderRow{}, resolveErr
		}
		branchID = resolvedBranchID

		latNumeric, latErr := numericFromFloat64(order.Location.Lat)
		if latErr != nil {
			return pgsqlc.CreateOrderRow{}, latErr
		}
		lngNumeric, lngErr := numericFromFloat64(order.Location.Lng)
		if lngErr != nil {
			return pgsqlc.CreateOrderRow{}, lngErr
		}

		deliveryAddress = pgtype.Text{String: strings.TrimSpace(order.Location.AddressLine), Valid: true}
		deliveryCity = pgtype.Text{String: strings.TrimSpace(order.Location.City), Valid: true}
		deliveryLat = latNumeric
		deliveryLng = lngNumeric
	}

	cart, cartErr := service.store.GetCartByMerchantAndID(ctx, pgsqlc.GetCartByMerchantAndIDParams{MerchantID: order.MerchantID, ID: order.CartID})
	if cartErr != nil {
		return pgsqlc.CreateOrderRow{}, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant cart", cartErr)
	}

	itemCount, itemCountErr := service.store.CountCartItemsByMerchantAndCart(ctx, pgsqlc.CountCartItemsByMerchantAndCartParams{MerchantID: order.MerchantID, CartID: order.CartID})
	if itemCountErr != nil {
		return pgsqlc.CreateOrderRow{}, domainerr.MatchPostgresError(itemCountErr)
	}
	if itemCount == 0 {
		return pgsqlc.CreateOrderRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"cart_id": "cart is empty"}, errors.New("empty cart"))
	}

	cartItems, cartItemsErr := service.store.ListCartItemsByMerchantAndCart(ctx, pgsqlc.ListCartItemsByMerchantAndCartParams{MerchantID: order.MerchantID, CartID: order.CartID})
	if cartItemsErr != nil {
		return pgsqlc.CreateOrderRow{}, domainerr.MatchPostgresError(cartItemsErr)
	}

	subtotal := int64(0)
	tax := int64(0)
	for _, cartItem := range cartItems {
		lineSubtotal := cartItem.UnitPrice * int64(cartItem.Quantity)
		subtotal += lineSubtotal

		vatPercent, vatErr := service.resolveVATPercentForOrderItem(ctx, order.MerchantID, cartItem.ProductID, paymentMethodType, cartItem.VatPercent)
		if vatErr != nil {
			return pgsqlc.CreateOrderRow{}, vatErr
		}
		lineTax := int64(math.Round(float64(lineSubtotal) * vatPercent / 100))
		tax += lineTax
	}
	total := subtotal + tax

	createdOrder, createOrderErr := service.store.CreateOrder(ctx, pgsqlc.CreateOrderParams{
		MerchantID:          order.MerchantID,
		SessionID:           cart.SessionID,
		BranchID:            branchID,
		CartID:              order.CartID,
		Status:              pgsqlc.OrderStatusPending,
		FulfillmentType:     fulfillmentType,
		DeliveryAddressLine: deliveryAddress,
		DeliveryCity:        deliveryCity,
		DeliveryLat:         deliveryLat,
		DeliveryLng:         deliveryLng,
		Subtotal:            subtotal,
		Tax:                 tax,
		Total:               total,
	})
	if createOrderErr != nil {
		return pgsqlc.CreateOrderRow{}, domainerr.MatchPostgresError(createOrderErr)
	}

	for _, cartItem := range cartItems {
		lineTotal := cartItem.UnitPrice * int64(cartItem.Quantity)
		itemVATPercent, vatErr := service.resolveVATPercentForOrderItem(ctx, order.MerchantID, cartItem.ProductID, paymentMethodType, cartItem.VatPercent)
		if vatErr != nil {
			return pgsqlc.CreateOrderRow{}, vatErr
		}
		itemVATNumeric, numericErr := numericFromFloat64(itemVATPercent)
		if numericErr != nil {
			return pgsqlc.CreateOrderRow{}, numericErr
		}
		_, createOrderItemErr := service.store.CreateOrderItem(ctx, pgsqlc.CreateOrderItemParams{
			MerchantID:      order.MerchantID,
			OrderID:         createdOrder.ID,
			ProductID:       cartItem.ProductID,
			Quantity:        cartItem.Quantity,
			UnitPrice:       cartItem.UnitPrice,
			VatPercent:      itemVATNumeric,
			LineTotal:       lineTotal,
			Note:            cartItem.Note,
			PrescriptionRef: cartItem.PrescriptionRef,
		})
		if createOrderItemErr != nil {
			return pgsqlc.CreateOrderRow{}, domainerr.MatchPostgresError(createOrderItemErr)
		}
	}

	if setCartErr := service.store.SetCartInactive(ctx, pgsqlc.SetCartInactiveParams{MerchantID: order.MerchantID, ID: order.CartID}); setCartErr != nil {
		return pgsqlc.CreateOrderRow{}, domainerr.MatchPostgresError(setCartErr)
	}

	return createdOrder, nil
}

func (service *ServiceManager) resolvePaymentMethodTypeForOrder(ctx context.Context, merchantID uuid.UUID, paymentMethodRef string) (pgsqlc.PaymentMethodType, *domainerr.DomainError) {
	if paymentMethodRef == "cash" {
		if err := service.store.EnsureDefaultCashPaymentMethod(ctx, merchantID); err != nil {
			return "", domainerr.MatchPostgresError(err)
		}
		return pgsqlc.PaymentMethodTypeCash, nil
	}

	parsedID, parseErr := uuid.Parse(paymentMethodRef)
	if parseErr != nil {
		return "", domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"payment_method_id": "must be cash or a valid uuid"}, parseErr)
	}

	paymentMethod, paymentMethodErr := service.store.GetPaymentMethodByMerchantAndID(ctx, pgsqlc.GetPaymentMethodByMerchantAndIDParams{MerchantID: merchantID, ID: parsedID})
	if paymentMethodErr != nil {
		return "", domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant payment method", paymentMethodErr)
	}

	return paymentMethod.Type, nil
}

func (service *ServiceManager) resolveVATPercentForOrderItem(ctx context.Context, merchantID uuid.UUID, productID uuid.UUID, paymentMethodType pgsqlc.PaymentMethodType, fallbackVAT pgtype.Numeric) (float64, *domainerr.DomainError) {
	productRule, productRuleErr := service.store.GetVATRuleByMerchantProductAndPayment(ctx, pgsqlc.GetVATRuleByMerchantProductAndPaymentParams{
		MerchantID:        merchantID,
		ProductID:         productID,
		PaymentMethodType: paymentMethodType,
	})
	if productRuleErr == nil {
		vatPercent, vatErr := numericToFloat64InService(productRule.VatPercent)
		if vatErr != nil {
			return 0, vatErr
		}
		return vatPercent, nil
	}
	if !errors.Is(productRuleErr, pgx.ErrNoRows) {
		return 0, domainerr.MatchPostgresError(productRuleErr)
	}

	defaultRule, defaultRuleErr := service.store.GetDefaultVATRuleByMerchantAndPayment(ctx, pgsqlc.GetDefaultVATRuleByMerchantAndPaymentParams{
		MerchantID:        merchantID,
		PaymentMethodType: paymentMethodType,
	})
	if defaultRuleErr == nil {
		vatPercent, vatErr := numericToFloat64InService(defaultRule.VatPercent)
		if vatErr != nil {
			return 0, vatErr
		}
		return vatPercent, nil
	}
	if !errors.Is(defaultRuleErr, pgx.ErrNoRows) {
		return 0, domainerr.MatchPostgresError(defaultRuleErr)
	}

	vatPercent, fallbackErr := numericToFloat64InService(fallbackVAT)
	if fallbackErr != nil {
		return 0, fallbackErr
	}
	return vatPercent, nil
}

func (service *ServiceManager) resolveDeliveryBranchID(ctx context.Context, merchantID uuid.UUID, lat float64, lng float64) (uuid.UUID, *domainerr.DomainError) {
	branches, branchErr := service.store.ListBranchesByMerchant(ctx, merchantID)
	if branchErr != nil {
		return uuid.Nil, domainerr.MatchPostgresError(branchErr)
	}
	if len(branches) == 0 {
		return uuid.Nil, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"location": "outside service area"}, errors.New("no branches configured"))
	}

	deliveryAreas, deliveryAreaErr := service.store.ListDeliveryAreasByMerchant(ctx, merchantID)
	if deliveryAreaErr != nil {
		return uuid.Nil, domainerr.MatchPostgresError(deliveryAreaErr)
	}

	branchPolygons := make(map[uuid.UUID][]geo.Polygon)
	for _, area := range deliveryAreas {
		if len(area.PolygonPoints) == 0 {
			continue
		}

		points := make([]geo.Point, 0)
		if err := json.Unmarshal(area.PolygonPoints, &points); err != nil {
			return uuid.Nil, domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid delivery area polygon", err)
		}

		polygon, polygonErr := geo.NewPolygon(points)
		if polygonErr != nil {
			return uuid.Nil, domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid delivery area polygon", polygonErr)
		}

		branchPolygons[area.BranchID] = append(branchPolygons[area.BranchID], polygon)
	}

	deliveryPoint := geo.Point{Lat: lat, Lng: lng}
	var selectedBranchID uuid.UUID
	hasCandidate := false
	closestDistance := 0.0
	for _, branch := range branches {
		isServiceableBranch := false
		branchZones := branchPolygons[branch.ID]
		for _, polygon := range branchZones {
			if polygon.Contains(deliveryPoint) {
				isServiceableBranch = true
				break
			}
		}

		if !isServiceableBranch {
			continue
		}

		distanceKM := geo.HaversineDistanceKM(geo.Point{Lat: branch.Latitude, Lng: branch.Longitude}, deliveryPoint)
		if !hasCandidate || distanceKM < closestDistance {
			hasCandidate = true
			closestDistance = distanceKM
			selectedBranchID = branch.ID
		}
	}

	if !hasCandidate {
		return uuid.Nil, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"location": "outside service area"}, errors.New("outside service area"))
	}

	return selectedBranchID, nil
}

func (service *ServiceManager) UpdateOrderStatus(ctx context.Context, merchantID uuid.UUID, orderID uuid.UUID, status string) (pgsqlc.UpdateOrderStatusByMerchantRow, *domainerr.DomainError) {
	targetStatus := pgsqlc.OrderStatus(status)
	if targetStatus != pgsqlc.OrderStatusPending && targetStatus != pgsqlc.OrderStatusConfirmed && targetStatus != pgsqlc.OrderStatusCancelled && targetStatus != pgsqlc.OrderStatusOutForDelivery && targetStatus != pgsqlc.OrderStatusCompleted && targetStatus != pgsqlc.OrderStatusRefunded {
		return pgsqlc.UpdateOrderStatusByMerchantRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"status": "invalid order status"}, errors.New("invalid order status"))
	}

	currentOrder, orderErr := service.store.GetOrderByMerchantAndID(ctx, pgsqlc.GetOrderByMerchantAndIDParams{MerchantID: merchantID, ID: orderID})
	if orderErr != nil {
		return pgsqlc.UpdateOrderStatusByMerchantRow{}, domainerr.NewDomainError(http.StatusUnauthorized, domainerr.UnauthorizedError, "invalid merchant order", orderErr)
	}

	if !isValidStatusTransition(currentOrder.Status, targetStatus) {
		return pgsqlc.UpdateOrderStatusByMerchantRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"status": "invalid status transition"}, errors.New("invalid status transition"))
	}

	if targetStatus == pgsqlc.OrderStatusRefunded && !currentOrder.IsPaid {
		return pgsqlc.UpdateOrderStatusByMerchantRow{}, domainerr.NewDomainError(http.StatusUnprocessableEntity, domainerr.ValidationError, map[string]string{"status": "refunded allowed only for paid orders"}, errors.New("order is not paid"))
	}

	updatedOrder, updateErr := service.store.UpdateOrderStatusByMerchant(ctx, pgsqlc.UpdateOrderStatusByMerchantParams{
		MerchantID: merchantID,
		ID:         orderID,
		Status:     targetStatus,
		Column4:    targetStatus == pgsqlc.OrderStatusCancelled,
		Column5:    targetStatus == pgsqlc.OrderStatusRefunded,
	})
	if updateErr != nil {
		return pgsqlc.UpdateOrderStatusByMerchantRow{}, domainerr.MatchPostgresError(updateErr)
	}

	return updatedOrder, nil
}

func numericToFloat64InService(value pgtype.Numeric) (float64, *domainerr.DomainError) {
	floatVal, err := value.Float64Value()
	if err != nil {
		return 0, domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid numeric value", err)
	}
	if !floatVal.Valid {
		return 0, domainerr.NewDomainError(http.StatusInternalServerError, domainerr.InternalError, "invalid numeric value", errors.New("numeric value is not valid"))
	}
	return floatVal.Float64, nil
}

func isValidStatusTransition(current pgsqlc.OrderStatus, target pgsqlc.OrderStatus) bool {
	if current == target {
		return false
	}

	switch current {
	case pgsqlc.OrderStatusPending:
		return target == pgsqlc.OrderStatusConfirmed || target == pgsqlc.OrderStatusCancelled
	case pgsqlc.OrderStatusConfirmed:
		return target == pgsqlc.OrderStatusOutForDelivery || target == pgsqlc.OrderStatusCancelled || target == pgsqlc.OrderStatusRefunded
	case pgsqlc.OrderStatusOutForDelivery:
		return target == pgsqlc.OrderStatusCompleted || target == pgsqlc.OrderStatusRefunded
	case pgsqlc.OrderStatusCompleted:
		return target == pgsqlc.OrderStatusRefunded
	default:
		return false
	}
}
