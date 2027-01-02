package mathutil

import (
	"testing"
)

func TestDivide(t *testing.T) {
	tests := []struct {
		name    string
		a       float64
		b       float64
		want    float64
		wantErr bool
	}{
		{

			name:    "normal division",
			a:       10,
			b:       2,
			want:    5,
			wantErr: false,
		},
		{

			name:    "decimal division",
			a:       5,
			b:       2,
			want:    2.5,
			wantErr: false,
		},

		{

			name:    "divide by zero",
			a:       5,
			b:       0,
			want:    0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Divide(tt.a, tt.b)

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}
			if err == nil && result != tt.want {
				t.Errorf("expected %v, got %v", tt.want, result)
			}
		})
	}
}
