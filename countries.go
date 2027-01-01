package gainflow

import (
	"context"
	"net/http"
)

// Countries lists the countries pages can be read from directly. Any other
// country code falls back to the nearest one.
type Countries struct {
	// NativeCountries holds ISO 3166-1 alpha-2 codes, such as "US" and "PL".
	NativeCountries []string `json:"native_countries"`
	// RequestCountryURL is where to ask for another country; put its code in
	// the query parameter named RequestCountryParam.
	RequestCountryURL   string `json:"request_country_url"`
	RequestCountryParam string `json:"request_country_param"`
	ContactEmail        string `json:"contact_email"`
}

// Countries returns the countries pages can be read from directly. It costs
// nothing.
func (c *Client) Countries(ctx context.Context, opts ...RequestOption) (*Countries, error) {
	var out Countries
	if err := c.Do(ctx, http.MethodGet, "/v1/countries", nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
