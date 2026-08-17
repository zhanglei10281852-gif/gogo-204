package stoich

import (
	"math"
	"strings"
	"testing"

	"retort/internal/balance"
)

func roughly(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func worked(t *testing.T, text string) *balance.Balanced {
	t.Helper()
	held, err := balance.BalanceText(text)
	if err != nil {
		t.Fatalf("BalanceText(%s): %v", text, err)
	}
	return held
}

// TestThePlanWorkedBackwardsPrints covers the report of a plan that was worked the
// other way round. Asked forwards, a plan has a reagent that runs out first, and that
// reagent is the answer: putting more of anything else in changes nothing. Asked
// backwards, from a wanted amount of a product, there is no such reagent, because
// nothing has been put in yet. The plan says how much to put in, and every reagent of
// it is there in whatever quantity the answer calls for.
//
// So the two reports differ in one line, and the backwards one is not a rare case: it
// is the question a chemist asks when they know what they want out. Both have to print.
func TestThePlanWorkedBackwardsPrints(t *testing.T) {
	held := worked(t, "CaCO3 + HCl -> CaCl2 + H2O + CO2")
	if got := held.Equation(); got != "CaCO3 + 2 HCl -> CaCl2 + H2O + CO2" {
		t.Fatalf("the equation balances as %q", got)
	}
	plan, err := FromProduct(held, Amount{Formula: "CO2", Grams: 10})
	if err != nil {
		t.Fatalf("FromProduct: %v", err)
	}
	if !plan.Backwards || plan.Target != "CO2" {
		t.Fatalf("the plan is %+v", plan)
	}
	if plan.Limiting != nil {
		t.Fatalf("Limiting = %+v, and a plan worked backwards has none", *plan.Limiting)
	}
	if !roughly(plan.Extent, 0.227226) {
		t.Fatalf("Extent = %v, want about 0.227226", plan.Extent)
	}

	text := plan.Render()
	for _, want := range []string{
		"plan      CaCO3 + 2 HCl -> CaCl2 + H2O + CO2",
		"extent    0.227226 turn(s) of the equation",
		"limiting  none; the plan is worked backwards from CO2",
		"100.0860",
		"36.4580",
		"in excess",
		"110.9780",
		"44.0090",
		"10.0000",
		"totals    39.3106 g in and 39.3106 g out",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the report of a plan worked backwards leaves %q out:\n%s", want, text)
		}
	}
	if strings.Contains(text, "limiting  CO2") || strings.Contains(text, "limiting  CaCO3") {
		t.Fatalf("the report names a limiting reagent of a plan that has none:\n%s", text)
	}

	// Asked backwards in moles, and of an equation with a coefficient on the product,
	// the report reads the same way.
	other := worked(t, "Fe + O2 -> Fe2O3")
	back, err := FromProduct(other, Amount{Formula: "Fe2O3", Moles: 2})
	if err != nil {
		t.Fatalf("FromProduct: %v", err)
	}
	if back.Limiting != nil {
		t.Fatalf("Limiting = %+v", *back.Limiting)
	}
	text = back.Render()
	for _, want := range []string{
		"plan      4 Fe + 3 O2 -> 2 Fe2O3",
		"extent    1.000000 turn(s) of the equation",
		"limiting  none; the plan is worked backwards from Fe2O3",
		"159.6870",
		"totals    319.3740 g in and 319.3740 g out",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the report leaves %q out:\n%s", want, text)
		}
	}

	// Every worked example that is asked backwards prints, whichever product it is
	// asked about.
	for _, formula := range []string{"CaCl2", "H2O", "CO2"} {
		one, err := FromProduct(held, Amount{Formula: formula, Moles: 1})
		if err != nil {
			t.Fatalf("FromProduct(%s): %v", formula, err)
		}
		got := one.Render()
		if !strings.Contains(got, "limiting  none; the plan is worked backwards from "+formula) {
			t.Fatalf("the report of a plan worked backwards from %s reads:\n%s", formula, got)
		}
		if !strings.Contains(got, "plan      CaCO3 + 2 HCl -> CaCl2 + H2O + CO2") {
			t.Fatalf("the report of a plan worked backwards from %s reads:\n%s", formula, got)
		}
	}

	// And a plan worked forwards still names the reagent that runs out, so that the one
	// line is the only difference between the two reports.
	forward, err := FromReactants(held, []Amount{{Formula: "CaCO3", Grams: 100.086}})
	if err != nil {
		t.Fatalf("FromReactants: %v", err)
	}
	if forward.Limiting == nil || forward.Limiting.Formula != "CaCO3" {
		t.Fatalf("Limiting = %+v, want the limestone", forward.Limiting)
	}
	text = forward.Render()
	if !strings.Contains(text, "limiting  CaCO3 at 100.0860 g/mol, 1.000000 mol supplied against 1 per turn") {
		t.Fatalf("the report of a plan worked forwards reads:\n%s", text)
	}
	if strings.Contains(text, "worked backwards") {
		t.Fatalf("a plan worked forwards says it was worked backwards:\n%s", text)
	}
}
