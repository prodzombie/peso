package user

// Identity is the signed Homelab identity. ProfileID is only used on first sign-in.
type Identity struct {
	Issuer    string `json:"iss"`
	Subject   string `json:"sub"`
	ProfileID string `json:"peso_uid"`
	Name      string `json:"name"`
	Email     string `json:"email"`
}
