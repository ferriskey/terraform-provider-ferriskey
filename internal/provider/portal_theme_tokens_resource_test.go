package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func testAccPortalThemeTokensConfig(realm, links string) string {
	return fmt.Sprintf(`
resource "ferriskey_realm" "test" {
  name = %q
}

resource "ferriskey_portal_theme_tokens" "test" {
  realm  = ferriskey_realm.test.name
  config = jsonencode({
    colors     = { links = %q }
    darkColors = { pageBackground = "#0a090b" }
  })
}
`, realm, links)
}

func TestAccPortalThemeTokensResource(t *testing.T) {
	realm := testAccPortalRealm()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccPortalThemeTokensConfig(realm, "#111111"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("ferriskey_portal_theme_tokens.test", "id", realm),
					resource.TestCheckResourceAttr("ferriskey_portal_theme_tokens.test", "config",
						`{"colors":{"links":"#111111"},"darkColors":{"pageBackground":"#0a090b"}}`),
				),
			},
			{
				ResourceName:            "ferriskey_portal_theme_tokens.test",
				ImportState:             true,
				ImportStateId:           realm,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"config"},
			},
			{
				Config: testAccPortalThemeTokensConfig(realm, "#222222"),
				Check: resource.TestCheckResourceAttr("ferriskey_portal_theme_tokens.test", "config",
					`{"colors":{"links":"#222222"},"darkColors":{"pageBackground":"#0a090b"}}`),
			},
		},
	})
}
