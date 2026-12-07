package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type ok struct{ _ int }

func (*ok) Given() error { return nil }
func (*ok) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*ok) Check(c *lexlegis.C) { c.Verify(true, "") }

type (
	BalanceNeverNegativeLaw struct{ ok }
	HTTPRetryLaw            struct{ ok }
	OAuth2TokenLaw          struct{ ok }
	LoginTest               struct{ ok }
	Balance_NeverLaw        struct{ ok }
	Law                     struct{ ok }
)

func TestBalanceNeverNegativeLaw(t *testing.T) {
	lexlegis.Run(t, func() *BalanceNeverNegativeLaw { return &BalanceNeverNegativeLaw{} })
}
func TestHTTPRetryLaw(t *testing.T) {
	lexlegis.Run(t, func() *HTTPRetryLaw { return &HTTPRetryLaw{} })
}
func TestOAuth2TokenLaw(t *testing.T) {
	lexlegis.Run(t, func() *OAuth2TokenLaw { return &OAuth2TokenLaw{} })
}
func TestLoginTest(t *testing.T) { lexlegis.Run(t, func() *LoginTest { return &LoginTest{} }) }
func TestBalance_NeverLaw(t *testing.T) {
	lexlegis.Run(t, func() *Balance_NeverLaw { return &Balance_NeverLaw{} })
}
func TestLaw(t *testing.T) { lexlegis.Run(t, func() *Law { return &Law{} }) }
