package ports

type ApplicationService interface {
	MerchantAdminPort
	CatalogPort
	CommercePort
	AuthPort
}
