package main

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
)

// -------------------------------------------
// CONFIG STRUCT
// -------------------------------------------
// Ye struct provider ke config ko hold karega.
// Terraform se jo "api_base_url" aata hai, yahan store hota hai.
// Ye struct har resource function ko pass hota hai.
type Config struct {
	APIBaseURL string
	Client     *http.Client
}

// -------------------------------------------
// MAIN FUNCTION (Plugin start)
// -------------------------------------------
func main() {
	plugin.Serve(&plugin.ServeOpts{
		ProviderFunc: func() *schema.Provider {
			return Provider()
		},
	})
}

// -------------------------------------------
// Provider Definition
// -------------------------------------------
// Yahan hum batate hain:
// - provider ke config me kya chahiye
// - kaunse resources ye provider handle karega
// - provider config ko kaise load karna hai
func Provider() *schema.Provider {
	return &schema.Provider{
		// Provider ke config fields (like api_base_url)
		Schema: map[string]*schema.Schema{
			"api_base_url": {
				Type:     schema.TypeString,
				Required: true,
			},
		},

		// Resources supported by this provider
		ResourcesMap: map[string]*schema.Resource{
			"notes_note": resourceNote(),
		},

		// Provider ko configure kaise karna hai
		ConfigureContextFunc: providerConfigure,
	}
}

// -------------------------------------------
// CONFIGURE PROVIDER
// -------------------------------------------
// Terraform se config uthao → Config struct banao → return karo
func providerConfigure(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {

	apiURL := d.Get("api_base_url").(string)

	conf := &Config{
		APIBaseURL: apiURL,
		Client:     &http.Client{},
	}

	// Returning empty diagnostics means no error
	return conf, nil
}
