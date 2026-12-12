package provider

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	userAccPassword1 = "First-Pass-2026!"
	userAccPassword2 = "Second-Pass-2026!"
)

func TestAccUserResourcePassword(t *testing.T) {
	realm := rxRealmName()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{ // Create: the password is set but never stored.
				Config: testAccUserPasswordConfig(realm, userAccPassword1, "1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("ferriskey_user.test", "password_wo"),
					resource.TestCheckResourceAttr("ferriskey_user.test", "password_trigger", "1"),
					resource.TestCheckResourceAttr("ferriskey_user.test", "password_temporary", "false"),
					testAccCheckUserLogin(realm, userAccPassword1, true),
				),
			},
			{ // A new password without a new trigger is not sent.
				Config: testAccUserPasswordConfig(realm, userAccPassword2, "1"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: testAccCheckUserLogin(realm, userAccPassword1, true),
			},
			{ // Changing the trigger sends it.
				Config: testAccUserPasswordConfig(realm, userAccPassword2, "2"),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckUserLogin(realm, userAccPassword2, true),
					testAccCheckUserLogin(realm, userAccPassword1, false),
				),
			},
			{
				ResourceName:            "ferriskey_user.test",
				ImportState:             true,
				ImportStateIdFunc:       importStateIDFunc("ferriskey_user.test"),
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password_trigger"},
			},
		},
	})
}

// testAccCheckUserLogin tries the password grant as the test user through the
// test client, and checks whether the login succeeds.
func testAccCheckUserLogin(realm, password string, wantOK bool) resource.TestCheckFunc {
	return func(*terraform.State) error {
		form := url.Values{
			"grant_type": {"password"},
			"client_id":  {"login-check"},
			"username":   {"pwuser"},
			"password":   {password},
		}
		endpoint := strings.TrimRight(os.Getenv("FERRISKEY_URL"), "/") + "/realms/" + url.PathEscape(realm) + "/protocol/openid-connect/token"
		resp, err := http.PostForm(endpoint, form)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if ok := resp.StatusCode == http.StatusOK; ok != wantOK {
			return fmt.Errorf("login with %q: got HTTP %d, want success=%t", password, resp.StatusCode, wantOK)
		}
		return nil
	}
}

func testAccUserPasswordConfig(realm, password, trigger string) string {
	return fmt.Sprintf(`
resource "ferriskey_realm" "test" {
  name = %q
}

resource "ferriskey_client" "login_check" {
  realm                        = ferriskey_realm.test.name
  client_id                    = "login-check"
  name                         = "login-check"
  client_type                  = "public"
  public_client                = true
  direct_access_grants_enabled = true
}

resource "ferriskey_user" "test" {
  realm            = ferriskey_realm.test.name
  username         = "pwuser"
  email            = "pwuser@example.com"
  email_verified   = true
  password_wo      = %q
  password_trigger = %q
}
`, realm, password, trigger)
}
