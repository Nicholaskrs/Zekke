package helpers

import "testing"

func TestEscapeLike(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Admin", "Admin"},
		{"", ""},
		{"100%", `100\%`},
		{"super_user", `super\_user`},
		{`back\slash`, `back\\slash`},
		{`%_\`, `\%\_\\`},
	}
	for _, tt := range tests {
		if got := EscapeLike(tt.in); got != tt.want {
			t.Errorf("EscapeLike(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
