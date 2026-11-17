package hash

import (
	"testing"
)

func TestHash(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		pass string
		want bool
	}{
		{
			name: "Successful hash",
			pass: "test_pass",
			want: true,
		},
	}
	h := New()
	for _, tt := range tests {
		hashed := h.Hash(tt.pass)
		isSame := h.Check(tt.pass, hashed)
		t.Run(tt.name, func(t *testing.T) {
			if !isSame {
				t.Errorf("Hash is same with plain = %v, want %v", hashed, tt.want)
			}
		})
	}
}
