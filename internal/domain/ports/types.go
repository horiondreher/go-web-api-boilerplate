package ports

import (
	"time"

	"github.com/google/uuid"
)

type NewUser struct {
	MerchantID uuid.UUID
	Role       string
	FullName   string
	Email      string
	Password   string
}

type NewMerchant struct {
	Name    string
	Slug    string
	Logo    string
	Number  string
	Address string
	NTN     string
	Domain  string
	Type    string
}

type NewBranch struct {
	MerchantID uuid.UUID
	Name       string
	Code       string
	Address    string
	Latitude   float64
	Longitude  float64
}

type NewDeliveryArea struct {
	MerchantID uuid.UUID
	BranchID   uuid.UUID
	Name       string
	City       string
	Polygon    []DeliveryZonePoint
}

type NewArea struct {
	Name    string
	City    string
	Polygon []DeliveryZonePoint
}

type NewZone struct {
	MerchantID uuid.UUID
	Name       string
	City       string
	AreaIDs    []uuid.UUID
}

type AssignBranchZones struct {
	MerchantID uuid.UUID
	BranchID   uuid.UUID
	ZoneIDs    []uuid.UUID
}

type DeliveryZonePoint struct {
	Lat float64
	Lng float64
}

type NewVATRule struct {
	MerchantID        uuid.UUID
	ProductID         *uuid.UUID
	PaymentMethodType string
	VATPercent        float64
}

type NewSubscription struct {
	MerchantID uuid.UUID
	Plan       string
	Status     string
	StartsAt   time.Time
	EndsAt     time.Time
}

type LoginUser struct {
	MerchantID uuid.UUID
	Email      string
	Password   string
}

type MerchantContext struct {
	MerchantID         uuid.UUID
	MerchantSlug       string
	MerchantType       string
	SubscriptionStatus string
}

type NewProduct struct {
	MerchantID           uuid.UUID
	Name                 string
	Category             string
	Sku                  string
	BasePrice            int64
	IsPreorder           bool
	MadeToOrder          bool
	RequiresPrescription bool
	AvailableForDelivery bool
	AvailableForPickup   bool
}

type NewCategory struct {
	MerchantID uuid.UUID
	Name       string
}

type UpdateCategory struct {
	MerchantID uuid.UUID
	CategoryID uuid.UUID
	Name       string
}

type CategorySummary struct {
	ID         uuid.UUID
	MerchantID uuid.UUID
	Name       string
}

type ProductSummary struct {
	ID                   uuid.UUID
	MerchantID           uuid.UUID
	Name                 string
	Category             string
	Sku                  string
	BasePrice            int64
	IsPreorder           bool
	MadeToOrder          bool
	RequiresPrescription bool
	AvailableForDelivery bool
	AvailableForPickup   bool
}

type NewDiscount struct {
	MerchantID uuid.UUID
	ProductID  uuid.UUID
	Code       string
	Name       string
	Type       string
	Value      float64
	StartsAt   time.Time
	EndsAt     time.Time
}

type NewProductAddon struct {
	MerchantID uuid.UUID
	ProductID  uuid.UUID
	Name       string
	Price      int64
}

type NewInventory struct {
	MerchantID uuid.UUID
	ProductID  uuid.UUID
	InStock    int32
}

type NewCartItem struct {
	MerchantID      uuid.UUID
	SessionID       uuid.UUID
	ProductID       uuid.UUID
	Quantity        int32
	VATPercent      float64
	Note            string
	PrescriptionRef string
	HasNote         bool
	HasPrescription bool
}

type NewOrderLocation struct {
	AddressLine string
	City        string
	Lat         float64
	Lng         float64
}

type SetSessionArea struct {
	MerchantID uuid.UUID
	SessionID  uuid.UUID
	AreaID     *uuid.UUID
	Lat        *float64
	Lng        *float64
}

type NewOrder struct {
	MerchantID       uuid.UUID
	CartID           uuid.UUID
	PaymentMethodRef string
	FulfillmentType  string
	Location         *NewOrderLocation
}

type NewPaymentMethod struct {
	MerchantID uuid.UUID
	Type       string
	Label      string
	IsDefault  bool
}

type PayOrder struct {
	MerchantID       uuid.UUID
	OrderID          uuid.UUID
	PaymentMethodRef string
	Amount           int64
}

type NewUserSession struct {
	MerchantID            uuid.UUID
	RefreshTokenID        uuid.UUID
	Email                 string
	RefreshToken          string
	UserAgent             string
	ClientIP              string
	RefreshTokenExpiresAt time.Time
}
