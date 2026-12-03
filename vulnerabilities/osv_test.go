package vulnerabilities

import "testing"

func TestSeverityAndScore_RatingInWords(t *testing.T) {
	for _, tc := range []struct{ summary, details, want string }{
		{"Important: kernel security update", "", "HIGH"},
		{"Moderate: openssl security update", "", "MEDIUM"},
		{"Buffer overflow in parser", "Allows a remote attacker to follow links.", "UNKNOWN"},
		{"Highly unusual input crashes the server", "", "UNKNOWN"},
		{"Low: curl bug fix", "", "LOW"},
	} {
		v := osvVuln{Summary: tc.summary, Details: tc.details}
		if got, _ := v.severityAndScore(); got != tc.want {
			t.Errorf("%q / %q: got %s, want %s", tc.summary, tc.details, got, tc.want)
		}
	}
}
