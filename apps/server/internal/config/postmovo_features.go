package config

// UnavailableFeatures names what this instance cannot serve, so the app leaves
// it out: tracked links need a host to serve them from (a shared one, or the
// CNAME target customers point their own domain at), a customer's own link
// domain needs that CNAME target, and stock photos and videos need a provider
// key.
func (c *Config) UnavailableFeatures() []string {
	features := []string{}
	if c.LinkSharedHost == "" && c.LinkCNAME == "" {
		features = append(features, "links")
	}
	if c.LinkCNAME == "" {
		features = append(features, "link_domains")
	}
	if c.PexelsAPIKey == "" && c.UnsplashAccessKey == "" && c.PixabayAPIKey == "" {
		features = append(features, "stock_media")
	}
	return features
}
