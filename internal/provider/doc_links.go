package provider

import "fmt"

const (
	aisiaProductDocsURL = "https://aisia.fr/docs"
	// La référence publique est la page /docs/api du site : l'UI Swagger
	// https://api.aisia.fr/docs est désactivée en production (404).
	aisiaAPIDocsURL = "https://aisia.fr/docs/api"
)

// docLinksForEndpoint — liens markdown vers la doc produit et l'OpenAPI (registry Terraform).
func docLinksForEndpoint(path string) string {
	if path == "" {
		return fmt.Sprintf(
			"\n\n- **Documentation produit** : [aisia.fr/docs](%s)\n- **Référence API** : [aisia.fr/docs/api](%s)",
			aisiaProductDocsURL, aisiaAPIDocsURL,
		)
	}
	return fmt.Sprintf(
		"\n\n- **Endpoint** : `%s`\n- **Documentation produit** : [aisia.fr/docs](%s)\n- **Référence API** : [aisia.fr/docs/api](%s)",
		path, aisiaProductDocsURL, aisiaAPIDocsURL,
	)
}
