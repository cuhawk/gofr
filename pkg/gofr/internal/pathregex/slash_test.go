package pathregex

import "testing"

func TestAdmitsSlash(t *testing.T) {
	testCases := []struct {
		name    string
		pattern string
		want    bool
	}{
		{"literal slash", `/`, true},
		{"escaped slash", `\x2f`, true},
		{"slash in character class", `[a-z/]+`, true},
		{"wildcard", `.*`, true},
		{"excluded slash", `[^/]+`, false},
		{"digits", `[0-9]+`, false},
		{"invalid regex", `[`, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := AdmitsSlash(tc.pattern); got != tc.want {
				t.Errorf("AdmitsSlash(%q) = %t, want %t", tc.pattern, got, tc.want)
			}
		})
	}
}
